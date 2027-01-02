import pytest


async def test_public_flags(service_client):
    response = await service_client.get('/api/settings/public')

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'pdCollection': True}}


async def test_all_flags_for_bot(service_client, bot_auth):
    response = await service_client.get('/api/admin/settings', headers=bot_auth)

    assert response.status == 200
    assert response.json() == {
        'success': True,
        'data': {
            'flags': {
                'pdCollection': True,
                'dogsBooking': True,
                'autoPublishReleases': False,
                'autoPublishNews': False,
                'autoPublishTimeline': False,
                'autoPublishChannels': False,
            }
        },
    }


@pytest.mark.parametrize('enabled, message', [
    (False, 'Сбор персональных данных выключен'),
    (True, 'Сбор персональных данных включён'),
])
async def test_toggle_pd_collection(service_client, auth, select, wait_for, enabled, message):
    response = await service_client.post(
        '/api/admin/settings/pd-collection', json={'enabled': enabled}, headers=auth('admin', 'admin-1')
    )

    assert response.status == 200
    assert response.json() == {'success': True, 'message': message, 'data': {'pdCollection': enabled}}
    public = await service_client.get('/api/settings/public')
    assert public.json()['data'] == {'pdCollection': enabled}
    assert await wait_for(lambda: select('SELECT action, actor_id, target_id, metadata FROM audit_logs')) == [{
        'action': 'settings.pd_collection_toggled',
        'actor_id': 'admin-1',
        'target_id': 'pdCollection',
        'metadata': {'enabled': enabled},
    }]


async def test_toggle_auto_publish(service_client, auth, select):
    response = await service_client.post(
        '/api/admin/settings/auto-publish',
        json={'key': 'autoPublishNews', 'enabled': True},
        headers=auth('admin'),
    )

    assert response.status == 200
    assert response.json() == {
        'success': True,
        'message': 'Автопубликация включена',
        'data': {'autoPublishNews': True},
    }
    assert select("SELECT value FROM app_settings WHERE key = 'autoPublishNews'") == [{'value': 'true'}]


@pytest.mark.parametrize('path, body', [
    ('pd-collection', {'enabled': 'yes'}),
    ('pd-collection', {}),
    ('auto-publish', {'key': 'pdCollection', 'enabled': True}),
    ('auto-publish', {'key': 'autoPublishNews'}),
])
async def test_toggle_refuses_wrong_body(service_client, auth, path, body):
    response = await service_client.post(f'/api/admin/settings/{path}', json=body, headers=auth('admin'))

    assert response.status == 400
    assert response.json()['success'] is False


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_admin_only(service_client, auth, role, status):
    headers = auth(role) if role else {}

    assert (await service_client.get('/api/admin/settings', headers=headers)).status == status
    response = await service_client.post(
        '/api/admin/settings/pd-collection', json={'enabled': False}, headers=headers
    )
    assert response.status == status
    public = await service_client.get('/api/settings/public')
    assert public.json()['data'] == {'pdCollection': True}
