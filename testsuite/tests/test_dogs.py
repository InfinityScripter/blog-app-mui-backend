import asyncio
import base64
import datetime
import email
import email.header
import email.policy
import json
import re

import pytest
from conftest import BOT_TOKEN, VAPID_PUBLIC_KEY, sign_token

SESSION_SECRET = 'dogs-session-secret'
TELEGRAM = '/telegram/botdogs-bot-token/sendMessage'
ANNA = 'token-of-anna-0123456789'
PETR = 'token-of-petr-0123456789'

CLIENTS = f"""
INSERT INTO dogs_clients (id, name, phone, phone_normalized, email, access_token, telegram_user_id, created_at, updated_at)
VALUES
  ('anna', 'Анна', '+7 900 111-22-33', '+79001112233', 'anna@example.com', '{ANNA}', '501', '2026-12-01T10:00:00Z', '2026-12-02T10:00:00Z'),
  ('petr', 'Пётр', '8 900 222 33 44', '89002223344', NULL, '{PETR}', NULL, '2026-12-01T10:00:00Z', '2026-12-01T10:00:00Z')
"""
SLOTS = """
INSERT INTO dogs_booking_slots (id, starts_at, ends_at, is_active, created_at, updated_at)
VALUES
  ('past', '2020-06-01T09:00:00Z', '2020-06-01T10:00:00Z', TRUE, '2020-01-01T00:00:00Z', '2020-01-01T00:00:00Z'),
  ('free', '2099-06-01T09:00:00Z', '2099-06-01T10:00:00Z', TRUE, '2026-12-01T00:00:00Z', '2026-12-01T00:00:00.123456Z'),
  ('hidden', '2099-06-02T09:00:00Z', '2099-06-02T10:00:00Z', FALSE, '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z'),
  ('busy', '2099-06-03T09:00:00Z', '2099-06-03T10:00:00Z', TRUE, '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z'),
  ('returned', '2099-06-04T09:00:00Z', '2099-06-04T10:00:00Z', TRUE, '2026-12-01T00:00:00Z', '2026-12-01T00:00:00Z')
"""
BOOKINGS = """
INSERT INTO dogs_booking_requests (id, client_id, slot_id, service_id, dog, comment, status, source, created_at, updated_at)
VALUES
  ('active', 'anna', 'busy', 'training', 'Бим', 'Тянет поводок', 'pending', 'site', '2026-12-05T10:00:00Z', '2026-12-05T10:00:00Z'),
  ('old', 'anna', 'returned', 'online', '', '', 'declined', 'telegram', '2026-12-04T10:00:00Z', '2026-12-04T10:00:00Z')
"""
FILLED = [CLIENTS, SLOTS, BOOKINGS]

filled = pytest.mark.pgsql('dogs_teacher', queries=FILLED)

FREE_SLOT = {
    'id': 'free',
    'startsAt': '2099-06-01T09:00:00.000Z',
    'endsAt': '2099-06-01T10:00:00.000Z',
    'isActive': True,
    'createdAt': '2026-12-01T00:00:00.000Z',
    'updatedAt': '2026-12-01T00:00:00.123Z',
}
ACTIVE_BOOKING = {
    'id': 'active',
    'serviceId': 'training',
    'dog': 'Бим',
    'comment': 'Тянет поводок',
    'status': 'pending',
    'source': 'site',
    'createdAt': '2026-12-05T10:00:00.000Z',
    'updatedAt': '2026-12-05T10:00:00.000Z',
    'client': {
        'id': 'anna',
        'name': 'Анна',
        'phone': '+7 900 111-22-33',
        'email': 'anna@example.com',
        'accessToken': ANNA,
    },
    'slot': {'id': 'busy', 'startsAt': '2099-06-03T09:00:00.000Z', 'endsAt': '2099-06-03T10:00:00.000Z'},
}
OLD_BOOKING = {
    **ACTIVE_BOOKING,
    'id': 'old',
    'serviceId': 'online',
    'dog': '',
    'comment': '',
    'status': 'declined',
    'source': 'telegram',
    'createdAt': '2026-12-04T10:00:00.000Z',
    'updatedAt': '2026-12-04T10:00:00.000Z',
    'slot': {'id': 'returned', 'startsAt': '2099-06-04T09:00:00.000Z', 'endsAt': '2099-06-04T10:00:00.000Z'},
}


@pytest.fixture(autouse=True)
def telegram(mockserver):
    """Messages that the bot sent: {'chat_id': ..., 'text': ..., 'reply_markup': ...}."""
    messages = []

    @mockserver.json_handler(TELEGRAM)
    def _send(request):
        messages.append(request.json)
        return {'ok': True}

    return messages


@pytest.fixture
def dogs_auth():
    return {'Authorization': 'Bearer ' + sign_token({'scope': 'dogs-admin'}, SESSION_SECRET)}


@pytest.fixture
def dogs(select):
    """Rows of the booking database."""
    return lambda query, *args: select(query, *args, database='dogs_teacher')


def booking_form(**changes):
    form = {
        'name': 'Анна',
        'phone': '+7 900 111-22-33',
        'serviceId': 'training',
        'slotId': 'free',
        'personalDataConsent': True,
        'personalDataConsentVersion': '2026-08-01',
        **changes,
    }
    return {key: value for key, value in form.items() if value is not None}


def read_letter(letter):
    headers = email.message_from_bytes(letter['raw'])
    body = email.message_from_bytes(letter['raw'], policy=email.policy.default)
    return {
        'from': decode_header(headers['From']),
        'subject': decode_header(headers['Subject']),
        'html': body.get_body(['html']).get_content(),
        'text': body.get_body(['plain']).get_content(),
    }


def decode_header(value):
    return str(email.header.make_header(email.header.decode_header(value))).strip()


# Public settings and slots


async def test_public_settings(service_client):
    response = await service_client.get('/api/dogs/settings/public')

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'dogsBooking': True}}


@filled
async def test_available_slots(service_client):
    response = await service_client.get('/api/dogs/booking/slots')

    assert response.status == 200
    body = response.json()
    # Hidden, past and busy slots are missing. A declined booking returns its slot.
    assert [slot['id'] for slot in body['data']['slots']] == ['free', 'returned']
    assert body == {'success': True, 'data': {'slots': [FREE_SLOT, body['data']['slots'][1]]}}


@filled
@pytest.mark.parametrize('params, ids', [
    ({'from': '2020-01-01T00:00:00Z'}, ['past', 'free', 'returned']),
    ({'from': '2099-06-01T09:00:00Z', 'to': '2099-06-04T09:00:00Z'}, ['free']),
    ({'from': '2099-06-01T15:00:00.5+05:00'}, ['returned']),
    ({'to': '2099-01-01T00:00:00Z'}, []),
])
async def test_available_slots_in_period(service_client, params, ids):
    response = await service_client.get('/api/dogs/booking/slots', params=params)

    assert response.status == 200
    assert [slot['id'] for slot in response.json()['data']['slots']] == ids


@pytest.mark.parametrize('params', [{'from': 'tomorrow'}, {'to': '2099-06-01'}, {'from': ''}])
async def test_available_slots_refuse_wrong_date(service_client, params):
    response = await service_client.get('/api/dogs/booking/slots', params=params)

    assert response.status == 400
    assert response.json()['success'] is False


# Booking


@pytest.mark.pgsql('dogs_teacher', queries=[SLOTS])
async def test_book(service_client, dogs):
    response = await service_client.post('/api/dogs/booking/requests', json=booking_form(
        name='  Анна ',
        phone=' +7 (900) 111-22-33 ',
        email=' Anna@Example.com ',
        dog=' Бим ',
        comment=' Тянет поводок ',
        source='telegram',
    ))

    assert response.status == 201
    body = response.json()
    request = body['data']['request']
    assert body == {'success': True, 'data': {'request': {
        'id': request['id'],
        'serviceId': 'training',
        'dog': 'Бим',
        'comment': 'Тянет поводок',
        'status': 'pending',
        'source': 'telegram',
        'createdAt': request['createdAt'],
        'updatedAt': request['createdAt'],
        'client': {
            'id': request['client']['id'],
            'name': 'Анна',
            'phone': '+7 (900) 111-22-33',
            'email': 'anna@example.com',
            'accessToken': request['client']['accessToken'],
        },
        'slot': {'id': 'free', 'startsAt': '2099-06-01T09:00:00.000Z', 'endsAt': '2099-06-01T10:00:00.000Z'},
    }}}
    assert re.fullmatch(r'[\w-]{43}', request['client']['accessToken'])
    assert dogs('SELECT phone_normalized, email, access_token, telegram_user_id FROM dogs_clients') == [{
        'phone_normalized': '+79001112233',
        'email': 'anna@example.com',
        'access_token': request['client']['accessToken'],
        'telegram_user_id': None,
    }]
    assert dogs(
        'SELECT id, status, personal_data_consent_version, personal_data_consent_at IS NOT NULL AS has_consent '
        'FROM dogs_booking_requests'
    ) == [{
        'id': request['id'],
        'status': 'pending',
        'personal_data_consent_version': '2026-08-01',
        'has_consent': True,
    }]


@pytest.mark.pgsql('dogs_teacher', queries=[SLOTS])
async def test_book_with_required_fields_only(service_client):
    response = await service_client.post('/api/dogs/booking/requests', json=booking_form())

    assert response.status == 201
    request = response.json()['data']['request']
    assert (request['dog'], request['comment'], request['source']) == ('', '', 'site')
    assert request['client']['email'] is None


# The site keeps the token of a client in the browser and sends it with the next booking.
@filled
async def test_booking_with_token_continues_history(service_client, dogs):
    for changes in (
        {'slotId': 'free', 'email': 'new@example.com', 'accessToken': ANNA},
        {'slotId': 'returned', 'name': 'Анна Петровна', 'phone': '+7(900)1112233', 'accessToken': f' {ANNA} '},
    ):
        response = await service_client.post('/api/dogs/booking/requests', json=booking_form(**changes))
        assert response.status == 201

    # A booking without an e-mail keeps the saved one.
    assert response.json()['data']['request']['client'] == {
        'id': 'anna',
        'name': 'Анна Петровна',
        'phone': '+7(900)1112233',
        'email': 'new@example.com',
        'accessToken': ANNA,
    }
    assert dogs('SELECT COUNT(*) AS count FROM dogs_clients') == [{'count': 2}]
    assert dogs("SELECT COUNT(*) AS count FROM dogs_booking_requests WHERE client_id = 'anna'") == [{'count': 4}]


@filled
@pytest.mark.go_only('the field accessToken is new')
@pytest.mark.parametrize('changes', [
    {},
    {'accessToken': ''},
    {'accessToken': 'short'},
    {'accessToken': 'unknown-token-0123456789'},
    # A shared computer: the token is from one person, the phone from another.
    {'accessToken': PETR},
    {'accessToken': ANNA, 'phone': '+7 900 333-44-55'},
], ids=str)
async def test_booking_gets_its_own_client(service_client, dogs, changes):
    others = dogs('SELECT * FROM dogs_clients ORDER BY id')

    response = await service_client.post(
        '/api/dogs/booking/requests', json=booking_form(name='Мария', email='maria@example.com', **changes)
    )

    assert response.status == 201
    request = response.json()['data']['request']
    assert (request['client']['name'], request['client']['email']) == ('Мария', 'maria@example.com')
    assert re.fullmatch(r'[\w-]{43}', request['client']['accessToken'])
    portal = await service_client.get(f'/api/dogs/booking/client/{request["client"]["accessToken"]}')
    assert portal.json()['data']['requests'] == [request]
    assert dogs('SELECT * FROM dogs_clients WHERE id <> %s ORDER BY id', request['client']['id']) == others


@filled
@pytest.mark.parametrize('slot_id, status, message', [
    ('missing', 404, 'Slot not found'),
    ('hidden', 404, 'Slot not found'),
    ('past', 404, 'Slot not found'),
    ('busy', 409, 'Slot is already reserved'),
])
async def test_book_unavailable_slot(service_client, dogs, slot_id, status, message):
    response = await service_client.post('/api/dogs/booking/requests', json=booking_form(slotId=slot_id))

    assert response.status == status
    assert response.json() == {'success': False, 'message': message}
    assert dogs('SELECT COUNT(*) AS count FROM dogs_booking_requests') == [{'count': 2}]


@pytest.mark.pgsql('dogs_teacher', queries=[SLOTS])
async def test_only_one_of_parallel_bookings_wins(service_client, dogs):
    responses = await asyncio.gather(*[
        service_client.post('/api/dogs/booking/requests', json=booking_form(phone=f'+7900111220{number}'))
        for number in range(8)
    ])

    assert sorted(response.status for response in responses) == [201] + [409] * 7
    assert dogs('SELECT COUNT(*) AS count FROM dogs_booking_requests') == [{'count': 1}]


@pytest.mark.pgsql('dogs_teacher', queries=[SLOTS])
@pytest.mark.parametrize('changes', [
    {'name': 'Я'},
    {'name': '  Я  '},
    {'name': 'я' * 121},
    {'phone': '1234'},
    {'phone': 'телефон'},
    {'phone': '1' * 41},
    {'email': 'anna'},
    {'email': 'anna@example'},
    {'email': ''},
    {'dog': 'д' * 161},
    {'comment': 'к' * 1001},
    {'serviceId': ' '},
    {'serviceId': None},
    {'slotId': ''},
    {'source': 'phone'},
    {'personalDataConsent': False},
    {'personalDataConsent': None},
    {'personalDataConsentVersion': '2020-01-01'},
    {'personalDataConsentVersion': None},
], ids=str)
async def test_book_refuses_wrong_form(service_client, dogs, changes):
    response = await service_client.post('/api/dogs/booking/requests', json=booking_form(**changes))

    assert response.status == 400
    assert response.json()['success'] is False
    assert dogs('SELECT id FROM dogs_clients') == []


@pytest.mark.pgsql('dogs_teacher', queries=[SLOTS])
async def test_booking_is_closed_with_flag(service_client, dogs_auth):
    await service_client.patch('/api/dogs/admin/settings', json={'enabled': False}, headers=dogs_auth)
    try:
        response = await service_client.post('/api/dogs/booking/requests', json=booking_form())

        assert response.status == 404
        assert response.json() == {'success': False, 'message': 'Not found'}
        # People who already have a booking still see and change it.
        assert (await service_client.get('/api/dogs/booking/slots')).status == 200
    finally:
        # The previous backend keeps flags in memory between tests.
        await service_client.patch('/api/dogs/admin/settings', json={'enabled': True}, headers=dogs_auth)


@pytest.mark.parametrize('method, path, requests', [
    ('POST', '/api/dogs/booking/requests', 10),
    ('GET', f'/api/dogs/booking/client/{ANNA}', 20),
    ('PATCH', f'/api/dogs/booking/client/{ANNA}/cancel', 10),
    ('POST', '/api/dogs/push/subscribe', 10),
    ('POST', '/api/dogs/push/unsubscribe', 10),
    ('POST', '/api/dogs/admin/login', 5),
])
async def test_rate_limits(service_client, method, path, requests):
    async def send():
        return await service_client.request(method, path, json={}, headers={'X-Test-Rate-Limit': '1'})

    for _ in range(requests):
        assert (await send()).status in (400, 404)
    response = await send()

    assert response.status == 429
    assert 0 < int(response.headers['Retry-After']) <= 60
    assert response.json() == {'success': False, 'message': 'Too many requests, please try again later.'}


# Personal page of a client


@filled
async def test_client_portal(service_client):
    response = await service_client.get(f'/api/dogs/booking/client/{ANNA}')

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {
        'client': {
            'id': 'anna',
            'name': 'Анна',
            'phone': '+7 900 111-22-33',
            'email': 'anna@example.com',
            'accessToken': ANNA,
            'telegramUserId': '501',
            'createdAt': '2026-12-01T10:00:00.000Z',
            'updatedAt': '2026-12-02T10:00:00.000Z',
        },
        'requests': [OLD_BOOKING, ACTIVE_BOOKING],
    }}


@filled
async def test_client_portal_without_bookings(service_client):
    data = (await service_client.get(f'/api/dogs/booking/client/{PETR}')).json()['data']

    assert data['requests'] == []
    assert (data['client']['email'], data['client']['telegramUserId']) == (None, None)


# People copy the personal link from messengers together with a space.
@filled
async def test_space_after_token_is_ignored(service_client):
    portal = await service_client.get(f'/api/dogs/booking/client/{ANNA}%20')
    cancel = await service_client.patch(f'/api/dogs/booking/client/{ANNA}%20/cancel', json={'requestId': 'active'})
    subscribe = await service_client.post(
        '/api/dogs/push/subscribe', json={'accessToken': f'{ANNA} ', 'subscription': SUBSCRIPTION}
    )

    assert (portal.status, cancel.status, subscribe.status) == (200, 200, 200)
    assert portal.json()['data']['client']['id'] == 'anna'


@pytest.mark.parametrize('token, status', [('unknown-token-0123456789', 404), ('short', 400)])
async def test_client_portal_refuses_wrong_token(service_client, token, status):
    portal = await service_client.get(f'/api/dogs/booking/client/{token}')
    cancel = await service_client.patch(f'/api/dogs/booking/client/{token}/cancel', json={'requestId': 'active'})

    assert (portal.status, cancel.status) == (status, status)
    if status == 404:
        assert portal.json() == cancel.json() == {'success': False, 'message': 'Client not found'}


@filled
@pytest.mark.parametrize('status', ['pending', 'confirmed'])
async def test_client_cancels(service_client, pgsql, dogs, status):
    pgsql['dogs_teacher'].cursor().execute(f"UPDATE dogs_booking_requests SET status = '{status}' WHERE id = 'active'")

    response = await service_client.patch(f'/api/dogs/booking/client/{ANNA}/cancel', json={'requestId': ' active '})

    assert response.status == 200
    booking = response.json()['data']['booking']
    assert response.json() == {'success': True, 'data': {
        'booking': {**ACTIVE_BOOKING, 'status': 'cancelled', 'updatedAt': booking['updatedAt']},
    }}
    assert booking['updatedAt'] > ACTIVE_BOOKING['updatedAt']
    slots = (await service_client.get('/api/dogs/booking/slots')).json()['data']['slots']
    assert 'busy' in [slot['id'] for slot in slots]


@filled
@pytest.mark.parametrize('token, booking_id, status, message', [
    (PETR, 'active', 404, 'Booking request not found'),
    (ANNA, 'missing', 404, 'Booking request not found'),
    (ANNA, 'old', 409, 'Only an active request can be cancelled'),
])
async def test_client_cannot_cancel(service_client, dogs, token, booking_id, status, message):
    response = await service_client.patch(f'/api/dogs/booking/client/{token}/cancel', json={'requestId': booking_id})

    assert response.status == status
    assert response.json() == {'success': False, 'message': message}
    assert dogs('SELECT status FROM dogs_booking_requests ORDER BY id') == [{'status': 'pending'}, {'status': 'declined'}]


@filled
@pytest.mark.parametrize('body', [{}, {'requestId': ''}, {'requestId': 5}, {'requestId': 'x' * 81}], ids=str)
async def test_client_cancel_refuses_wrong_body(service_client, body):
    response = await service_client.patch(f'/api/dogs/booking/client/{ANNA}/cancel', json=body)

    assert response.status == 400


# Browser notifications

SUBSCRIPTION = {'endpoint': 'https://push.example.com/abc', 'keys': {'p256dh': 'key', 'auth': 'secret'}}


async def test_vapid_public_key(service_client):
    response = await service_client.get('/api/dogs/push/vapid-public-key')

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'publicKey': VAPID_PUBLIC_KEY}}


@filled
async def test_subscribe_and_unsubscribe(service_client, dogs):
    query = 'SELECT client_id, endpoint, p256dh, auth FROM dogs_push_subscriptions'
    done = {'success': True, 'data': {'success': True}}

    first = await service_client.post('/api/dogs/push/subscribe', json={'accessToken': ANNA, 'subscription': SUBSCRIPTION})
    assert (first.status, first.json()) == (200, done)

    # The same browser moves to another client.
    second = await service_client.post('/api/dogs/push/subscribe', json={
        'accessToken': PETR,
        'subscription': {**SUBSCRIPTION, 'expirationTime': None, 'keys': {'p256dh': 'new', 'auth': 'newer'}},
    })
    assert second.status == 200
    saved = [{'client_id': 'petr', 'endpoint': SUBSCRIPTION['endpoint'], 'p256dh': 'new', 'auth': 'newer'}]
    assert dogs(query) == saved

    # Another client cannot drop it.
    for token, rows in [(ANNA, saved), (PETR, []), (PETR, [])]:
        response = await service_client.post(
            '/api/dogs/push/unsubscribe', json={'accessToken': token, 'endpoint': SUBSCRIPTION['endpoint']}
        )
        assert (response.status, response.json()) == (200, done)
        assert dogs(query) == rows


async def test_subscribe_unknown_client(service_client):
    response = await service_client.post(
        '/api/dogs/push/subscribe', json={'accessToken': 'x' * 40, 'subscription': SUBSCRIPTION}
    )

    assert response.status == 404
    assert response.json() == {'success': False, 'message': 'Client not found'}


@filled
@pytest.mark.parametrize('path, body', [
    ('subscribe', {'accessToken': 'short', 'subscription': SUBSCRIPTION}),
    ('subscribe', {'accessToken': ANNA}),
    ('subscribe', {'accessToken': ANNA, 'subscription': {**SUBSCRIPTION, 'endpoint': 'abc'}}),
    ('subscribe', {'accessToken': ANNA, 'subscription': {**SUBSCRIPTION, 'keys': {'p256dh': 'key'}}}),
    ('subscribe', {'accessToken': ANNA, 'subscription': {**SUBSCRIPTION, 'keys': {'p256dh': '', 'auth': 'a'}}}),
    ('unsubscribe', {'accessToken': ANNA}),
    ('unsubscribe', {'accessToken': ANNA, 'endpoint': 'abc'}),
    ('unsubscribe', {'accessToken': 'short', 'endpoint': SUBSCRIPTION['endpoint']}),
], ids=str)
async def test_subscription_refuses_wrong_body(service_client, path, body):
    response = await service_client.post(f'/api/dogs/push/{path}', json=body)

    assert response.status == 400
    assert response.json()['success'] is False


@filled
@pytest.mark.go_only('the service saved any address; only HTTPS keeps the sender away from programs inside the server')
async def test_subscribe_only_https(service_client, dogs):
    response = await service_client.post('/api/dogs/push/subscribe', json={
        'accessToken': ANNA,
        'subscription': {**SUBSCRIPTION, 'endpoint': 'http://127.0.0.1:9200/posts'},
    })

    assert response.status == 400
    assert response.json() == {'success': False, 'message': 'subscription.endpoint: Invalid URL'}
    assert dogs('SELECT id FROM dogs_push_subscriptions') == []


@filled
@pytest.mark.go_only('the library of the previous backend cannot send to an HTTP address')
@pytest.mark.parametrize('push_status, subscriptions', [(201, 1), (500, 1), (404, 0), (410, 0)])
async def test_push_on_new_status(service_client, mockserver, pgsql, dogs, dogs_auth, push_status, subscriptions):
    @mockserver.handler('/browser')
    def _push(request):
        return mockserver.make_response(status=push_status)

    pgsql['dogs_teacher'].cursor().execute(
        'INSERT INTO dogs_push_subscriptions (id, client_id, endpoint, p256dh, auth) VALUES (%s, %s, %s, %s, %s)',
        ('1', 'anna', mockserver.url('/browser'), VAPID_PUBLIC_KEY, base64.urlsafe_b64encode(b'0123456789abcdef').decode()),
    )

    response = await service_client.patch(
        '/api/dogs/admin/bookings/active', json={'status': 'confirmed'}, headers=dogs_auth
    )

    assert response.status == 200
    request = (await _push.wait_call())['request']
    assert request.headers['Content-Encoding'] == 'aes128gcm'
    assert request.headers['TTL'] == '2419200'
    assert request.headers['Authorization'].endswith(f', k={VAPID_PUBLIC_KEY}')
    for _ in range(100):
        left = dogs('SELECT id FROM dogs_push_subscriptions')
        if len(left) == subscriptions:
            break
        await asyncio.sleep(0.02)
    assert len(left) == subscriptions


# Telegram bot

WEBHOOK_HEADERS = {'X-Telegram-Bot-Api-Secret-Token': 'dogs-webhook-secret'}


@pytest.fixture
def say(service_client):
    """Sends a text to the bot."""

    async def send(text, chat_id=700, sender_id=700, chat_type='private'):
        return await service_client.post('/api/dogs/telegram/webhook', headers=WEBHOOK_HEADERS, json={
            'update_id': 1,
            'message': {
                'message_id': 1,
                'text': text,
                'chat': {'id': chat_id, 'type': chat_type},
                'from': {'id': sender_id, 'is_bot': False},
            },
        })

    return send


def menu(bookings_url='https://teacher.dog/booking'):
    return {'inline_keyboard': [
        [{'text': 'Записаться', 'url': 'https://teacher.dog/booking?source=telegram'}],
        [{'text': 'Мои заявки', 'url': bookings_url}],
        [{'text': 'Контакты', 'url': 'https://teacher.dog/#location'}],
    ]}


GREETING = 'Здравствуйте! Здесь можно записаться на занятие к кинологу и посмотреть свои заявки.'
CONTACTS = """📞 Телефон
+7 922 254 14 87

📍 Где меня найти
Ноябрьск, ул. Молодёжная, 4 (ближнее СМП), центр DOG-CITY
Следующее здание после ветклиники «Айболит»

🗺 Яндекс Карты (маршрут и точка)
https://yandex.ru/maps/11231/noyabrsk/house/molodyozhnaya_ulitsa_4/Y0wYcgZkTEQGQFhpfX10c3xnYQ==/?ll=75.414861%2C63.151911&z=17"""
LINK_FAILED = (
    'Не получилось привязать Telegram: ссылка устарела или неверна. Откройте свежую личную ссылку из вашей заявки на сайте.'
)


@pytest.mark.parametrize('headers', [{}, {'X-Telegram-Bot-Api-Secret-Token': 'wrong'}], ids=str)
async def test_webhook_refuses_wrong_secret(service_client, telegram, headers):
    response = await service_client.post(
        '/api/dogs/telegram/webhook', headers=headers, json={'message': {'text': '/start', 'chat': {'id': 1}}}
    )

    assert response.status == 401
    assert response.json() == {'success': False, 'message': 'Unauthorized'}
    assert telegram == []


@pytest.mark.parametrize('update', [
    {},
    {'update_id': 1, 'edited_message': {'text': 'x', 'chat': {'id': 1}}},
    {'message': {'chat': {'id': 1}, 'photo': []}},
    {'message': None},
    {'message': {'text': ''}},
    {'message': {'text': None, 'chat': None}},
    {'message': {'chat': {'id': 1}, 'from': None}},
    {'message': {'chat': {'id': 1, 'type': None}}},
], ids=str)
async def test_webhook_ignores_updates_without_text(service_client, telegram, update):
    response = await service_client.post('/api/dogs/telegram/webhook', headers=WEBHOOK_HEADERS, json=update)

    assert response.status == 200
    assert response.json() == {'success': True}
    assert telegram == []


@filled
@pytest.mark.go_only('the address of Telegram was hard-coded')
@pytest.mark.parametrize('text, sender_id, answer, markup', [
    ('/start', 700, GREETING, menu()),
    ('привет', 501, GREETING, menu(f'https://teacher.dog/booking/client/{ANNA}')),
    ('/contacts', 700, CONTACTS, menu()),
    ('Контакты', 501, CONTACTS, menu(f'https://teacher.dog/booking/client/{ANNA}')),
    ('/my', 501, f'Ваши заявки: https://teacher.dog/booking/client/{ANNA}', None),
    (
        'Мои заявки',
        700,
        'Я пока не нашла привязанных заявок. Создайте первую заявку на сайте, затем откройте личную ссылку из заявки.',
        menu(),
    ),
    ('/start unknown-token', 700, LINK_FAILED, menu()),
], ids=str)
async def test_bot_answers(say, telegram, text, sender_id, answer, markup):
    response = await say(text, chat_id=sender_id, sender_id=sender_id)

    assert response.status == 200
    assert response.json() == {'success': True}
    message = {'chat_id': str(sender_id), 'text': answer}
    assert telegram == [message if markup is None else {**message, 'reply_markup': markup}]


@filled
@pytest.mark.go_only('the address of Telegram was hard-coded')
async def test_bot_links_client(say, telegram, dogs):
    query = 'SELECT id, telegram_user_id FROM dogs_clients ORDER BY id'

    for _ in range(2):
        assert (await say(f'/start {PETR}')).status == 200
        assert telegram.pop() == {
            'chat_id': '700',
            'text': 'Готово, Telegram привязан! Здесь будут приходить подтверждения и напоминания о занятиях.',
            'reply_markup': menu(f'https://teacher.dog/booking/client/{PETR}'),
        }
    assert dogs(query) == [{'id': 'anna', 'telegram_user_id': '501'}, {'id': 'petr', 'telegram_user_id': '700'}]

    # A client belongs to the account that was linked last.
    await say(f'/start {PETR}', chat_id=501, sender_id=501)
    both = [{'id': 'anna', 'telegram_user_id': '501'}, {'id': 'petr', 'telegram_user_id': '501'}]
    assert dogs(query) == both

    # A broken link does not unlink anybody.
    await say('/start broken-token', chat_id=501, sender_id=501)
    assert dogs(query) == both


# A person who books from a phone and from a computer is two clients.
@filled
@pytest.mark.go_only('the address of Telegram was hard-coded')
async def test_one_telegram_follows_several_clients(service_client, say, telegram, dogs_auth, wait_for):
    await say(f'/start {PETR}', chat_id=501, sender_id=501)
    telegram.clear()

    await say('/my', chat_id=501, sender_id=501)
    assert telegram.pop()['text'] == f'Ваши заявки: https://teacher.dog/booking/client/{PETR}'

    await service_client.patch('/api/dogs/admin/bookings/active', json={'status': 'confirmed'}, headers=dogs_auth)
    assert await wait_for(lambda: telegram)
    assert telegram[0]['chat_id'] == '501'
    assert telegram[0]['text'].endswith(f'Все ваши заявки: https://teacher.dog/booking/client/{ANNA}')


@filled
@pytest.mark.go_only('the address of Telegram was hard-coded')
@pytest.mark.parametrize('text, answer', [
    ('/my', 'Личная ссылка на заявки приходит в личные сообщения — напишите мне.'),
    ('/start', GREETING),
    ('/contacts', CONTACTS),
    (f'/start {ANNA}', 'Привязать Telegram можно только в личном чате со мной — напишите мне напрямую.'),
])
async def test_bot_keeps_personal_link_out_of_groups(say, telegram, text, answer):
    assert (await say(text, chat_id=-100, sender_id=501, chat_type='group')).status == 200

    assert [(message['chat_id'], message['text']) for message in telegram] == [('-100', answer)]
    assert ANNA not in json.dumps(telegram)


@pytest.mark.go_only('the address of Telegram was hard-coded')
async def test_bot_asks_to_repeat_when_telegram_fails(say, mockserver):
    @mockserver.handler(TELEGRAM)
    def _send(request):
        return mockserver.make_response(status=500)

    response = await say('/start')

    assert response.status == 503
    assert response.json() == {'success': False, 'message': 'Telegram API request failed'}


# Notifications


@pytest.mark.pgsql('dogs_teacher', queries=[SLOTS])
@pytest.mark.go_only('the addresses of Telegram and of the mail server were hard-coded')
async def test_notifications_about_new_booking(service_client, telegram, letters, wait_for):
    response = await service_client.post('/api/dogs/booking/requests', json=booking_form(
        name='<b>Анна</b>', email='new-booking@example.com', dog='Бим & Бом', comment='Тянет поводок', serviceId='<i>x</i>'
    ))

    token = response.json()['data']['request']['client']['accessToken']
    assert await wait_for(lambda: [m for m in telegram if 'Тянет поводок' in m['text']]) == [{
        'chat_id': '1000',
        'text': '\n'.join([
            '🐾 Новая заявка на занятие',
            '',
            'Когда: понедельник, 1 июня в 14:00',
            'Услуга: <i>x</i>',
            'Клиент: <b>Анна</b>',
            'Телефон: +7 900 111-22-33',
            'Собака: Бим & Бом',
            'Комментарий: Тянет поводок',
            '',
            'Подтвердить в админке: https://teacher.dog/admin',
        ]),
    }]
    found = await wait_for(lambda: [item for item in letters if item['to'] == ['new-booking@example.com']])
    letter = read_letter(found[0])
    assert letter['from'] == 'DOG-CITY · Виктория Фролова <robot@example.com>'
    assert letter['subject'] == '🐾 Заявка получена — понедельник, 1 июня, 14:00'
    assert 'Здравствуйте, &lt;b&gt;Анна&lt;/b&gt;!' in letter['html']
    assert 'Бим &amp; Бом' in letter['html']
    assert '&lt;i&gt;x&lt;/i&gt;' in letter['html']
    assert 'Здравствуйте, <b>Анна</b>!' in letter['text']
    assert f'Мои заявки: https://teacher.dog/booking/client/{token}' in letter['text']


@filled
@pytest.mark.go_only('the addresses of Telegram and of the mail server were hard-coded')
async def test_notifications_about_new_status(service_client, pgsql, telegram, letters, wait_for, dogs_auth):
    pgsql['dogs_teacher'].cursor().execute("UPDATE dogs_clients SET email = 'new-status@example.com' WHERE id = 'anna'")

    # The second request changes nothing and sends nothing.
    for _ in range(2):
        response = await service_client.patch(
            '/api/dogs/admin/bookings/active', json={'status': 'confirmed'}, headers=dogs_auth
        )
        assert response.status == 200
    await service_client.patch('/api/dogs/admin/bookings/active', json={'status': 'declined'}, headers=dogs_auth)

    def received():
        return [item for item in letters if item['to'] == ['new-status@example.com']]

    await wait_for(lambda: len(received()) >= 2 and len(telegram) >= 2)
    assert sorted(read_letter(item)['subject'] for item in received()) == [
        'Время не подошло — занятие среда, 3 июня, 14:00',
        '✅ Занятие подтверждено — среда, 3 июня, 14:00',
    ]
    assert sorted(message['text'] for message in telegram) == [
        '✅ Ваша заявка подтверждена. Ждём вас на занятии!\n\nКогда: среда, 3 июня в 14:00\nСобака: Бим\n'
        f'Все ваши заявки: https://teacher.dog/booking/client/{ANNA}',
        '❌ К сожалению, заявку пришлось отклонить. Напишите нам, подберём другое время.\n\n'
        f'Когда: среда, 3 июня в 14:00\nСобака: Бим\nВсе ваши заявки: https://teacher.dog/booking/client/{ANNA}',
    ]
    assert {message['chat_id'] for message in telegram} == {'501'}


@filled
@pytest.mark.go_only('the addresses of Telegram and of the mail server were hard-coded')
async def test_notifications_about_cancel(service_client, telegram, wait_for):
    await service_client.patch(f'/api/dogs/booking/client/{ANNA}/cancel', json={'requestId': 'active'})

    await wait_for(lambda: len(telegram) >= 2)
    assert sorted((message['chat_id'], message['text'].split('\n')[0]) for message in telegram) == [
        ('1000', '↩️ Клиент отменил заявку'),
        ('501', 'ℹ️ Ваша заявка отменена.'),
    ]


@pytest.mark.pgsql('dogs_teacher', queries=[SLOTS])
@pytest.mark.go_only('the address of Telegram was hard-coded')
async def test_failed_notification_does_not_fail_booking(service_client, mockserver):
    @mockserver.handler(TELEGRAM)
    def _send(request):
        return mockserver.make_response(status=500)

    response = await service_client.post('/api/dogs/booking/requests', json=booking_form())

    assert response.status == 201
    await _send.wait_call()


# Reminders


@pytest.fixture
def add_lesson(pgsql):
    """Adds a slot and a booking that start in some hours."""

    def add(booking_id, hours, status='confirmed', client_id='petr'):
        starts_at = datetime.datetime.now(datetime.timezone.utc) + datetime.timedelta(hours=hours)
        cursor = pgsql['dogs_teacher'].cursor()
        cursor.execute(
            'INSERT INTO dogs_booking_slots (id, starts_at, ends_at) VALUES (%s, %s, %s)',
            (booking_id, starts_at, starts_at + datetime.timedelta(hours=1)),
        )
        cursor.execute(
            'INSERT INTO dogs_booking_requests (id, client_id, slot_id, service_id, status) VALUES (%s, %s, %s, %s, %s)',
            (booking_id, client_id, booking_id, 'training', status),
        )
        return starts_at

    return add


REMINDERS_HEADERS = {'Authorization': 'Bearer dogs-reminders-secret'}


@pytest.mark.parametrize('method', ['GET', 'POST'])
@pytest.mark.parametrize('headers', [{}, {'Authorization': 'Bearer wrong'}, {'Authorization': f'Bearer {BOT_TOKEN}'}], ids=str)
async def test_reminders_need_secret(service_client, method, headers):
    response = await service_client.request(method, '/api/dogs/internal/reminders', headers=headers)

    assert response.status == 401
    assert response.json() == {'success': False, 'message': 'Unauthorized'}


@pytest.mark.pgsql('dogs_teacher', queries=[CLIENTS])
@pytest.mark.parametrize('method', ['GET', 'POST'])
async def test_reminders_are_sent_once(service_client, dogs, add_lesson, method):
    add_lesson('soon', 20)
    add_lesson('tomorrow', 29)
    add_lesson('far', 31)
    add_lesson('started', -1)
    add_lesson('unconfirmed', 10, 'pending')

    for count in (2, 0):
        response = await service_client.request(method, '/api/dogs/internal/reminders', headers=REMINDERS_HEADERS)
        assert response.status == 200
        assert response.json() == {'success': True, 'data': {'reminders': {'due': count, 'sent': count}}}
    assert dogs('SELECT id FROM dogs_booking_requests WHERE reminder_sent_at IS NOT NULL ORDER BY id') == [
        {'id': 'soon'},
        {'id': 'tomorrow'},
    ]


@pytest.mark.pgsql('dogs_teacher', queries=[CLIENTS])
async def test_parallel_runs_share_reminders(service_client, add_lesson):
    for number in range(5):
        add_lesson(f'lesson-{number}', 10 + number)

    responses = await asyncio.gather(*[
        service_client.post('/api/dogs/internal/reminders', headers=REMINDERS_HEADERS) for _ in range(4)
    ])

    assert sum(response.json()['data']['reminders']['sent'] for response in responses) == 5


@pytest.mark.pgsql('dogs_teacher', queries=[CLIENTS])
@pytest.mark.go_only('the addresses of Telegram and of the mail server were hard-coded')
async def test_reminder_text(service_client, pgsql, telegram, letters, add_lesson):
    pgsql['dogs_teacher'].cursor().execute("UPDATE dogs_clients SET email = 'reminder@example.com' WHERE id = 'anna'")
    starts_at = add_lesson('soon', 1, client_id='anna')
    yekaterinburg = datetime.timezone(datetime.timedelta(hours=5))
    today = datetime.datetime.now(yekaterinburg).date()
    local = starts_at.astimezone(yekaterinburg)
    when = f'{"сегодня" if local.date() == today else "завтра"} в {local:%H:%M}'

    await service_client.post('/api/dogs/internal/reminders', headers=REMINDERS_HEADERS)

    # The answer comes after the last notification, so there is nothing to wait for.
    assert telegram == [{
        'chat_id': '501',
        'text': f'🔔 Напоминание: занятие {when}. Ждём вас!\n\n{CONTACTS}\n\n'
                f'Ваши заявки: https://teacher.dog/booking/client/{ANNA}',
    }]
    subjects = [read_letter(item)['subject'] for item in letters if item['to'] == ['reminder@example.com']]
    assert subjects == [f'🔔 Напоминание: занятие {when}']


# Admin

ADMIN_ROUTES = [
    ('GET', 'settings', None),
    ('PATCH', 'settings', {'enabled': False}),
    ('GET', 'slots', None),
    ('POST', 'slots', {'startsAt': '2099-01-01T00:00:00Z', 'endsAt': '2099-01-01T01:00:00Z'}),
    ('POST', 'slots/batch', {'slots': [{'startsAt': '2099-01-01T00:00:00Z', 'endsAt': '2099-01-01T01:00:00Z'}]}),
    ('PATCH', 'slots/free', {'isActive': False}),
    ('DELETE', 'slots/free', None),
    ('GET', 'bookings', None),
    ('PATCH', 'bookings/active', {'status': 'declined'}),
    ('DELETE', 'bookings/active', None),
]


async def test_login(service_client):
    response = await service_client.post('/api/dogs/admin/login', json={'password': 'dogs-password'})

    assert response.status == 200
    token = response.json()['data']['token']
    assert response.json() == {'success': True, 'data': {'token': token}}
    claims = json.loads(base64.urlsafe_b64decode(token.split('.')[1] + '=='))
    assert claims == {'scope': 'dogs-admin', 'iat': claims['iat'], 'exp': claims['iat'] + 7 * 24 * 3600}
    admin = await service_client.get('/api/dogs/admin/bookings', headers={'Authorization': f'Bearer {token}'})
    assert admin.status == 200


@pytest.mark.parametrize('body, status', [({'password': 'wrong'}, 401), ({'password': ''}, 400), ({}, 400)], ids=str)
async def test_login_refuses(service_client, body, status):
    response = await service_client.post('/api/dogs/admin/login', json=body)

    assert response.status == status
    if status == 401:
        assert response.json() == {'success': False, 'message': 'Unauthorized'}


@filled
@pytest.mark.parametrize('token', [
    None,
    'garbage',
    BOT_TOKEN,
    sign_token({'userId': 'u-1', 'role': 'admin'}),
    sign_token({'scope': 'dogs-admin'}),
    sign_token({'scope': 'other'}, SESSION_SECRET),
    sign_token({'scope': 'dogs-admin', 'exp': 1000000000}, SESSION_SECRET),
], ids=['no token', 'garbage', 'news bot', 'blog admin', 'blog secret', 'other scope', 'expired'])
async def test_admin_needs_dogs_session(service_client, dogs, token):
    headers = {'Authorization': f'Bearer {token}'} if token else {}

    for method, path, body in ADMIN_ROUTES:
        response = await service_client.request(method, f'/api/dogs/admin/{path}', json=body, headers=headers)
        assert (method, path, response.status) == (method, path, 401)
        assert response.json() == {'success': False, 'message': 'Unauthorized'}
    assert dogs('SELECT COUNT(*) AS count FROM dogs_booking_slots WHERE is_active') == [{'count': 4}]
    assert dogs("SELECT status FROM dogs_booking_requests WHERE id = 'active'") == [{'status': 'pending'}]


async def test_dogs_session_does_not_open_blog(service_client, dogs_auth):
    assert (await service_client.get('/api/admin/settings', headers=dogs_auth)).status == 401


async def test_admin_settings(service_client, dogs_auth, select, wait_for):
    response = await service_client.get('/api/dogs/admin/settings', headers=dogs_auth)
    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'flags': {'dogsBooking': True}}}

    for enabled, message in [(False, 'Онлайн-запись выключена'), (True, 'Онлайн-запись включена')]:
        response = await service_client.patch('/api/dogs/admin/settings', json={'enabled': enabled}, headers=dogs_auth)
        assert response.status == 200
        assert response.json() == {'success': True, 'message': message, 'data': {'dogsBooking': enabled}}
        public = await service_client.get('/api/dogs/settings/public')
        assert public.json()['data'] == {'dogsBooking': enabled}

    query = "SELECT action, actor_id, actor_role, target_type, target_id FROM audit_logs WHERE metadata->>'enabled' = 'false'"
    assert await wait_for(lambda: select(query)) == [{
        'action': 'dogs.settings.booking_toggled',
        'actor_id': None,
        'actor_role': None,
        'target_type': 'setting',
        'target_id': 'dogsBooking',
    }]


@pytest.mark.parametrize('body', [{}, {'enabled': 'yes'}], ids=str)
async def test_admin_settings_refuse_wrong_body(service_client, dogs_auth, body):
    response = await service_client.patch('/api/dogs/admin/settings', json=body, headers=dogs_auth)

    assert response.status == 400


@filled
async def test_admin_slots(service_client, dogs_auth):
    response = await service_client.get('/api/dogs/admin/slots', headers=dogs_auth)

    assert response.status == 200
    slots = response.json()['data']['slots']
    assert [slot['id'] for slot in slots] == ['returned', 'busy', 'hidden', 'free', 'past']
    assert slots[3] == FREE_SLOT
    assert slots[2]['isActive'] is False


async def test_create_slot(service_client, dogs_auth, dogs):
    period = {'startsAt': '2099-07-01T14:00:00+05:00', 'endsAt': '2099-07-01T10:30:00.000Z'}

    response = await service_client.post('/api/dogs/admin/slots', json=period, headers=dogs_auth)

    assert response.status == 201
    slot = response.json()['data']['slot']
    assert response.json() == {'success': True, 'data': {'slot': {
        'id': slot['id'],
        'startsAt': '2099-07-01T09:00:00.000Z',
        'endsAt': '2099-07-01T10:30:00.000Z',
        'isActive': True,
        'createdAt': slot['createdAt'],
        'updatedAt': slot['createdAt'],
    }}}

    # The same start again is not a failure, but there is no new slot.
    response = await service_client.post('/api/dogs/admin/slots', json=period, headers=dogs_auth)
    assert response.status == 201
    assert response.json() == {'success': True, 'data': {'slot': None}}
    assert dogs('SELECT id FROM dogs_booking_slots') == [{'id': slot['id']}]


def period(hour, minutes=60):
    start = datetime.datetime(2099, 7, 1, tzinfo=datetime.timezone.utc) + datetime.timedelta(hours=hour)
    end = start + datetime.timedelta(minutes=minutes)
    return {'startsAt': start.isoformat(), 'endsAt': end.isoformat()}


@pytest.mark.pgsql('dogs_teacher', queries=[
    "INSERT INTO dogs_booking_slots (id, starts_at, ends_at) VALUES ('old', '2099-07-01T09:00:00Z', '2099-07-01T10:00:00Z')"
])
async def test_create_slots(service_client, dogs_auth, dogs):
    response = await service_client.post(
        '/api/dogs/admin/slots/batch',
        json={'slots': [period(9), period(10), period(10, 30), period(11)]},
        headers=dogs_auth,
    )

    assert response.status == 201
    slots = response.json()['data']['slots']
    assert [(slot['startsAt'], slot['endsAt']) for slot in slots] == [
        ('2099-07-01T10:00:00.000Z', '2099-07-01T11:00:00.000Z'),
        ('2099-07-01T11:00:00.000Z', '2099-07-01T12:00:00.000Z'),
    ]
    assert set(slots[0]) == {'id', 'startsAt', 'endsAt', 'isActive', 'createdAt', 'updatedAt'}
    assert dogs('SELECT COUNT(*) AS count FROM dogs_booking_slots') == [{'count': 3}]


@pytest.mark.parametrize('path, body, message', [
    ('slots', {}, None),
    ('slots', {'startsAt': 'tomorrow', 'endsAt': '2099-07-01T10:00:00Z'}, None),
    ('slots', {'startsAt': '2099-07-01T10:00:00', 'endsAt': '2099-07-01T11:00:00'}, None),
    ('slots', period(9, 0), 'endsAt: endsAt must be after startsAt'),
    ('slots', period(9, -30), 'endsAt: endsAt must be after startsAt'),
    ('slots/batch', {}, None),
    ('slots/batch', {'slots': []}, 'slots: Add at least one slot'),
    ('slots/batch', {'slots': [period(hour) for hour in range(49)]}, 'slots: Too many slots in one request'),
    ('slots/batch', {'slots': [period(9), period(10, 0)]}, 'slots.1.endsAt: endsAt must be after startsAt'),
], ids=lambda value: str(value)[:40])
async def test_create_slots_refuses(service_client, dogs_auth, dogs, path, body, message):
    response = await service_client.post(f'/api/dogs/admin/{path}', json=body, headers=dogs_auth)

    assert response.status == 400
    assert response.json()['success'] is False
    if message:
        assert response.json()['message'] == message
    assert dogs('SELECT id FROM dogs_booking_slots') == []


@filled
async def test_change_slot(service_client, dogs_auth):
    response = await service_client.patch('/api/dogs/admin/slots/free', json={'isActive': False}, headers=dogs_auth)

    assert response.status == 200
    slot = response.json()['data']['slot']
    assert response.json() == {'success': True, 'data': {
        'slot': {**FREE_SLOT, 'isActive': False, 'updatedAt': slot['updatedAt']},
    }}
    assert slot['updatedAt'] > FREE_SLOT['updatedAt']


@filled
async def test_delete_slot_with_booking(service_client, dogs_auth, dogs):
    response = await service_client.delete('/api/dogs/admin/slots/busy', headers=dogs_auth)

    assert response.status == 200
    assert response.json() == {'success': True, 'message': 'Slot deleted'}
    assert dogs('SELECT id FROM dogs_booking_requests') == [{'id': 'old'}]


@filled
async def test_missing_slot(service_client, dogs_auth):
    change = await service_client.patch('/api/dogs/admin/slots/missing', json={'isActive': False}, headers=dogs_auth)
    delete = await service_client.delete('/api/dogs/admin/slots/missing', headers=dogs_auth)
    wrong = await service_client.patch('/api/dogs/admin/slots/free', json={'isActive': 1}, headers=dogs_auth)

    assert (change.status, delete.status, wrong.status) == (404, 404, 400)
    assert change.json() == delete.json() == {'success': False, 'message': 'Slot not found'}


@filled
async def test_admin_bookings(service_client, dogs_auth):
    response = await service_client.get('/api/dogs/admin/bookings', headers=dogs_auth)

    assert response.status == 200
    assert response.json() == {'success': True, 'data': {'bookings': [ACTIVE_BOOKING, OLD_BOOKING]}}


async def test_admin_lists_are_empty(service_client, dogs_auth):
    bookings = await service_client.get('/api/dogs/admin/bookings', headers=dogs_auth)
    slots = await service_client.get('/api/dogs/admin/slots', headers=dogs_auth)

    assert bookings.json() == {'success': True, 'data': {'bookings': []}}
    assert slots.json() == {'success': True, 'data': {'slots': []}}


@filled
@pytest.mark.parametrize('status', ['confirmed', 'declined', 'cancelled', 'pending'])
async def test_change_booking(service_client, dogs_auth, dogs, status):
    response = await service_client.patch('/api/dogs/admin/bookings/active', json={'status': status}, headers=dogs_auth)

    assert response.status == 200
    booking = response.json()['data']['booking']
    assert response.json() == {'success': True, 'data': {
        'booking': {**ACTIVE_BOOKING, 'status': status, 'updatedAt': booking['updatedAt']},
    }}
    # The old status again does not touch the row.
    assert (booking['updatedAt'] == ACTIVE_BOOKING['updatedAt']) is (status == 'pending')
    assert dogs("SELECT status FROM dogs_booking_requests WHERE id = 'active'") == [{'status': status}]


@filled
async def test_booking_cannot_return_to_busy_slot(service_client, pgsql, dogs_auth):
    pgsql['dogs_teacher'].cursor().execute("UPDATE dogs_booking_requests SET slot_id = 'busy' WHERE id = 'old'")

    response = await service_client.patch('/api/dogs/admin/bookings/old', json={'status': 'confirmed'}, headers=dogs_auth)

    assert response.status == 409
    assert response.json() == {'success': False, 'message': 'Slot is already reserved'}


@filled
async def test_delete_booking(service_client, dogs_auth, dogs):
    response = await service_client.delete('/api/dogs/admin/bookings/active', headers=dogs_auth)

    assert response.status == 200
    assert response.json() == {'success': True, 'message': 'Booking request deleted'}
    assert dogs('SELECT id FROM dogs_booking_requests') == [{'id': 'old'}]


@filled
async def test_missing_booking(service_client, dogs_auth):
    change = await service_client.patch('/api/dogs/admin/bookings/missing', json={'status': 'declined'}, headers=dogs_auth)
    delete = await service_client.delete('/api/dogs/admin/bookings/missing', headers=dogs_auth)
    wrong = await service_client.patch('/api/dogs/admin/bookings/active', json={'status': 'done'}, headers=dogs_auth)

    assert (change.status, delete.status, wrong.status) == (404, 404, 400)
    assert change.json() == delete.json() == {'success': False, 'message': 'Booking request not found'}


@pytest.mark.parametrize('method, path', [
    ('GET', '/api/dogs/booking/requests'),
    ('GET', f'/api/dogs/booking/client/{ANNA}/cancel'),
    ('GET', '/api/dogs/telegram/webhook'),
    ('POST', '/api/dogs/booking/slots'),
])
async def test_wrong_method(service_client, method, path):
    response = await service_client.request(method, path)

    assert response.status == 405
    assert response.json() == {'success': False, 'message': 'Method not allowed'}
