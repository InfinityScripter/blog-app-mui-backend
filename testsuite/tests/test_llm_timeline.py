import pytest

ID = 'anthropic-claude-fable-5-1'

MODELS = """
INSERT INTO llm_timeline_models (id, slug, vendor, name, release_date, highlight, description, source_url, created_at, updated_at)
VALUES
  ('b-newer', 'newer', 'V', 'Newer', '2026-09-02', 'h', 'd', 'https://example.com', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z'),
  ('c-older', 'older-2', 'V', 'Older 2', '2026-08-31', 'h', 'd', 'https://example.com', NOW(), NOW()),
  ('a-older', 'older', 'V', 'Older', '2026-08-31', 'h', 'd', 'https://example.com', NOW(), NOW())
"""

BODY = {
    'slug': 'claude-fable-5-1',
    'vendor': 'Anthropic',
    'name': 'Claude Fable 5.1',
    'releaseDate': '2026-09-01',
    'contextTokens': 1000000,
    'params': None,
    'highlight': ' Чтение из кеша подешевело вчетверо. ',
    'description': 'Обновление старшей модели Anthropic.',
    'capabilities': ['agentic', 'coding'],
    'sourceUrl': 'https://www.anthropic.com/claude-fable-and-mythos-5-1',
    'wikiUrl': 'https://en.wikipedia.org/wiki/Claude_(language_model)',
    'funFact': None,
}


@pytest.fixture
def set_publishing(service_client, auth):
    """Switches the flag through the API: the old backend keeps flags in memory and does not see a change in the database."""

    async def switch(enabled):
        response = await service_client.post(
            '/api/admin/settings/auto-publish',
            json={'key': 'autoPublishTimeline', 'enabled': enabled},
            headers=auth('admin'),
        )
        assert response.status == 200

    return switch


@pytest.fixture
async def publishing_on(set_publishing):
    await set_publishing(True)


@pytest.fixture
async def publishing_off(set_publishing):
    await set_publishing(False)


@pytest.fixture
def select_events(select):
    return lambda: select("""
        SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs
        WHERE target_type = 'llm_timeline_model' ORDER BY action
    """)


@pytest.mark.pgsql('blog_app', queries=[MODELS])
async def test_list(service_client):
    response = await service_client.get('/api/llm-timeline/list')

    assert response.status == 200
    models = response.json()['models']
    assert [model['id'] for model in models] == ['a-older', 'c-older', 'b-newer']
    assert response.json() == {'models': models}
    assert models[2] == {
        'id': 'b-newer',
        'slug': 'newer',
        'vendor': 'V',
        'name': 'Newer',
        'releaseDate': '2026-09-02',
        'contextTokens': None,
        'params': None,
        'highlight': 'h',
        'description': 'd',
        'capabilities': [],
        'sourceUrl': 'https://example.com',
        'wikiUrl': None,
        'funFact': None,
        'createdAt': '2026-01-01T00:00:00.000Z',
        'updatedAt': '2026-01-01T00:00:00.000Z',
    }


@pytest.mark.usefixtures('publishing_on')
async def test_create_then_update(service_client, bot_auth, select, select_events, wait_for):
    created = await service_client.put(f'/api/llm-timeline/{ID}', json=BODY, headers=bot_auth)

    assert created.status == 201
    answer = created.json()
    model = answer['data']['model']
    assert answer == {
        'success': True,
        'data': {
            'created': True,
            'model': {
                **BODY,
                'id': ID,
                'highlight': 'Чтение из кеша подешевело вчетверо.',
                'createdAt': model['createdAt'],
                'updatedAt': model['createdAt'],
            },
        },
    }

    body = {**BODY, 'highlight': 'Другой заголовок', 'contextTokens': 5.0}
    del body['capabilities'], body['wikiUrl']
    updated = await service_client.put(f'/api/llm-timeline/{ID}', json=body, headers=bot_auth)

    assert updated.status == 200
    data = updated.json()['data']
    assert data == {
        'created': False,
        'model': {
            **model,
            'highlight': 'Другой заголовок',
            'contextTokens': 5,
            'capabilities': [],
            'wikiUrl': None,
            'updatedAt': data['model']['updatedAt'],
        },
    }
    assert data['model']['updatedAt'] >= model['updatedAt']
    assert select('SELECT id, highlight FROM llm_timeline_models') == [{'id': ID, 'highlight': 'Другой заголовок'}]

    event = {
        'actor_id': 'owner-1',
        'target_type': 'llm_timeline_model',
        'target_id': ID,
        'metadata': {'vendor': 'Anthropic', 'name': 'Claude Fable 5.1', 'releaseDate': '2026-09-01'},
    }
    await wait_for(lambda: len(select_events()) == 2)
    assert select_events() == [
        {'action': 'llm_timeline_model.created', **event},
        {'action': 'llm_timeline_model.updated', **event},
    ]


@pytest.mark.usefixtures('publishing_on')
@pytest.mark.pgsql('blog_app', queries=[MODELS])
async def test_slug_is_taken(service_client, bot_auth):
    response = await service_client.put(f'/api/llm-timeline/{ID}', json={**BODY, 'slug': 'newer'}, headers=bot_auth)

    assert response.status == 409
    assert response.json() == {'success': False, 'message': 'Another timeline model already uses this slug'}


@pytest.mark.usefixtures('publishing_on')
@pytest.mark.parametrize('change, field', [
    ({'slug': 'Not Kebab'}, 'slug'),
    ({'vendor': ''}, 'vendor'),
    ({'vendor': '\u00a0'}, 'vendor'),
    ({'name': None}, 'name'),
    ({'releaseDate': '2026-9-1'}, 'releaseDate'),
    ({'releaseDate': '2026-13-01'}, 'releaseDate'),
    ({'contextTokens': 2147483648}, 'contextTokens'),
    ({'params': ''}, 'params'),
    ({'params': '\u00a0'}, 'params'),
    ({'highlight': 'x' * 501}, 'highlight'),
    ({'description': ' '}, 'description'),
    ({'capabilities': ['x'] * 17}, 'capabilities'),
    ({'capabilities': ['']}, 'capabilities.0'),
    ({'sourceUrl': 'ftp://example.com'}, 'sourceUrl'),
    ({'wikiUrl': 'javascript:alert(1)'}, 'wikiUrl'),
])
async def test_put_refuses(service_client, bot_auth, select, change, field):
    response = await service_client.put(f'/api/llm-timeline/{ID}', json={**BODY, **change}, headers=bot_auth)

    assert response.status == 400
    assert response.json()['success'] is False
    assert response.json()['message'].startswith(f'{field}: ')
    assert select('SELECT id FROM llm_timeline_models') == []


@pytest.mark.go_only('the old backend saves a day that the calendar does not have')
@pytest.mark.usefixtures('publishing_on')
async def test_put_refuses_impossible_day(service_client, bot_auth):
    response = await service_client.put(
        f'/api/llm-timeline/{ID}', json={**BODY, 'releaseDate': '2026-02-31'}, headers=bot_auth
    )

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'releaseDate: releaseDate must be YYYY-MM-DD'}


@pytest.mark.usefixtures('publishing_on')
async def test_wrong_id(service_client, bot_auth):
    answer = {'success': False, 'message': 'id: id must be kebab-case'}

    saved = await service_client.put('/api/llm-timeline/Not%20Kebab', json=BODY, headers=bot_auth)
    assert (saved.status, saved.json()) == (400, answer)

    deleted = await service_client.delete('/api/llm-timeline/Not%20Kebab/delete', headers=bot_auth)
    assert (deleted.status, deleted.json()) == (400, answer)


@pytest.mark.usefixtures('publishing_off')
async def test_put_is_hidden_without_flag(service_client, bot_auth, select):
    response = await service_client.put(f'/api/llm-timeline/{ID}', json=BODY, headers=bot_auth)

    assert response.status == 404
    assert response.json() == {'success': False, 'message': 'Not found'}
    assert select('SELECT id FROM llm_timeline_models') == []


@pytest.mark.usefixtures('publishing_off')
@pytest.mark.pgsql('blog_app', queries=[MODELS])
async def test_delete_works_without_flag(service_client, bot_auth, select, select_events, wait_for):
    response = await service_client.delete('/api/llm-timeline/b-newer/delete', headers=bot_auth)

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'id': 'b-newer'}}
    assert select('SELECT id FROM llm_timeline_models ORDER BY id') == [{'id': 'a-older'}, {'id': 'c-older'}]
    assert await wait_for(select_events) == [{
        'action': 'llm_timeline_model.deleted',
        'actor_id': 'owner-1',
        'target_type': 'llm_timeline_model',
        'target_id': 'b-newer',
        'metadata': {},
    }]

    repeated = await service_client.delete('/api/llm-timeline/b-newer/delete', headers=bot_auth)
    assert repeated.status == 404
    assert repeated.json() == {'success': False, 'message': 'Timeline model not found'}


@pytest.mark.usefixtures('publishing_on')
@pytest.mark.pgsql('blog_app', queries=[MODELS])
@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_admin_only(service_client, auth, select, role, status):
    headers = auth(role) if role else {}

    assert (await service_client.put(f'/api/llm-timeline/{ID}', json=BODY, headers=headers)).status == status
    assert (await service_client.delete('/api/llm-timeline/b-newer/delete', headers=headers)).status == status
    assert len(select('SELECT id FROM llm_timeline_models')) == 3
