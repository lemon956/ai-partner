"""Run only through scripts/test-gnome-calendar.sh; never touch the user's session."""
import datetime as dt
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import uuid

fixture = os.environ.get('PARTNER_GNOME_TEST_ROOT', '')
assert fixture.startswith('/tmp/partner-gnome.'), 'Use the isolated test wrapper'
assert all(os.environ.get(key, '').startswith(fixture + '/') for key in ['XDG_CONFIG_HOME', 'XDG_DATA_HOME', 'XDG_CACHE_HOME'])
helper = Path(__file__).with_name('calendar.py')
spec = importlib.util.spec_from_file_location('calendar_adapter', helper)
adapter = importlib.util.module_from_spec(spec)
spec.loader.exec_module(adapter)
registry = adapter.EDataServer.SourceRegistry.new_sync(None)
calendar_id = 'partner-fixture-' + uuid.uuid4().hex
source = adapter.EDataServer.Source.new_with_uid(calendar_id, None)
source.set_display_name('Partner isolated fixture')
source.get_extension(adapter.EDataServer.SOURCE_EXTENSION_CALENDAR).set_backend_name('local')
registry.commit_source_sync(source, None)

def invoke(value):
    process = subprocess.run(['/usr/bin/python3', str(helper)], input=json.dumps(value), capture_output=True, text=True, timeout=30)
    reply = json.loads(process.stdout)
    assert reply['ok'], reply
    return reply['result']

assert any(c['id'] == calendar_id and c['writable'] for c in invoke({'action': 'authorize'}))
start = dt.datetime.now(dt.timezone.utc).replace(microsecond=0) + dt.timedelta(hours=2)
event = {'title': '中文，分号；与换行', 'description': 'line1\nline2', 'starts_at': start.isoformat(), 'ends_at': (start + dt.timedelta(hours=1)).isoformat(), 'timezone': 'UTC', 'location': 'fixture', 'remind_before_minutes': 10}
value = {'action': 'upsert', 'calendar_id': calendar_id, 'marker': 'partner:fixture-1', 'event': event}
first = invoke(value)
assert invoke(value) == first, 'Retry created a duplicate'
items = invoke({'action': 'list', 'calendar_id': calendar_id, 'from': (start - dt.timedelta(days=1)).isoformat(), 'to': (start + dt.timedelta(days=1)).isoformat()})
assert len(items) == 1 and items[0]['title'] == event['title'] and items[0]['marker'] == value['marker'], items
event.update(external_id=first['external_id'], title='updated')
invoke(value)
value['action'] = 'delete'
invoke(value)
invoke(value)
print('GNOME isolated create, retry, read, update and delete passed')
