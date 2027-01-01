import json

import pytest

PATH = '/api/admin/llm-stats/snapshot'
BUNDLE = {
    'kpis': {'totalTokens': 9007199254740991, 'totalCostUsd': 12.3456789, 'topHarness': None},
    'trend': [{'dateKey': '2026-12-01', 'tokens': 5, 'byHarness': {'codex': 5}}],
    'byProject': [],
    'meta': {'generatedAt': '2026-12-20T10:00:00.000Z', 'warnings': ['<b> & «кавычки»']},
}


async def test_no_snapshot(service_client, auth):
    response = await service_client.get(PATH, headers=auth('admin'))

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'bundle': None, 'pushedAt': None}}


async def test_push_and_read(service_client, auth, select, wait_for):
    headers = auth('admin', 'admin-1')

    response = await service_client.post(PATH, json=BUNDLE, headers=headers)

    assert response.status == 201
    body = response.json()
    pushed_at = body['data']['pushedAt']
    assert body == {'success': True, 'message': 'Снапшот сохранён', 'data': {'pushedAt': pushed_at}}

    response = await service_client.get(PATH, headers=headers)
    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'bundle': BUNDLE, 'pushedAt': pushed_at}}

    time_format = """to_char({} AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.MS"Z"')"""
    assert select(
        f'SELECT id, {time_format.format("generated_at")} AS generated_at, '
        f'{time_format.format("pushed_at")} AS pushed_at FROM llm_stats_snapshots'
    ) == [{'id': 'latest', 'generated_at': '2026-12-20T10:00:00.000Z', 'pushed_at': pushed_at}]
    assert await wait_for(lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs')) == [{
        'action': 'llm_stats.snapshot_pushed',
        'actor_id': 'admin-1',
        'target_type': 'llm_stats',
        'target_id': None,
        'metadata': {'pushedAt': pushed_at},
    }]


async def test_new_snapshot_replaces_old(service_client, auth, select):
    headers = auth('admin')
    await service_client.post(PATH, json=BUNDLE, headers=headers)

    response = await service_client.post(PATH, json={**BUNDLE, 'kpis': {'totalTokens': 1}}, headers=headers)

    assert response.status == 201
    assert select("SELECT bundle->'kpis' AS kpis FROM llm_stats_snapshots") == [{'kpis': {'totalTokens': 1}}]


@pytest.mark.parametrize('body', [
    {},
    [],
    {'not': 'a bundle'},
    {'kpis': {}},
    {'meta': BUNDLE['meta']},
    {'kpis': {}, 'meta': None},
    {'kpis': {}, 'meta': 'text'},
    {'kpis': {}, 'meta': {}},
    {'kpis': {}, 'meta': {'generatedAt': 5}},
])
async def test_refuses_other_json(service_client, auth, select, body):
    response = await service_client.post(PATH, json=body, headers=auth('admin'))

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'Invalid stats bundle'}
    assert select('SELECT id FROM llm_stats_snapshots') == []


@pytest.mark.go_only('the previous backend answers 500')
async def test_refuses_wrong_date(service_client, auth):
    response = await service_client.post(
        PATH, json={'kpis': {}, 'meta': {'generatedAt': 'yesterday'}}, headers=auth('admin')
    )

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'Invalid stats bundle'}


@pytest.mark.parametrize('size, status', [(1024 * 1024, 201), (1024 * 1024 + 1, 413)])
async def test_size_limit(service_client, auth, size, status):
    empty = json.dumps({**BUNDLE, 'filler': ''})
    data = json.dumps({**BUNDLE, 'filler': 'x' * (size - len(empty))})
    assert len(data) == size

    response = await service_client.post(
        PATH, data=data, headers={**auth('admin'), 'Content-Type': 'application/json'}
    )

    assert response.status == status


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_admin_only(service_client, auth, select, role, status):
    headers = auth(role) if role else {}

    assert (await service_client.get(PATH, headers=headers)).status == status
    assert (await service_client.post(PATH, json=BUNDLE, headers=headers)).status == status
    assert select('SELECT id FROM llm_stats_snapshots') == []
