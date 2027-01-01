import pytest


async def test_list(service_client, auth, create_user):
    headers = auth('admin', 'admin-1', name='Admin', created_at='2026-12-02T10:00:00Z')
    create_user(
        'user-1',
        name='Person',
        avatar_url='/a.png',
        is_email_verified=False,
        is_locked=True,
        password_hash='secret',
        created_at='2026-12-01T10:00:00.123456Z',
    )

    response = await service_client.get('/api/admin/users', headers=headers)

    assert response.status == 200
    assert response.json() == {
        'users': [
            {
                'id': 'admin-1',
                'name': 'Admin',
                'email': 'admin-1@example.com',
                'avatarURL': None,
                'role': 'admin',
                'isEmailVerified': True,
                'isLocked': False,
                'createdAt': '2026-12-02T10:00:00.000Z',
            },
            {
                'id': 'user-1',
                'name': 'Person',
                'email': 'user-1@example.com',
                'avatarURL': '/a.png',
                'role': 'user',
                'isEmailVerified': False,
                'isLocked': True,
                'createdAt': '2026-12-01T10:00:00.123Z',
            },
        ]
    }


async def test_delete(service_client, auth, create_user, pgsql, select, wait_for):
    headers = auth('admin', 'admin-1')
    create_user('user-1')
    pgsql['blog_app'].cursor().execute(
        'INSERT INTO refresh_tokens (id, user_id, token_hash, family_id, expires_at) '
        "VALUES ('token-1', 'user-1', 'hash', 'family', '2100-01-01T00:00:00Z')"
    )

    response = await service_client.delete('/api/admin/users/user-1', headers=headers)

    assert response.status == 200
    assert response.json() == {'success': True, 'message': 'User deleted'}
    assert select('SELECT id FROM users') == [{'id': 'admin-1'}]
    assert select('SELECT id FROM refresh_tokens') == []
    assert await wait_for(
        lambda: select('SELECT action, actor_id, target_type, target_id, metadata FROM audit_logs')
    ) == [{
        'action': 'user.deleted',
        'actor_id': 'admin-1',
        'target_type': 'user',
        'target_id': 'user-1',
        'metadata': {'deletedByAdminId': 'admin-1'},
    }]

    again = await service_client.delete('/api/admin/users/user-1', headers=headers)
    assert again.status == 200


async def test_delete_own_account(service_client, auth, select):
    response = await service_client.delete('/api/admin/users/admin-1', headers=auth('admin', 'admin-1'))

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'Cannot delete your own account'}
    assert select('SELECT id FROM users') == [{'id': 'admin-1'}]


@pytest.mark.parametrize('role, status, message', [
    (None, 401, 'Unauthorized'),
    ('user', 403, 'Forbidden: admin only'),
])
@pytest.mark.parametrize('method, path', [('GET', '/api/admin/users'), ('DELETE', '/api/admin/users/victim')])
async def test_admin_only(service_client, auth, create_user, select, method, path, role, status, message):
    create_user('victim')
    headers = auth(role) if role else {}

    response = await service_client.request(method, path, headers=headers)

    assert response.status == status
    assert response.json() == {'success': False, 'message': message}
    assert select("SELECT id FROM users WHERE id = 'victim'") == [{'id': 'victim'}]


@pytest.mark.parametrize('method, path', [('POST', '/api/admin/users'), ('GET', '/api/admin/users/user-1')])
async def test_wrong_method(service_client, auth, method, path):
    response = await service_client.request(method, path, headers=auth('admin'))

    assert response.status == 405
    assert response.json()['message'] == 'Method not allowed'
