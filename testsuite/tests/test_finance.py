import asyncio

import pytest
from yarl import URL

HEADER = (
    'Дата операции', 'Дата платежа', 'Номер карты', 'Статус', 'Сумма операции', 'Валюта операции', 'Сумма платежа',
    'Валюта платежа', 'Кэшбэк', 'Категория', 'MCC', 'Описание', 'Бонусы (включая кэшбэк)', 'Округление на инвесткопилку',
    'Сумма операции с округлением',
)


def line(*cells):
    return ';'.join('"' + cell.replace('"', '""') + '"' for cell in cells)


def row(date, amount, category, description, status='OK', card='', mcc='', cashback='', currency='RUB'):
    return line(date, date[:10], card, status, amount, currency, amount, currency, cashback, category, mcc, description,
                '0,00', '0,00', amount)


def statement(*rows):
    return '\n'.join([line(*HEADER), *rows])


JUNE = row('30.06.2026 23:59:59', '-100,10', 'Супермаркеты', 'Лавка', mcc='5411')
STATEMENT = statement(
    JUNE,
    row('01.07.2026 00:00:05', '84251,00', 'Зарплата', 'Пополнение. ООО "Ромашка". Зарплата', card='*1234'),
    row('02.07.2026 10:00:00', '-1157,30', 'Другое', 'Platido', mcc='4900'),
    row('03.07.2026 10:00:00', '-20000,00', 'Переводы', 'ОАО Ардшинбанк'),
    row('04.07.2026 10:00:00', '-5000,00', 'Переводы', 'Анна К.'),
    row('04.07.2026 10:00:30', '5000,00', 'Переводы', 'Анна К.'),
    row('05.07.2026 10:00:00', '-300,00', 'Переводы', 'Анна К.'),
    row('06.07.2026 10:00:00', '1532532,76', 'Переводы', 'Закрытие вклада Т-Банк'),
    row('06.07.2026 10:05:00', '-1530000,00', 'Переводы', 'Пополнение вклада'),
    row('07.07.2026 10:00:00', '-158,00', 'Цифровые товары', 'Steambuy', status='FAILED'),
    row('08.07.2026 10:00:00', '-900,20', 'Супермаркеты', 'ЛАВКА', mcc='5411', cashback='9,01'),
    row('09.07.2026 10:00:00', '854,18', 'Супермаркеты', "О'КЕЙ", mcc='5411'),
    row('10.07.2026 10:00:00', '118,00', 'Бонусы', 'Зачисление кэшбэка'),
    row('11.07.2026 10:00:00', 'много', 'Другое', 'Без суммы'),
)
IMPORTED = {'inserted': 12, 'duplicates': 0, 'skippedFailed': 1, 'badRows': 1}


@pytest.fixture
def admin(auth):
    return auth('admin', 'admin-1')


@pytest.fixture
def upload(service_client, admin):
    async def run(csv=STATEMENT, **body):
        response = await service_client.post('/api/finance/import', json={'csv': csv, **body}, headers=admin)
        assert response.status == 200
        assert response.json()['success'] is True
        return response.json()['data']

    return run


@pytest.fixture
def get(service_client, admin):
    async def run(path, **params):
        response = await service_client.get(f'/api/finance/{path}', params=params, headers=admin)
        assert response.status == 200, response.text
        return response

    return run


async def test_import(upload, select, wait_for):
    assert await upload(filename='  july.csv ') == IMPORTED

    assert len(select('SELECT id FROM finance_operations')) == 12
    rows = select("""
        SELECT op_at AT TIME ZONE 'UTC' = '2026-07-08T07:00:00' AS same_time, ym, pay_date, card, amount::FLOAT, currency,
               bank_category, mcc, description, cashback::FLOAT, flow, bucket, income_source
        FROM finance_operations WHERE cashback > 0
    """)
    assert rows == [{
        'same_time': True,
        'ym': '2026-07',
        'pay_date': '08.07.2026',
        'card': '',
        'amount': -900.2,
        'currency': 'RUB',
        'bank_category': 'Супермаркеты',
        'mcc': '5411',
        'description': 'ЛАВКА',
        'cashback': 9.01,
        'flow': 'expense',
        'bucket': 'Продукты (супермаркеты)',
        'income_source': '',
    }]
    audit = await wait_for(lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs'))
    assert audit == [{
        'action': 'finance.imported',
        'actor_id': 'admin-1',
        'target_type': 'finance_operations',
        'target_id': 'july.csv',
        'metadata': IMPORTED,
    }]


async def test_import_again_adds_nothing(upload, select, wait_for):
    await upload()
    before = select('SELECT * FROM finance_operations ORDER BY id')

    assert await upload() == {**IMPORTED, 'inserted': 0, 'duplicates': 12}

    assert select('SELECT * FROM finance_operations ORDER BY id') == before
    targets = await wait_for(lambda: select('SELECT target_id FROM audit_logs'))
    assert targets[0] == {'target_id': 'statement.csv'}


async def test_import_overlapping_statement(upload, select):
    """The second statement brings the other half of a pair, so an old operation changes its flow."""
    await upload(statement(JUNE, row('04.07.2026 10:00:00', '-5000,00', 'Переводы', 'Анна К.')))
    flows = "SELECT flow, bucket FROM finance_operations WHERE description = 'Анна К.' ORDER BY op_at"
    assert select(flows) == [{'flow': 'expense', 'bucket': 'Переводы другим людям'}]

    result = await upload(statement(
        JUNE,
        JUNE,
        row('04.07.2026 10:02:00', '5000,00', 'Переводы', 'Анна К.'),
    ))

    assert result == {'inserted': 1, 'duplicates': 2, 'skippedFailed': 0, 'badRows': 0}
    assert select(flows) == [{'flow': 'wash', 'bucket': ''}, {'flow': 'wash', 'bucket': ''}]


async def test_import_at_the_same_time(upload, select):
    await asyncio.gather(*(upload() for _ in range(4)))

    assert len(select('SELECT id FROM finance_operations')) == 12


@pytest.mark.go_only('the old backend has the rules in its code')
async def test_import_uses_personal_rules(upload, select, get):
    await upload(statement(
        row('01.07.2026 10:00:00', '-7000,00', 'Переводы', 'Иван И.'),
        row('02.07.2026 10:00:00', '900,00', 'Другое', 'Анна Иванова'),
        row('03.07.2026 10:00:00', '-400,00', 'Переводы', 'Мария И.'),
        row('04.07.2026 10:00:00', '-250,00', 'Другое', 'IP SIDOROV'),
    ))

    assert select('SELECT description, flow, bucket, income_source FROM finance_operations ORDER BY op_at') == [
        {'description': 'Иван И.', 'flow': 'internal', 'bucket': '', 'income_source': ''},
        {'description': 'Анна Иванова', 'flow': 'income', 'bucket': '', 'income_source': 'Семья'},
        {'description': 'Мария И.', 'flow': 'expense', 'bucket': 'Семья', 'income_source': ''},
        {'description': 'IP SIDOROV', 'flow': 'expense', 'bucket': 'Питомцы', 'income_source': ''},
    ]
    summary = (await get('summary')).json()['data']
    assert summary['totals'] == {'income': 900, 'expense': 650, 'saved': 250}
    assert summary['internalVolume'] == 7000
    assert summary['buckets'] == [
        {'bucket': 'Семья', 'total': 400, 'merchants': [{'name': 'Мария И.', 'total': 400, 'count': 1}]},
        {'bucket': 'Питомцы', 'total': 250, 'merchants': [{'name': 'Ветклиника', 'total': 250, 'count': 1}]},
    ]


async def test_import_windows_file(upload, get):
    await upload('\ufeff' + statement(JUNE).replace('"', '').replace('\n', '\r\n') + '\r\n;;;\r\n')

    (operation,) = (await get('export', format='json')).json()['data']['operations']
    assert (operation['description'], operation['mcc']) == ('Лавка', '5411')


@pytest.mark.parametrize('body, message', [
    ({'csv': 'просто текст'}, 'Это не похоже на CSV-выписку Т-Банка: не нашла колонку «Дата операции»'),
    (
        {'csv': 'Дата операции;Описание\n01.07.2026 10:00:00;Лавка'},
        'Это не похоже на CSV-выписку Т-Банка: нет колонок «Сумма операции» и «Описание»',
    ),
    ({'csv': ''}, 'csv: Пустой файл'),
    ({'csv': 'x' * 2_000_001}, 'csv: Файл больше 2 МБ — выгрузи период покороче'),
    ({'csv': 5}, None),
    ({'csv': None}, None),
    ({}, None),
    ({'csv': STATEMENT, 'filename': 'x' * 201}, None),
])
async def test_import_refuses(service_client, admin, select, body, message):
    response = await service_client.post('/api/finance/import', json=body, headers=admin)

    assert response.status == 400
    assert response.json()['success'] is False
    if message:
        assert response.json() == {'success': False, 'message': message}
    else:
        assert '2 МБ' not in response.json()['message']
    assert select('SELECT id FROM finance_operations') == []
    assert select('SELECT id FROM audit_logs') == []


async def test_import_accepts_more_than_the_common_limit(upload):
    description = 'x' * 1_500_000

    result = await upload(statement(JUNE, row('01.07.2026 10:00:00', '-1,00', 'Другое', description, status='FAILED')))

    assert result == {'inserted': 1, 'duplicates': 0, 'skippedFailed': 1, 'badRows': 0}


async def test_import_has_its_own_limit(service_client, admin):
    response = await service_client.post('/api/finance/import', json={'csv': 'x' * 4_200_000}, headers=admin)

    assert response.status == 413


async def test_summary(upload, get):
    await upload()

    assert (await get('summary')).json() == {
        'success': True,
        'data': {
            'range': {'from': '2026-06', 'to': '2026-07'},
            'months': [
                {'ym': '2026-06', 'income': 0, 'expense': 100.1},
                {'ym': '2026-07', 'income': 84369, 'expense': 21503.32},
            ],
            'coverage': [{'ym': '2026-06', 'count': 1}, {'ym': '2026-07', 'count': 11}],
            'totals': {'income': 84369, 'expense': 21603.42, 'saved': 62765.58},
            'incomeBySource': [
                {
                    'source': 'Зарплата',
                    'total': 84251,
                    'payers': [{'name': 'Пополнение. ООО "Ромашка". Зарплата', 'total': 84251, 'count': 1}],
                },
                {
                    'source': 'Кэшбэк и бонусы',
                    'total': 118,
                    'payers': [{'name': 'Зачисление кэшбэка', 'total': 118, 'count': 1}],
                },
            ],
            'buckets': [
                {
                    'bucket': 'ИИ-инструменты',
                    'total': 20000,
                    'merchants': [{'name': 'ОАО Ардшинбанк (ИИ-подписки)', 'total': 20000, 'count': 1}],
                },
                {
                    'bucket': 'ЖКХ и квартира',
                    'total': 1157.3,
                    'merchants': [{'name': 'Дом онлайн/Platido (квартплата)', 'total': 1157.3, 'count': 1}],
                },
                {
                    'bucket': 'Переводы другим людям',
                    'total': 300,
                    'merchants': [{'name': 'Анна К.', 'total': 300, 'count': 1}],
                },
                {
                    'bucket': 'Продукты (супермаркеты)',
                    'total': 146.12,
                    'merchants': [
                        {'name': 'Лавка', 'total': 1000.3, 'count': 2},
                        {'name': "О'КЕЙ", 'total': -854.18, 'count': 0},
                    ],
                },
            ],
            'subscriptions': [],
            'internalVolume': 3062532.76,
            'washVolume': 10000,
        },
    }


async def test_summary_of_a_period(upload, get):
    await upload()

    data = (await get('summary', to='2026-06', **{'from': '2026-06'})).json()['data']

    assert data['range'] == {'from': '2026-06', 'to': '2026-06'}
    assert data['totals'] == {'income': 0, 'expense': 100.1, 'saved': -100.1}
    assert [month['ym'] for month in data['months']] == ['2026-06', '2026-07']
    assert len(data['coverage']) == 2
    assert data['incomeBySource'] == []
    assert data['internalVolume'] == 0


async def test_summary_subscriptions(upload, get):
    await upload(statement(*(
        row(f'05.{month:02}.2026 10:00:00', amount, 'Цифровые товары', 'Подписка Музыка')
        for month, amount in enumerate(['-299,00', '-299,00', '-299,00', '-299,00', '-299,00', '-320,50'], start=1)
    )))

    data = (await get('summary')).json()['data']

    assert data['subscriptions'] == [{'name': 'Подписка Музыка', 'average': 303, 'monthsCount': 6, 'total': 1815.5}]


async def test_summary_of_an_empty_ledger(get):
    assert (await get('summary')).json()['data'] == {
        'range': {'from': None, 'to': None},
        'months': [],
        'coverage': [],
        'totals': {'income': 0, 'expense': 0, 'saved': 0},
        'incomeBySource': [],
        'buckets': [],
        'subscriptions': [],
        'internalVolume': 0,
        'washVolume': 0,
    }


async def test_operations_of_a_bucket(upload, get):
    await upload()

    body = (await get('operations', bucket='Продукты (супермаркеты)')).json()

    assert body['success'] is True
    operations = body['data']['operations']
    assert [operation['opAt'] for operation in operations] == [
        '2026-07-09T07:00:00.000Z', '2026-07-08T07:00:00.000Z', '2026-06-30T20:59:59.000Z',
    ]
    assert isinstance(operations[1].pop('id'), str)
    assert operations[1] == {
        'opAt': '2026-07-08T07:00:00.000Z',
        'merchant': 'ЛАВКА',
        'description': 'ЛАВКА',
        'amount': -900.2,
        'card': '',
        'mcc': '5411',
        'bankCategory': 'Супермаркеты',
        'cashback': 9.01,
    }


@pytest.mark.parametrize('params, merchants', [
    ({'bucket': ' ИИ-инструменты ', 'from': '2026-07', 'to': '2026-07'}, ['ОАО Ардшинбанк (ИИ-подписки)']),
    ({'bucket': 'ИИ-инструменты', 'from': '2026-08'}, []),
    ({'bucket': 'Продукты (супермаркеты)', 'to': '2026-06'}, ['Лавка']),
    ({'source': 'Кэшбэк и бонусы'}, ['Зачисление кэшбэка']),
    # A source and a bucket belong to different flows.
    ({'bucket': 'Зарплата'}, []),
    ({'source': 'ИИ-инструменты'}, []),
])
async def test_operations_filters(upload, get, params, merchants):
    await upload()

    operations = (await get('operations', **params)).json()['data']['operations']

    assert [operation['merchant'] for operation in operations] == merchants


async def test_export_csv(upload, get):
    await upload(statement(
        row('01.07.2026 00:00:05', '-100,00', '+Категория', '=HYPERLINK("http://example.com")', mcc='@1', card='*1234'),
        row('02.07.2026 10:00:00', '7,50', 'Бонусы', '-5% за покупку', cashback='0,05', currency='USD'),
        row('01.08.2026 10:00:00', '-1,00', 'Другое', 'Другой месяц'),
    ))

    response = await get('export', **{'from': '2026-07', 'to': '2026-07'})

    assert response.headers['Content-Type'] == 'text/csv; charset=utf-8'
    assert response.headers['X-Content-Type-Options'] == 'nosniff'
    assert response.headers['Content-Disposition'] == 'attachment; filename="finance-2026-07-2026-07.csv"'
    assert response.content.decode() == '\ufeff' + '\n'.join([
        line(*HEADER, 'Поток', 'Категория учёта', 'Источник дохода'),
        line('01.07.2026 00:00:05', '01.07.2026', '*1234', 'OK', '-100,00', 'RUB', '-100,00', 'RUB', '', "'+Категория",
             "'@1", '\'=HYPERLINK("http://example.com")', '0,00', '0,00', '-100,00', 'expense', 'Остальное', ''),
        line('02.07.2026 10:00:00', '02.07.2026', '', 'OK', '7,50', 'USD', '7,50', 'USD', '0,05', 'Бонусы', '',
             '-5% за покупку', '0,00', '0,00', '7,50', 'income', '', 'Кэшбэк и бонусы'),
    ])


@pytest.mark.parametrize('params, filename', [
    ({}, 'finance-all-all.csv'),
    ({'from': '2026-07', 'format': 'csv'}, 'finance-2026-07-all.csv'),
])
async def test_export_csv_name(get, params, filename):
    response = await get('export', **params)

    assert response.headers['Content-Disposition'] == f'attachment; filename="{filename}"'
    assert len(response.content.decode().split('\n')) == 1


async def test_export_json(upload, get):
    await upload()

    response = await get('export', format='json', to='2026-06')

    assert 'Content-Disposition' not in response.headers
    body = response.json()
    assert isinstance(body['data']['operations'][0].pop('id'), str)
    assert body == {'success': True, 'data': {'operations': [{
        'opAt': '2026-06-30T20:59:59.000Z',
        'ym': '2026-06',
        'payDate': '30.06.2026',
        'card': '',
        'amount': -100.1,
        'currency': 'RUB',
        'bankCategory': 'Супермаркеты',
        'mcc': '5411',
        'description': 'Лавка',
        'cashback': 0,
        'flow': 'expense',
        'bucket': 'Продукты (супермаркеты)',
        'incomeSource': '',
    }]}}


NO_TARGET = 'Нужна либо категория расходов (bucket), либо источник дохода (source)'


@pytest.mark.parametrize('path, params, message', [
    ('summary', {'from': '2026-13'}, 'from: Ожидается месяц в формате YYYY-MM'),
    ('summary', {'to': ''}, 'to: Ожидается месяц в формате YYYY-MM'),
    ('export', {'from': '2026-7'}, 'from: Ожидается месяц в формате YYYY-MM'),
    ('export', {'format': 'xml'}, 'format: Invalid option: expected one of "csv"|"json"'),
    ('operations', {'bucket': 'Налоги', 'to': 'июль'}, 'to: Ожидается месяц в формате YYYY-MM'),
    ('operations', {}, NO_TARGET),
    ('operations', {'bucket': 'Налоги', 'source': 'Зарплата'}, NO_TARGET),
    ('operations', {'bucket': ' '}, None),
    ('operations', {'source': 'x' * 121}, None),
])
async def test_wrong_query(service_client, admin, path, params, message):
    response = await service_client.get(f'/api/finance/{path}', params=params, headers=admin)

    assert response.status == 400
    assert response.json()['success'] is False
    if message:
        assert response.json() == {'success': False, 'message': message}


@pytest.mark.parametrize('path', ['summary?from=%zz', 'export?format=json&from=%zz'])
async def test_broken_query(service_client, admin, upload, path):
    """A lost filter would give the whole ledger instead of a period."""
    await upload()

    response = await service_client.get(URL(service_client.url(f'/api/finance/{path}'), encoded=True), headers=admin)

    assert response.status == 400


@pytest.mark.parametrize('name', ['%ff', pytest.param('%00', marks=pytest.mark.go_only('the old backend answers 500'))])
async def test_operations_of_a_broken_name(service_client, admin, name):
    address = service_client.url(f'/api/finance/operations?bucket={name}')

    response = await service_client.get(URL(address, encoded=True), headers=admin)

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'operations': []}}


OPERATIONS = [
    ('POST', 'import'),
    ('GET', 'summary'),
    ('GET', 'operations?bucket=x'),
    ('GET', 'export'),
]


@pytest.mark.parametrize('method, path', OPERATIONS)
@pytest.mark.parametrize('role, status, message', [(None, 401, 'Unauthorized'), ('user', 403, 'Forbidden: admin only')])
async def test_admin_only(service_client, auth, select, method, path, role, status, message):
    body = {'json': {'csv': STATEMENT}} if method == 'POST' else {}
    response = await service_client.request(method, f'/api/finance/{path}', headers=auth(role) if role else {}, **body)

    assert response.status == status
    assert response.json() == {'success': False, 'message': message}
    assert select('SELECT id FROM finance_operations') == []


@pytest.mark.parametrize('method, path', OPERATIONS)
async def test_closed_for_the_news_bot(service_client, bot_auth, method, path):
    body = {'json': {'csv': STATEMENT}} if method == 'POST' else {}
    response = await service_client.request(method, f'/api/finance/{path}', headers=bot_auth, **body)

    assert response.status == 403
    assert response.json() == {'success': False, 'message': 'Forbidden: service token'}


@pytest.mark.parametrize('method, path', [('GET', 'import'), ('POST', 'summary'), ('POST', 'operations'), ('POST', 'export')])
async def test_wrong_method(service_client, admin, method, path):
    assert (await service_client.request(method, f'/api/finance/{path}', headers=admin)).status == 405
