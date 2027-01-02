import email
import email.policy
import hashlib
import re
import urllib.parse

import pytest

CONSENT_VERSION = '2026-07-22'
CONSENT = {'personal_data_consent_at': '2026-12-01T10:00:00Z', 'personal_data_consent_version': CONSENT_VERSION}
AGREED = {'personalDataConsent': True, 'personalDataConsentVersion': CONSENT_VERSION}

PASSWORD = 'password123'
# bcrypt with the smallest cost, made by the library of the old backend.
PASSWORD_HASH = '$2b$04$8A07NLY44dY7r1LUDQfW5.cNFhpGp2NAoWUtwoOlSKw/fxOMV4gZS'

# Cookies for the site on another domain need HTTPS. In production it ends at nginx.
HTTPS = {'X-Forwarded-Proto': 'https'}
MONTH = str(30 * 24 * 3600)

# Consent tokens hold an encrypted profile. The old backend made these two with the key of the tests:
# google-1 and yandex-1, both with the address person@example.com.
GOOGLE_CONSENT = (
    'google0000000000000000000000000000000000000.tmpqaXEEKorOs7X0d8MgFSJHYU0ISFT_eKMX4CmT1U_rzb2IwMwuwnNyMwQD2ARLQyFJNmbM'
    'NcDlLyicKJCjRMVn1MmnZLatJ7n4wbNWy_VuGAVnolj5K65uFStT3G1LFOaZ88Y5jbT9VhUejREFrf0CfnCe4sxMHWLJ-keOAyvqss3TX10getNol-oNZ'
    'aRdh8z2JeVoEIKI-CzyFJhbDKciB_TGQuvVaFNcDzSX'
)
YANDEX_CONSENT = (
    'yandex0000000000000000000000000000000000000.Jc5JK8aqOEJwz-_9T5VfTbJDGSXOaWKFP1dKmB2ZGEDokNHDcv738XJF__oUfM0ajc1jSEd-'
    'FiLfCNp93yCXpNbSqRfXpvK67btKM7kAN3r9JMch2ZfMxglbVwqfi4MancQZElMXvAoOmI6P7NrHS_Ev89ZK3ZKynsltxrJ8Nw6z4iiwcP3hwUvzrrrMz'
    'EMDJZq3AznmJGsN9f1DcLrD'
)

SITE = 'http://localhost:3033'
SIGN_IN_PAGE = f'{SITE}/auth/jwt/sign-in?oauthError='
NEUTRAL_RESEND = 'If an unverified account exists for this email, a code has been sent.'
NEUTRAL_RESET = 'If an account exists for that email, a password reset code has been sent.'
SIGNED_UP = 'User created successfully. Please check your email for verification code.'
LOCKED = 'Account locked due to too many failed sign-in attempts. Reset your password to unlock.'
CONSENT_REQUIRED = 'Подтвердите согласие на обработку персональных данных, чтобы продолжить вход.'


def read_cookies(response):
    """Set-Cookie headers as {name: (value, attributes)}."""
    result = {}
    for line in response.headers.getall('Set-Cookie', []):
        pair, *attributes = [part.strip() for part in line.split(';')]
        name, _, value = pair.partition('=')
        parts = (attribute.partition('=') for attribute in attributes)
        result[name] = (value, {key.lower(): text for key, _, text in parts})
    return result


def session_headers(cookies, **changes):
    """Headers that a browser with this session and our page send."""
    values = {name: value for name, (value, _) in cookies.items()} | changes
    headers = {'Cookie': '; '.join(f'{name}={value}' for name, value in values.items()), **HTTPS}
    return headers | {'X-CSRF-Token': values['csrf_token']}


def assert_cleared(response):
    cookies = read_cookies(response)
    assert {name: (value, attributes['max-age']) for name, (value, attributes) in cookies.items()} == {
        'access_token': ('', '0'),
        'refresh_token': ('', '0'),
        'csrf_token': ('', '0'),
    }
    assert cookies['refresh_token'][1]['path'] == '/api/auth'


def sha256(text):
    return hashlib.sha256(text.encode()).hexdigest()


@pytest.fixture
def person(create_user):
    """Adds an account with a password that may sign in."""

    def create(**columns):
        return create_user(
            'person-1',
            email=columns.pop('email', 'person@example.com'),
            **{'name': 'Person', 'password_hash': PASSWORD_HASH, **CONSENT, **columns},
        )

    return create


@pytest.fixture
def get_person(select):
    def get():
        return select('SELECT * FROM users')[0]

    return get


@pytest.fixture
def sign_in(service_client):
    async def run(password=PASSWORD, address='person@example.com', **fields):
        return await service_client.post(
            '/api/auth/sign-in',
            json={'email': address, 'password': password, **fields},
            headers={**HTTPS, 'User-Agent': 'browser'},
        )

    return run


@pytest.fixture
def audit(select, wait_for):
    async def get(action):
        return await wait_for(lambda: select(
            'SELECT actor_id, actor_role, target_type, target_id, metadata FROM audit_logs WHERE action = %s', action
        ))

    return get


# --- sign-in ---


async def test_sign_in(sign_in, person, select, audit):
    person(avatar_url='https://example.com/a.png', failed_login_attempts=2)

    response = await sign_in(address=' Person@Example.com\xa0')

    assert response.status == 200
    body = response.json()
    user = body['user']
    assert re.fullmatch(r'\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z', user.pop('createdAt'))
    assert re.fullmatch(r'\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z', user.pop('updatedAt'))
    assert body == {
        'accessToken': body['accessToken'],
        'user': {
            '_id': 'person-1',
            'id': 'person-1',
            'name': 'Person',
            'email': 'person@example.com',
            'googleId': None,
            'yandexId': None,
            'avatarURL': 'https://example.com/a.png',
            'isEmailVerified': True,
            'role': 'user',
        },
    }
    cookies = read_cookies(response)
    assert {name: attributes for name, (_, attributes) in cookies.items()} == {
        'access_token': {'path': '/', 'samesite': 'None', 'httponly': '', 'secure': '', 'max-age': '900'},
        'refresh_token': {'path': '/api/auth', 'samesite': 'None', 'httponly': '', 'secure': '', 'max-age': MONTH},
        'csrf_token': {'path': '/', 'samesite': 'None', 'secure': '', 'max-age': MONTH},
    }
    assert cookies['access_token'][0] == body['accessToken']
    assert select(
        "SELECT user_id, token_hash, revoked_at, user_agent, expires_at > NOW() + INTERVAL '29 days' AS month "
        'FROM refresh_tokens'
    ) == [{
        'user_id': 'person-1',
        'token_hash': sha256(cookies['refresh_token'][0]),
        'revoked_at': None,
        'user_agent': 'browser',
        'month': True,
    }]
    assert select('SELECT failed_login_attempts FROM users') == [{'failed_login_attempts': 0}]
    assert await audit('auth.login.succeeded') == [{
        'actor_id': 'person-1',
        'actor_role': 'user',
        'target_type': 'user',
        'target_id': 'person-1',
        'metadata': {'method': 'password'},
    }]


@pytest.mark.go_only('the old backend runs as production, where every cookie is secure')
async def test_sign_in_cookies_without_https(service_client, person):
    person()

    response = await service_client.post(
        '/api/auth/sign-in', json={'email': 'person@example.com', 'password': PASSWORD}
    )

    for _, attributes in read_cookies(response).values():
        assert attributes['samesite'] == 'Lax'
        assert 'secure' not in attributes


@pytest.mark.parametrize('columns, password', [
    ({}, 'wrong'),
    ({'password_hash': None}, PASSWORD),
    ({'email': 'another@example.com'}, PASSWORD),
])
async def test_sign_in_wrong_credentials(sign_in, person, select, audit, columns, password):
    person(**columns)

    response = await sign_in(password)

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'Wrong email or password'}
    assert not read_cookies(response)
    assert select('SELECT id FROM refresh_tokens') == []
    assert await audit('auth.login.failed') == [{
        'actor_id': None,
        'actor_role': None,
        'target_type': 'user',
        'target_id': None,
        'metadata': {'method': 'password', 'reason': 'invalid'},
    }]


async def test_sign_in_locks_after_five_failures(sign_in, person, get_person, audit):
    person(failed_login_attempts=3)

    assert (await sign_in('wrong')).status == 400
    assert get_person()['is_locked'] is False
    assert (await sign_in('wrong')).status == 400
    assert get_person()['is_locked'] is True

    response = await sign_in()
    assert response.status == 403
    assert response.json() == {'success': False, 'message': LOCKED}
    assert [log['metadata'] for log in await audit('auth.account.locked')] == [
        {'method': 'password', 'reason': 'account_locked'}
    ]


async def test_sign_in_needs_confirmed_email(sign_in, person):
    person(is_email_verified=False)

    response = await sign_in()

    assert response.status == 403
    assert response.json() == {
        'success': False,
        'message': 'Please verify your email before signing in',
        'requiresVerification': True,
    }


@pytest.mark.parametrize('columns', [
    {'personal_data_consent_at': None, 'personal_data_consent_version': None},
    {'personal_data_consent_version': '2020-01-01'},
])
async def test_sign_in_asks_for_consent(sign_in, person, get_person, audit, columns):
    person(**columns)

    refused = await sign_in()

    assert refused.status == 428
    assert refused.json() == {'success': False, 'message': CONSENT_REQUIRED, 'requiresPersonalDataConsent': True}
    assert not read_cookies(refused)
    assert [log['metadata'] for log in await audit('auth.consent.required')] == [
        {'method': 'password', 'reason': 'consent_required'}
    ]

    assert (await sign_in(**AGREED)).status == 200
    assert get_person()['personal_data_consent_version'] == CONSENT_VERSION
    assert get_person()['personal_data_consent_at'] is not None


@pytest.mark.parametrize('body, message', [
    ({}, None),
    ({'email': 'person@example.com'}, None),
    ({'email': 'person@example.com', 'password': ''}, None),
    ({'email': 'person', 'password': 'x'}, 'email: Invalid email address'),
    ({'email': 'person@example.com', 'password': 'x', 'personalDataConsent': False}, None),
    ({'email': 'person@example.com', 'password': 'x', **AGREED, 'personalDataConsentVersion': '2020-01-01'}, None),
    (
        {'email': 'person@example.com', 'password': 'x', 'personalDataConsent': True},
        'Consent and its version must be provided together',
    ),
    (
        {'email': 'person@example.com', 'password': 'x', 'personalDataConsentVersion': CONSENT_VERSION},
        'Consent and its version must be provided together',
    ),
])
async def test_sign_in_wrong_body(service_client, body, message):
    response = await service_client.post('/api/auth/sign-in', json=body)

    assert response.status == 400
    assert response.json()['success'] is False
    assert message is None or response.json()['message'] == message


# --- me ---


async def test_me(service_client, sign_in, person):
    person()
    signed_in = await sign_in()
    cookie = {'Cookie': f"access_token={signed_in.json()['accessToken']}"}

    by_cookie = await service_client.get('/api/auth/me', headers=cookie)
    by_header = await service_client.get(
        '/api/auth/me', headers={'Authorization': f"Bearer {signed_in.json()['accessToken']}"}
    )

    assert by_cookie.status == by_header.status == 200
    assert list(by_cookie.json()) == ['user']
    assert by_cookie.json() == by_header.json()
    assert by_cookie.json()['user']['_id'] == 'person-1'
    assert set(by_cookie.json()['user']) == set(signed_in.json()['user'])


async def test_me_refuses(service_client, auth):
    anonymous = await service_client.get('/api/auth/me')
    assert (anonymous.status, anonymous.json()['message']) == (401, 'Unauthorized')

    broken = await service_client.get('/api/auth/me', headers={'Authorization': 'Bearer broken'})
    assert (broken.status, broken.json()['message']) == (401, 'Invalid or expired token')

    deleted = await service_client.get('/api/auth/me', headers=auth(user_id='deleted', create=False))
    assert (deleted.status, deleted.json()['message']) == (401, 'Invalid authorization token')


# --- refresh and sign-out ---


async def test_refresh(service_client, sign_in, person, select):
    person()
    first = read_cookies(await sign_in())

    response = await service_client.post('/api/auth/refresh', headers=session_headers(first))

    assert response.status == 200
    assert response.json()['success'] is True
    assert response.json()['user']['id'] == 'person-1'
    assert set(response.json()) == {'success', 'user'}
    second = read_cookies(response)
    assert {name: attributes for name, (_, attributes) in second.items()} == {
        name: attributes for name, (_, attributes) in first.items()
    }
    assert second['refresh_token'][0] != first['refresh_token'][0]
    assert second['csrf_token'][0] != first['csrf_token'][0]
    rows = select('SELECT token_hash, family_id, revoked_at IS NULL AS live FROM refresh_tokens')
    assert {row['token_hash']: row['live'] for row in rows} == {
        sha256(first['refresh_token'][0]): False,
        sha256(second['refresh_token'][0]): True,
    }
    assert len({row['family_id'] for row in rows}) == 1


async def test_refresh_second_use_closes_session(service_client, sign_in, person, select):
    person()
    first = read_cookies(await sign_in())
    second = read_cookies(await service_client.post('/api/auth/refresh', headers=session_headers(first)))

    stolen = await service_client.post('/api/auth/refresh', headers=session_headers(first))

    assert stolen.status == 401
    assert stolen.json() == {'success': False, 'message': 'Unauthorized'}
    assert_cleared(stolen)
    assert select('SELECT id FROM refresh_tokens WHERE revoked_at IS NULL') == []
    assert (await service_client.post('/api/auth/refresh', headers=session_headers(second))).status == 401


@pytest.mark.parametrize('change, status, body', [
    ("UPDATE refresh_tokens SET expires_at = NOW() - INTERVAL '1 second'", 401, {'message': 'Unauthorized'}),
    ('DELETE FROM users', 401, {'message': 'Unauthorized'}),
    ('UPDATE users SET is_locked = TRUE', 403, {'message': LOCKED}),
    (
        "UPDATE users SET personal_data_consent_version = '2020-01-01'",
        428,
        {'message': CONSENT_REQUIRED, 'requiresPersonalDataConsent': True},
    ),
])
async def test_refresh_refuses(service_client, sign_in, person, pgsql, select, change, status, body):
    person()
    cookies = read_cookies(await sign_in())
    pgsql['blog_app'].cursor().execute(change)

    response = await service_client.post('/api/auth/refresh', headers=session_headers(cookies))

    assert response.status == status
    assert response.json() == {'success': False, **body}
    assert_cleared(response)
    assert select('SELECT id FROM refresh_tokens WHERE revoked_at IS NULL') == []


@pytest.mark.parametrize('headers, status, message', [
    ({}, 403, 'CSRF validation failed'),
    ({'Cookie': 'csrf_token=one; refresh_token=any'}, 403, 'CSRF validation failed'),
    ({'Cookie': 'csrf_token=one; refresh_token=any', 'X-CSRF-Token': 'two'}, 403, 'CSRF validation failed'),
    ({'Cookie': 'csrf_token=one', 'X-CSRF-Token': 'one'}, 401, 'No refresh token'),
    ({'Cookie': 'csrf_token=one; refresh_token=forged', 'X-CSRF-Token': 'one'}, 401, 'Unauthorized'),
])
async def test_refresh_wrong_cookies(service_client, headers, status, message):
    response = await service_client.post('/api/auth/refresh', headers=headers)

    assert response.status == status
    assert response.json() == {'success': False, 'message': message}
    if status == 401:
        assert_cleared(response)


async def test_sign_out(service_client, sign_in, person, select):
    person()
    here = read_cookies(await sign_in())
    other = read_cookies(await sign_in())

    response = await service_client.post('/api/auth/sign-out', headers=session_headers(here))

    assert response.status == 200
    assert response.json() == {'success': True}
    assert_cleared(response)
    assert select('SELECT token_hash FROM refresh_tokens WHERE revoked_at IS NULL') == [
        {'token_hash': sha256(other['refresh_token'][0])}
    ]


async def test_sign_out_without_session(service_client):
    refused = await service_client.post('/api/auth/sign-out')
    assert (refused.status, refused.json()['message']) == (403, 'CSRF validation failed')

    response = await service_client.post(
        '/api/auth/sign-out', headers={'Cookie': 'csrf_token=one', 'X-CSRF-Token': 'one'}
    )
    assert response.status == 200
    assert_cleared(response)


async def test_sign_out_all(service_client, sign_in, person, select):
    person()
    cookies = read_cookies(await sign_in())
    await sign_in()

    refused = await service_client.post('/api/auth/sign-out-all', headers=session_headers(cookies) | {'X-CSRF-Token': ''})
    assert (refused.status, refused.json()['message']) == (403, 'CSRF validation failed')

    response = await service_client.post('/api/auth/sign-out-all', headers=session_headers(cookies))

    assert response.status == 200
    assert response.json() == {'success': True}
    assert_cleared(response)
    assert select('SELECT id FROM refresh_tokens WHERE revoked_at IS NULL') == []
    assert (await service_client.post('/api/auth/sign-out-all')).status == 401


# --- sign-up and codes ---

NEW_PERSON = {
    'email': ' New@Example.com ',
    'password': PASSWORD,
    'firstName': ' Анна ',
    'lastName': 'Иванова',
    **AGREED,
}


def read_letter(letter):
    message = email.message_from_bytes(letter['raw'], policy=email.policy.default)
    return message, message.get_body(('html',)).get_content()


@pytest.fixture
def letter_to(letters, wait_for):
    """Waits for the only letter to an address. A late letter of the previous test has another one."""

    async def find(address):
        [letter] = await wait_for(lambda: [letter for letter in letters if letter['to'] == [address]])
        return read_letter(letter)

    return find


@pytest.mark.go_only('the old backend sends letters only through smtp.gmail.com')
async def test_sign_up(service_client, sign_in, letter_to, get_person, audit):
    response = await service_client.post('/api/auth/sign-up', json=NEW_PERSON)

    assert response.status == 201
    row = get_person()
    assert response.json() == {
        'message': SIGNED_UP,
        'user': {'id': row['id'], 'email': 'new@example.com', 'name': 'Анна Иванова', 'isEmailVerified': False},
    }
    assert (row['role'], row['is_email_verified']) == ('user', False)
    assert row['personal_data_consent_version'] == CONSENT_VERSION
    code = row['email_verification_code']
    assert re.fullmatch(r'[1-9]\d{5}', code)

    message, html = await letter_to('new@example.com')
    assert message['Subject'] == 'Email Verification'
    assert message['From'] == 'Blog App Support <robot@example.com>'
    assert code in html
    assert f'{SITE}/auth/verify?email=new%40example.com&amp;code={code}' in html

    assert await audit('auth.signup') == [{
        'actor_id': row['id'],
        'actor_role': 'user',
        'target_type': 'user',
        'target_id': row['id'],
        'metadata': {'method': 'password', 'personalDataConsentVersion': CONSENT_VERSION},
    }]

    verified = await service_client.post('/api/auth/verify', json={'email': 'new@example.com', 'code': code})
    assert verified.status == 200
    assert (await sign_in(address='new@example.com')).status == 200


async def test_sign_up_taken_address(service_client, person, select):
    person(email='New@Example.com')

    response = await service_client.post('/api/auth/sign-up', json=NEW_PERSON)

    assert response.status == 201
    assert response.json() == {'message': SIGNED_UP}
    assert select('SELECT id, name FROM users') == [{'id': 'person-1', 'name': 'Person'}]


@pytest.mark.parametrize('change', [
    {'email': 'new'},
    {'email': 'new..person@example.com'},
    {'password': '12345'},
    {'firstName': ' \xa0'},
    {'lastName': ''},
    {'personalDataConsent': False},
    {'personalDataConsentVersion': '2020-01-01'},
    {'personalDataConsent': None},
])
async def test_sign_up_wrong_body(service_client, select, change):
    response = await service_client.post('/api/auth/sign-up', json=NEW_PERSON | change)

    assert response.status == 400
    assert response.json()['success'] is False
    assert response.json()['message'].startswith(f'{next(iter(change))}: ')
    assert select('SELECT id FROM users') == []


@pytest.fixture
async def personal_data_off(service_client, auth):
    """Switches the flag back through the API too: the old backend keeps it in memory."""
    headers = auth('admin')

    async def switch(enabled):
        await service_client.post('/api/admin/settings/pd-collection', json={'enabled': enabled}, headers=headers)

    await switch(False)
    yield
    await switch(True)


@pytest.mark.parametrize('method, path', [
    ('POST', '/api/auth/sign-up'),
    ('GET', '/api/auth/google'),
    ('GET', '/api/auth/google/callback'),
    ('GET', '/api/auth/yandex'),
    ('GET', '/api/auth/yandex/callback'),
    ('POST', '/api/auth/oauth/consent'),
])
async def test_closed_while_personal_data_is_off(service_client, personal_data_off, method, path):
    response = await service_client.request(method, path, allow_redirects=False)

    assert response.status == 404
    assert response.json() == {'success': False, 'message': 'Not found'}


UNVERIFIED = {
    'is_email_verified': False,
    'email_verification_code': '123456',
    'email_verification_expires': '2100-01-01T00:00:00Z',
}


@pytest.mark.parametrize('code', ['123456', ' 123456 ', 123456])
async def test_verify(service_client, person, get_person, audit, code):
    person(**UNVERIFIED)

    response = await service_client.post('/api/auth/verify', json={'email': 'Person@Example.com', 'code': code})

    assert response.status == 200
    assert response.json() == {'success': True, 'message': 'Email successfully verified'}
    row = get_person()
    assert row['is_email_verified'] is True
    assert (row['email_verification_code'], row['email_verification_expires']) == (None, None)
    assert [log['actor_id'] for log in await audit('auth.email_verified')] == ['person-1']


@pytest.mark.parametrize('columns, body, message', [
    ({}, {'code': '654321'}, 'Invalid verification code'),
    ({'email_verification_code': None}, {}, 'Invalid verification code'),
    ({'email_verification_expires': '2020-01-01T00:00:00Z'}, {}, 'Verification code has expired'),
    ({'is_email_verified': True}, {}, 'Email is already verified'),
    ({}, {'email': 'nobody@example.com'}, 'User not found with this email'),
    ({}, {'code': ''}, None),
    ({}, {'code': ' '}, None),
    ({}, {'code': None}, None),
    ({}, {'email': 'person'}, 'email: Invalid email address'),
])
async def test_verify_refuses(service_client, person, get_person, columns, body, message):
    person(**UNVERIFIED | columns)
    before = get_person()

    response = await service_client.post(
        '/api/auth/verify', json={'email': 'person@example.com', 'code': '123456', **body}
    )

    assert response.status == 400
    assert message is None or response.json()['message'] == message
    assert get_person() == before


async def test_resend_verification(service_client, person, get_person, select):
    person(**UNVERIFIED | {'email_verification_expires': '2020-01-01T00:00:00Z'})

    response = await service_client.post('/api/auth/resend-verification', json={'email': 'person@example.com'})

    assert response.status == 200
    assert response.json() == {'message': NEUTRAL_RESEND}
    assert re.fullmatch(r'[1-9]\d{5}', get_person()['email_verification_code'])
    assert select(
        "SELECT email_verification_expires BETWEEN NOW() + INTERVAL '23 hours' AND NOW() + INTERVAL '25 hours' AS day "
        'FROM users'
    ) == [{'day': True}]


@pytest.mark.go_only('the old backend sends letters only through smtp.gmail.com')
async def test_resend_verification_letter(service_client, person, get_person, letter_to):
    person(email='letter@example.com', **UNVERIFIED)

    await service_client.post('/api/auth/resend-verification', json={'email': 'letter@example.com'})

    _, html = await letter_to('letter@example.com')
    assert get_person()['email_verification_code'] in html


@pytest.mark.parametrize('path, address, message', [
    ('resend-verification', 'nobody@example.com', NEUTRAL_RESEND),
    ('resend-verification', 'person@example.com', NEUTRAL_RESEND),
    ('reset-password', 'nobody@example.com', NEUTRAL_RESET),
])
async def test_codes_do_not_tell_about_accounts(service_client, person, get_person, path, address, message):
    person()
    before = get_person()

    response = await service_client.post(f'/api/auth/{path}', json={'email': address})

    assert response.status == 200
    assert response.json() == {'message': message}
    assert get_person() == before


@pytest.mark.parametrize('path', ['resend-verification', 'reset-password'])
@pytest.mark.parametrize('body', [{}, {'email': 'person'}])
async def test_codes_wrong_body(service_client, path, body):
    response = await service_client.post(f'/api/auth/{path}', json=body)

    assert response.status == 400
    assert response.json()['success'] is False


async def test_reset_password(service_client, person, get_person, select):
    person()

    response = await service_client.post('/api/auth/reset-password', json={'email': 'Person@example.com'})

    assert response.status == 200
    assert response.json() == {'message': NEUTRAL_RESET}
    assert re.fullmatch(r'[1-9]\d{5}', get_person()['password_reset_code'])
    assert select(
        "SELECT password_reset_expires BETWEEN NOW() + INTERVAL '59 minutes' AND NOW() + INTERVAL '61 minutes' AS hour "
        'FROM users'
    ) == [{'hour': True}]


@pytest.mark.go_only('the old backend sends this letter to an address that a test cannot set')
async def test_reset_password_letter(service_client, person, get_person, letter_to):
    person(email='per+son@example.com')

    await service_client.post('/api/auth/reset-password', json={'email': 'per+son@example.com'})

    message, html = await letter_to('per+son@example.com')
    assert message['Subject'] == 'Password Reset Code'
    assert message['From'] == 'robot@example.com'
    code = get_person()['password_reset_code']
    link = f'{SITE}/auth/update-password?email=per%2Bson%40example.com&code={code}'
    assert code in html
    assert f'href="{link.replace("&", "&amp;")}"' in html
    assert link in message.get_body(('plain',)).get_content()


RESET = {'password_reset_code': '123456', 'password_reset_expires': '2100-01-01T00:00:00Z'}


async def test_update_password(service_client, sign_in, person, get_person, audit):
    person(is_locked=True, failed_login_attempts=5, **RESET)

    response = await service_client.post(
        '/api/auth/update-password', json={'email': 'PERSON@example.com', 'code': '123456', 'password': 'new-password'}
    )

    assert response.status == 200
    assert response.json() == {'message': 'Password has been updated successfully'}
    row = get_person()
    assert (row['password_reset_code'], row['password_reset_expires']) == (None, None)
    assert (row['is_locked'], row['failed_login_attempts']) == (False, 0)
    assert [log['actor_id'] for log in await audit('auth.password_reset')] == ['person-1']
    assert (await sign_in()).status == 400
    assert (await sign_in('new-password')).status == 200


@pytest.mark.parametrize('columns, body, message', [
    ({}, {'code': '654321'}, 'Invalid or expired reset code'),
    ({'password_reset_code': None}, {}, 'Invalid or expired reset code'),
    ({'password_reset_expires': '2020-01-01T00:00:00Z'}, {}, 'Invalid or expired reset code'),
    ({}, {'email': 'nobody@example.com'}, 'Invalid or expired reset code'),
    ({}, {'password': '12345'}, None),
    ({}, {'code': ''}, None),
])
async def test_update_password_refuses(service_client, person, get_person, columns, body, message):
    person(**RESET | columns)
    before = get_person()

    response = await service_client.post(
        '/api/auth/update-password',
        json={'email': 'person@example.com', 'code': '123456', 'password': 'new-password', **body},
    )

    assert response.status == 400
    assert message is None or response.json()['message'] == message
    assert get_person() == before


@pytest.mark.parametrize('path, limit', [
    ('sign-up', 3),
    ('verify', 10),
    ('resend-verification', 3),
    ('reset-password', 5),
    ('update-password', 10),
    ('sign-in', 5),
    ('refresh', 20),
    ('oauth/consent', 5),
])
async def test_rate_limits(service_client, path, limit):
    # Only the Go service reads this header. The old backend always has the limits on.
    headers = {'X-Test-Rate-Limit': 'on'}

    for _ in range(limit):
        assert (await service_client.post(f'/api/auth/{path}', json={}, headers=headers)).status in (400, 403)

    response = await service_client.post(f'/api/auth/{path}', json={}, headers=headers)

    assert response.status == 429
    assert response.json() == {'success': False, 'message': 'Too many requests, please try again later.'}
    assert 0 < int(response.headers['Retry-After']) <= 60


@pytest.mark.parametrize('method, path', [
    ('GET', 'sign-up'), ('GET', 'sign-in'), ('GET', 'verify'), ('GET', 'resend-verification'), ('GET', 'reset-password'),
    ('GET', 'update-password'), ('GET', 'refresh'), ('GET', 'sign-out'), ('GET', 'sign-out-all'), ('GET', 'oauth/consent'),
    ('POST', 'google'), ('POST', 'google/callback'), ('POST', 'yandex'), ('POST', 'yandex/callback'),
])
async def test_wrong_method(service_client, method, path):
    response = await service_client.request(method, f'/api/auth/{path}')

    assert response.status == 405
    assert response.json()['message'] == 'Method not allowed'


# --- Google and Yandex ---

STATE = 'state-from-the-start-route'


@pytest.mark.parametrize('provider, status, expected', [
    ('google', 302, {'client_id': 'google-client', 'scope': 'profile email'}),
    ('yandex', 307, {'client_id': 'yandex-client'}),
])
async def test_oauth_start(service_client, service_env, provider, status, expected):
    response = await service_client.get(f'/api/auth/{provider}', headers=HTTPS, allow_redirects=False)

    assert response.status == status
    [(name, (state, attributes))] = read_cookies(response).items()
    assert name == f'oauth_state_{provider}'
    assert re.fullmatch(r'[\w-]{43}', state)
    assert attributes == {
        'path': f'/api/auth/{provider}/callback', 'samesite': 'Lax', 'httponly': '', 'secure': '', 'max-age': '600',
    }
    query = urllib.parse.urlsplit(response.headers['Location']).query
    assert dict(urllib.parse.parse_qsl(query)) == {
        'response_type': 'code',
        'redirect_uri': f"{service_env['BACKEND_URL']}/api/auth/{provider}/callback",
        'state': state,
        **expected,
    }


@pytest.fixture
def callback(service_client):
    """The provider sends the browser back."""

    async def run(provider, cookie=STATE, **params):
        headers = {**HTTPS, 'User-Agent': 'browser'}
        if cookie:
            headers['Cookie'] = f'oauth_state_{provider}={cookie}'
        return await service_client.get(
            f'/api/auth/{provider}/callback', params=params, headers=headers, allow_redirects=False
        )

    return run


@pytest.mark.parametrize('provider', ['google', 'yandex'])
@pytest.mark.parametrize('cookie, params', [
    (STATE, {'code': 'code', 'state': 'short'}),
    (STATE, {'code': 'code', 'state': STATE[:-1] + 'X'}),
    (STATE, {'code': 'code'}),
    (None, {'code': 'code', 'state': STATE}),
    (None, {'code': 'code', 'state': ''}),
])
async def test_oauth_wrong_state(callback, select, provider, cookie, params):
    response = await callback(provider, cookie, **params)

    assert response.status == 307
    assert response.headers['Location'] == f'{SIGN_IN_PAGE}{provider}_state'
    assert read_cookies(response) == {f'oauth_state_{provider}': ('', {
        'path': f'/api/auth/{provider}/callback', 'samesite': 'Lax', 'httponly': '', 'secure': '', 'max-age': '0',
    })}
    assert select('SELECT id FROM refresh_tokens') == []


@pytest.mark.parametrize('provider, params, reason', [
    ('google', {'error': 'access_denied', 'state': STATE}, 'google_failed'),
    ('google', {'error': 'server_error', 'state': STATE}, 'google_failed'),
    ('yandex', {'error': 'access_denied', 'state': STATE}, 'yandex_denied'),
    ('yandex', {'state': STATE}, 'yandex_no_code'),
    ('yandex', {}, 'yandex_no_code'),
])
async def test_oauth_refused_by_person(callback, provider, params, reason):
    response = await callback(provider, **params)

    assert response.status == 307
    assert response.headers['Location'] == SIGN_IN_PAGE + reason
    assert 'access_token' not in read_cookies(response)


@pytest.mark.go_only('the old backend sends the browser back to Google in this case')
async def test_google_without_code(callback):
    response = await callback('google', state=STATE)

    assert response.headers['Location'] == f'{SIGN_IN_PAGE}google_failed'


PROFILES = {
    'google': {
        'sub': 'google-1',
        'name': 'Имя из Google',
        'email': 'Person@Example.com',
        'email_verified': True,
        'picture': 'https://example.com/a.png',
    },
    'yandex': {
        'id': 'yandex-1',
        'real_name': 'Имя из Яндекса',
        'default_email': 'Person@Example.com',
        'default_avatar_id': '42',
    },
}
AVATARS = {'google': 'https://example.com/a.png', 'yandex': 'https://avatars.yandex.net/get-yapic/42/islands-200'}
REMOTE = pytest.mark.go_only('the old backend has the addresses of the providers in its code')


@pytest.fixture
def remote(mockserver):
    """Answers of the providers. A test may replace them."""

    class Remote:
        token = {'access_token': 'remote-token'}
        token_status = 200
        profile = None
        profile_status = 200
        requests = []

    state = Remote()
    state.requests = []

    def connect(provider):
        state.profile = PROFILES[provider]

        @mockserver.handler(f'/{provider}/token')
        def _token(request):
            state.requests.append((request.method, dict(request.form)))
            return mockserver.make_response(json=state.token, status=state.token_status)

        @mockserver.handler(f'/{provider}/profile')
        def _profile(request):
            state.requests.append((request.headers['Authorization'], dict(request.query)))
            return mockserver.make_response(json=state.profile, status=state.profile_status)

        return state

    return connect


@REMOTE
@pytest.mark.parametrize('provider, prefix, query', [('google', 'Bearer', {}), ('yandex', 'OAuth', {'format': 'json'})])
async def test_oauth_signs_in(callback, service_env, person, get_person, select, remote, provider, prefix, query):
    person()
    state = remote(provider)

    response = await callback(provider, code='the code', state=STATE)

    assert response.status == 307
    assert response.headers['Location'] == f'{SITE}/auth/success'
    cookies = read_cookies(response)
    assert cookies[f'oauth_state_{provider}'][0] == ''
    assert set(cookies) == {f'oauth_state_{provider}', 'access_token', 'refresh_token', 'csrf_token'}
    assert select('SELECT user_id, token_hash, user_agent FROM refresh_tokens') == [{
        'user_id': 'person-1', 'token_hash': sha256(cookies['refresh_token'][0]), 'user_agent': 'browser',
    }]
    row = get_person()
    assert row[f'{provider}_id'] == f'{provider}-1'
    assert (row['name'], row['avatar_url']) == ('Person', AVATARS[provider])
    assert state.requests == [
        ('POST', {
            'grant_type': 'authorization_code',
            'code': 'the code',
            'client_id': f'{provider}-client',
            'client_secret': f'{provider}-secret',
            'redirect_uri': f"{service_env['BACKEND_URL']}/api/auth/{provider}/callback",
        }),
        (f'{prefix} remote-token', query),
    ]


@REMOTE
@pytest.mark.parametrize('provider', ['google', 'yandex'])
@pytest.mark.parametrize('columns', [
    None,
    {'is_email_verified': False},
    {'personal_data_consent_version': '2020-01-01'},
])
async def test_oauth_asks_for_consent(service_client, callback, person, get_person, select, remote, provider, columns):
    if columns:
        person(**columns)
    remote(provider)

    response = await callback(provider, code='code', state=STATE)

    page, _, token = response.headers['Location'].partition('#token=')
    assert page == f'{SITE}/auth/oauth-consent'
    assert 'access_token' not in read_cookies(response)
    assert select(
        "SELECT token_hash, expires_at > NOW() + INTERVAL '9 minutes' AS fresh FROM oauth_consent_challenges"
    ) == [{'token_hash': sha256(urllib.parse.unquote(token)), 'fresh': True}]

    accepted = await service_client.post(
        '/api/auth/oauth/consent', json={'token': urllib.parse.unquote(token), **AGREED}, headers=HTTPS
    )
    assert accepted.status == 200
    assert get_person()[f'{provider}_id'] == f'{provider}-1'


@REMOTE
@pytest.mark.parametrize('provider, reason', [('google', 'google_failed'), ('yandex', 'yandex_unknown')])
async def test_oauth_locked_account(callback, person, get_person, select, remote, provider, reason):
    person(is_locked=True)
    before = get_person()
    remote(provider)

    response = await callback(provider, code='code', state=STATE)

    assert response.status == 307
    assert response.headers['Location'] == SIGN_IN_PAGE + reason
    assert 'access_token' not in read_cookies(response)
    assert get_person() == before
    assert select('SELECT id FROM refresh_tokens') == []


@REMOTE
@pytest.mark.parametrize('provider, changes, reason', [
    ('google', {'token_status': 400}, 'google_failed'),
    ('google', {'token': {}}, 'google_failed'),
    ('google', {'profile_status': 401}, 'google_failed'),
    ('google', {'profile': {'sub': 'google-1'}}, 'google_failed'),
    ('google', {'profile': PROFILES['google'] | {'email_verified': False}}, 'google_failed'),
    ('yandex', {'token_status': 400}, 'yandex_token'),
    ('yandex', {'token': {}}, 'yandex_token'),
    ('yandex', {'token': 'not an object'}, 'yandex_unknown'),
    ('yandex', {'profile_status': 401}, 'yandex_userinfo'),
    ('yandex', {'profile': {'id': 'yandex-1'}}, 'yandex_email'),
])
async def test_oauth_provider_fails(callback, person, get_person, remote, provider, changes, reason):
    person()
    before = get_person()
    state = remote(provider)
    for name, value in changes.items():
        setattr(state, name, value)

    response = await callback(provider, code='code', state=STATE)

    assert response.status == 307
    assert response.headers['Location'] == SIGN_IN_PAGE + reason
    assert 'access_token' not in read_cookies(response)
    assert get_person() == before


# --- consent after Google and Yandex ---


@pytest.fixture
def challenge(pgsql):
    """Saves a consent token as if a callback had created it."""

    def save(token, expires='10 minutes'):
        pgsql['blog_app'].cursor().execute(
            'INSERT INTO oauth_consent_challenges (token_hash, expires_at) VALUES (%s, NOW() + %s::interval)',
            [sha256(token), expires],
        )
        return token

    return save


@pytest.fixture
def accept(service_client):
    async def run(token, **changes):
        return await service_client.post(
            '/api/auth/oauth/consent', json={'token': token, **AGREED, **changes}, headers=HTTPS
        )

    return run


@pytest.mark.parametrize('token, provider, name, avatar', [
    (GOOGLE_CONSENT, 'google', 'Имя из Google', 'https://example.com/a.png'),
    (YANDEX_CONSENT, 'yandex', 'Имя из Яндекса', None),
])
async def test_consent_creates_account(accept, challenge, get_person, select, audit, token, provider, name, avatar):
    response = await accept(challenge(token))

    assert response.status == 200
    assert response.json() == {'success': True}
    row = get_person()
    assert (row['name'], row['email'], row['role']) == (name, 'person@example.com', 'user')
    assert (row[f'{provider}_id'], row['avatar_url']) == (f'{provider}-1', avatar)
    assert (row['is_email_verified'], row['password_hash']) == (True, None)
    assert row['personal_data_consent_version'] == CONSENT_VERSION
    cookies = read_cookies(response)
    assert set(cookies) == {'access_token', 'refresh_token', 'csrf_token'}
    assert select('SELECT user_id, token_hash FROM refresh_tokens') == [
        {'user_id': row['id'], 'token_hash': sha256(cookies['refresh_token'][0])}
    ]
    assert select('SELECT token_hash FROM oauth_consent_challenges') == []
    assert await audit('auth.oauth.consent.completed') == [{
        'actor_id': row['id'],
        'actor_role': 'user',
        'target_type': 'user',
        'target_id': row['id'],
        'metadata': {'personalDataConsentVersion': CONSENT_VERSION},
    }]

    again = await accept(token)
    assert again.status == 410
    assert again.json() == {'success': False, 'message': 'Ссылка согласия недействительна или устарела'}


async def test_consent_keeps_confirmed_account(accept, challenge, person, get_person):
    person(avatar_url='https://example.com/old.png', personal_data_consent_version='2020-01-01')

    assert (await accept(challenge(GOOGLE_CONSENT))).status == 200

    row = get_person()
    assert (row['id'], row['name'], row['avatar_url']) == ('person-1', 'Person', 'https://example.com/old.png')
    assert (row['password_hash'], row['google_id']) == (PASSWORD_HASH, 'google-1')
    assert row['personal_data_consent_version'] == CONSENT_VERSION


async def test_consent_drops_password_of_unconfirmed_account(accept, challenge, person, get_person):
    person(**UNVERIFIED, **RESET)

    assert (await accept(challenge(GOOGLE_CONSENT))).status == 200

    row = get_person()
    assert (row['id'], row['name'], row['is_email_verified']) == ('person-1', 'Имя из Google', True)
    assert [row[name] for name in (
        'password_hash', 'password_reset_code', 'password_reset_expires', 'email_verification_code',
        'email_verification_expires',
    )] == [None] * 5


async def test_consent_finds_account_by_provider(accept, challenge, person, get_person):
    person(email='old@example.com', google_id='google-1', personal_data_consent_version='2020-01-01')

    assert (await accept(challenge(GOOGLE_CONSENT))).status == 200

    row = get_person()
    assert (row['id'], row['email'], row['password_hash']) == ('person-1', 'old@example.com', PASSWORD_HASH)


async def test_consent_conflict(accept, challenge, person, create_user, select):
    person()
    create_user('other', google_id='google-1')

    response = await accept(challenge(GOOGLE_CONSENT))

    assert response.status == 409
    assert response.json() == {'success': False, 'message': 'Этот OAuth-аккаунт уже связан с другим пользователем'}
    assert select('SELECT id FROM refresh_tokens') == []


async def test_consent_locked_account(accept, challenge, person, get_person):
    person(is_locked=True)

    response = await accept(challenge(GOOGLE_CONSENT))

    assert response.status == 403
    assert response.json() == {'success': False, 'message': 'Аккаунт заблокирован'}
    assert get_person()['google_id'] is None


async def test_consent_claimed_by_another_request(accept, challenge, person, pgsql):
    person(is_locked=True)
    token = challenge(GOOGLE_CONSENT)
    assert (await accept(token)).status == 403

    busy = await accept(token)
    assert busy.status == 409
    assert busy.json() == {
        'success': False, 'message': 'Согласие уже обрабатывается, повторите через несколько секунд',
    }

    cursor = pgsql['blog_app'].cursor()
    cursor.execute('UPDATE users SET is_locked = FALSE')
    cursor.execute("UPDATE oauth_consent_challenges SET claim_expires_at = NOW() - INTERVAL '1 second'")
    assert (await accept(token)).status == 200


@pytest.mark.parametrize('token, expires', [
    (GOOGLE_CONSENT, '-1 second'),
    (GOOGLE_CONSENT[:-4] + 'AAAA', '10 minutes'),
    ('x' * 43, '10 minutes'),
])
async def test_consent_token_is_over(accept, challenge, select, token, expires):
    response = await accept(challenge(token, expires))

    assert response.status == 410
    assert response.json() == {'success': False, 'message': 'Ссылка согласия недействительна или устарела'}
    assert select('SELECT id FROM users') == []


@pytest.mark.parametrize('changes', [
    {'token': 'short'},
    {'token': 'x' * 2001},
    {'personalDataConsent': False},
    {'personalDataConsentVersion': '2020-01-01'},
])
async def test_consent_wrong_body(accept, challenge, select, changes):
    challenge(GOOGLE_CONSENT)

    response = await accept(**{'token': GOOGLE_CONSENT, **changes})

    assert response.status == 400
    assert response.json()['success'] is False
    assert select('SELECT id FROM users') == []
