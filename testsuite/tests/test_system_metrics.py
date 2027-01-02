import os
import platform
import re
import socket

import pytest

PATH = '/api/admin/system-metrics'


def near(value, share=0.1):
    return pytest.approx(value, rel=share)


async def test_metrics(service_client, auth, pytestconfig):
    response = await service_client.get(PATH, headers=auth('admin'))

    assert response.status == 200
    body = response.json()
    assert body['success'] is True
    data = body['data']
    assert set(data) == {'host', 'cpu', 'memory', 'disk', 'process', 'database'}

    host = data['host']
    with open('/proc/uptime') as file:
        uptime = float(file.read().split()[0])
    assert re.fullmatch(r'\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z', host.pop('timestamp'))
    assert host.pop('uptimeSeconds') == pytest.approx(uptime, abs=3)
    assert host == {
        'hostname': socket.gethostname(),
        'platform': 'linux',
        'kernel': platform.release(),
        'distro': platform.freedesktop_os_release()['PRETTY_NAME'],
    }

    cpu = data['cpu']
    assert set(cpu) == {'cores', 'loadAvg', 'usagePercent'}
    assert cpu['cores'] >= 1
    assert len(cpu['loadAvg']) == 3
    assert 0 <= cpu['usagePercent'] <= 100

    memory = data['memory']
    assert memory['totalBytes'] == os.sysconf('SC_PHYS_PAGES') * os.sysconf('SC_PAGE_SIZE')
    assert memory['usedBytes'] == memory['totalBytes'] - memory['availableBytes']
    assert memory['usedPercent'] == round(memory['usedBytes'] / memory['totalBytes'] * 100, 1)
    swap = memory.pop('swap')
    assert swap is None or set(swap) == {'totalBytes', 'usedBytes', 'usedPercent'}
    assert set(memory) == {'totalBytes', 'usedBytes', 'availableBytes', 'usedPercent'}

    disk = data['disk']
    stat = os.statvfs('/')
    assert disk['mount'] == '/'
    assert disk['totalBytes'] == stat.f_blocks * stat.f_frsize
    assert disk['usedBytes'] == near((stat.f_blocks - stat.f_bfree) * stat.f_frsize)
    assert disk['availableBytes'] == near(stat.f_bavail * stat.f_frsize)
    assert disk['usedPercent'] == pytest.approx(
        disk['usedBytes'] / (disk['usedBytes'] + disk['availableBytes']) * 100, abs=0.06
    )
    assert set(disk) == {'mount', 'totalBytes', 'usedBytes', 'availableBytes', 'usedPercent', 'inodesUsedPercent'}

    process = data['process']
    prefix = 'v' if pytestconfig.option.backend == 'node' else 'go'
    assert process['nodeVersion'].startswith(prefix)
    with open(f'/proc/{process["pid"]}/statm') as file:
        resident = int(file.read().split()[1]) * os.sysconf('SC_PAGE_SIZE')
    assert process['rssBytes'] == near(resident, 0.5)
    assert 0 < process['heapUsedBytes'] <= process['heapTotalBytes'] <= process['rssBytes'] * 2
    assert process['uptimeSeconds'] >= 0
    assert len(process) == 6

    database = data['database']
    assert set(database) == {'sizeBytes', 'activeConnections'}
    assert database['sizeBytes'] > 1_000_000
    assert database['activeConnections'] >= 1


@pytest.mark.parametrize('role, status', [(None, 401), ('user', 403)])
async def test_admin_only(service_client, auth, role, status):
    response = await service_client.get(PATH, headers=auth(role) if role else {})

    assert response.status == status
    assert response.json()['success'] is False
