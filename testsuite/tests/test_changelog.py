import pytest

RELEASES = """
INSERT INTO model_releases (id, vendor, model, version, slug, released_at, context_tokens, price_in, price_out, changes,
  verdict, source_url, source_name, created_at, updated_at)
VALUES
  ('r-1', 'OpenAI', 'GPT-5', '2025-06', 'openai-gpt-5-2025-06', '2025-06-01T00:00:00Z', 400000, 1.25, 10,
   '["Bigger context"]', 'Solid upgrade', 'https://openai.com/gpt-5', 'OpenAI', '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z'),
  ('r-2', 'OpenAI', 'GPT-5 mini', '2025-09', 'openai-gpt-5-mini-2025-09', '2025-09-01T00:00:00Z', NULL, NULL, NULL,
   '[]', NULL, 'https://openai.com/mini', NULL, '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z'),
  ('r-3', 'Anthropic', 'Claude', '4', 'anthropic-claude-4', '2025-05-01T00:00:00Z', NULL, 0.15, 0.6,
   '[]', NULL, 'https://anthropic.com', NULL, '2026-01-01T00:00:00Z', '2026-01-02T00:00:00Z')
"""

GPT_5 = {
    'id': 'r-1',
    'slug': 'openai-gpt-5-2025-06',
    'vendor': 'OpenAI',
    'model': 'GPT-5',
    'version': '2025-06',
    'releasedAt': '2025-06-01T00:00:00.000Z',
    'contextTokens': 400000,
    'priceIn': 1.25,
    'priceOut': 10,
    'changes': ['Bigger context'],
    'verdict': 'Solid upgrade',
    'sourceUrl': 'https://openai.com/gpt-5',
    'sourceName': 'OpenAI',
    'createdAt': '2026-01-01T00:00:00.000Z',
    'updatedAt': '2026-01-02T00:00:00.000Z',
}

NEW = {
    'vendor': ' OpenAI ',
    'model': 'GPT-5',
    'version': '2025-06',
    'releasedAt': '2025-06-01T03:00:00+03:00',
    'sourceUrl': 'https://openai.com/gpt-5',
}


@pytest.mark.pgsql('blog_app', queries=[RELEASES])
@pytest.mark.parametrize('params, ids, total', [
    ({}, ['r-2', 'r-1', 'r-3'], 3),
    ({'vendor': 'OpenAI'}, ['r-2', 'r-1'], 2),
    ({'limit': '1', 'offset': '1'}, ['r-1'], 3),
    ({'limit': '5000'}, ['r-2', 'r-1', 'r-3'], 3),
    ({'limit': '', 'offset': ''}, ['r-2', 'r-1', 'r-3'], 3),
    ({'limit': '1.0', 'offset': '1e0'}, ['r-1'], 3),
    ({'vendor': 'nobody'}, [], 0),
])
async def test_list(service_client, params, ids, total):
    response = await service_client.get('/api/changelog/list', params=params)

    assert response.status == 200
    body = response.json()
    assert [release['id'] for release in body['releases']] == ids
    assert body['total'] == total


@pytest.mark.pgsql('blog_app', queries=[RELEASES])
async def test_list_shape(service_client):
    response = await service_client.get('/api/changelog/list', params={'limit': '1', 'offset': '1'})

    assert response.json() == {'releases': [GPT_5], 'total': 3}


@pytest.mark.parametrize('params', [
    {'limit': 'many'}, {'limit': '-1'}, {'limit': 'Infinity'}, {'offset': '-1'}, {'offset': '1.5'},
])
async def test_list_refuses(service_client, params):
    response = await service_client.get('/api/changelog/list', params=params)

    assert response.status == 400
    assert response.json()['success'] is False


@pytest.mark.parametrize('path', ['/api/changelog/list', '/api/llm-timeline/list'])
async def test_list_rate_limit(service_client, path, reading_limit):
    statuses = [(await service_client.get(path, headers={'X-Test-Rate-Limit': '1'})).status for _ in range(reading_limit + 1)]

    assert statuses == [200] * reading_limit + [429]


@pytest.mark.pgsql('blog_app', queries=[RELEASES])
async def test_get(service_client):
    response = await service_client.get('/api/changelog/openai-gpt-5-2025-06')

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'release': GPT_5}}


async def test_get_unknown(service_client):
    response = await service_client.get('/api/changelog/nope')

    assert response.status == 404
    assert response.json() == {'success': False, 'message': 'Model release not found'}


async def test_create(service_client, bot_auth, select, wait_for):
    body = {
        **NEW,
        'contextTokens': 400000,
        'priceIn': 1.25,
        'priceOut': 10,
        'changes': ['Bigger context'],
        'verdict': 'Solid upgrade',
        'sourceName': 'OpenAI',
    }
    response = await service_client.post('/api/changelog/new', json=body, headers=bot_auth)

    assert response.status == 201
    answer = response.json()
    release = answer['data']['release']
    assert answer == {
        'success': True,
        'data': {
            'release': {
                **GPT_5,
                'id': release['id'],
                'createdAt': release['createdAt'],
                'updatedAt': release['createdAt'],
            }
        },
    }
    assert select('SELECT id, vendor, price_in::text, changes FROM model_releases') == [
        {'id': release['id'], 'vendor': 'OpenAI', 'price_in': '1.25', 'changes': ['Bigger context']}
    ]
    events = await wait_for(
        lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs')
    )
    assert events == [{
        'action': 'model_release.created',
        'actor_id': 'owner-1',
        'target_type': 'model_release',
        'target_id': release['id'],
        'metadata': {
            'vendor': 'OpenAI', 'model': 'GPT-5', 'version': '2025-06', 'slug': 'openai-gpt-5-2025-06',
        },
    }]


async def test_create_unknown_facts_are_null(service_client, auth):
    body = {**NEW, 'slug': 'My own Slug!', 'priceIn': None}
    response = await service_client.post('/api/changelog/new', json=body, headers=auth('admin'))

    assert response.status == 201
    release = response.json()['data']['release']
    assert release['slug'] == 'my-own-slug'
    assert release['changes'] == []
    for key in ('contextTokens', 'priceIn', 'priceOut', 'verdict', 'sourceName'):
        assert release[key] is None


async def test_create_accepts_whole_number_with_fraction(service_client, auth, select):
    response = await service_client.post('/api/changelog/new', json={**NEW, 'contextTokens': 1e6}, headers=auth('admin'))

    assert response.status == 201
    assert response.json()['data']['release']['contextTokens'] == 1000000
    assert select('SELECT context_tokens FROM model_releases') == [{'context_tokens': 1000000}]


@pytest.mark.pgsql('blog_app', queries=[RELEASES])
async def test_create_duplicate(service_client, auth):
    response = await service_client.post('/api/changelog/new', json=NEW, headers=auth('admin'))

    assert response.status == 409
    assert response.json() == {'success': False, 'message': 'A release with this slug already exists'}


@pytest.mark.parametrize('change, field', [
    ({'vendor': None}, 'vendor'),
    ({'vendor': '  '}, 'vendor'),
    ({'vendor': '\u00a0'}, 'vendor'),
    ({'model': 'x' * 161}, 'model'),
    ({'releasedAt': '2025-06-01'}, 'releasedAt'),
    ({'sourceUrl': 'not an address'}, 'sourceUrl'),
    ({'contextTokens': 2147483648}, 'contextTokens'),
    ({'contextTokens': -1}, 'contextTokens'),
    ({'contextTokens': 1.5}, 'contextTokens'),
    ({'priceIn': '5'}, 'priceIn'),
    ({'changes': 'text'}, 'changes'),
    ({'slug': ''}, 'slug'),
])
async def test_create_refuses(service_client, auth, select, change, field):
    response = await service_client.post('/api/changelog/new', json={**NEW, **change}, headers=auth('admin'))

    assert response.status == 400
    assert response.json()['success'] is False
    assert response.json()['message'].startswith(f'{field}: ')
    assert select('SELECT id FROM model_releases') == []


@pytest.mark.go_only('the old backend saves a release that has no address')
async def test_create_refuses_empty_slug(service_client, auth):
    body = {**NEW, 'vendor': 'Вендор', 'model': 'Модель', 'version': 'Про'}
    response = await service_client.post('/api/changelog/new', json=body, headers=auth('admin'))

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'slug: must have Latin letters or digits'}


@pytest.mark.go_only('the old backend saves any scheme')
async def test_create_refuses_script_address(service_client, auth):
    body = {**NEW, 'sourceUrl': 'javascript:alert(1)'}
    response = await service_client.post('/api/changelog/new', json=body, headers=auth('admin'))

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'sourceUrl: must be an http(s) URL'}


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_create_admin_only(service_client, auth, select, role, status):
    response = await service_client.post('/api/changelog/new', json=NEW, headers=auth(role) if role else {})

    assert response.status == status
    assert select('SELECT id FROM model_releases') == []


@pytest.mark.pgsql('blog_app', queries=[RELEASES])
async def test_seed_command(run_command, select):
    count = 'SELECT COUNT(*) AS count FROM model_releases'

    output = await run_command('seed-changelog')
    assert 'Known releases: 62, missing in the database: 62' in output
    assert select(count) == [{'count': 3}]

    assert 'Added: 62' in await run_command('seed-changelog', '--apply')
    assert select(count) == [{'count': 65}]
    assert select('SELECT model, price_in::float, released_at::text FROM model_releases WHERE slug = %s', 'openai-gpt-4o-mini-mini') == [
        {'model': 'GPT-4o mini', 'price_in': 0.15, 'released_at': '2024-07-18 00:00:00+00'}
    ]

    assert 'missing in the database: 0' in await run_command('seed-changelog', '--apply')
    assert select(count) == [{'count': 65}]
