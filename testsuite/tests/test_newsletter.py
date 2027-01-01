import email
import re
from email.header import decode_header, make_header

import pytest

NO_SMTP = 'the old backend sends letters only through the real mail provider'
ADDRESS = 'Reader@example.com'
BODY = {'email': ADDRESS, 'personalDataConsent': True, 'personalDataConsentVersion': '2026-07-22'}
DIGEST = {'subject': 'Дайджест недели', 'html': '<p>Привет</p>'}
SUBSCRIBERS = """
INSERT INTO subscribers (id, email, status, confirm_token, confirm_expires_at, unsubscribe_token, created_at, confirmed_at)
VALUES
  ('s-pending', 'pending@example.com', 'pending', 'confirm-1', NOW() + INTERVAL '1 hour', 'stop-1', '2026-01-01T00:00:00Z', NULL),
  ('s-expired', 'expired@example.com', 'pending', 'confirm-2', NOW() - INTERVAL '1 hour', 'stop-2', '2026-01-01T00:00:00Z', NULL),
  ('s-confirmed', 'confirmed@example.com', 'confirmed', NULL, NULL, 'stop-3', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z'),
  ('s-gone', 'gone@example.com', 'unsubscribed', NULL, NULL, 'stop-4', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')
"""
EVENTS = 'SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs'


@pytest.fixture
async def collection_off(service_client, auth):
    """Switches the flag through the API: the old backend keeps flags in memory, the next test needs it back."""
    headers = auth('admin')

    async def switch(enabled):
        response = await service_client.post(
            '/api/admin/settings/pd-collection', json={'enabled': enabled}, headers=headers
        )
        assert response.status == 200

    await switch(False)
    yield
    await switch(True)


def read_letter(letter):
    message = email.message_from_bytes(letter['raw'])
    return {
        'to': letter['to'],
        'from': str(make_header(decode_header(message['From']))),
        'subject': str(make_header(decode_header(message['Subject']))),
        'html': message.get_payload(decode=True).decode(),
    }


@pytest.mark.go_only(NO_SMTP)
async def test_subscribe(service_client, letters, select, wait_for):
    response = await service_client.post('/api/newsletter/subscribe', json={**BODY, 'email': f' {ADDRESS} '})

    assert response.status == 201
    answer = response.json()
    subscriber = answer['data']['subscriber']
    assert answer == {
        'success': True,
        'data': {
            'subscriber': {
                'id': subscriber['id'],
                'email': ADDRESS,
                'status': 'pending',
                'createdAt': subscriber['createdAt'],
                'confirmedAt': None,
            }
        },
    }

    [row] = select("""
        SELECT confirm_token, unsubscribe_token, personal_data_consent_version,
          personal_data_consent_at > NOW() - INTERVAL '1 minute' AS has_consent,
          confirm_expires_at - NOW() > INTERVAL '23 hours' AS is_fresh
        FROM subscribers
    """)
    assert row['has_consent'] and row['is_fresh'] and row['unsubscribe_token']
    assert row['personal_data_consent_version'] == '2026-07-22'

    [letter] = map(read_letter, letters)
    assert letter['to'] == [ADDRESS]
    assert letter['from'] == 'AI First — рассылка <robot@example.com>'
    assert letter['subject'] == 'Подтвердите подписку на рассылку'
    assert 'Ссылка действует 24 часа.' in letter['html']
    link = f'http://localhost:3033/newsletter/confirm/?token={row["confirm_token"]}'
    assert f'href="{link}"' in letter['html']

    assert await wait_for(lambda: select(EVENTS)) == [{
        'action': 'newsletter.subscribed',
        'actor_id': None,
        'target_type': 'subscriber',
        'target_id': subscriber['id'],
        'metadata': {'email': ADDRESS},
    }]


@pytest.mark.go_only(NO_SMTP)
@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS])
@pytest.mark.parametrize('address, subscriber_id', [
    ('PENDING@example.com', 's-pending'),
    ('gone@example.com', 's-gone'),
])
async def test_subscribe_again(service_client, letters, select, address, subscriber_id):
    response = await service_client.post('/api/newsletter/subscribe', json={**BODY, 'email': address})

    assert response.status == 201
    subscriber = response.json()['data']['subscriber']
    assert (subscriber['id'], subscriber['status'], subscriber['confirmedAt']) == (subscriber_id, 'pending', None)
    assert len(letters) == 1

    rows = select('SELECT id, confirm_token FROM subscribers')
    assert 's-expired' not in [row['id'] for row in rows]
    [token] = [row['confirm_token'] for row in rows if row['id'] == subscriber_id]
    assert token not in (None, 'confirm-1')


@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS])
async def test_subscribe_confirmed(service_client, letters, select):
    response = await service_client.post('/api/newsletter/subscribe', json={**BODY, 'email': 'Confirmed@example.com'})

    assert response.status == 409
    assert response.json() == {'success': False, 'message': 'Вы уже подписаны'}
    assert letters == []
    assert select("""
        SELECT status, confirm_token, confirmed_at::text, unsubscribe_token, personal_data_consent_version
        FROM subscribers WHERE id = 's-confirmed'
    """) == [{
        'status': 'confirmed',
        'confirm_token': None,
        'confirmed_at': '2026-01-02 00:00:00+00',
        'unsubscribe_token': 'stop-3',
        'personal_data_consent_version': '2026-07-22',
    }]


@pytest.mark.parametrize('change, field', [
    ({'email': 'not-an-email'}, 'email'),
    ({'email': 'two..dots@example.com'}, 'email'),
    ({'email': f'{"x" * 250}@example.com'}, 'email'),
    ({'personalDataConsent': False}, 'personalDataConsent'),
    ({'personalDataConsent': None}, 'personalDataConsent'),
    ({'personalDataConsentVersion': '2020-01-01'}, 'personalDataConsentVersion'),
])
async def test_subscribe_refuses(service_client, letters, select, change, field):
    response = await service_client.post('/api/newsletter/subscribe', json={**BODY, **change})

    assert response.status == 400
    assert response.json()['success'] is False
    assert response.json()['message'].startswith(f'{field}: ')
    assert letters == []
    assert select('SELECT id FROM subscribers') == []


async def test_subscribe_needs_consent(service_client, select):
    response = await service_client.post('/api/newsletter/subscribe', json={'email': ADDRESS})

    assert response.status == 400
    assert select('SELECT id FROM subscribers') == []


@pytest.mark.parametrize('method, path, limit, status', [
    ('POST', 'subscribe', 5, 400),
    ('GET', 'confirm?token=unknown', 20, 404),
    ('GET', 'unsubscribe?token=unknown', 20, 404),
])
async def test_rate_limit(service_client, method, path, limit, status):
    async def send():
        kwargs = {'json': {}} if method == 'POST' else {}
        return await service_client.request(
            method, f'/api/newsletter/{path}', headers={'X-Test-Rate-Limit': '1'}, **kwargs
        )

    assert [(await send()).status for _ in range(limit)] == [status] * limit
    refused = await send()
    assert refused.status == 429
    assert refused.json() == {'success': False, 'message': 'Too many requests, please try again later.'}
    assert 1 <= int(refused.headers['Retry-After']) <= 60


@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS])
async def test_confirm(service_client, select, wait_for):
    response = await service_client.get('/api/newsletter/confirm', params={'token': 'confirm-1'})

    assert response.status == 200
    answer = response.json()
    confirmed_at = answer['data']['subscriber']['confirmedAt']
    assert re.fullmatch(r'\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z', confirmed_at)
    assert answer == {
        'success': True,
        'data': {
            'subscriber': {
                'id': 's-pending',
                'email': 'pending@example.com',
                'status': 'confirmed',
                'createdAt': '2026-01-01T00:00:00.000Z',
                'confirmedAt': confirmed_at,
            }
        },
    }
    assert select("SELECT status, confirm_token, confirm_expires_at FROM subscribers WHERE id = 's-pending'") == [
        {'status': 'confirmed', 'confirm_token': None, 'confirm_expires_at': None}
    ]
    assert await wait_for(lambda: select(EVENTS)) == [{
        'action': 'newsletter.confirmed',
        'actor_id': None,
        'target_type': 'subscriber',
        'target_id': 's-pending',
        'metadata': {'email': 'pending@example.com'},
    }]

    repeated = await service_client.get('/api/newsletter/confirm', params={'token': 'confirm-1'})
    assert repeated.status == 404


@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS])
async def test_confirm_expired(service_client, select):
    response = await service_client.get('/api/newsletter/confirm', params={'token': 'confirm-2'})

    assert response.status == 410
    assert response.json() == {'success': False, 'message': 'Ссылка устарела, подпишитесь заново'}
    assert select("SELECT id FROM subscribers WHERE id = 's-expired'") == []


@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS])
async def test_unsubscribe(service_client, select, wait_for):
    for _ in range(2):
        response = await service_client.get('/api/newsletter/unsubscribe', params={'token': 'stop-3'})

        assert response.status == 200
        assert response.json() == {
            'success': True, 'data': {'email': 'confirmed@example.com', 'status': 'unsubscribed'},
        }

    assert select("SELECT status FROM subscribers WHERE id = 's-confirmed'") == [{'status': 'unsubscribed'}]
    [event, *_] = await wait_for(lambda: select(EVENTS))
    assert event == {
        'action': 'newsletter.unsubscribed',
        'actor_id': None,
        'target_type': 'subscriber',
        'target_id': None,
        'metadata': {'email': 'confirmed@example.com'},
    }


@pytest.mark.parametrize('path', ['confirm', 'unsubscribe'])
async def test_wrong_token(service_client, path):
    unknown = await service_client.get(f'/api/newsletter/{path}', params={'token': 'not-a-uuid'})
    assert unknown.status == 404
    assert unknown.json() == {'success': False, 'message': 'Ссылка недействительна'}

    for params in ({}, {'token': ' '}):
        response = await service_client.get(f'/api/newsletter/{path}', params=params)
        assert response.status == 400
        assert response.json()['message'].startswith('token: ')


@pytest.mark.usefixtures('collection_off')
@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS])
async def test_flag_hides_everything_except_unsubscribe(service_client):
    hidden = [
        await service_client.post('/api/newsletter/subscribe', json=BODY),
        await service_client.get('/api/newsletter/confirm', params={'token': 'confirm-1'}),
        await service_client.get('/api/newsletter/confirm'),
    ]
    for response in hidden:
        assert response.status == 404
        assert response.json() == {'success': False, 'message': 'Not found'}

    response = await service_client.get('/api/newsletter/unsubscribe', params={'token': 'stop-3'})
    assert response.status == 200


@pytest.mark.go_only(NO_SMTP)
@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS, """
    INSERT INTO subscribers (id, email, status) VALUES
      ('s-no-link', 'no-link@example.com', 'confirmed'), ('s-broken', 'broken', 'confirmed')
"""])
async def test_send(service_client, bot_auth, letters, select, wait_for):
    response = await service_client.post('/api/newsletter/send', json=DIGEST, headers=bot_auth)

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'sent': 2, 'failed': 1}}

    [personal, plain] = sorted(map(read_letter, letters), key=lambda letter: letter['to'])
    assert personal['to'] == ['confirmed@example.com']
    assert personal['from'] == 'AI First — рассылка <robot@example.com>'
    assert personal['subject'] == 'Дайджест недели'
    assert personal['html'].startswith('<p>Привет</p>')
    assert 'href="http://localhost:3033/newsletter/unsubscribe/?token=stop-3"' in personal['html']
    assert plain['to'] == ['no-link@example.com']
    assert plain['html'].strip() == '<p>Привет</p>'

    assert await wait_for(lambda: select(EVENTS)) == [{
        'action': 'newsletter.sent',
        'actor_id': 'owner-1',
        'target_type': 'newsletter',
        'target_id': None,
        'metadata': {'sent': 2, 'failed': 1},
    }]


@pytest.mark.go_only(NO_SMTP)
@pytest.mark.usefixtures('slow_mail')
@pytest.mark.pgsql('blog_app', queries=[SUBSCRIBERS])
async def test_send_answers_after_slow_delivery(service_client, bot_auth, letters):
    response = await service_client.post('/api/newsletter/send', json=DIGEST, headers=bot_auth)

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'sent': 1, 'failed': 0}}
    assert len(letters) == 1


async def test_send_without_subscribers(service_client, auth):
    response = await service_client.post('/api/newsletter/send', json=DIGEST, headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'sent': 0, 'failed': 0}}


@pytest.mark.parametrize('body, field', [
    ({'subject': '', 'html': '<p>x</p>'}, 'subject'),
    ({'subject': 'x' * 301, 'html': '<p>x</p>'}, 'subject'),
    ({'subject': 'x', 'html': ' '}, 'html'),
    ({'subject': '\u00a0', 'html': '<p>x</p>'}, 'subject'),
    ({'subject': 'x', 'html': 'x' * 200001}, 'html'),
])
async def test_send_refuses(service_client, auth, body, field):
    response = await service_client.post('/api/newsletter/send', json=body, headers=auth('admin'))

    assert response.status == 400
    assert response.json()['message'].startswith(f'{field}: ')


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_send_admin_only(service_client, auth, role, status):
    response = await service_client.post('/api/newsletter/send', json=DIGEST, headers=auth(role) if role else {})

    assert response.status == status
