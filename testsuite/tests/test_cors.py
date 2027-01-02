import pytest

PATH = '/api/settings/public'


@pytest.mark.parametrize(
    'origin',
    [
        'https://aifirst.us.com',
        'https://teacher.dog',
        'https://dogs-teacher.vercel.app',
        'https://dogs-teacher-git-main-sh0nyits-projects.vercel.app',
        'http://localhost:3033',
    ],
)
async def test_own_site(service_client, origin):
    response = await service_client.get(PATH, headers={'Origin': origin})

    assert response.headers['Access-Control-Allow-Origin'] == origin
    assert response.headers['Access-Control-Allow-Credentials'] == 'true'


@pytest.mark.parametrize('origin', ['https://example.com', 'https://teacher.dog.example.com'])
async def test_another_site(service_client, origin):
    response = await service_client.get(PATH, headers={'Origin': origin})

    assert 'Access-Control-Allow-Origin' not in response.headers
