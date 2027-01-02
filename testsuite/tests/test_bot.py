import asyncio

import pytest

OPERATIONS = [
    ('GET', 'status', None),
    ('GET', 'providers', None),
    ('GET', 'models?provider=glm', None),
    ('GET', 'models-health', None),
    ('POST', 'model', {'provider': 'glm', 'model': 'glm-4.7-flash'}),
    ('POST', 'mock', {'enabled': True}),
]
CONTROL_PATHS = {
    'status': 'status',
    'providers': 'providers',
    'models?provider=glm': 'models',
    'models-health': 'models/health',
    'model': 'model',
    'mock': 'mock',
}


@pytest.fixture
def control(mockserver):
    """Control server of the bot: control('status', {...}) returns the handler with its calls."""

    def create(path, answer, status=200):
        @mockserver.handler(f'/bot-control/control/{path}')
        def handler(request):
            assert request.headers['Authorization'] == 'Bearer bot-control-token'
            if isinstance(answer, str):
                return mockserver.make_response(answer, status=status)
            return mockserver.make_response(json=answer, status=status)

        return handler

    return create


async def test_status(service_client, auth, control):
    control('status', {'provider': 'glm', 'model': 'glm-4.7-flash', 'isMockEnabled': False, 'uptime': 5})

    response = await service_client.get('/api/admin/bot/status', headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {
        'success': True,
        'data': {'isAlive': True, 'provider': 'glm', 'model': 'glm-4.7-flash', 'isMockEnabled': False},
    }


@pytest.mark.parametrize('answer', [
    {},
    {'provider': None, 'model': None, 'isMockEnabled': None},
    'not json',
    [],
])
async def test_status_of_bot_that_tells_nothing(service_client, auth, control, answer):
    control('status', answer)

    response = await service_client.get('/api/admin/bot/status', headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'isAlive': True}}


@pytest.mark.parametrize('status', [401, 404, 500, 503])
async def test_status_of_broken_bot(service_client, auth, control, status):
    control('status', {'error': 'broken'}, status)

    response = await service_client.get('/api/admin/bot/status', headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'isAlive': False}}


async def test_providers(service_client, auth, control):
    providers = [
        {'name': 'glm', 'label': 'GLM', 'hasKey': True},
        {'name': 'openrouter', 'label': 'OpenRouter', 'hasKey': False},
    ]
    control('providers', {'providers': providers})

    response = await service_client.get('/api/admin/bot/providers', headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'providers': providers}}


async def test_models(service_client, auth, control):
    models = [{'id': 'glm-4.7-flash', 'tier': 'free', 'note': 'быстрая'}, {'id': 'glm-5', 'tier': 'paid'}]
    handler = control('models', {'models': models})

    response = await service_client.get(
        '/api/admin/bot/models', params={'provider': 'glm & co'}, headers=auth('admin')
    )

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'provider': 'glm & co', 'models': models}}
    assert dict(handler.next_call()['request'].query) == {'provider': 'glm & co'}


@pytest.mark.parametrize('params', [{}, {'provider': ''}])
async def test_models_need_provider(service_client, auth, params):
    response = await service_client.get('/api/admin/bot/models', params=params, headers=auth('admin'))

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'provider is required'}


async def test_models_health(service_client, auth, control):
    health = {
        'healthy': False,
        'checks': [
            {'provider': 'glm', 'label': 'GLM', 'model': 'glm-4.7-flash', 'ok': True, 'ms': 42},
            {'provider': 'deepseek', 'label': 'DeepSeek', 'model': 'v4', 'ok': False, 'ms': 12.5, 'error': 'HTTP 402'},
        ],
    }
    control('models/health', health)

    response = await service_client.get('/api/admin/bot/models-health', headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {'success': True, 'data': health}


@pytest.mark.parametrize('path, data', [
    ('providers', {'providers': []}),
    ('models?provider=glm', {'provider': 'glm', 'models': []}),
    ('models-health', {'healthy': False, 'checks': []}),
])
@pytest.mark.parametrize('answer', [{}, {'providers': 'x', 'models': 'x', 'checks': 'x'}, 'not json'])
async def test_answers_without_lists(service_client, auth, control, path, data, answer):
    control(CONTROL_PATHS[path], answer)

    response = await service_client.get(f'/api/admin/bot/{path}', headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {'success': True, 'data': data}


@pytest.mark.parametrize('answer, validation', [({'validation': 'skipped'}, 'skipped'), ({}, 'pinged')])
async def test_set_model(service_client, auth, control, select, wait_for, answer, validation):
    handler = control('model', answer)
    body = {'provider': 'glm', 'model': 'glm-4.7-flash'}

    response = await service_client.post('/api/admin/bot/model', json=body, headers=auth('admin', 'admin-1'))

    assert response.status == 200
    assert response.json() == {'success': True, 'message': 'Модель обновлена', 'data': {'validation': validation}}
    assert handler.next_call()['request'].json == body
    assert await wait_for(lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'bot.model_changed',
        'actor_id': 'admin-1',
        'target_type': 'bot',
        'target_id': None,
        'metadata': body,
    }]


@pytest.mark.parametrize('body', [{}, {'provider': 'glm'}, {'model': 'glm-5'}, {'provider': '', 'model': 'glm-5'}])
async def test_set_model_needs_both_fields(service_client, auth, body):
    response = await service_client.post('/api/admin/bot/model', json=body, headers=auth('admin'))

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'provider and model are required'}


@pytest.mark.parametrize('enabled, message', [(True, 'Mock включён'), (False, 'Mock выключен')])
@pytest.mark.parametrize('says_state', [True, False])
async def test_set_mock(service_client, auth, control, select, wait_for, enabled, message, says_state):
    handler = control('mock', {'isMockEnabled': enabled} if says_state else {})

    response = await service_client.post(
        '/api/admin/bot/mock', json={'enabled': enabled}, headers=auth('admin', 'admin-1')
    )

    assert response.status == 200
    assert response.json() == {'success': True, 'message': message, 'data': {'isMockEnabled': enabled}}
    assert handler.next_call()['request'].json == {'enabled': enabled}
    assert await wait_for(lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'bot.mock_toggled',
        'actor_id': 'admin-1',
        'target_type': 'bot',
        'target_id': None,
        'metadata': {'enabled': enabled},
    }]


@pytest.mark.parametrize('path, body, action', [
    ('model', {'provider': 'glm', 'model': 'glm-5'}, 'bot.model_changed'),
    ('mock', {'enabled': True}, 'bot.mock_toggled'),
])
async def test_client_leaves_before_bot_answers(
    service_client, auth, mockserver, select, wait_for, path, body, action
):
    received, released = asyncio.Event(), asyncio.Event()

    @mockserver.handler(f'/bot-control/control/{path}')
    async def _handler(request):
        received.set()
        await released.wait()
        return mockserver.make_response(json={})

    request = asyncio.create_task(
        service_client.post(f'/api/admin/bot/{path}', json=body, headers=auth('admin'))
    )
    await asyncio.wait_for(received.wait(), 5)
    request.cancel()
    await asyncio.wait([request])
    # The service needs a moment to see the closed connection.
    await asyncio.sleep(0.3)
    released.set()

    assert await wait_for(lambda: select('SELECT action, metadata FROM audit_logs')) == [
        {'action': action, 'metadata': body}
    ]


@pytest.mark.parametrize('body', [{}, {'enabled': 'yes'}, {'enabled': None}])
async def test_set_mock_needs_boolean(service_client, auth, body):
    response = await service_client.post('/api/admin/bot/mock', json=body, headers=auth('admin'))

    assert response.status == 400
    assert response.json()['success'] is False


@pytest.mark.parametrize('status, answer, expected, message', [
    (400, {'error': 'unknown model'}, 400, 'unknown model'),
    (400, {}, 400, 'Бот ответил 400'),
    (401, {'error': 'bad token'}, 503, 'bad token'),
    (500, 'oops', 503, 'Бот ответил 500'),
    (502, {'error': 5}, 503, 'Бот ответил 502'),
])
@pytest.mark.parametrize('method, path, body', OPERATIONS[1:])
async def test_refusal_of_bot(
    service_client, auth, control, select, method, path, body, status, answer, expected, message
):
    control(CONTROL_PATHS[path], answer, status)

    response = await service_client.request(method, f'/api/admin/bot/{path}', json=body, headers=auth('admin'))

    assert response.status == expected
    assert response.json() == {'success': False, 'message': message}
    assert select('SELECT action FROM audit_logs') == []


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
@pytest.mark.parametrize('method, path, body', OPERATIONS)
async def test_admin_only(service_client, auth, control, method, path, body, role, status):
    handler = control(CONTROL_PATHS[path], {})

    response = await service_client.request(
        method, f'/api/admin/bot/{path}', json=body, headers=auth(role) if role else {}
    )

    assert response.status == status
    assert response.json()['success'] is False
    assert not handler.has_calls
