import asyncio
import json
import pathlib
import signal
import socket

import pytest

pytestmark = pytest.mark.go_only('the site had this part before, not the old backend')

HASH_A, HASH_B = 'a' * 64, 'b' * 64
OPENAI_PAGE = 'https://developers.openai.com/api/docs/pricing'
PRICES = """### Standard pricing data

| Model | Input | Output |
| --- | --- | --- |
| gpt-6.3-astra | ${price} | $40.00 |
"""
RELEASES = """
INSERT INTO model_releases (id, vendor, model, version, slug, released_at, source_url) VALUES
  ('release-1', 'OpenAI', 'GPT-6.4', 'Astra', 'gpt-6-4-astra', '2026-12-30T00:00:00Z', 'https://example.com')
"""


def model(family, name, lab='OpenAI', **changes):
    metrics = {'intelligence': 64, 'tokens': 100, 'tokensTotal': 2000, 'cost': 0.5, 'costTotal': 50, 'time': None}
    return {
        'family': family,
        'name': name,
        'labName': lab,
        'released': '2026-12-11',
        'open': False,
        'effortLabel': 'max',
        'context': 1000000,
        'inputPrice': 8,
        'outputPrice': 40,
        **metrics,
        'code': {**metrics, 'intelligence': 55},
        **changes,
    }


ASTRA = model('gpt-6-3-astra', 'GPT-6.3 Astra')
OTHERS = [model(f'model-{i}', f'Model {i}', 'Lab') for i in range(10)]


def sample(family, name, vendor, tier, **changes):
    return {
        'name': name,
        'slug': family,
        'vendor': vendor,
        'released': '2026-12-11',
        'open': False,
        'context': 1000000,
        'inputPrice': 8,
        'outputPrice': 40,
        'tier': tier,
        'full': {'max': [64, 100, 2000, 0.5, 50, None]},
        'code': {'max': [55, 100, 2000, 0.5, 50, None]},
        **changes,
    }


ASTRA_SAMPLE = sample(
    'gpt-6-3-astra', 'GPT-6.3 Astra', 'OpenAI', 'Large',
    analysis=[{'version': 5, 'effort': 'max', 'score': 60, 'cost': 1.5}],
    metricsSource='https://artificialanalysis.ai/leaderboards/models',
    pricingSource=OPENAI_PAGE,
    context=1050000,
    contextSource='https://developers.openai.com/api/docs/models/gpt-6.3-astra',
)


@pytest.fixture
def source(mockserver):
    """Remote services of a check. A test changes the fields between checks."""

    class Source:
        models = [ASTRA, *OTHERS]
        fetched_at = '2026-12-12T23:32:40.347Z'
        hash = HASH_A
        status = 200
        price = '8.00'
        keys = []

        def script(self):
            data = {'fetchedAt': self.fetched_at, 'sourceHash': self.hash, 'models': self.models}
            body = json.dumps(data).replace('{"fetchedAt"', '{fetchedAt', 1).replace('false', '!1').replace('0.5', '.5')
            return 'var a=' + body + ',b={"gpt-6-3-astra":{tier:`Large`}},c=Object.keys(b),d={};'

    source = Source()

    @mockserver.handler('/measurements/')
    async def _page(request):
        return mockserver.make_response('<script type="module" src="/assets/index-a_b.js"></script>', source.status)

    @mockserver.handler('/measurements/assets/index-a_b.js')
    async def _script(request):
        return mockserver.make_response(source.script())

    @mockserver.handler('/benchmark-openai/api/docs/pricing.md')
    async def _prices(request):
        return mockserver.make_response(PRICES.replace('{price}', source.price))

    @mockserver.handler('/benchmark-openai/api/docs/models/gpt-6.3-astra.md')
    async def _context(request):
        return mockserver.make_response('Model ID: `gpt-6.3-astra`\n- 1,050,000 context window')

    @mockserver.handler('/benchmark-anthropic', prefix=True)
    async def _anthropic(request):
        return mockserver.make_response('', 503)

    @mockserver.handler('/benchmark-google', prefix=True)
    async def _google(request):
        return mockserver.make_response('nothing that we know')

    @mockserver.json_handler('/benchmark-analysis/api/v2/language/models/free')
    async def _analysis(request):
        source.keys.append(request.headers['x-api-key'])
        row = {
            'model_creator': {'name': 'OpenAI'},
            'evaluations': {'artificial_analysis_intelligence_index': 60},
            'artificial_analysis_intelligence_index_cost': {'cost_per_task': {'total_cost': 1.5}},
        }
        return {
            'intelligence_index_version': 5,
            'pagination': {'page': 1, 'total_pages': 1, 'has_more': False},
            'data': [{'name': 'GPT-6.3 Astra (Max)', **row}, {'name': 'GPT-6.4 Astra', **row}],
        }

    return source


SOURCES = [
    {'name': 'Slopalytics', 'url': 'https://slopalytics.com/', 'status': 'ok', 'count': 11},
    {'name': 'OpenAI', 'url': OPENAI_PAGE, 'status': 'ok', 'count': 1},
    {
        'name': 'Anthropic',
        'url': 'https://platform.claude.com/docs/en/models/overview',
        'status': 'error',
        'count': 0,
        'detail': 'Source unavailable or invalid response',
    },
    {
        'name': 'Google',
        'url': 'https://aistudio.google.com/docs/pricing',
        'status': 'error',
        'count': 0,
        'detail': 'No matching rows',
    },
    {
        'name': 'Artificial Analysis',
        'url': 'https://artificialanalysis.ai/leaderboards/models',
        'status': 'ok',
        'count': 1,
    },
]


@pytest.fixture
def refresh(service_client, bot_auth):
    async def run():
        return await service_client.post('/api/benchmarks/refresh', headers=bot_auth)

    return run


@pytest.fixture
def snapshot(service_client):
    async def read():
        response = await service_client.get('/api/benchmarks/snapshot')
        assert response.status == 200
        return response.json()['snapshot']

    return read


@pytest.fixture
def monitor(service_client, bot_auth):
    async def read():
        response = await service_client.get('/api/admin/benchmark-monitor', headers=bot_auth)
        assert response.status == 200
        assert response.headers['Cache-Control'] == 'private, no-store'
        return response.json()

    return read


async def test_nothing_is_published(service_client, monitor):
    response = await service_client.get('/api/benchmarks/snapshot')

    assert response.status == 200
    assert response.json() == {'snapshot': None}
    assert await monitor() == []


@pytest.mark.pgsql('blog_app', queries=[RELEASES])
async def test_first_check(source, refresh, snapshot, monitor, select):
    source.models = [*source.models, model('gpt-6-3-astra', 'GPT-6.3 Astra', effortLabel='turbo')]

    response = await refresh()

    sources = [*SOURCES[:-1], {**SOURCES[-1], 'count': 2}]
    assert response.status == 200
    assert response.json() == {
        'changed': True,
        'skippedEfforts': ['turbo'],
        'fetchedAt': '2026-12-12T23:32:40.347Z',
        'families': 11,
        'sources': sources,
    }

    published = await snapshot()
    day = published['observedAt'][:10]
    trend = {'date': day, 'score': 64, 'cost': 0.5, 'codeCost': 0.5, 'inputPrice': 8, 'outputPrice': 40}
    waiting = sample(
        'catalog-release-gpt-6-4-astra', 'GPT-6.4 Astra', 'OpenAI', 'Other',
        released='2026-12-30', context=None, inputPrice=None, outputPrice=None, full={}, code={},
        analysis=[{'version': 5, 'effort': 'Default', 'score': 60, 'cost': 1.5}],
        metricsSource='https://artificialanalysis.ai/leaderboards/models',
    )
    assert published == {
        'fetchedAt': '2026-12-12T23:32:40.347Z',
        'sourceHash': HASH_A,
        'observedAt': published['observedAt'],
        'publishedAt': published['publishedAt'],
        'samples': [
            {**ASTRA_SAMPLE, 'pricingDate': day},
            *(sample(f'model-{i}', f'Model {i}', 'Lab', 'Other') for i in range(10)),
        ],
        'supplements': [waiting],
        'featuredKeys': ['openai:gpt6.3astra', 'openai:gpt6.4astra'],
        'trends': [{**trend, 'slug': slug} for slug in ['gpt-6-3-astra', *(f'model-{i}' for i in range(10))]],
        'history': [],
    }

    [entry] = await monitor()
    assert entry == {
        'checkedAt': entry['checkedAt'],
        'status': 'changed',
        'published': True,
        'lastPublishedAt': published['publishedAt'],
        'fetchedAt': '2026-12-12T23:32:40.347Z',
        'families': 11,
        'added': ['GPT-6.3 Astra', *(f'Model {i}' for i in range(10))],
        'sources': sources,
    }
    assert select('SELECT source_hash FROM benchmark_snapshots') == [{'source_hash': HASH_A}]
    assert source.keys[-1] == 'analysis-key'


async def test_next_checks(source, refresh, snapshot, monitor, select):
    assert (await refresh()).json()['changed'] is True
    first = await snapshot()

    again = await refresh()
    assert again.status == 200
    assert again.json() == {
        'changed': False,
        'skippedEfforts': [],
        'fetchedAt': source.fetched_at,
        'families': 11,
        'sources': SOURCES,
    }
    assert await snapshot() == first

    source.hash, source.fetched_at, source.price = HASH_B, '2026-12-13T23:32:40.347Z', '7.00'
    source.models = [*source.models[:-1], model('new', 'New model', 'Lab')]
    assert (await refresh()).json()['changed'] is True

    second = await snapshot()
    assert second['retiredKeys'] == {'model-9': 'lab:model9'}
    assert second['history'] == [
        {
            'date': second['observedAt'],
            'name': 'GPT-6.3 Astra',
            'slug': 'gpt-6-3-astra',
            'metric': 'inputPrice',
            'before': 8,
            'after': 7,
        },
        {'date': second['observedAt'], 'name': 'New model', 'slug': 'new', 'metric': 'added'},
    ]
    assert [point['slug'] for point in second['trends'] if point.get('removed')] == ['model-9']

    entries = await monitor()
    assert [(entry['status'], entry['published'], entry['added']) for entry in entries[:2]] == [
        ('changed', True, ['New model']),
        ('unchanged', False, []),
    ]
    assert entries[1]['lastPublishedAt'] == first['publishedAt']
    assert len(select('SELECT id FROM benchmark_snapshots')) == 2


async def test_measurements_do_not_load(source, refresh, snapshot, monitor):
    source.status = 500
    response = await refresh()
    assert response.status == 502
    assert response.json() == {
        'success': False,
        'message': 'Slopalytics unavailable',
        'error': 'Slopalytics unavailable',
        'changed': False,
    }
    assert await snapshot() is None

    source.status = 200
    await refresh()
    source.status, source.price = 500, '5.00'
    response = await refresh()

    # An official price is published even without new measurements.
    assert response.status == 502
    assert response.json()['changed'] is True
    assert (await snapshot())['samples'][0]['inputPrice'] == 5
    latest, _, first = await monitor()
    assert (latest['status'], latest['published'], latest['error']) == ('failed', True, 'Slopalytics unavailable')
    assert latest['sources'][0] == {**SOURCES[0], 'status': 'error', 'count': 0, 'detail': 'Using previous measurements'}
    assert first == {
        'checkedAt': first['checkedAt'],
        'status': 'failed',
        'published': False,
        'families': 0,
        'added': [],
        'sources': [{**SOURCES[0], 'status': 'error', 'count': 0}],
        'error': 'Slopalytics unavailable',
    }


@pytest.mark.parametrize('models', [
    pytest.param([ASTRA, *OTHERS[:5]], id='half of the models'),
    pytest.param([{**ASTRA, 'cost': None}, *OTHERS], id='a flagship without a cost'),
    pytest.param([{**ASTRA, 'name': 'Another'}, *OTHERS], id='another model behind a slug'),
])
async def test_incomplete_data_is_refused(source, refresh, snapshot, monitor, models):
    await refresh()
    before = await snapshot()
    source.models, source.hash, source.fetched_at = models, HASH_B, '2026-12-13T23:32:40.347Z'

    response = await refresh()

    assert response.status == 503
    assert response.json() == {
        'success': False,
        'message': 'Validating and publishing',
        'error': 'Validating and publishing',
    }
    assert await snapshot() == before
    latest = (await monitor())[0]
    assert (latest['status'], latest['published'], latest['error']) == ('failed', False, 'Validating and publishing')
    assert latest['lastPublishedAt'] == before['publishedAt']


async def test_one_check_at_a_time(source, refresh, mockserver, select):
    started, finish = asyncio.Event(), asyncio.Event()

    @mockserver.handler('/measurements/')
    async def _slow_page(request):
        started.set()
        await finish.wait()
        return mockserver.make_response('', 500)

    first = asyncio.create_task(refresh())
    await started.wait()
    second = await refresh()
    finish.set()

    assert second.status == 409
    assert second.json() == {'success': False, 'message': 'Refresh in progress', 'error': 'Refresh in progress'}
    assert (await first).status == 502
    assert len(select('SELECT checked_at FROM benchmark_attempts')) == 1


async def test_shutdown_during_check(service_client, service_env, bot_auth, create_service_client, mockserver, monitor):
    """A deploy must not wait for a source that does not answer."""
    started, finish = asyncio.Event(), asyncio.Event()

    @mockserver.handler('/measurements/')
    async def _slow_page(request):
        started.set()
        await finish.wait()
        return mockserver.make_response('', 500)

    with socket.socket() as free:
        free.bind(('127.0.0.1', 0))
        port = free.getsockname()[1]
    binary = pathlib.Path(__file__).parents[2] / 'bin' / 'app'
    service = await asyncio.create_subprocess_exec(
        str(binary), env={**service_env, 'HTTP_LISTEN_ADDRESS': f'127.0.0.1:{port}'}, stdout=asyncio.subprocess.DEVNULL,
    )
    try:
        for _ in range(100):
            try:
                _, writer = await asyncio.open_connection('127.0.0.1', port)
                writer.close()
                break
            except OSError:
                await asyncio.sleep(0.05)
        client = create_service_client(f'http://127.0.0.1:{port}/')
        check = asyncio.create_task(client.post('/api/benchmarks/refresh', headers=bot_auth))
        await asyncio.wait_for(started.wait(), 5)

        service.send_signal(signal.SIGTERM)
        response = await asyncio.wait_for(check, 5)

        assert response.status == 503
        assert response.json()['message'] == 'The service is stopping'
        assert await asyncio.wait_for(service.wait(), 5) == 0
    finally:
        finish.set()
        if service.returncode is None:
            service.kill()
            await service.wait()

    [entry] = await monitor()
    assert (entry['status'], entry['error']) == ('failed', 'The service is stopping')


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_admin_only(service_client, auth, select, role, status):
    headers = auth(role) if role else {}

    assert (await service_client.post('/api/benchmarks/refresh', headers=headers)).status == status
    assert (await service_client.get('/api/admin/benchmark-monitor', headers=headers)).status == status
    assert select('SELECT checked_at FROM benchmark_attempts') == []


async def test_import(run_command, source, refresh, snapshot, tmp_path):
    exported = {
        'publications': [{'checkedAt': '2026-12-12T10:00:00.000Z', 'status': 'changed'}],
        'publishedAt': '2026-12-12T10:00:00.000Z',
        'observedAt': '2026-12-12T10:00:00.000Z',
        'fetchedAt': '2026-12-12T09:00:00.000Z',
        'sourceHash': HASH_B,
        'samples': [
            {**ASTRA_SAMPLE, 'pricingDate': '2026-11-01'},
            *(sample(f'model-{i}', f'Model {i}', 'Lab', 'Other') for i in range(10)),
        ],
        'retiredKeys': {'gone': 'lab:gone'},
        'featuredKeys': ['openai:gpt6.3astra'],
        'trends': [{
            'date': '2026-06-01', 'slug': 'gpt-6-3-astra', 'score': 60, 'cost': None,
            'codeCost': None, 'inputPrice': 9, 'outputPrice': 45,
        }],
        'history': [{'date': '2026-12-10T10:00:00.000Z', 'name': 'Model 1', 'slug': 'model-1', 'metric': 'added'}],
    }
    path = tmp_path / 'latest.json'
    path.write_text(json.dumps(exported))
    # The first check can happen before the import. The imported history must win.
    await refresh()

    output = await run_command('import-benchmarks', str(path))

    assert output.splitlines()[-1] == 'Imported 11 models, 1 changes and 1 trend points'
    exported.pop('publications')
    assert await snapshot() == exported

    await refresh()
    merged = await snapshot()
    assert merged['trends'][0] == exported['trends'][0]
    assert merged['retiredKeys'] == {'gone': 'lab:gone'}
    assert merged['samples'][0]['pricingDate'] == '2026-11-01'


@pytest.mark.parametrize('change, reason', [
    ({'pricingSource': 'javascript:alert(1)', 'pricingDate': '2026-12-12'}, 'wrong source'),
    ({'full': {'turbo': [64, 100, 2000, 0.5, 50, None]}}, 'unknown mode'),
])
async def test_import_refuses_bad_file(run_command, source, refresh, snapshot, tmp_path, change, reason):
    await refresh()
    before = await snapshot()
    path = tmp_path / 'latest.json'
    path.write_text(json.dumps({**before, 'samples': [{**before['samples'][0], **change}, *before['samples'][1:]]}))

    output = await run_command('import-benchmarks', str(path), exit_code=1)

    assert reason in output
    assert await snapshot() == before
