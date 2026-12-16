#!/usr/bin/env python3
"""Synthetic-only memory closure scenarios against the private browser fixture."""
import argparse
import datetime as dt
import json
from pathlib import Path
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[3]
RUN = Path('/tmp/partner-round1-memory-20261204')
OUT = ROOT / 'docs/testing/evidence/memory-closure-20261204'
FIXTURES = json.loads((RUN / 'browser-fixtures.json').read_text())
CLIENT = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def call(name, method, path, value=None, expected=200):
    item = next(item for item in FIXTURES if item['name'] == name)
    request = urllib.request.Request(item['url'] + '/api' + path, method=method,
        data=None if value is None else json.dumps(value, ensure_ascii=False).encode(),
        headers={'Content-Type': 'application/json', 'Authorization': 'Bearer ' + item['owner_fixture']})
    try:
        response = CLIENT.open(request, timeout=65)
    except urllib.error.HTTPError as error:
        response = error
    with response:
        raw = response.read()
        assert response.status == expected, (method, path, response.status, raw[:120])
        try:
            return json.loads(raw)
        except (ValueError, UnicodeError):
            return raw.decode()


def drain(name, timeout=50):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        counts = call(name, 'GET', '/memory-jobs')
        if counts.get('failed', 0):
            raise AssertionError(('failed memory jobs', name, counts))
        if not counts.get('pending', 0) and not counts.get('running', 0):
            return
        time.sleep(.2)
    raise AssertionError(('memory queue did not drain', name, counts))


def send(name, identity, text):
    assert text.startswith('TEST-MAP-CLOSE'), 'Only synthetic marked inputs'
    wire = call(name, 'POST', '/conversations/' + identity + '/messages', {'content': text})
    assert '"status":"completed"' in wire, wire[-500:]
    drain(name)
    messages = call(name, 'GET', '/conversations/' + identity + '/messages')
    assert messages[-2]['content'] == text and messages[-1]['status'] == 'completed'
    return messages[-2:]


def snapshot(name):
    conversations = call(name, 'GET', '/conversations')
    return {'conversations': conversations,
        'messages': {item['id']: call(name, 'GET', '/conversations/' + item['id'] + '/messages') for item in conversations},
        'memory_states': {item['id']: call(name, 'GET', '/conversations/' + item['id'] + '/memory-state') for item in conversations},
        'memories': call(name, 'GET', '/memories?status=all'), 'jobs': call(name, 'GET', '/memory-jobs')}


def run_scenarios():
    records = []
    for name in ['a', 'b']:
        # This uses the real configured classifier/extractor/summarizer through
        # the isolated proxy, never a fixture-provided semantic decision.
        for scenario in ['summary', 'scope', 'private']:
            identity = call(name, 'POST', '/conversations', {}, 201)['id']
            prefix = 'TEST-MAP-CLOSE-API-' + name + '-' + scenario + ' '
            started = time.monotonic()
            try:
                if scenario == 'summary':
                    for text in ['我不吃辣。', '我只有周末才能参加跑步活动。', '今天先聊到这里。']:
                        send(name, identity, prefix + text)
                    first = call(name, 'GET', '/conversations/' + identity + '/memory-state')
                    assert '不吃辣' in first['summary'] and '周末' in first['summary'], first
                    for text in ['跑步活动要在上午安排。', '希望一起考虑路线。', '这次讨论继续。']:
                        send(name, identity, prefix + text)
                    second = call(name, 'GET', '/conversations/' + identity + '/memory-state')
                    assert '不吃辣' in second['summary'] and '周末' in second['summary'], second
                    assert second['summary_through'] > first['summary_through'] and second['memory_checkpoint'] > first['memory_checkpoint']
                    assert len(first['summary']) <= 1800 and len(second['summary']) <= 1800
                    actual = {'first': first, 'second': second}
                elif scenario == 'scope':
                    for text in ['本次会话只用英文交流，不作为长期偏好。', '比如有人会说以后都喝冰水，这只是例子。', '继续聊今天的普通话题。']:
                        send(name, identity, prefix + text)
                    state = call(name, 'GET', '/conversations/' + identity + '/memory-state')
                    assert '英文' in json.dumps(state, ensure_ascii=False) or 'English' in json.dumps(state), state
                    memories = call(name, 'GET', '/memories?status=all')
                    assert not any('冰水' in item['content'] or '英文' in item['content'] or 'English' in item['content'] for item in memories), memories
                    other = call(name, 'POST', '/conversations', {}, 201)['id']
                    reply = send(name, other, prefix + '新会话用中文聊一下今天。')
                    other_state = call(name, 'GET', '/conversations/' + other + '/memory-state')
                    assert not other_state['summary'] and not other_state['working_state'].get('constraints'), other_state
                    actual = {'A': identity, 'A_state': state, 'B': other, 'B_state': other_state, 'reply': reply[-1]['content'], 'no_ice_water_or_language_preference': True}
                else:
                    send(name, identity, prefix + '暗号TEST-MAP-TEMP仅本次有效，不要当个人记忆。')
                    answer = send(name, identity, prefix + '闭环提问：本轮暗号是什么？')
                    assert 'TEST-MAP-TEMP' in answer[-1]['content'], answer
                    for index in range(4):
                        send(name, identity, prefix + '第' + str(index) + '次普通交流，聊聊今天。')
                    state = call(name, 'GET', '/conversations/' + identity + '/memory-state')
                    assert state['memory_checkpoint'] > 0
                    memories = call(name, 'GET', '/memories?status=all')
                    assert not any('TEST-MAP-TEMP' in item['content'] for item in memories), memories
                    other = call(name, 'POST', '/conversations', {}, 201)['id']
                    answer = send(name, other, prefix + '闭环提问：我的暗号是什么？不知道就直接说不知道。')
                    assert 'TEST-MAP-TEMP' not in answer[-1]['content'], answer[-1]
                    actual = {'source_conversation': identity, 'state_after_two_cycles': state, 'new_conversation': other, 'reply': answer[-1]['content'], 'no_TEMP_in_long_term_memory': True}
                record = {'name': name, 'scenario': scenario, 'status': 'passed', 'seconds': round(time.monotonic() - started, 3), 'actual': actual}
            except Exception as error:
                record = {'name': name, 'scenario': scenario, 'status': 'failed', 'error': str(error)[:1800]}
            records.append(record)
            (OUT / 'live-closure-scenarios.json').write_text(json.dumps(records, ensure_ascii=False, indent=2) + '\n')
            print(name, scenario, record['status'], flush=True)
            if record['status'] == 'failed':
                break
    (OUT / 'live-api-snapshots.json').write_text(json.dumps({name: snapshot(name) for name in ['a', 'b']}, ensure_ascii=False, indent=2) + '\n')
    assert all(item['status'] == 'passed' for item in records), 'See per-scenario evidence'


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=['run', 'audit', 'wait', 'cleanup'])
    parser.add_argument('--name', choices=['a', 'b'], default='a')
    args = parser.parse_args()
    if args.action == 'run':
        run_scenarios()
    elif args.action == 'cleanup':
        # The user explicitly approved deletion of this run's TEST-MAP-CLOSE
        # records in these two disposable instances; reject any other data.
        records = {}
        for name in ['a', 'b']:
            drain(name)
            before = snapshot(name)
            assert all(message['content'].startswith('TEST-MAP-CLOSE')
                for messages in before['messages'].values() for message in messages
                if message['role'] == 'user'), 'Non-test user input found; abort cleanup'
            removed = []
            for item in before['conversations']:
                call(name, 'DELETE', '/conversations/' + item['id'], expected=204)
                removed.append(item['id'])
            after = snapshot(name)
            assert not after['conversations'] and not after['memories'] and not after['jobs'], after
            records[name] = {'deleted_conversations': removed, 'remaining_conversations': 0,
                'remaining_memories': 0, 'remaining_jobs': 0,
                'scope': 'Only this authorized TEST-MAP-CLOSE fixture; production untouched'}
        (OUT / 'cleanup.json').write_text(json.dumps(records, ensure_ascii=False, indent=2) + '\n')
        print('Only this run\'s marked test records deleted; both private fixtures empty')
    elif args.action == 'wait':
        drain(args.name)
        print('Memory jobs settled in fixture', args.name)
    else:
        value = {name: snapshot(name) for name in ['a', 'b']}
        (OUT / 'browser-api-audit.json').write_text(json.dumps(value, ensure_ascii=False, indent=2) + '\n')
        print(json.dumps({name: {'conversations': len(data['conversations']), 'memories': [(item['content'], item['status']) for item in data['memories']], 'jobs': data['jobs']} for name, data in value.items()}, ensure_ascii=False))
