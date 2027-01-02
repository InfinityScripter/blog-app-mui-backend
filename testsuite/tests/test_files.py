import aiohttp
import pytest

PNG = b'\x89PNG\r\n\x1a\n' + b'picture'
LIMIT = 5 * 1024 * 1024
NO_IMAGE = 'No valid image uploaded (allowed: JPEG, PNG, WebP, GIF, AVIF)'


def form(data, content_type='image/png', filename='my cover.png', field='file'):
    result = aiohttp.FormData(quote_fields=False)
    result.add_field('title', 'text before the file')
    result.add_field(field, data, content_type=content_type, filename=filename)
    return result


@pytest.fixture
def add_file(pgsql, create_user):
    def add(content_type='image/png', name='cover.png', owner='owner'):
        create_user(owner)
        pgsql['blog_app'].cursor().execute(
            'INSERT INTO files (id, filename, originalname, mimetype, size, data, user_id) '
            "VALUES ('file-1', 'unique.png', %s, %s, %s, %s, %s)",
            [name, content_type, len(PNG), PNG, owner],
        )

    return add


async def test_upload_and_show(service_client, auth, select):
    response = await service_client.post('/api/upload', data=form(PNG), headers=auth('user', 'user-1'))

    assert response.status == 200
    [row] = select('SELECT id, filename, originalname, mimetype, size, data, user_id FROM files')
    assert bytes(row.pop('data')) == PNG
    assert row['filename'].endswith('.png')
    assert row == {
        'id': row['id'],
        'filename': row['filename'],
        'originalname': 'my cover.png',
        'mimetype': 'image/png',
        'size': len(PNG),
        'user_id': 'user-1',
    }
    assert response.json() == {
        'message': 'File uploaded successfully',
        'file': {'name': row['filename'], 'path': f'/api/file/{row["id"]}', 'id': row['id']},
    }

    shown = await service_client.get(response.json()['file']['path'])
    assert shown.status == 200
    assert shown.content == PNG
    assert shown.headers['Content-Type'] == 'image/png'
    assert shown.headers['Content-Length'] == str(len(PNG))
    assert shown.headers['X-Content-Type-Options'] == 'nosniff'
    assert shown.headers['Content-Disposition'] == 'inline; filename="my%20cover.png"'


async def test_upload_repairs_broken_name(service_client, auth, select):
    body = (
        b'--x\r\nContent-Disposition: form-data; name="file"; filename="caf\xe9.png"\r\n'
        b'Content-Type: image/png\r\n\r\n' + PNG + b'\r\n--x--\r\n'
    )
    response = await service_client.post(
        '/api/upload', data=body, headers={**auth('user'), 'Content-Type': 'multipart/form-data; boundary=x'}
    )

    assert response.status == 200
    assert select('SELECT originalname FROM files') == [{'originalname': 'caf\ufffd.png'}]


async def test_unchanged_file_is_not_sent_again(service_client, add_file, pgsql):
    add_file()
    tag = (await service_client.get('/api/file/file-1')).headers['ETag']

    # A proxy may mark the tag as weak, and a browser may send several tags.
    for known in (tag, f'W/{tag}', f'"other", {tag}', '*'):
        response = await service_client.get('/api/file/file-1', headers={'If-None-Match': known})
        assert response.status == 304
        assert response.content == b''
        assert response.headers['ETag'] == tag

    for other in ('"other"', ''):
        response = await service_client.get('/api/file/file-1', headers={'If-None-Match': other})
        assert response.status == 200
        assert response.content == PNG

    pgsql['blog_app'].cursor().execute('DELETE FROM files')
    response = await service_client.get('/api/file/file-1', headers={'If-None-Match': tag})
    assert response.status == 404


async def test_upload_limit(service_client, auth, select):
    headers = auth('user')

    largest = await service_client.post('/api/upload', data=form(PNG.ljust(LIMIT, b'.')), headers=headers)
    assert largest.status == 200

    refused = await service_client.post('/api/upload', data=form(PNG.ljust(LIMIT + 1, b'.')), headers=headers)
    assert refused.status == 413
    assert refused.json()['message'] == 'File too large (max 5 MB)'
    assert select('SELECT size FROM files') == [{'size': LIMIT}]


@pytest.mark.parametrize('data', [
    form(b'<svg onload="alert(1)"/>', 'image/svg+xml', 'x.svg'),
    form(b'<html>', 'text/html', 'x.html'),
    form(PNG, field='picture'),
])
async def test_upload_refuses(service_client, auth, select, data):
    response = await service_client.post('/api/upload', data=data, headers=auth('user'))

    assert response.status == 400
    assert response.json()['message'] == NO_IMAGE
    assert select('SELECT id FROM files') == []


@pytest.mark.go_only('the old backend trusts the declared type')
async def test_upload_refuses_page_that_pretends_to_be_picture(service_client, auth, select):
    response = await service_client.post('/api/upload', data=form(b'<html><script>'), headers=auth('user'))

    assert response.status == 400
    assert response.json() == {'success': False, 'message': NO_IMAGE}
    assert select('SELECT id FROM files') == []


async def test_upload_broken_form(service_client, auth):
    response = await service_client.post(
        '/api/upload',
        data=b'no boundary here',
        headers={**auth('user'), 'Content-Type': 'multipart/form-data; boundary=x'},
    )

    assert response.status == 400


@pytest.mark.parametrize('content_type', ['text/html', 'image/svg+xml'])
async def test_unsafe_type_is_download(service_client, add_file, content_type):
    add_file(content_type, 'a"b.html')
    response = await service_client.get('/api/file/file-1')

    assert response.status == 200
    assert response.content == PNG
    assert response.headers['Content-Type'] == 'application/octet-stream'
    assert response.headers['X-Content-Type-Options'] == 'nosniff'
    assert response.headers['Content-Disposition'] == 'attachment; filename="a%22b.html"'


async def test_unknown_file(service_client, auth):
    for response in (
        await service_client.get('/api/file/unknown'),
        await service_client.delete('/api/file/delete', params={'id': 'unknown'}, headers=auth('user')),
    ):
        assert response.status == 404
        assert response.json()['message'] == 'File not found'


async def test_delete(service_client, add_file, auth, select):
    add_file(owner='user-1')
    response = await service_client.delete(
        '/api/file/delete', params={'id': 'file-1'}, headers=auth('user', 'user-1', create=False)
    )

    assert response.status == 200
    assert response.json() == {'message': 'File deleted successfully'}
    assert select('SELECT id FROM files') == []


@pytest.mark.parametrize('role', ['user', 'admin'])
async def test_delete_only_own(service_client, add_file, auth, select, role):
    add_file()
    response = await service_client.delete('/api/file/delete', params={'id': 'file-1'}, headers=auth(role))

    assert response.status == 403
    assert response.json()['message'] == 'Нет доступа к удалению данного файла'
    assert select('SELECT id FROM files') == [{'id': 'file-1'}]


async def test_delete_without_id(service_client, auth):
    response = await service_client.delete('/api/file/delete', headers=auth('user'))

    assert response.status == 400
    assert response.json()['message'] == 'Invalid file id'


async def test_needs_user(service_client, add_file, select):
    add_file()

    assert (await service_client.post('/api/upload', data=form(PNG))).status == 401
    assert (await service_client.delete('/api/file/delete', params={'id': 'file-1'})).status == 401
    assert select('SELECT id FROM files') == [{'id': 'file-1'}]
