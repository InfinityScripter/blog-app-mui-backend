import pytest

LOGS = """
INSERT INTO audit_logs (id, action, actor_id, actor_role, target_type, target_id, metadata, ip, request_id, created_at)
VALUES
  ('log-1', 'post.created', NULL, NULL, 'post', 'post-1', '{"title": "x"}', '203.0.113.7', 'request-1', '2026-12-01T10:00:00Z'),
  ('log-2', 'post.deleted', NULL, 'admin', 'post', 'post-1', '{}', NULL, NULL, '2026-12-02T10:00:00.123456Z'),
  ('log-3', 'user.deleted', NULL, 'admin', 'user', 'user-1', '{}', NULL, NULL, '2026-12-03T10:00:00Z')
"""


@pytest.mark.pgsql('blog_app', queries=[LOGS])
@pytest.mark.parametrize('params, ids, total', [
    ({}, ['log-3', 'log-2', 'log-1'], 3),
    ({'targetType': 'post'}, ['log-2', 'log-1'], 2),
    ({'action': 'post.created'}, ['log-1'], 1),
    ({'limit': '1', 'offset': '1'}, ['log-2'], 3),
    ({'actorId': 'nobody'}, [], 0),
])
async def test_list(service_client, auth, params, ids, total):
    response = await service_client.get('/api/admin/audit-logs', params=params, headers=auth('admin'))

    assert response.status == 200
    body = response.json()
    assert [log['id'] for log in body['logs']] == ids
    assert body['total'] == total


@pytest.mark.pgsql('blog_app', queries=[LOGS])
async def test_list_shape(service_client, auth):
    response = await service_client.get(
        '/api/admin/audit-logs', params={'limit': '1', 'offset': '1'}, headers=auth('admin')
    )

    assert response.json() == {
        'logs': [{
            'id': 'log-2',
            'action': 'post.deleted',
            'actorId': None,
            'actorRole': 'admin',
            'targetType': 'post',
            'targetId': 'post-1',
            'metadata': {},
            'ip': None,
            'requestId': None,
            'createdAt': '2026-12-02T10:00:00.123Z',
        }],
        'total': 3,
        'limit': 1,
        'offset': 1,
    }


async def test_ingest(service_client, bot_auth, select, wait_for):
    response = await service_client.post(
        '/api/admin/audit/ingest',
        json={'action': 'bot.relevance_kept', 'targetId': 'url-1', 'metadata': {'score': 5}},
        headers=bot_auth,
    )

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'recorded': True}}
    rows = await wait_for(lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs'))
    assert rows == [{
        'action': 'bot.relevance_kept',
        'actor_id': 'owner-1',
        'target_type': 'post',
        'target_id': 'url-1',
        'metadata': {'score': 5},
    }]


@pytest.mark.parametrize('body, message', [
    ({}, 'action is required and must be an allowed bot event'),
    ({'action': 'user.deleted'}, 'action is required and must be an allowed bot event'),
    ({'action': 'bot.relevance_kept', 'metadata': {'text': 'я' * 4000}}, 'metadata is too large'),
])
async def test_ingest_refuses(service_client, bot_auth, body, message):
    response = await service_client.post('/api/admin/audit/ingest', json=body, headers=bot_auth)

    assert response.status == 400
    assert response.json() == {'success': False, 'message': message}
