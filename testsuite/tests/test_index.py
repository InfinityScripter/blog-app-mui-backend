import pytest


async def test_page(service_client):
    response = await service_client.get('/')

    assert response.status == 200
    assert response.headers['Content-Type'] == 'text/html; charset=utf-8'
    assert '<h1>blog-app-mui-backend</h1>' in response.text


async def test_head(service_client):
    response = await service_client.request('HEAD', '/')

    assert response.status == 200
    assert response.headers['Content-Type'] == 'text/html; charset=utf-8'
    assert response.text == ''


@pytest.mark.go_only('the previous page is written by hand')
async def test_page_lists_operations_of_all_specs(service_client):
    page = (await service_client.get('/')).text

    for title in ('Settings', 'Audit', 'News bot', 'LLM statistics', 'System metrics'):
        assert f'<h2>{title}</h2>' in page
    for method, path, access in [
        ('GET', '/api/settings/public', 'none'),
        ('POST', '/api/admin/bot/model', 'admin'),
    ]:
        assert (
            f'<span class="method">{method}</span> <code>{path}</code> <span class="access">{access}</span>' in page
        )
