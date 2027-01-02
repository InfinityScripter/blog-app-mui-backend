import pytest

# bcrypt of password123 with the smallest cost.
PASSWORD_HASH = '$2b$04$8A07NLY44dY7r1LUDQfW5.cNFhpGp2NAoWUtwoOlSKw/fxOMV4gZS'

REQUESTS = [
    ('PATCH', '/api/user/profile', {'name': 'New name'}),
    ('POST', '/api/user/avatar', {'avatarURL': '/api/file/file-1'}),
    ('DELETE', '/api/user/avatar', None),
    ('POST', '/api/user/change-password', {'currentPassword': 'password123', 'newPassword': 'new-password'}),
]


@pytest.fixture
def audit(select, wait_for):
    async def get():
        return await wait_for(
            lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs')
        )

    return get


def event(action, metadata=None):
    return {
        'action': action,
        'actor_id': 'user-1',
        'target_type': 'user',
        'target_id': 'user-1',
        'metadata': metadata or {},
    }


@pytest.mark.parametrize('method, path, body, message, changed, action, metadata', [
    (
        'PATCH', '/api/user/profile', {'name': '  Новое имя '},
        'Profile updated successfully', {'name': 'Новое имя'}, 'user.profile.updated', {'fields': ['name']},
    ),
    (
        'POST', '/api/user/avatar', {'avatarURL': ' /api/file/file-1 '},
        'Avatar updated successfully', {'avatarURL': '/api/file/file-1'}, 'user.avatar.updated', {},
    ),
    (
        'DELETE', '/api/user/avatar', None,
        'Avatar removed successfully', {'avatarURL': None}, 'user.avatar.removed', {},
    ),
])
async def test_change(
    service_client, auth, select, audit, method, path, body, message, changed, action, metadata
):
    headers = auth(user_id='user-1', name='Old name', avatar_url='/old.png', google_id='google-1')

    response = await service_client.request(method, path, json=body, headers=headers)

    assert response.status == 200
    answer = response.json()
    assert answer['user'].pop('createdAt') < answer['user'].pop('updatedAt')
    expected = {
        '_id': 'user-1',
        'id': 'user-1',
        'name': 'Old name',
        'email': 'user-1@example.com',
        'googleId': 'google-1',
        'yandexId': None,
        'avatarURL': '/old.png',
        'isEmailVerified': True,
        'role': 'user',
        **changed,
    }
    assert answer == {'success': True, 'message': message, 'user': expected}
    assert select('SELECT name, avatar_url FROM users') == [
        {'name': expected['name'], 'avatar_url': expected['avatarURL']}
    ]
    assert await audit() == [event(action, metadata)]


async def test_remove_missing_avatar(service_client, auth):
    response = await service_client.delete('/api/user/avatar', headers=auth())

    assert response.status == 200
    assert response.json()['user']['avatarURL'] is None


async def test_change_password(service_client, auth, select, audit):
    headers = auth(user_id='user-1', password_hash=PASSWORD_HASH)
    change = {'currentPassword': 'password123', 'newPassword': 'new-password'}

    response = await service_client.post('/api/user/change-password', json=change, headers=headers)

    assert response.status == 200
    assert response.json() == {'success': True, 'message': 'Password changed successfully'}
    assert select('SELECT password_hash FROM users') != [{'password_hash': PASSWORD_HASH}]
    assert await audit() == [event('user.password.changed')]

    old = await service_client.post('/api/user/change-password', json=change, headers=headers)
    assert old.status == 400
    assert old.json() == {'success': False, 'message': 'Current password is incorrect'}

    new = {'currentPassword': 'new-password', 'newPassword': 'password123'}
    assert (await service_client.post('/api/user/change-password', json=new, headers=headers)).status == 200


async def test_change_password_without_password(service_client, auth):
    response = await service_client.post(
        '/api/user/change-password',
        json={'currentPassword': 'password123', 'newPassword': 'new-password'},
        headers=auth(google_id='google-1'),
    )

    assert response.status == 400
    assert response.json() == {
        'success': False,
        'message': 'Cannot change password: no password is set for this account',
    }


@pytest.mark.parametrize('method, path, body', [
    ('PATCH', '/api/user/profile', {}),
    ('PATCH', '/api/user/profile', {'name': ' \xa0'}),
    ('PATCH', '/api/user/profile', {'name': 'x' * 101}),
    ('POST', '/api/user/avatar', {}),
    ('POST', '/api/user/avatar', {'avatarURL': ' \xa0'}),
    ('POST', '/api/user/avatar', {'avatarURL': 'x' * 2049}),
    ('POST', '/api/user/change-password', {'currentPassword': '', 'newPassword': 'new-password'}),
    ('POST', '/api/user/change-password', {'currentPassword': 'password123', 'newPassword': '12345'}),
])
async def test_wrong_body(service_client, auth, select, method, path, body):
    headers = auth(password_hash=PASSWORD_HASH)
    before = select('SELECT * FROM users')

    response = await service_client.request(method, path, json=body, headers=headers)

    assert response.status == 400
    assert response.json()['success'] is False
    assert select('SELECT * FROM users') == before


@pytest.mark.parametrize('method, path, body', REQUESTS)
async def test_needs_user(service_client, auth, method, path, body):
    anonymous = await service_client.request(method, path, json=body)
    assert (anonymous.status, anonymous.json()) == (401, {'success': False, 'message': 'Unauthorized'})

    headers = auth(user_id='deleted', create=False)
    deleted = await service_client.request(method, path, json=body, headers=headers)
    assert (deleted.status, deleted.json()) == (401, {'success': False, 'message': 'Пользователь не найден'})


@pytest.mark.parametrize('method, path, body', REQUESTS)
async def test_cookie_needs_csrf(service_client, auth, method, path, body):
    token = auth(password_hash=PASSWORD_HASH)['Authorization'].removeprefix('Bearer ')
    headers = {'Cookie': f'access_token={token}; csrf_token=one'}

    refused = await service_client.request(method, path, json=body, headers=headers)
    assert (refused.status, refused.json()) == (403, {'success': False, 'message': 'CSRF validation failed'})

    allowed = await service_client.request(method, path, json=body, headers=headers | {'X-CSRF-Token': 'one'})
    assert allowed.status == 200


@pytest.mark.parametrize('method, path', [
    ('POST', '/api/user/profile'), ('PUT', '/api/user/avatar'), ('PATCH', '/api/user/change-password'),
])
async def test_wrong_method(service_client, auth, method, path):
    response = await service_client.request(method, path, headers=auth())

    assert response.status == 405
    assert response.json() == {'success': False, 'message': 'Method not allowed'}
