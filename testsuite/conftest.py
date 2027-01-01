"""Contract tests: they start the built service and talk to it over HTTP.

`--backend=node` runs the same tests against the previous TypeScript backend. It proves that
the tests describe the real contract and not the new code.
"""

import asyncio
import base64
import hashlib
import hmac
import json
import os
import pathlib
import time
import uuid

import pytest
from testsuite.databases.pgsql import discover

pytest_plugins = [
    'testsuite.pytest_plugin',
    'testsuite.databases.pgsql.pytest_plugin',
]

ROOT = pathlib.Path(__file__).parent.parent
MIGRATIONS = ROOT / 'migrations' / 'postgresql'
SERVICE_PORT = int(os.environ.get('TESTSUITE_SERVICE_PORT', '7474'))
# Two runs on one machine need different ports and different databases.
DATABASE_PREFIX = os.environ.get('TESTSUITE_DATABASE_PREFIX', 'testsuite')

JWT_SECRET = 'testsuite-jwt-secret'
BOT_TOKEN = 'testsuite-bot-token'
OWNER_EMAIL = 'owner@example.com'
FINANCE_RULES = {
    'own': {'descriptions': ['Иван И.'], 'parts': ['Иванов Иван']},
    'payers': [{'part': 'Иванова', 'source': 'Семья'}],
    'transferBuckets': {'Мария И.': 'Семья'},
    'merchants': [{'part': 'sidorov', 'name': 'Ветклиника', 'bucket': 'Питомцы'}],
}
# The private key is the number 1, so the public key is the base point of the curve P-256. Everybody knows this pair.
VAPID_PRIVATE_KEY = 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAE'
VAPID_PUBLIC_KEY = 'BGsX0fLhLEJH-Lzm5WOkQPJ3A32BLeszoPShOUXYmMKWT-NC4v4af5uO5-tKfA-eFivOM1drMV7Oy7ZAaDe_UfU'


def pytest_addoption(parser):
    group = parser.getgroup('backend')
    group.addoption('--backend', choices=['go', 'node'], default='go', help='Which backend to start')
    group.addoption('--node-dir', default=os.environ.get('NODE_BACKEND_DIR', ''), help='Built TypeScript backend')


def pytest_make_parametrize_id(val):
    """Keeps Russian text readable in test names."""
    return val if isinstance(val, str) else None


def pytest_collection_modifyitems(config, items):
    if config.option.backend != 'node':
        return
    for item in items:
        mark = item.get_closest_marker('go_only')
        if mark:
            item.add_marker(pytest.mark.skip(reason=mark.args[0] if mark.args else 'go only'))


def _journal(database: str) -> str:
    """The service must see the migrations as applied."""
    rows = []
    for path in sorted((MIGRATIONS / database / 'migrations').glob('V*.sql')):
        version, _, title = path.stem.partition('__')
        checksum = hashlib.sha256(path.read_bytes()).hexdigest()
        rows.append(f"('{version[1:]}_{title}', '{checksum}')")
    return (
        'CREATE TABLE schema_migrations (id TEXT PRIMARY KEY, checksum TEXT NOT NULL, '
        'applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW());\n'
        f'INSERT INTO schema_migrations (id, checksum) VALUES {", ".join(rows)};\n'
    )


@pytest.fixture(scope='session')
def pgsql_local(pgsql_local_create, tmp_path_factory):
    schemas = tmp_path_factory.mktemp('schemas')
    for database in ('blog_app', 'dogs_teacher'):
        target = schemas / database
        target.mkdir()
        for path in (MIGRATIONS / database / 'migrations').glob('V*.sql'):
            (target / path.name).write_bytes(path.read_bytes())
        (target / 'W_journal.sql').write_text(_journal(database))
    databases = discover.find_schemas(DATABASE_PREFIX, [schemas])
    return pgsql_local_create(list(databases.values()))


@pytest.fixture(scope='session')
def pgsql_cleanup_exclude_tables():
    return frozenset(['public.schema_migrations'])


class SmtpServer:
    """Accepts letters without TLS and keeps them for the test."""

    def __init__(self):
        self.letters = []
        self.port = 0
        self.delay = 0

    async def handle(self, reader, writer):
        async def say(line):
            writer.write(line.encode() + b'\r\n')
            await writer.drain()

        await say('220 test')
        letter = {'to': []}
        while line := (await reader.readline()).decode().strip():
            command = line.upper()
            if command.startswith('RCPT TO:'):
                letter['to'].append(line[8:].strip('<> '))
                await say('250 ok')
            elif command == 'DATA':
                await say('354 go')
                raw = await reader.readuntil(b'\r\n.\r\n')
                await asyncio.sleep(self.delay)
                letter['raw'] = raw[:-5]
                self.letters.append(letter)
                letter = {'to': []}
                await say('250 ok')
            elif command == 'QUIT':
                await say('221 bye')
                break
            else:
                await say('250 ok')
        writer.close()


@pytest.fixture(scope='session')
async def _smtp_server():
    smtp = SmtpServer()
    server = await asyncio.start_server(smtp.handle, '127.0.0.1', 0)
    smtp.port = server.sockets[0].getsockname()[1]
    yield smtp
    server.close()


@pytest.fixture
def letters(_smtp_server):
    """Letters that the service sent during the test: {'to': [...], 'raw': bytes}."""
    _smtp_server.letters.clear()
    return _smtp_server.letters


@pytest.fixture
def slow_mail(_smtp_server):
    """One letter takes longer than http_server.write_timeout in config_vars.testsuite.yaml."""
    _smtp_server.delay = 4.5
    yield
    _smtp_server.delay = 0


@pytest.fixture(scope='session')
def service_env(pgsql_local, mockserver_info, _smtp_server):
    """Environment of the service. Addresses of remote services point to the mock server."""
    mock = mockserver_info.base_url.rstrip('/')
    return {
        'PATH': os.environ['PATH'],
        'APP_ENV': 'testsuite',
        'HTTP_LISTEN_ADDRESS': f'127.0.0.1:{SERVICE_PORT}',
        'DATABASE_URL': pgsql_local['blog_app'].get_uri(),
        'DOGS_DATABASE_URL': pgsql_local['dogs_teacher'].get_uri(),
        'JWT_SECRET': JWT_SECRET,
        'BOT_API_TOKEN': BOT_TOKEN,
        'OWNER_EMAIL': OWNER_EMAIL,
        'PD_COLLECTION_ENABLED': 'true',
        'DOGS_BOOKING_ENABLED': 'true',
        'FRONTEND_URL': 'http://localhost:3033',
        'BACKEND_URL': f'http://localhost:{SERVICE_PORT}',
        'SMTP_HOST': '127.0.0.1',
        'SMTP_PORT': str(_smtp_server.port),
        'SMTP_REQUIRE_TLS': 'false',
        'EMAIL_USER': 'robot@example.com',
        'EMAIL_PASSWORD': 'password',
        # Remote services. The path tells a test which service the request was for.
        'OPENROUTER_BASE_URL': f'{mock}/openrouter',
        'OPENROUTER_API_KEY': 'openrouter-key',
        'UNSPLASH_BASE_URL': f'{mock}/unsplash',
        'BOT_CONTROL_URL': f'{mock}/bot-control',
        'BOT_CONTROL_TOKEN': 'bot-control-token',
        'GOOGLE_AUTHORIZE_URL': f'{mock}/google/authorize',
        'GOOGLE_TOKEN_URL': f'{mock}/google/token',
        'GOOGLE_PROFILE_URL': f'{mock}/google/profile',
        'GOOGLE_CLIENT_ID': 'google-client',
        'GOOGLE_CLIENT_SECRET': 'google-secret',
        'YANDEX_AUTHORIZE_URL': f'{mock}/yandex/authorize',
        'YANDEX_TOKEN_URL': f'{mock}/yandex/token',
        'YANDEX_PROFILE_URL': f'{mock}/yandex/profile',
        'YANDEX_CLIENT_ID': 'yandex-client',
        'YANDEX_CLIENT_SECRET': 'yandex-secret',
        'TELEGRAM_BASE_URL': f'{mock}/telegram',
        'DOGS_ADMIN_PASSWORD': 'dogs-password',
        'DOGS_ADMIN_SESSION_SECRET': 'dogs-session-secret',
        'DOGS_TELEGRAM_BOT_TOKEN': 'dogs-bot-token',
        'DOGS_TELEGRAM_WEBHOOK_SECRET': 'dogs-webhook-secret',
        'DOGS_OWNER_TELEGRAM_ID': '1000',
        'DOGS_SITE_URL': 'https://teacher.dog',
        'DOGS_REMINDERS_SECRET': 'dogs-reminders-secret',
        'DOGS_VAPID_PUBLIC_KEY': VAPID_PUBLIC_KEY,
        'DOGS_VAPID_PRIVATE_KEY': VAPID_PRIVATE_KEY,
        'BENCHMARK_MEASUREMENTS_URL': f'{mock}/measurements',
        'BENCHMARK_OPENAI_URL': f'{mock}/benchmark-openai',
        'BENCHMARK_ANTHROPIC_URL': f'{mock}/benchmark-anthropic',
        'BENCHMARK_GOOGLE_URL': f'{mock}/benchmark-google',
        'BENCHMARK_ANALYSIS_URL': f'{mock}/benchmark-analysis',
        'AA_API_KEY': 'analysis-key',
        'FINANCE_PERSONAL_RULES': json.dumps(FINANCE_RULES),
    }


@pytest.fixture(scope='session')
async def _service_scope(pytestconfig, create_daemon_scope, service_env):
    if pytestconfig.option.backend == 'node':
        folder = pytestconfig.option.node_dir
        if not folder:
            raise RuntimeError('Set --node-dir or NODE_BACKEND_DIR')
        args = ['node', f'{folder}/node_modules/next/dist/bin/next', 'start', folder, '-p', str(SERVICE_PORT)]
        ping = f'http://localhost:{SERVICE_PORT}/api/settings/public'
    else:
        args = [str(ROOT / 'bin' / 'app')]
        ping = f'http://localhost:{SERVICE_PORT}/ping'
    async with create_daemon_scope(args=args, ping_url=ping, env=service_env) as scope:
        yield scope


@pytest.fixture
def reading_limit(pytestconfig):
    """Requests a minute for lists and posts. The site asks for them from one address, 60 were not enough for robots."""
    return 600 if pytestconfig.getoption('--backend') == 'go' else 60


@pytest.fixture
def service_client_default_headers():
    """Every test has its own IP address, so rate limits of different tests do not add up."""
    address = uuid.uuid4().bytes
    return {'X-Forwarded-For': '.'.join(str(part) for part in (10, *address[:3]))}


@pytest.fixture
async def service_client(ensure_daemon_started, _service_scope, create_service_client, pgsql, mockserver):
    """HTTP client of the service."""
    await ensure_daemon_started(_service_scope)
    return create_service_client(f'http://localhost:{SERVICE_PORT}/')


def _encode(data: bytes) -> str:
    return base64.urlsafe_b64encode(data).rstrip(b'=').decode()


def sign_token(payload: dict, secret: str = JWT_SECRET) -> str:
    now = int(time.time())
    header = _encode(json.dumps({'alg': 'HS256', 'typ': 'JWT'}).encode())
    body = _encode(json.dumps({'iat': now, 'exp': now + 600, **payload}).encode())
    signature = hmac.new(secret.encode(), f'{header}.{body}'.encode(), hashlib.sha256).digest()
    return f'{header}.{body}.{_encode(signature)}'


@pytest.fixture
def create_user(pgsql):
    """Adds an account and returns its id."""

    def create(user_id=None, role='user', email=None, **columns):
        user_id = user_id or str(uuid.uuid4())
        row = {
            'id': user_id,
            'name': columns.pop('name', f'{role} name'),
            'email': email or f'{user_id}@example.com',
            'role': role,
            'is_email_verified': columns.pop('is_email_verified', True),
            **columns,
        }
        names = ', '.join(row)
        values = ', '.join(['%s'] * len(row))
        pgsql['blog_app'].cursor().execute(f'INSERT INTO users ({names}) VALUES ({values})', list(row.values()))
        return user_id

    return create


@pytest.fixture
def auth(create_user):
    """Headers of a signed-in user: auth('admin'), auth('user', user_id='u-1')."""

    def headers(role='user', user_id=None, create=True, **columns):
        if create:
            user_id = create_user(user_id, role, **columns)
        return {'Authorization': 'Bearer ' + sign_token({'userId': user_id, 'role': role})}

    return headers


@pytest.fixture
def bot_auth(create_user):
    """Headers of the news bot. It acts as the owner."""
    create_user('owner-1', 'admin', OWNER_EMAIL)
    return {'Authorization': f'Bearer {BOT_TOKEN}'}


@pytest.fixture
def select(pgsql):
    """Rows of a query as dictionaries."""

    def run(query, *args, database='blog_app'):
        cursor = pgsql[database].cursor()
        cursor.execute(query, args)
        names = [column[0] for column in cursor.description]
        return [dict(zip(names, row)) for row in cursor.fetchall()]

    return run


@pytest.fixture(autouse=True)
def _no_translator(mockserver):
    """A published post is translated in the background. Tests that do not look at it get a refusal."""

    @mockserver.handler('/openrouter/chat/completions')
    async def _refuse(request):
        return mockserver.make_response(status=401)


@pytest.fixture
def translator(mockserver, _no_translator):
    """Translates every text to '[EN] text'. Texts in `refuse` get 401, `free.clear()` holds all answers."""

    class Translator:
        def __init__(self):
            self.texts = []
            self.refuse = set()
            self.free = asyncio.Event()
            self.free.set()

    state = Translator()

    @mockserver.handler('/openrouter/chat/completions')
    async def _complete(request):
        text = request.json['messages'][-1]['content']
        state.texts.append(text)
        await state.free.wait()
        if text in state.refuse:
            return mockserver.make_response(status=401)
        answer = {'choices': [{'message': {'content': f'[EN] {text}'}, 'finish_reason': 'stop'}]}
        return mockserver.make_response(json=answer)

    return state


@pytest.fixture
def run_command(service_env, pgsql, pytestconfig):
    """Runs `app <command>` and returns its output. Another exit code fails the test. `env` changes the environment."""

    async def run(*args, exit_code=0, env=None):
        if pytestconfig.option.backend != 'go':
            pytest.skip('commands exist only in the Go service')
        process = await asyncio.create_subprocess_exec(
            str(ROOT / 'bin' / 'app'),
            *args,
            env={**service_env, **(env or {})},
            stdout=asyncio.subprocess.PIPE,
            stderr=asyncio.subprocess.STDOUT,
        )
        output, _ = await process.communicate()
        assert process.returncode == exit_code, output.decode()
        return output.decode()

    return run


@pytest.fixture
def wait_for():
    """Waits for background work: await wait_for(lambda: select('...'))."""

    async def wait(check, timeout=3.0):
        deadline = time.monotonic() + timeout
        while True:
            result = check()
            if result or time.monotonic() > deadline:
                return result
            await asyncio.sleep(0.02)

    return wait
