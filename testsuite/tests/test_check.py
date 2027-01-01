import pytest


async def test_ready(run_command):
    assert 'The service is ready to start' in await run_command('check')


@pytest.mark.parametrize(
    'variable, value, reason',
    [
        ('PD_COLLECTION_ENABLED', '1', 'cannot unmarshal !!int `1` into bool'),
        ('JWT_REFRESH_EXPIRES_IN', '1 week', 'parse duration "1 week"'),
        ('FINANCE_PERSONAL_RULES', '{"own": 1}', 'parse personal rules'),
        ('HTTP_LISTEN_ADDRESS', '7272', 'HTTP_LISTEN_ADDRESS: address 7272: missing port in address'),
        ('DATABASE_URL', 'postgresql://postgres:postgres@127.0.0.1:1/blog_app', 'migrate blog_app: connect'),
        ('DOGS_DATABASE_URL', 'postgresql://postgres:postgres@127.0.0.1:1/dogs_teacher', 'migrate dogs_teacher: connect'),
    ],
    ids=['flag', 'lifetime', 'rules', 'address', 'blog database', 'booking database'],
)
async def test_mistake_in_environment(run_command, variable, value, reason):
    output = await run_command('check', exit_code=1, env={variable: value})

    assert reason in output
