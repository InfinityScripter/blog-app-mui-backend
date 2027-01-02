import asyncio
import json
import re

import pytest

ISO = re.compile(r'^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$')
UUID = re.compile(r'^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$')
# Spaces outside ASCII: text from web pages and from editors has them.
WIDE_SPACES = '\u00a0\u3000\ufeff'

COMMENTS = [
    {
        'id': 'comment-1',
        'userId': 'reader',
        'name': 'Old reader',
        'avatarUrl': '',
        'message': 'First',
        'postedAt': '2026-12-01T10:00:00.000Z',
        'replyComment': [
            {
                'id': 'reply-1',
                'userId': 'author',
                'name': 'Old author',
                'avatarUrl': 'https://example.com/old.png',
                'message': 'Thanks',
                'tagUser': 'Old reader',
                'postedAt': '2026-12-01T11:00:00.120Z',
            },
            {
                'id': 'reply-2',
                'userId': 'deleted-user',
                'name': 'Nobody',
                'avatarUrl': '',
                'message': 'Me too',
                'postedAt': '2026-12-01T12:00:00.000Z',
            },
        ],
    },
    {
        'id': 'comment-2',
        'userId': 'author',
        'name': 'Old author',
        'avatarUrl': '',
        'message': 'Second',
        'postedAt': '2026-12-02T10:00:00.000Z',
        'replyComment': [],
    },
]


@pytest.fixture
def create_post(pgsql):
    """Adds a post. The number of the day in December 2026 makes the order clear."""

    def create(post_id, day=1, **columns):
        row = {
            'id': post_id,
            'title': post_id,
            'publish': 'published',
            'user_id': 'author',
            'author': {'name': 'Author', 'avatarUrl': None},
            'created_at': f'2026-12-{day:02}T10:00:00.123456Z',
            'updated_at': f'2026-12-{day:02}T10:00:00Z',
            **columns,
        }
        values = [json.dumps(value) if isinstance(value, (list, dict)) else value for value in row.values()]
        pgsql['blog_app'].cursor().execute(
            f'INSERT INTO posts ({", ".join(row)}) VALUES ({", ".join(["%s"] * len(row))})', values
        )

    return create


@pytest.fixture
def author(auth):
    return auth('user', 'author', name='Author', avatar_url='https://example.com/author.png')


@pytest.fixture
def reader(auth):
    return auth('user', 'reader', name='Reader')


@pytest.fixture
def full_post(author, reader, create_post):
    """A post where every field has a value. Returns what the details must show."""
    create_post(
        'post-1',
        title='Hello World',
        description='About the world',
        content='<p>' + 'word ' * 500 + '</p>',
        cover_url='/assets/images/cover/cover-3.webp',
        cover_credit_name='Ann',
        cover_credit_url='https://unsplash.com/@ann',
        tags=['ai', 'новости'],
        meta_title='Meta',
        meta_description='Meta text',
        meta_keywords=['one', 'two'],
        total_views=7,
        total_shares=2,
        total_comments=4,
        total_favorites=3,
        favorite_person=[{'name': 'Fan', 'avatarUrl': 'https://example.com/fan.png'}],
        comments=COMMENTS,
    )
    return {
        '_id': 'post-1',
        'id': 'post-1',
        'publish': 'published',
        'title': 'Hello World',
        'description': 'About the world',
        'content': '<p>' + 'word ' * 500 + '</p>',
        'coverUrl': '/assets/images/cover/cover-3.webp',
        'coverCreditName': 'Ann',
        'coverCreditUrl': 'https://unsplash.com/@ann',
        'tags': ['ai', 'новости'],
        'metaTitle': 'Meta',
        'metaDescription': 'Meta text',
        'metaKeywords': ['one', 'two'],
        'totalViews': 7,
        'totalShares': 2,
        'totalComments': 4,
        'totalFavorites': 3,
        'favoritePerson': [{'name': 'Fan', 'avatarUrl': 'https://example.com/fan.png'}],
        'comments': COMMENTS,
        'userId': 'author',
        'author': {'name': 'Author', 'avatarUrl': None},
        'createdAt': '2026-12-01T10:00:00.123Z',
        'updatedAt': '2026-12-01T10:00:00.000Z',
    }


@pytest.fixture
def library(author, auth, create_post):
    """Posts of two people: published ones, drafts and news."""
    auth('user', 'other')
    create_post('article', 1, tags=['AI/LLM'])
    create_post('draft', 2, tags=['новости'], publish='draft')
    create_post('news', 3, tags=['новости', 'политика'])
    create_post('foreign', 4, user_id='other')
    create_post('foreign-draft', 5, user_id='other', publish='draft')


def without(post, *names):
    return {name: value for name, value in post.items() if name not in names}


# List


async def test_list_shape(service_client, full_post):
    response = await service_client.get('/api/post/list')

    assert response.status == 200
    assert response.json() == {'posts': [{**without(full_post, 'content'), 'totalComments': 2, 'readingTime': 3}]}


async def test_list_empty(service_client):
    assert (await service_client.get('/api/post/list')).json() == {'posts': []}
    assert (await service_client.get('/api/post/list', params={'page': '1'})).json() == {
        'posts': [],
        'total': 0,
        'hasMore': False,
    }


async def test_list_shows_by_role(service_client, library, author, auth, bot_auth):
    async def titles(headers):
        response = await service_client.get('/api/post/list', headers=headers)
        assert response.status == 200
        return [post['title'] for post in response.json()['posts']]

    public = ['article', 'news', 'foreign']
    assert await titles({}) == public
    assert await titles({'Authorization': 'Bearer wrong'}) == public
    assert await titles(bot_auth) == public
    assert await titles(author) == ['article', 'draft', 'news']
    assert await titles(auth('admin')) == ['article', 'draft', 'news', 'foreign', 'foreign-draft']


async def test_list_reads_session_cookie(service_client, library, auth):
    token = auth('admin')['Authorization'].removeprefix('Bearer ')

    response = await service_client.get('/api/post/list', headers={'Cookie': f'access_token={token}'})

    assert len(response.json()['posts']) == 5


@pytest.mark.parametrize('params, titles, total, has_more', [
    ({'tag': 'новости'}, ['news'], None, None),
    ({'tag': 'спорт'}, [], None, None),
    ({'excludeTag': 'новости'}, ['article', 'foreign'], None, None),
    ({'tag': '', 'excludeTag': ''}, ['article', 'news', 'foreign'], None, None),
    ({'utm_source': 'letter'}, ['article', 'news', 'foreign'], None, None),
    ({'page': '1', 'limit': '2'}, ['foreign', 'news'], 3, True),
    ({'page': '2', 'limit': '2'}, ['article'], 3, False),
    ({'page': '9', 'limit': '2'}, [], 3, False),
    ({'page': '0', 'limit': '0'}, ['foreign'], 3, True),
    ({'page': '99999999999999999999', 'limit': '100'}, [], 3, False),
    ({'limit': '1'}, ['foreign'], 3, True),
    ({'page': '1'}, ['foreign', 'news', 'article'], 3, False),
    ({'page': '1', 'tag': 'новости'}, ['news'], 1, False),
])
async def test_list_filters(service_client, library, params, titles, total, has_more):
    response = await service_client.get('/api/post/list', params=params)

    assert response.status == 200
    body = response.json()
    assert [post['title'] for post in body['posts']] == titles
    assert body.get('total') == total
    assert body.get('hasMore') == has_more


async def test_list_page_has_at_most_100_posts(service_client, author, create_post):
    for number in range(101):
        create_post(f'post-{number}', created_at=f'2026-11-01T10:{number // 60:02}:{number % 60:02}Z')

    body = (await service_client.get('/api/post/list', params={'limit': '9999'})).json()
    standard = (await service_client.get('/api/post/list', params={'page': '1'})).json()

    assert (len(body['posts']), body['total'], body['hasMore']) == (100, 101, True)
    assert body['posts'][0]['title'] == 'post-100'
    assert len(standard['posts']) == 20


@pytest.mark.parametrize('query, message', [
    ('page=abc', 'page: must be a positive integer'),
    ('page=-1', 'page: must be a positive integer'),
    ('limit=', 'limit: must be a positive integer'),
    ('limit=1.5', 'limit: must be a positive integer'),
    ('tag=a&tag=b', None),
])
async def test_list_refuses_wrong_query(service_client, query, message):
    response = await service_client.get(f'/api/post/list?{query}')

    assert response.status == 400
    assert response.json()['success'] is False
    assert message is None or response.json()['message'] == message


# Details


async def test_details(service_client, full_post):
    response = await service_client.get('/api/post/details', params={'id': 'post-1'})

    comments = json.loads(json.dumps(COMMENTS))
    comments[0]['replyComment'][0].update(userName='Author', userAvatar='https://example.com/author.png')
    assert response.status == 200
    assert response.json() == {'post': {**full_post, 'totalComments': 2, 'comments': comments}}


async def test_details_reply_of_user_without_picture(service_client, author, reader, create_post):
    comment = {**COMMENTS[1], 'replyComment': [{**COMMENTS[0]['replyComment'][1], 'userId': 'reader'}]}
    create_post('post-1', comments=[comment])

    response = await service_client.get('/api/post/details', params={'id': 'post-1'})

    reply = response.json()['post']['comments'][0]['replyComment'][0]
    assert reply['userName'] == 'Reader'
    assert 'userAvatar' not in reply


async def test_details_of_minimal_post(service_client, author, create_post):
    create_post('post-1', publish='draft')

    response = await service_client.get('/api/post/details', params={'id': 'post-1', 'lang': 'xx'})

    assert response.json() == {
        'post': {
            '_id': 'post-1',
            'id': 'post-1',
            'publish': 'draft',
            'title': 'post-1',
            'description': '',
            'content': '',
            'coverUrl': '',
            'coverCreditName': None,
            'coverCreditUrl': None,
            'tags': [],
            'metaTitle': '',
            'metaDescription': '',
            'metaKeywords': [],
            'totalViews': 0,
            'totalShares': 0,
            'totalComments': 0,
            'totalFavorites': 0,
            'favoritePerson': [],
            'comments': [],
            'userId': 'author',
            'author': {'name': 'Author', 'avatarUrl': None},
            'createdAt': '2026-12-01T10:00:00.123Z',
            'updatedAt': '2026-12-01T10:00:00.000Z',
        }
    }


@pytest.mark.parametrize('query, status', [('', 400), ('id=', 400), ('id=a&id=b', 400), ('id=absent', 404)])
async def test_details_refuses(service_client, query, status):
    response = await service_client.get(f'/api/post/details?{query}')

    assert response.status == status
    if status == 404:
        assert response.json()['message'] == 'Post not found'


# Latest


async def test_latest(service_client, full_post, create_post):
    create_post('Draft', 9, publish='draft')
    for day in range(2, 7):
        create_post(f'Post\u00a0Number {day}', day)

    response = await service_client.get('/api/post/latest', params={'title': 'post-number-5'})

    assert response.status == 200
    titles = [post['title'] for post in response.json()['latestPosts']]
    assert titles == [f'Post\u00a0Number {day}' for day in (6, 4, 3, 2)]


async def test_latest_shape(service_client, full_post):
    response = await service_client.get('/api/post/latest', params={'title': 'another-post'})

    assert response.json() == {'latestPosts': [full_post]}


async def test_latest_refuses(service_client, full_post):
    only_this_post = await service_client.get('/api/post/latest', params={'title': 'hello-world'})
    assert only_this_post.status == 404
    assert only_this_post.json()['message'] == 'Posts not found!'

    assert (await service_client.get('/api/post/latest')).status == 400
    assert (await service_client.get('/api/post/latest', params={'title': ' '})).status == 400


# Search


async def test_search_shape(service_client, full_post):
    response = await service_client.get('/api/post/search', params={'query': ' hello '})

    assert response.status == 200
    assert response.json() == {'results': [without(full_post, 'content')]}


@pytest.mark.parametrize('params, titles', [
    ({'query': 'FOREIGN'}, ['foreign']),
    ({'query': 'nothing'}, []),
    ({'query': ''}, ['foreign', 'news', 'article']),
    ({}, ['foreign', 'news', 'article']),
    ({'query': 'draft', 'dashboard': 'true'}, ['draft']),
    ({'dashboard': 'true'}, ['news', 'draft', 'article']),
    ({'query': 'draft', 'dashboard': 'false'}, []),
])
async def test_search(service_client, library, author, params, titles):
    response = await service_client.get('/api/post/search', params=params, headers=author)

    assert response.status == 200
    assert [post['title'] for post in response.json()['results']] == titles


async def test_search_returns_50_newest(service_client, author, create_post):
    for number in range(53):
        create_post(f'Пост про модели №{number}', created_at=f'2026-11-01T10:00:{number:02}Z')

    response = await service_client.get('/api/post/search', params={'query': 'модели'})

    results = response.json()['results']
    assert len(results) == 50
    assert results[0]['title'] == 'Пост про модели №52'


async def test_search_in_own_posts_needs_sign_in(service_client, library, bot_auth):
    for headers in ({}, {'Authorization': 'Bearer wrong'}, bot_auth):
        response = await service_client.get('/api/post/search', params={'dashboard': 'true'}, headers=headers)

        assert response.status == 401
        assert response.json() == {'success': False, 'message': 'Отсутствует токен авторизации'}


async def test_search_refuses_wrong_mode(service_client):
    assert (await service_client.get('/api/post/search', params={'dashboard': 'yes'})).status == 400


@pytest.mark.go_only('the previous backend treated % and _ as wildcards of LIKE')
async def test_search_takes_text_literally(service_client, author, create_post):
    create_post('100% sure')
    create_post('100 reasons')

    response = await service_client.get('/api/post/search', params={'query': '100%'})

    assert [post['title'] for post in response.json()['results']] == ['100% sure']


# Create


async def test_create(service_client, author, select, wait_for):
    response = await service_client.post(
        '/api/post/new',
        json={
            'title': f'{WIDE_SPACES} Новый пост ',
            'description': 'Описание',
            'content': '<p>Текст</p>',
            'publish': 'published',
            'tags': 'ai, новости',
            'metaTitle': 'Meta',
            'metaDescription': 'Meta text',
            'metaKeywords': ['one', ' two'],
            'coverUrl': 'https://example.com/cover.jpg',
            'favoritePerson': [{'name': 'Fan', 'avatarUrl': None}],
            'totalViews': 1000,
            'userId': 'another',
        },
        headers=author,
    )

    assert response.status == 201
    body = response.json()
    post = body['post']
    assert body == {'message': 'Пост успешно создан', 'success': True, 'post': post}
    assert UUID.match(post['id'])
    assert ISO.match(post['createdAt']) and ISO.match(post['updatedAt'])
    assert without(post, '_id', 'id', 'createdAt', 'updatedAt') == {
        'publish': 'published',
        'title': 'Новый пост',
        'description': 'Описание',
        'content': '<p>Текст</p>',
        'coverUrl': 'https://example.com/cover.jpg',
        'coverCreditName': None,
        'coverCreditUrl': None,
        'tags': ['ai', 'новости'],
        'metaTitle': 'Meta',
        'metaDescription': 'Meta text',
        'metaKeywords': ['one', ' two'],
        'totalViews': 0,
        'totalShares': 0,
        'totalComments': 0,
        'totalFavorites': 0,
        'favoritePerson': [{'name': 'Fan', 'avatarUrl': None}],
        'comments': [],
        'userId': 'author',
        'author': {'name': 'Author', 'avatarUrl': 'https://example.com/author.png'},
    }
    saved = await service_client.get('/api/post/details', params={'id': post['id']})
    assert saved.json() == {'post': post}
    assert await wait_for(lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'post.created',
        'actor_id': 'author',
        'target_type': 'post',
        'target_id': post['id'],
        'metadata': {'publish': 'published', 'tagCount': 2, 'hasCover': True},
    }]


@pytest.mark.parametrize('body, publish, tags, keywords', [
    ({}, 'draft', [], []),
    ({'tags': None, 'metaKeywords': None, 'coverUrl': None}, 'draft', [], []),
    ({'tags': '', 'metaKeywords': 'a,,b', 'coverUrl': ''}, 'draft', [''], ['a', '', 'b']),
    ({'coverUrl': WIDE_SPACES}, 'draft', [], []),
    ({'tags': [], 'coverUrl': {}, 'publish': 'draft'}, 'draft', [], []),
])
async def test_create_defaults(service_client, reader, body, publish, tags, keywords):
    response = await service_client.post('/api/post/new', json={'title': 'Title', **body}, headers=reader)

    assert response.status == 201
    post = response.json()['post']
    assert (post['publish'], post['tags'], post['metaKeywords']) == (publish, tags, keywords)
    assert (post['description'], post['content'], post['metaTitle'], post['metaDescription']) == ('', '', '', '')
    assert post['author'] == {'name': 'Reader', 'avatarUrl': None}
    assert post['coverUrl'].strip(WIDE_SPACES) != ''


async def test_create_by_bot(service_client, bot_auth):
    response = await service_client.post(
        '/api/post/new', json={'title': 'News', 'publish': 'published', 'tags': ['новости']}, headers=bot_auth
    )

    assert response.status == 201
    assert response.json()['post']['userId'] == 'owner-1'
    assert response.json()['post']['author']['name'] == 'admin name'


async def test_create_takes_uploaded_cover(service_client, author):
    response = await service_client.post(
        '/api/post/new', json={'title': 'Title', 'coverUrl': {'path': '/api/file/1', 'size': 5}}, headers=author
    )

    assert response.json()['post']['coverUrl'] == '/api/file/1'


@pytest.mark.parametrize('body', [
    {},
    {'title': ''},
    {'title': '  '},
    {'title': WIDE_SPACES},
    {'title': 5},
    {'title': 'a', 'publish': 'hidden'},
    {'title': 'a', 'content': None},
    {'title': 'a', 'description': 5},
    {'title': 'a', 'tags': [1]},
    {'title': 'a', 'tags': {'a': 1}},
    {'title': 'a', 'coverUrl': 'javascript:alert(1)'},
    {'title': 'a', 'coverUrl': 'data:image/png;base64,AA'},
    {'title': 'a', 'coverUrl': {'path': 'javascript:alert(1)'}},
    {'title': 'a', 'coverUrl': {'path': None}},
    {'title': 'a', 'favoritePerson': [{'avatarUrl': 'x'}]},
    ['title'],
])
async def test_create_refuses_wrong_body(service_client, author, select, body):
    response = await service_client.post('/api/post/new', json=body, headers=author)

    assert response.status == 400
    assert response.json()['success'] is False
    assert select('SELECT id FROM posts') == []


@pytest.mark.parametrize('body, field', [
    ({}, 'title'),
    ({'title': ''}, 'title'),
    ({'title': 5}, 'title'),
    ({'title': 'a', 'publish': 'hidden'}, 'publish'),
    ({'title': 'a', 'tags': [1]}, 'tags'),
    ({'title': 'a', 'coverUrl': 'javascript:alert(1)'}, 'coverUrl'),
])
async def test_create_names_wrong_field(service_client, author, body, field):
    response = await service_client.post('/api/post/new', json=body, headers=author)

    assert response.status == 400
    assert response.json()['message'].startswith(f'{field}: ')


async def test_longest_post(service_client, author):
    longest = {'title': 'я' * 300, 'description': 'я' * 1000, 'content': 'я' * 50_000}

    created = await service_client.post('/api/post/new', json=longest, headers=author)
    edited = await service_client.put(f'/api/post/{created.json()["post"]["id"]}/edit', json=longest, headers=author)

    assert (created.status, edited.status) == (201, 200)
    assert edited.json()['post']['content'] == longest['content']


@pytest.mark.go_only('the previous backend had no limits')
@pytest.mark.parametrize('changes, message', [
    ({'title': 'я' * 301}, 'title: Нужен заголовок от 1 до 300 символов'),
    ({'description': 'я' * 1001}, 'description: Не больше 1000 символов'),
    ({'metaDescription': 'я' * 1001}, 'metaDescription: Не больше 1000 символов'),
    ({'tags': ['я'] * 51}, 'tags: Не больше 50 слов, каждое до 200 символов'),
    ({'metaKeywords': ['я' * 201]}, 'metaKeywords: Не больше 50 слов, каждое до 200 символов'),
    ({'coverUrl': f'https://example.com/{"я" * 2000}'}, 'coverUrl: must be an http(s) URL or a site-relative path'),
    (
        {'content': 'я' * 50_001},
        'content: Текст вместе с разметкой длиннее 50 000 символов. Сократите его или разделите на два поста',
    ),
], ids=['title', 'description', 'meta', 'tags', 'keywords', 'cover', 'content'])
async def test_too_long_post(service_client, full_post, author, bot_auth, select, changes, message):
    for method, path, headers in (
        ('POST', '/api/post/new', author),
        ('POST', '/api/post/new', bot_auth),
        ('PUT', '/api/post/post-1/edit', author),
        ('PATCH', '/api/post/post-1/edit', author),
        ('PUT', '/api/admin/posts/post-1', bot_auth),
    ):
        response = await service_client.request(method, path, json={'title': 'Title', **changes}, headers=headers)
        assert (response.status, response.json()) == (400, {'success': False, 'message': message})
    assert select('SELECT title, content FROM posts') == [{key: full_post[key] for key in ('title', 'content')}]


async def test_create_needs_existing_account(service_client, auth):
    headers = auth('user', 'deleted', create=False)

    response = await service_client.post('/api/post/new', json={'title': 'Title'}, headers=headers)

    assert response.status == 401
    assert response.json() == {'success': False, 'message': 'Пользователь не найден'}


# Covers


@pytest.mark.parametrize('title, tags, cover', [
    ('Заголовок', ['новости', 'Нейросети '], 'photo-1717501218385-55bc3a95be94'),
    ('Заголовок', ['новости'], 'photo-1591453089816-0fbb971b454c'),
    ('GPT-5 вышел 🚀', 'ai', 'photo-1697577418970-95d99b5a55cf'),
])
async def test_cover_depends_on_title_and_topic(service_client, author, title, tags, cover):
    response = await service_client.post('/api/post/new', json={'title': title, 'tags': tags}, headers=author)

    assert response.json()['post']['coverUrl'] == f'https://images.unsplash.com/{cover}?auto=format&fit=crop&w=1200&q=80'


async def test_covers_do_not_repeat(service_client, author):
    covers = set()
    for number in range(25):
        response = await service_client.post('/api/post/new', json={'title': f'AI {number}', 'tags': ['ai']}, headers=author)
        covers.add(response.json()['post']['coverUrl'])

    assert len(covers) == 25


@pytest.mark.pgsql('blog_app', queries=["""
INSERT INTO cover_reserve (url, topic, credit_name, credit_url, created_at) VALUES
  ('https://images.unsplash.com/used', 'ai', 'Used', 'https://unsplash.com/@used', '2026-01-01'),
  ('https://images.unsplash.com/science', 'science', 'Bob', 'https://unsplash.com/@bob', '2026-01-02'),
  ('https://images.unsplash.com/ai', 'ai', 'Ann', 'https://unsplash.com/@ann', '2026-01-03')
"""])
async def test_cover_from_reserve(service_client, author, create_post, select):
    create_post('old', cover_url='https://images.unsplash.com/used')

    async def create():
        response = await service_client.post('/api/post/new', json={'title': 'Title', 'tags': ['ai']}, headers=author)
        post = response.json()['post']
        return post['coverUrl'], post['coverCreditName'], post['coverCreditUrl']

    assert await create() == ('https://images.unsplash.com/ai', 'Ann', 'https://unsplash.com/@ann')
    assert await create() == ('https://images.unsplash.com/science', 'Bob', 'https://unsplash.com/@bob')
    cover, name, link = await create()
    assert 'photo-' in cover
    assert (name, link) == (None, None)
    assert select('SELECT url FROM cover_reserve') == [{'url': 'https://images.unsplash.com/used'}]


# Edit


@pytest.mark.parametrize('method', ['put', 'patch'])
async def test_edit(service_client, full_post, author, select, wait_for, method):
    response = await getattr(service_client, method)(
        '/api/post/post-1/edit',
        json={'title': ' New title ', 'tags': None, 'publish': 'draft', 'totalViews': 9, 'id': 'post-1'},
        headers=author,
    )

    assert response.status == 200
    body = response.json()
    updated_at = body['post']['updatedAt']
    assert updated_at > full_post['updatedAt']
    assert body == {
        'message': 'Пост успешно обновлен',
        'success': True,
        'post': {
            **full_post,
            'title': 'New title',
            'tags': [],
            'publish': 'draft',
            'author': {'name': 'Author', 'avatarUrl': 'https://example.com/author.png'},
            'updatedAt': updated_at,
        },
    }
    assert await wait_for(lambda: select('SELECT action, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'post.updated',
        'target_type': 'post',
        'target_id': 'post-1',
        'metadata': {'publish': 'draft', 'updatedFieldNames': ['title', 'publish', 'tags']},
    }]


async def test_edit_all_fields(service_client, full_post, author):
    fields = {
        'description': '',
        'content': '',
        'metaTitle': '',
        'metaDescription': 'd',
        'metaKeywords': 'a, b',
        'tags': ['x'],
        'favoritePerson': [],
        'coverUrl': {'path': '/api/file/2'},
    }

    response = await service_client.put('/api/post/post-1/edit', json=fields, headers=author)

    post = response.json()['post']
    assert {name: post[name] for name in fields} == {**fields, 'metaKeywords': ['a', 'b'], 'coverUrl': '/api/file/2'}
    assert (post['coverCreditName'], post['coverCreditUrl']) == (None, None)
    assert post['comments'] == COMMENTS


@pytest.mark.parametrize('cover', ['/assets/images/cover/cover-3.webp', '', WIDE_SPACES, None, {}])
async def test_edit_keeps_cover(service_client, full_post, author, cover):
    response = await service_client.put('/api/post/post-1/edit', json={'coverUrl': cover}, headers=author)

    post = response.json()['post']
    assert post['coverUrl'] == '/assets/images/cover/cover-3.webp'
    assert (post['coverCreditName'], post['coverCreditUrl']) == ('Ann', 'https://unsplash.com/@ann')


@pytest.mark.parametrize('body', [
    {'title': ' '},
    {'title': WIDE_SPACES},
    {'publish': 'x'},
    {'content': None},
    {'coverUrl': 'ftp://x'},
])
async def test_edit_refuses_wrong_body(service_client, full_post, author, body):
    response = await service_client.put('/api/post/post-1/edit', json=body, headers=author)

    assert response.status == 400
    assert response.json()['success'] is False


# Publish


@pytest.mark.parametrize('method', ['post', 'put', 'patch'])
async def test_publish(service_client, full_post, author, select, wait_for, method):
    response = await getattr(service_client, method)(
        '/api/post/post-1/publish', json={'publish': 'draft'}, headers=author
    )

    assert response.status == 200
    updated_at = response.json()['post']['updatedAt']
    assert response.json() == {
        'message': 'Статус публикации обновлён',
        'post': {**full_post, 'publish': 'draft', 'updatedAt': updated_at},
    }
    assert select('SELECT publish FROM posts') == [{'publish': 'draft'}]
    assert await wait_for(lambda: select('SELECT action, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'post.publish_changed',
        'target_type': 'post',
        'target_id': 'post-1',
        'metadata': {'publish': 'draft'},
    }]


@pytest.mark.parametrize('body', [{}, {'publish': 'hidden'}, {'publish': None}])
async def test_publish_refuses_wrong_body(service_client, full_post, author, body):
    assert (await service_client.put('/api/post/post-1/publish', json=body, headers=author)).status == 400


# Delete


async def test_delete(service_client, full_post, author, select, wait_for):
    response = await service_client.delete('/api/post/post-1/delete', headers=author)

    assert response.status == 200
    assert response.json() == {'message': 'Пост успешно удалён', 'success': True}
    assert select('SELECT id FROM posts') == []
    assert await wait_for(lambda: select('SELECT action, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'post.deleted',
        'target_type': 'post',
        'target_id': 'post-1',
        'metadata': {},
    }]


# Access to changes


CHANGES = [
    ('put', 'edit', {'title': 'Hack'}),
    ('patch', 'edit', {'title': 'Hack'}),
    ('put', 'publish', {'publish': 'draft'}),
    ('delete', 'delete', None),
]


@pytest.mark.parametrize('method, action, body', CHANGES)
async def test_only_author_changes_post(service_client, full_post, reader, auth, select, method, action, body):
    async def call(post_id, headers):
        response = await service_client.request(method, f'/api/post/{post_id}/{action}', json=body, headers=headers)
        return response.status, response.json()['message']

    assert await call('post-1', {}) == (401, 'Unauthorized')
    assert await call('post-1', {'Authorization': 'Bearer wrong'}) == (401, 'Invalid or expired token')
    assert await call('post-1', auth('user', 'deleted', create=False)) == (401, 'Пользователь не найден')
    assert await call('post-1', reader) == (403, 'Нет доступа к данному посту')
    assert await call('post-1', auth('admin')) == (403, 'Нет доступа к данному посту')
    assert await call('absent', reader) == (404, 'Пост не найден')
    assert select('SELECT title, publish FROM posts') == [{'title': 'Hello World', 'publish': 'published'}]
    assert select('SELECT action FROM audit_logs') == []


async def test_change_from_browser_needs_csrf_token(service_client, full_post, author):
    token = author['Authorization'].removeprefix('Bearer ')
    cookies = f'access_token={token}; csrf_token=secret'

    refused = await service_client.put(
        '/api/post/post-1/publish', json={'publish': 'draft'}, headers={'Cookie': cookies}
    )
    accepted = await service_client.put(
        '/api/post/post-1/publish', json={'publish': 'draft'}, headers={'Cookie': cookies, 'X-CSRF-Token': 'secret'}
    )

    assert (refused.status, refused.json()['message']) == (403, 'CSRF validation failed')
    assert accepted.status == 200


# Views


async def test_view(service_client, full_post, select):
    first = await service_client.post('/api/post/post-1/view')
    second = await service_client.post('/api/post/post-1/view')

    assert first.status == 200
    assert first.json() == {'message': 'View counted', 'totalViews': 8}
    assert second.json()['totalViews'] == 9
    assert select('SELECT total_views, total_comments FROM posts') == [{'total_views': 9, 'total_comments': 4}]
    assert select('SELECT action FROM audit_logs') == []


async def test_view_of_absent_post(service_client):
    response = await service_client.post('/api/post/absent/view')

    assert response.status == 404
    assert response.json()['message'] == 'Post not found'


# Comments


async def test_add_comment(service_client, full_post, reader, select, wait_for):
    response = await service_client.post(
        '/api/post/post-1/comments?postId=post-1',
        json={'message': ' Hi ', 'parentCommentId': None, 'tagUser': None},
        headers=reader,
    )

    assert response.status == 200
    post = response.json()['post']
    comment = post['comments'][-1]
    assert UUID.match(comment['id'])
    assert ISO.match(comment['postedAt'])
    assert without(comment, 'id', 'postedAt') == {
        'userId': 'reader',
        'name': 'Reader',
        'avatarUrl': '',
        'message': 'Hi',
        'replyComment': [],
    }
    assert response.json() == {
        'message': 'Comment added successfully',
        'post': {**full_post, 'comments': [*COMMENTS, comment], 'totalComments': 5, 'updatedAt': post['updatedAt']},
    }
    assert post['updatedAt'] > full_post['updatedAt']
    assert await wait_for(lambda: select('SELECT action, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'comment.created',
        'target_type': 'comment',
        'target_id': 'post-1',
        'metadata': {'postId': 'post-1', 'isReply': False},
    }]


async def test_add_reply(service_client, full_post, author, select, wait_for):
    response = await service_client.post(
        '/api/post/post-1/comments',
        json={'message': 'Answer', 'parentCommentId': 'comment-2', 'tagUser': 'Reader'},
        headers=author,
    )

    assert response.status == 200
    post = response.json()['post']
    assert post['totalComments'] == 5
    assert post['comments'][0] == COMMENTS[0]
    (reply,) = post['comments'][1]['replyComment']
    assert without(reply, 'id', 'postedAt') == {
        'userId': 'author',
        'name': 'Author',
        'avatarUrl': 'https://example.com/author.png',
        'message': 'Answer',
        'tagUser': 'Reader',
    }
    assert await wait_for(lambda: select('SELECT metadata FROM audit_logs')) == [
        {'metadata': {'postId': 'post-1', 'isReply': True}}
    ]


async def test_reply_without_tag(service_client, full_post, author):
    response = await service_client.post(
        '/api/post/post-1/comments',
        json={'message': 'Answer', 'parentCommentId': 'comment-2', 'tagUser': ''},
        headers=author,
    )

    assert 'tagUser' not in response.json()['post']['comments'][1]['replyComment'][0]


@pytest.mark.parametrize('user, target, body, is_reply', [
    ('reader', 'comment-1', {}, False),
    ('reader', 'comment-1', {'isReply': None, 'parentCommentId': None}, False),
    ('reader', 'comment-1', {'isReply': True}, True),
    ('author', 'reply-1', {'isReply': True, 'parentCommentId': 'comment-1'}, True),
])
async def test_edit_comment(service_client, full_post, auth, select, wait_for, user, target, body, is_reply):
    response = await service_client.put(
        '/api/post/post-1/comments',
        json={'commentId': target, 'message': ' Changed ', **body},
        headers=auth('user', user, create=False),
    )

    comments = json.loads(json.dumps(COMMENTS))
    changed = comments[0] if target == 'comment-1' else comments[0]['replyComment'][0]
    changed['message'] = 'Changed'
    assert response.status == 200
    assert response.json() == {
        'message': 'Comment updated successfully',
        'post': {**full_post, 'comments': comments, 'updatedAt': response.json()['post']['updatedAt']},
    }
    assert await wait_for(lambda: select('SELECT action, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'comment.updated',
        'target_type': 'comment',
        'target_id': target,
        'metadata': {'postId': 'post-1', 'isReply': is_reply},
    }]


async def test_delete_comment(service_client, full_post, reader, select, wait_for):
    response = await service_client.delete(
        '/api/post/post-1/comments?postId=post-1', json={'commentId': 'comment-1'}, headers=reader
    )

    assert response.status == 200
    assert response.json() == {
        'message': 'Comment deleted successfully',
        'post': {
            **full_post,
            'comments': [COMMENTS[1]],
            'totalComments': 1,
            'updatedAt': response.json()['post']['updatedAt'],
        },
    }
    assert await wait_for(lambda: select('SELECT action, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'comment.deleted',
        'target_type': 'comment',
        'target_id': 'comment-1',
        'metadata': {'postId': 'post-1', 'isReply': False},
    }]


async def test_delete_reply(service_client, full_post, author):
    response = await service_client.delete(
        '/api/post/post-1/comments',
        json={'commentId': 'reply-1', 'isReply': True, 'parentCommentId': 'comment-1'},
        headers=author,
    )

    assert response.status == 200
    comments = [{**COMMENTS[0], 'replyComment': COMMENTS[0]['replyComment'][1:]}, COMMENTS[1]]
    assert response.json()['post']['comments'] == comments
    assert response.json()['post']['totalComments'] == 3


@pytest.mark.parametrize('method, body, status, message', [
    ('post', {'message': 'a', 'parentCommentId': 'absent'}, 404, 'Comment not found'),
    ('put', {'commentId': 'absent', 'message': 'a'}, 404, 'Comment not found'),
    ('put', {'commentId': 'reply-1', 'message': 'a'}, 404, 'Comment not found'),
    ('put', {'commentId': 'reply-1', 'message': 'a', 'isReply': True, 'parentCommentId': 'x'}, 404, 'Parent comment not found'),
    ('put', {'commentId': 'x', 'message': 'a', 'isReply': True, 'parentCommentId': 'comment-1'}, 404, 'Reply not found'),
    ('put', {'commentId': 'comment-2', 'message': 'a'}, 403, 'Not authorized to edit this comment'),
    (
        'put',
        {'commentId': 'reply-1', 'message': 'a', 'isReply': True, 'parentCommentId': 'comment-1'},
        403,
        'Not authorized to edit this reply',
    ),
    ('delete', {'commentId': 'absent'}, 404, 'Comment not found'),
    ('delete', {'commentId': 'reply-1', 'isReply': True, 'parentCommentId': 'x'}, 404, 'Parent comment not found'),
    ('delete', {'commentId': 'x', 'isReply': True, 'parentCommentId': 'comment-1'}, 404, 'Reply not found'),
    ('delete', {'commentId': 'comment-2'}, 403, 'Not authorized to delete this comment'),
    (
        'delete',
        {'commentId': 'reply-1', 'isReply': True, 'parentCommentId': 'comment-1'},
        403,
        'Not authorized to delete this reply',
    ),
    ('post', {'message': ' '}, 400, None),
    ('post', {'message': WIDE_SPACES}, 400, None),
    ('put', {'commentId': 'comment-1', 'message': WIDE_SPACES}, 400, None),
    ('post', {}, 400, None),
    ('put', {'commentId': 'comment-1', 'message': ''}, 400, None),
    ('put', {'commentId': '', 'message': 'a'}, 400, None),
    ('put', {'commentId': 'comment-1', 'message': 'a', 'isReply': 'yes'}, 400, None),
    ('delete', {}, 400, None),
    ('delete', {'commentId': ''}, 400, None),
])
async def test_comment_refusals(service_client, full_post, reader, select, method, body, status, message):
    response = await service_client.request(method, '/api/post/post-1/comments', json=body, headers=reader)

    assert response.status == status
    assert response.json()['success'] is False
    assert message is None or response.json()['message'] == message
    assert select('SELECT comments FROM posts') == [{'comments': COMMENTS}]


@pytest.mark.go_only('the previous backend had no limits')
@pytest.mark.parametrize('method, body, status', [
    ('post', {'message': 'я' * 5000}, 200),
    ('post', {'message': 'я' * 5001}, 400),
    ('put', {'commentId': 'comment-1', 'message': 'я' * 5001}, 400),
    ('post', {'message': 'a', 'tagUser': 'я' * 301}, 400),
])
async def test_comment_length(service_client, full_post, reader, method, body, status):
    response = await service_client.request(method, '/api/post/post-1/comments', json=body, headers=reader)

    assert response.status == status


@pytest.mark.parametrize('method, body', [
    ('post', {'message': 'a'}),
    ('put', {'commentId': 'comment-1', 'message': 'a'}),
    ('delete', {'commentId': 'comment-1'}),
])
async def test_comments_access(service_client, full_post, auth, reader, method, body):
    async def call(post_id, headers):
        response = await service_client.request(method, f'/api/post/{post_id}/comments', json=body, headers=headers)
        return response.status, response.json()['message']

    assert await call('post-1', {}) == (401, 'Unauthorized')
    assert await call('post-1', auth('user', 'deleted', create=False)) == (401, 'Пользователь не найден')
    assert await call('absent', reader) == (404, 'Post not found')


@pytest.mark.go_only('the previous backend loses one of two comments that come at the same time')
async def test_parallel_comments_and_views(service_client, full_post, reader, select):
    def comment(number):
        return service_client.post('/api/post/post-1/comments', json={'message': f'{number}'}, headers=reader)

    responses = await asyncio.gather(
        *[comment(number) for number in range(10)], *[service_client.post('/api/post/post-1/view') for _ in range(10)]
    )

    assert {response.status for response in responses} == {200}
    (post,) = select('SELECT comments, total_comments, total_views FROM posts')
    assert {item['message'] for item in post['comments'][2:]} == {str(number) for number in range(10)}
    assert (post['total_comments'], post['total_views']) == (14, 17)


# Admin


async def test_admin_edit(service_client, full_post, auth, select):
    response = await service_client.put(
        '/api/admin/posts/post-1', json={'title': 'Fixed', 'userId': 'hacker'}, headers=auth('admin')
    )

    assert response.status == 200
    assert response.json() == {
        'post': {**full_post, 'title': 'Fixed', 'updatedAt': response.json()['post']['updatedAt']}
    }
    assert select('SELECT title, user_id FROM posts') == [{'title': 'Fixed', 'user_id': 'author'}]


async def test_admin_delete(service_client, full_post, auth, select):
    admin = auth('admin')

    for _ in range(2):
        response = await service_client.delete('/api/admin/posts/post-1', headers=admin)
        assert response.status == 200
        assert response.json() == {'success': True, 'message': 'Post deleted'}
    assert select('SELECT id FROM posts') == []


async def test_admin_edit_refuses(service_client, full_post, auth):
    admin = auth('admin')

    absent = await service_client.put('/api/admin/posts/absent', json={'title': 'a'}, headers=admin)
    wrong = await service_client.put('/api/admin/posts/post-1', json={'title': ''}, headers=admin)

    assert (absent.status, absent.json()['message']) == (404, 'Post not found')
    assert wrong.status == 400


async def test_admin_only(service_client, full_post, author):
    for method in ('put', 'delete'):
        anonymous = await service_client.request(method, '/api/admin/posts/post-1', json={'title': 'a'})
        user = await service_client.request(method, '/api/admin/posts/post-1', json={'title': 'a'}, headers=author)

        assert anonymous.status == 401
        assert (user.status, user.json()['message']) == (403, 'Forbidden: admin only')


# Common rules


@pytest.mark.parametrize('path', ['/api/post/list', '/api/post/details?id=absent'])
async def test_reading_limit(service_client, path, reading_limit):
    headers = {'X-Test-Rate-Limit': '1'}
    statuses = [(await service_client.get(path, headers=headers)).status for _ in range(reading_limit)]

    refused = await service_client.get(path, headers=headers)

    assert 429 not in statuses
    assert refused.status == 429


@pytest.mark.parametrize('method, path, limit', [
    ('get', '/api/post/search', 30),
    ('post', '/api/post/absent/view', 30),
    pytest.param('post', '/api/post/absent/comments', 10, marks=pytest.mark.go_only('the previous backend had no limits')),
])
async def test_rate_limit(service_client, method, path, limit):
    headers = {'X-Test-Rate-Limit': '1'}
    statuses = [(await service_client.request(method, path, headers=headers)).status for _ in range(limit)]

    refused = await service_client.request(method, path, headers=headers)

    assert 429 not in statuses
    assert refused.status == 429
    assert refused.json() == {'success': False, 'message': 'Too many requests, please try again later.'}
    assert 0 < int(refused.headers['Retry-After']) <= 60


@pytest.mark.parametrize('method, path', [
    ('post', '/api/post/list'),
    ('post', '/api/post/details'),
    ('post', '/api/post/latest'),
    ('post', '/api/post/search'),
    ('get', '/api/post/new'),
    ('get', '/api/post/post-1/edit'),
    ('get', '/api/post/post-1/publish'),
    ('get', '/api/post/post-1/delete'),
    ('get', '/api/post/post-1/view'),
    ('get', '/api/post/post-1/comments'),
    ('get', '/api/admin/posts/post-1'),
])
async def test_wrong_method(service_client, auth, method, path):
    response = await service_client.request(method, path, headers=auth('admin'))

    assert response.status == 405
    assert response.json()['message'] == 'Method not allowed'


@pytest.mark.parametrize('method, path, status, body', [
    ('get', '/api/post/list?tag=%FF', 200, {'posts': []}),
    ('get', '/api/post/search?query=%FF', 200, {'results': []}),
    ('get', '/api/post/details?id=%FF', 404, None),
    ('post', '/api/post/%FF/view', 400, None),
])
async def test_broken_utf8(service_client, full_post, method, path, status, body):
    response = await service_client.request(method, path)

    assert response.status == status
    assert body is None or response.json() == body


@pytest.mark.go_only('the previous backend answers 500')
@pytest.mark.parametrize('method, path, status', [
    ('get', '/api/post/list?tag=%00', 200),
    ('post', '/api/post/%00/view', 400),
])
async def test_zero_byte(service_client, full_post, method, path, status):
    assert (await service_client.request(method, path)).status == status
