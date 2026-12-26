#!/usr/bin/python3
"""JSON stdin/stdout adapter for the user's Evolution Data Server session."""
import json
import sys
import datetime as dt
import re
import gi

gi.require_version('EDataServer', '1.2')
gi.require_version('ECal', '2.0')
gi.require_version('ICalGLib', '3.0')
from gi.repository import EDataServer, ECal, ICalGLib, GLib

UTC = dt.timezone.utc

def stamp(value):
    return dt.datetime.fromtimestamp(value, UTC).isoformat().replace('+00:00', 'Z')

def parse(value):
    return dt.datetime.fromisoformat(value.replace('Z', '+00:00')).astimezone(UTC)

def escape(value):
    return str(value).replace('\\', '\\\\').replace('\r\n', '\n').replace('\r', '\n').replace('\n', '\\n').replace(';', '\\;').replace(',', '\\,')

# 展开日历文本中的折叠行，避免跨行的事件说明和自定义标记被拆成多个字段。
def unfold(value):
    # iCalendar allows folding only on UTF-8 boundaries.
    lines = []
    while len(value.encode('utf-8')) > 72:
        n = 1
        while len(value[:n+1].encode('utf-8')) <= 72:
            n += 1
        lines.append(value[:n]); value = ' ' + value[n:]
    lines.append(value)
    return '\r\n'.join(lines)

# 组装系统日历事件时转义用户文本，保持时间与事件标识能够被后续读取。
def component(event, uid, marker):
    start, end = parse(event['starts_at']), parse(event['ends_at'])
    lines = ['BEGIN:VEVENT', 'UID:' + escape(uid), 'DTSTAMP:' + dt.datetime.now(UTC).strftime('%Y%m%dT%H%M%SZ'),
             'DTSTART:' + start.strftime('%Y%m%dT%H%M%SZ'), 'DTEND:' + end.strftime('%Y%m%dT%H%M%SZ'),
             'SUMMARY:' + escape(event['title']), 'DESCRIPTION:' + escape(event.get('description', '') + '\n[' + marker + ']'),
             'LOCATION:' + escape(event.get('location', '')), 'X-PARTNER-TIMEZONE:' + escape(event.get('timezone', 'UTC'))]
    if event.get('remind_before_minutes') is not None:
        lines += ['BEGIN:VALARM', 'ACTION:DISPLAY', 'DESCRIPTION:' + escape(event['title']),
                  'TRIGGER:-PT%dM' % event['remind_before_minutes'], 'END:VALARM']
    lines += ['END:VEVENT']
    return ICalGLib.Component.new_from_string('\r\n'.join(unfold(v) for v in lines) + '\r\n')

# 将后端连接器的命令映射为 GNOME 本机日历操作，按账户选择目标并返回可核对的外部标识。
def execute(p):
    registry = EDataServer.SourceRegistry.new_sync(None)
    sources = registry.list_enabled(EDataServer.SOURCE_EXTENSION_CALENDAR)
    if p['action'] == 'authorize':
        result = []
        for source in sources:
            backend = source.get_extension(EDataServer.SOURCE_EXTENSION_CALENDAR).get_backend_name()
            # Birthdays are generated from contacts and cannot be edited as calendar events.
            if backend == 'contacts':
                continue
            result.append({'id': source.get_uid(), 'name': source.get_display_name(), 'writable': backend in ('local', 'caldav', 'google')})
        return result
    source = next((s for s in sources if s.get_uid() == p['calendar_id']), None)
    if source is None:
        raise ValueError('日历不存在或已被停用')
    client = ECal.Client.connect_sync(source, ECal.ClientSourceType.EVENTS, 5, None)
    if p['action'] == 'list':
        a, b = parse(p['from']), parse(p['to'])
        expression = '(occur-in-time-range? (make-time "%s") (make-time "%s"))' % (a.strftime('%Y%m%dT%H%M%SZ'), b.strftime('%Y%m%dT%H%M%SZ'))
        ok, objects = client.get_object_list_as_comps_sync(expression, None)
        if not ok:
            raise ValueError('无法完整读取日历')
        if len(objects) > 2000:
            raise ValueError('同步窗口超过 2000 个日程')
        result = []
        for obj in objects:
            c = obj.get_icalcomponent()
            # Recurrence series need explicit range UI; never flatten a series into an editable single event.
            if c.get_first_property(ICalGLib.PropertyKind.RRULE_PROPERTY) or c.get_first_property(ICalGLib.PropertyKind.RECURRENCEID_PROPERTY):
                continue
            start, end = c.get_dtstart(), c.get_dtend()
            if not start or not end:
                continue
            def epoch(t):
                zone = t.get_timezone() or ICalGLib.Timezone.get_utc_timezone()
                return t.as_timet_with_zone(zone)
            starts, ends = epoch(start), epoch(end)
            if ends <= a.timestamp() or starts >= b.timestamp():
                continue
            notes = c.get_description() or ''
            match = re.search(r'\[(partner:[A-Za-z0-9_-]+)\]', notes)
            zone = start.get_timezone()
            zone_id = zone.get_location() if zone else None
            result.append({'external_id': c.get_uid(), 'marker': match.group(1) if match else '', 'title': c.get_summary() or '无标题日程',
                           'description': re.sub(r'\n?\[partner:[A-Za-z0-9_-]+\]', '', notes)[:4000],
                           'starts_at': stamp(starts), 'ends_at': stamp(ends), 'timezone': zone_id or 'UTC', 'location': c.get_location() or ''})
        return result
    if client.is_readonly():
        raise ValueError('日历为只读')
    e, marker = p['event'], p['marker']
    uid = e.get('external_id') or marker + '@partner.local'
    existing = None
    try:
        ok, existing = client.get_object_sync(uid, None, None)
        if not ok:
            existing = None
    except GLib.Error as error:
        if not error.matches(ECal.Client.error_quark(), ECal.ClientError.OBJECT_NOT_FOUND):
            raise
    if existing and (existing.get_first_property(ICalGLib.PropertyKind.RRULE_PROPERTY) or existing.get_first_property(ICalGLib.PropertyKind.RECURRENCEID_PROPERTY)):
        raise ValueError('请在系统日历中处理重复日程的修改范围')
    if p['action'] == 'delete':
        if existing:
            client.remove_object_sync(uid, None, ECal.ObjModType.ALL, ECal.OperationFlags.NONE, None)
        return {'external_id': uid}
    if p['action'] != 'upsert':
        raise ValueError('未知操作')
    value = component(e, uid, marker)
    if existing:
        client.modify_object_sync(value, ECal.ObjModType.ALL, ECal.OperationFlags.NONE, None)
    else:
        ok, uid = client.create_object_sync(value, ECal.OperationFlags.NONE, None)
        if not ok:
            raise ValueError('系统没有确认日程写入')
    return {'external_id': uid}

# 从标准输入读取一次命令，标准输出保留给连接器解析结构化结果。
def main():
    try:
        raw = sys.stdin.read(2 * 1024 * 1024 + 1)
        if len(raw.encode()) > 2 * 1024 * 1024:
            raise ValueError('请求过大')
        result = execute(json.loads(raw))
        print(json.dumps({'ok': True, 'result': result}, ensure_ascii=False))
    except Exception as error:
        print(json.dumps({'ok': False, 'error': str(error)[:500]}, ensure_ascii=False))

if __name__ == '__main__':
    main()
