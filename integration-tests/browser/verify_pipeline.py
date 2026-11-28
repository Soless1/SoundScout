"""Check duplicate delivery and crash recovery on the local demo stack.

Run after e2e.py. Intentionally kills ONLY the scout service, then starts it.
Do not run against a live source or while another person is using the demo.
"""

import base64
import json
import subprocess
import time
import urllib.parse
import urllib.request
from pathlib import Path

from e2e import api, await_value

ROOT = Path(__file__).resolve().parents[2]
REPORT = ROOT / '.qa' / 'e2e.json'


def compose(*args, data=None):
    result = subprocess.run(['docker', 'compose', *args], input=data, capture_output=True, cwd=ROOT, timeout=45)
    if result.returncode:
        raise RuntimeError(result.stderr.decode('utf-8', errors='replace'))
    return result.stdout.decode('utf-8', errors='replace')


def query(sql, job_id):
    params = urllib.parse.urlencode({'param_job': job_id, 'output_format_json_quote_64bit_integers': '0'})
    request = urllib.request.Request('http://127.0.0.1:8123/?' + params, data=(sql + ' FORMAT JSONEachRow').encode())
    request.add_header('Authorization', 'Basic ' + base64.b64encode(b'soundscout:soundscout').decode())
    with urllib.request.urlopen(request, timeout=10) as response:
        return [json.loads(line) for line in response if line.strip()]


def main():
    assert api('/config')['source_mode'] == 'demo', 'Use a local demo stack'
    job_id = json.loads(REPORT.read_text(encoding='utf-8'))['job_id']
    assert job_id.isdigit()
    sql = 'SELECT count() AS rows, uniqExact(event_id) AS unique_events FROM soundscout.crawl_events WHERE job_id={job:UInt64}'
    before = query(sql, job_id)[0]
    stats_before = api('/jobs/' + job_id + '/statistics')
    event = query("SELECT * FROM soundscout.crawl_events WHERE job_id={job:UInt64} AND event_type='track_processed' LIMIT 1", job_id)[0]
    payload = ((json.dumps(event) + '\n') * 2).encode()
    compose('exec', '-T', 'kafka', '/opt/kafka/bin/kafka-console-producer.sh', '--bootstrap-server', 'kafka:9092', '--topic', 'soundscout.events', data=payload)
    await_value(lambda: query(sql, job_id)[0]['rows'] >= before['rows'] + 2, 'duplicate ingestion')
    after = query(sql, job_id)[0]
    assert after['unique_events'] == before['unique_events']
    stats_after = api('/jobs/' + job_id + '/statistics')
    for key in ('intervals', 'request_errors', 'average_request_ms', 'max_request_ms'):
        assert stats_before['analytics'][key] == stats_after['analytics'][key], key
    active = api('/jobs', {'tags': ['independent'], 'track_limit': 240})
    active_id = active['id']
    assert active_id.isdigit()
    api('/jobs/' + active_id + '/start', {})
    await_value(lambda: api('/jobs/' + active_id)['processed_tracks'] >= 5, 'initial saved results')
    compose('kill', '-s', 'SIGKILL', 'scout')
    saved_count = int(compose('exec', '-T', 'postgres', 'psql', '-U', 'soundscout', '-d', 'soundscout', '-At', '-c', 'SELECT count(*) FROM soundscout.job_items WHERE job_id=' + active_id).strip())
    compose('up', '-d', 'scout')
    def recovered_job():
        try:
            item = api('/jobs/' + active_id)
            return item if item['status'] == 'failed' else None
        except OSError:
            return None
    recovered = await_value(recovered_job, 'application recovery')
    assert recovered['processed_tracks'] == saved_count
    assert recovered['error_message'] == 'Приложение перезапущено во время поиска'
    assert api('/jobs/' + job_id) == stats_before['job']
    time.sleep(.3)
    assert api('/jobs/' + active_id)['processed_tracks'] == saved_count
    report = {'deduplication': {'job_id': job_id, 'before': before, 'after': after, 'analytics_unchanged': True}, 'recovery': {'job_id': active_id, 'status': recovered['status'], 'saved_tracks': saved_count, 'error_message': recovered['error_message']}}
    (ROOT / '.qa' / 'pipeline.json').write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding='utf-8')
    print(json.dumps(report, ensure_ascii=False, indent=2))


if __name__ == '__main__':
    main()
