"""Posts in English. Translations come from the database, a remote provider fills it."""

import hashlib

import pytest

NO_MOCK = 'the address of the provider is hard-coded there'
POST = {'title': 'Заголовок', 'description': 'Описание', 'content': '<p>Тело</p>'}
ENGLISH = {'title': 'Title', 'description': 'Description', 'content': '<p>Body</p>'}
MACHINE = {name: f'[EN] {text}' for name, text in POST.items()}


@pytest.fixture
def create_post(pgsql, create_user):
    """Adds a published post and returns its id. A smaller age means a newer post."""
    create_user('author')

    def create(post_id='post', age=0, **texts):
        row = {**POST, **texts}
        pgsql['blog_app'].cursor().execute(
            'INSERT INTO posts (id, user_id, publish, title, description, content, created_at) '
            "VALUES (%s, 'author', 'published', %s, %s, %s, NOW() - %s * INTERVAL '1 hour')",
            [post_id, row['title'], row['description'], row['content'], age],
        )
        return post_id

    return create


@pytest.fixture
def save_translation(pgsql):
    """Adds a stored translation of POST. `age` is in hours."""

    def save(post_id='post', status='ok', scope='full', age=0, source=POST, **texts):
        original = ' '.join([source['title'], source['description'], source['content']])
        row = {**ENGLISH, **texts}
        pgsql['blog_app'].cursor().execute(
            'INSERT INTO post_translations '
            '(post_id, lang, title, description, content, source_hash, status, scope, updated_at) '
            "VALUES (%s, 'en', %s, %s, %s, %s, %s, %s, NOW() - %s * INTERVAL '1 hour')",
            [
                post_id,
                row['title'],
                row['description'],
                row['content'],
                hashlib.sha256(original.encode()).hexdigest(),
                status,
                scope,
                age,
            ],
        )

    return save


@pytest.fixture
def translations(select):
    """Stored translations without dates and hashes."""
    return lambda: select('SELECT title, description, content, status, scope FROM post_translations')


@pytest.fixture
def get_post(service_client):
    async def get(post_id='post', **params):
        response = await service_client.get('/api/post/details', params={'id': post_id, **params})
        assert response.status == 200
        return response.json()['post']

    return get


@pytest.fixture
def get_titles(service_client):
    """Titles of a list by post id."""

    async def get(path='/api/post/list', key='posts', **params):
        response = await service_client.get(path, params=params)
        assert response.status == 200
        return {post['id']: post['title'] for post in response.json()[key]}

    return get


def texts(post):
    return {name: post[name] for name in POST}


async def test_details_from_database(create_post, save_translation, get_post):
    create_post()
    save_translation()

    original, translated = await get_post(), await get_post(lang='en')

    assert texts(original) == POST
    assert translated == {**original, **ENGLISH}


@pytest.mark.parametrize('params', [{}, {'lang': 'ru'}, {'lang': 'de'}, {'lang': ''}])
async def test_details_in_original_language(create_post, save_translation, get_post, params):
    create_post()
    save_translation()

    assert texts(await get_post(**params)) == POST


async def test_original_language_saves_nothing(create_post, get_post, get_titles, translations):
    create_post()

    await get_post(lang='ru')
    await get_titles(lang='ru')

    assert translations() == []


async def test_entities_in_stored_texts(create_post, save_translation, get_post, get_titles):
    create_post()
    save_translation(
        title='&quot;Title&quot; it&#x27;s&nbsp;&amp; more',
        description='&lt;tag&gt; it&#39;s &apos;ok&apos; /list?a=1&region=eu&copy=2',
        content='<p>Body &amp; &quot;tags&quot;</p>',
    )

    assert texts(await get_post(lang='en')) == {
        'title': '"Title" it\'s & more',
        'description': "<tag> it's 'ok' /list?a=1&region=eu&copy=2",
        'content': '<p>Body &amp; &quot;tags&quot;</p>',
    }
    assert await get_titles(lang='en') == {'post': '"Title" it\'s & more'}


@pytest.mark.parametrize('scope', ['summary', 'full'])
async def test_recent_failure_is_not_repeated(
    create_post, save_translation, get_post, get_titles, translations, scope
):
    create_post()
    save_translation(status='error', scope=scope, age=5, **POST)

    assert texts(await get_post(lang='en')) == POST
    assert await get_titles(lang='en') == {'post': 'Заголовок'}
    assert translations() == [{**POST, 'status': 'error', 'scope': scope}]


@pytest.mark.parametrize('scope', ['summary', 'full'])
@pytest.mark.parametrize('path, key, params', [
    ('/api/post/list', 'posts', {}),
    ('/api/post/list', 'posts', {'page': '1', 'limit': '10'}),
    ('/api/post/search', 'results', {'query': 'головок'}),
    ('/api/post/latest', 'latestPosts', {'title': 'another-post'}),
])
async def test_lists_from_database(
    service_client, create_post, save_translation, path, key, params, scope
):
    create_post()
    save_translation(scope=scope)

    original = (await service_client.get(path, params=params)).json()
    response = await service_client.get(path, params={**params, 'lang': 'en'})

    assert response.status == 200
    # Nobody shows the content of a list, so it is not a part of the contract.
    translated = response.json()
    for post in (*original[key], *translated[key]):
        post.pop('content', None)
    assert translated == {
        **original,
        key: [{**original[key][0], 'title': 'Title', 'description': 'Description'}],
    }


@pytest.mark.go_only(NO_MOCK)
async def test_details_ask_provider_once(create_post, get_post, translator, translations):
    create_post()

    assert texts(await get_post(lang='en')) == MACHINE
    assert texts(await get_post(lang='en')) == MACHINE

    assert translator.texts == list(POST.values())
    assert translations() == [{**MACHINE, 'status': 'ok', 'scope': 'full'}]


@pytest.mark.go_only(NO_MOCK)
async def test_changed_post_is_translated_again(
    create_post, save_translation, get_post, get_titles, translator, translations
):
    create_post(title='Новый заголовок')
    save_translation()

    assert await get_titles(lang='en') == {'post': '[EN] Новый заголовок'}
    assert translations() == [
        {**MACHINE, 'title': '[EN] Новый заголовок', 'content': POST['content'], 'status': 'ok', 'scope': 'summary'}
    ]
    assert (await get_post(lang='en'))['title'] == '[EN] Новый заголовок'


@pytest.mark.go_only(NO_MOCK)
async def test_details_complete_a_summary(create_post, save_translation, get_post, translator, translations):
    create_post()
    save_translation(scope='summary', content=POST['content'])

    assert texts(await get_post(lang='en')) == MACHINE
    assert translations() == [{**MACHINE, 'status': 'ok', 'scope': 'full'}]


@pytest.mark.go_only(NO_MOCK)
async def test_failed_content_keeps_the_summary(
    create_post, save_translation, get_post, get_titles, translator, translations
):
    create_post()
    save_translation(scope='summary', content=POST['content'])
    translator.refuse = {POST['content']}

    summary = {**ENGLISH, 'content': POST['content']}
    assert texts(await get_post(lang='en')) == summary
    assert translations() == [{**summary, 'status': 'ok', 'scope': 'summary'}]
    assert await get_titles(lang='en') == {'post': 'Title'}


@pytest.mark.go_only(NO_MOCK)
async def test_details_after_refusal(create_post, get_post, translator, translations):
    create_post()
    translator.refuse = {POST['title']}

    assert texts(await get_post(lang='en')) == POST
    assert texts(await get_post(lang='en')) == POST

    assert translator.texts == [POST['title']]
    assert translations() == [{**POST, 'status': 'error', 'scope': 'full'}]


@pytest.mark.go_only(NO_MOCK)
async def test_old_failure_is_repeated(create_post, save_translation, get_post, translator, translations):
    create_post()
    save_translation(status='error', age=7, **POST)

    assert texts(await get_post(lang='en')) == MACHINE
    assert translations() == [{**MACHINE, 'status': 'ok', 'scope': 'full'}]


@pytest.mark.go_only(NO_MOCK)
async def test_list_translates_summaries(create_post, get_titles, translator, translations):
    create_post()

    assert await get_titles(lang='en') == {'post': MACHINE['title']}
    assert await get_titles(lang='en') == {'post': MACHINE['title']}

    assert translator.texts == [POST['title'], POST['description']]
    assert translations() == [{**MACHINE, 'content': POST['content'], 'status': 'ok', 'scope': 'summary'}]


@pytest.mark.go_only(NO_MOCK)
async def test_list_does_not_wait_for_slow_provider(
    create_post, save_translation, get_titles, translator, select, wait_for
):
    create_post('new', age=1)
    create_post('newer', age=0)
    create_post('ready', age=2)
    save_translation('ready')
    translator.free.clear()

    assert await get_titles(lang='en', page='1', limit='10') == {
        'newer': 'Заголовок', 'new': 'Заголовок', 'ready': 'Title',
    }
    assert translator.texts == [POST['title']]

    # The translation that has started is ready for the next reader.
    translator.free.set()
    rows = await wait_for(lambda: select("SELECT post_id, status FROM post_translations WHERE post_id <> 'ready'"))
    assert rows == [{'post_id': 'newer', 'status': 'ok'}]


@pytest.mark.go_only(NO_MOCK)
@pytest.mark.parametrize('publish, count', [('published', 1), ('draft', 0)])
async def test_new_post_is_translated_in_advance(
    service_client, auth, translator, translations, wait_for, publish, count
):
    response = await service_client.post('/api/post/new', json={**POST, 'publish': publish}, headers=auth('admin'))

    assert response.status == 201
    rows = await wait_for(translations, timeout=3.0 if count else 0.3)
    assert rows == [{**MACHINE, 'status': 'ok', 'scope': 'full'}] * count
