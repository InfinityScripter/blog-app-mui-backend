import pytest

URL = '/api/admin/translate/warm'
NO_MOCK = 'the address of the provider is hard-coded there'


@pytest.fixture
def create_post(pgsql, create_user):
    """Adds a post and returns its id."""
    create_user('author')

    def create(post_id, publish='published'):
        pgsql['blog_app'].cursor().execute(
            'INSERT INTO posts (id, user_id, publish, title, description, content, created_at) '
            "VALUES (%s, 'author', %s, %s, 'Описание', '<p>Тело</p>', NOW())",
            [post_id, publish, f'Заголовок {post_id}'],
        )
        return post_id

    return create


@pytest.fixture
def translations(select):
    """Stored translations without dates and hashes."""
    return lambda: select(
        'SELECT post_id, lang, title, description, content, status, scope FROM post_translations ORDER BY post_id'
    )


@pytest.mark.parametrize('query, mode', [
    ({}, 'summary'),
    ({'mode': 'full'}, 'full'),
    ({'mode': 'everything'}, 'summary'),
    ({'lang': 'en', 'mode': 'full'}, 'full'),
])
async def test_start(service_client, auth, query, mode):
    response = await service_client.post(URL, params=query, headers=auth('admin'))

    assert response.status == 202
    assert response.json() == {
        'success': True,
        'message': f'Translation warmup started (mode={mode}). Runs in the background.',
        'data': {'started': True, 'running': True, 'mode': mode},
    }


async def test_bot_may_start(service_client, bot_auth):
    response = await service_client.post(URL, headers=bot_auth)

    assert response.status == 202


@pytest.mark.parametrize('lang', ['ru', 'de', ''])
async def test_unknown_language(service_client, auth, lang):
    response = await service_client.post(URL, params={'lang': lang}, headers=auth('admin'))

    assert response.status == 400
    assert response.json() == {
        'success': False,
        'message': f"Unsupported lang '{lang}'. 'ru' is the original (never translated).",
    }


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_admin_only(service_client, auth, role, status):
    response = await service_client.post(URL, headers=auth(role) if role else {})

    assert response.status == status
    assert response.json()['success'] is False


async def test_wrong_method(service_client, auth):
    response = await service_client.get(URL, headers=auth('admin'))

    assert response.status == 405


@pytest.mark.go_only(NO_MOCK)
async def test_summaries_of_published_posts(
    service_client, auth, create_post, translator, translations, wait_for
):
    create_post('draft', publish='draft')
    create_post('post')

    await service_client.post(URL, headers=auth('admin'))

    assert await wait_for(translations) == [{
        'post_id': 'post',
        'lang': 'en',
        'title': '[EN] Заголовок post',
        'description': '[EN] Описание',
        'content': '<p>Тело</p>',
        'status': 'ok',
        'scope': 'summary',
    }]
    assert translator.texts == ['Заголовок post', 'Описание']


@pytest.mark.go_only(NO_MOCK)
async def test_full_replaces_summary(service_client, auth, create_post, translator, translations, wait_for):
    create_post('post')
    headers = auth('admin')
    await service_client.post(URL, headers=headers)
    assert await wait_for(translations)

    await service_client.post(URL, params={'mode': 'full'}, headers=headers)

    assert await wait_for(lambda: [row for row in translations() if row['scope'] == 'full']) == [{
        'post_id': 'post',
        'lang': 'en',
        'title': '[EN] Заголовок post',
        'description': '[EN] Описание',
        'content': '[EN] <p>Тело</p>',
        'status': 'ok',
        'scope': 'full',
    }]


@pytest.mark.go_only(NO_MOCK)
async def test_refused_post_does_not_stop_others(
    service_client, auth, create_post, translator, translations, wait_for
):
    create_post('a')
    create_post('b')
    translator.refuse = {'Заголовок a'}

    await service_client.post(URL, headers=auth('admin'))

    rows = await wait_for(translations)
    assert [(row['post_id'], row['status']) for row in rows] == [('b', 'ok')]


@pytest.mark.go_only(NO_MOCK)
async def test_second_start_waits_for_the_first(
    service_client, auth, create_post, translator, translations, wait_for
):
    create_post('post')
    headers = auth('admin')
    translator.free.clear()
    await service_client.post(URL, headers=headers)

    response = await service_client.post(URL, params={'mode': 'full'}, headers=headers)

    assert response.status == 200
    assert response.json() == {
        'success': True,
        'message': 'A translation warmup is already running.',
        'data': {'started': False, 'running': True, 'mode': 'full'},
    }
    translator.free.set()
    assert await wait_for(translations)
