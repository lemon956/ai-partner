#!/usr/bin/env python3
"""Validate the casebook and generate a FreeMind map, detailed cases and preview."""
import argparse
from collections import Counter
import json
from pathlib import Path
import xml.etree.ElementTree as ET

ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / 'docs/testing/test-cases.json'
LABELS = {'passed': '通过', 'failed': '失败', 'partial': '部分完成', 'blocked': '受阻', 'deferred': '按用户要求延期', 'not_run': '待执行', 'not_applicable': '不适用', 'waived': '用户豁免（验收接受）'}


def cases_of(data):
    return [c for m in data['modules'] for g in m['groups'] for c in g['cases']]


# 在生成不同视图前统一检查用例结构，避免图形版和文字版展示不一致的数据。
def validate(data):
    cases = cases_of(data)
    assert len({c['id'] for c in cases}) == len(cases), 'Duplicate case IDs'
    for module in data['modules']:
        for path in module['references']:
            assert (ROOT / path).is_file(), f'Missing source: {path}'
    for case in cases:
        assert case['priority'] in data['priority_definitions'], case['id']
        for field in ('preconditions', 'steps', 'expected', 'evidence_required'):
            assert len(case[field]) >= 2 and all(case[field]), (case['id'], field)
        for field in ('title', 'environment', 'data', 'cleanup'):
            assert case[field].strip(), (case['id'], field)
        execution = case['execution']
        assert execution['status'] in LABELS, case['id']
        assert execution['scope'] and execution['actual'], case['id']
        if execution['status'] == 'passed':
            assert execution['at'] and execution['evidence'], case['id']
        if execution['status'] == 'waived':
            assert execution.get('acceptance') == 'accepted_by_user' and execution['evidence'], case['id']
        for path in execution['evidence']:
            assert (ROOT / path.split('#')[0]).is_file(), path
    # Historical P0 IDs are references, not a transfer of their old result.
    old = (ROOT / 'docs/testing/p0-cases.md').read_text()
    for c in cases:
        for ref in c['historical_references']:
            assert f'| {ref} |' in old, ref
    return cases


def mindmap(data, output):
    document = ET.Element('map', version='1.0.1')
    count = 0

    def node(parent, text, *, folded=False, identity=None):
        nonlocal count
        count += 1
        attrs = {'TEXT': text, 'ID': identity or f'N_{count}'}
        if folded:
            attrs['FOLDED'] = 'true'
        return ET.SubElement(parent, 'node', attrs)

    root = node(document, data['title'], identity='TEST_CASES_ROOT')
    rules = node(root, '阅读与执行规则', folded=True)
    for rule in data['execution_rules']:
        node(rules, rule)
    for key, value in data['platform_policy'].items():
        node(rules, f'{key}：{value}')
    for i, module in enumerate(data['modules']):
        size = sum(len(g['cases']) for g in module['groups'])
        branch = node(root, f'{module["title"]}（{size}例）', folded=True)
        branch.set('POSITION', 'right' if i < len(data['modules']) // 2 else 'left')
        for group in module['groups']:
            group_node = node(branch, group['title'], folded=True)
            for case in group['cases']:
                execution = case['execution']
                leaf = node(group_node,
                            f'[{case["priority"]}] {case["id"]} {case["title"]} · {LABELS[execution["status"]]}',
                            folded=True, identity='CASE_' + case['id'])
                node(leaf, '环境：' + case['environment'])
                for label, field in [('前置条件', 'preconditions'), ('操作步骤', 'steps'),
                                     ('预期结果', 'expected'), ('证据要求', 'evidence_required')]:
                    container = node(leaf, label, folded=True)
                    for j, text in enumerate(case[field], 1):
                        node(container, f'{j}. {text}')
                node(leaf, '测试数据：' + case['data'])
                node(leaf, '清理：' + case['cleanup'])
                result = node(leaf, '执行记录：' + LABELS[execution['status']], folded=True)
                node(result, execution['scope'])
                node(result, '实际结果：' + execution['actual'])
                if execution['at']:
                    node(result, '执行时间：' + execution['at'])
                for path in execution['evidence']:
                    node(result, '证据：' + path)
                if case['historical_references']:
                    node(result, '历史参考（非本例完整通过）：' + '、'.join(case['historical_references']))
    ET.indent(document, space='  ')
    ET.ElementTree(document).write(output, encoding='utf-8', xml_declaration=True)
    recovered = ET.parse(output)
    assert sum(n.get('ID', '').startswith('CASE_') for n in recovered.iter('node')) == len(cases_of(data))


def markdown(data, output):
    cases = cases_of(data)
    counts = Counter(c['execution']['status'] for c in cases)
    lines = [f'# {data["title"]}', '', f'更新日期：{data["updated_at"]}。共 {len(data["modules"])} 个模块、{len(cases)} 个用例。', '',
             '执行状态：' + '，'.join(f'{LABELS[k]} {counts[k]}' for k in LABELS) + f'。部分完成不计通过；时间、范围及剩余步骤见各条记录。最新结论见[测试报告]({data.get("latest_report", "round1-report-20261202.md")})。', '',
             '思维导图：[FreeMind 格式](test-cases.mm)；数据来源：[结构化用例](test-cases.json)。', '',
             '## 执行规则', '']
    lines.extend('- ' + rule for rule in data['execution_rules'])
    lines.extend(['', 'P0/P1 表示在该功能属于发布范围时的验收优先级；不代表所有平台已验证或所有用例已经自动化。', ''])
    for module in data['modules']:
        lines.extend([f'## {module["title"]}', '', '设计依据：' + '、'.join(f'`{p}`' for p in module['references']), ''])
        for group in module['groups']:
            lines.extend([f'### {group["title"]}', ''])
            for c in group['cases']:
                e = c['execution']
                lines.extend([f'#### {c["id"]} · {c["title"]} [{c["priority"]}]', '',
                              '**环境**：' + c['environment'], '', '**前置条件**：', ''])
                lines.extend(f'{j}. {v}' for j, v in enumerate(c['preconditions'], 1))
                lines.extend(['', '**测试数据**：' + c['data'], '', '**操作步骤**：', ''])
                lines.extend(f'{j}. {v}' for j, v in enumerate(c['steps'], 1))
                lines.extend(['', '**预期结果**：', ''])
                lines.extend(f'{j}. {v}' for j, v in enumerate(c['expected'], 1))
                lines.extend(['', '**执行状态**：' + LABELS[e['status']], '', '**结果范围**：' + e['scope'], '',
                              '**实际结果**：' + e['actual'], '', '**清理**：' + c['cleanup'], '', '**证据要求**：', ''])
                lines.extend('- ' + v for v in c['evidence_required'])
                for path in e['evidence']:
                    target = '../..' + '/' + path.split('#')[0]
                    lines.append(f'- 执行证据：[{path}]({target})')
                if e['at']:
                    lines.extend(['', '**执行时间**：' + e['at']])
                if c['historical_references']:
                    lines.extend(['', '**历史参考**：' + '、'.join(c['historical_references']) + '，见 [原 P0 报告](p0-report-20261201.md)；不继承为本例完整通过。'])
                lines.append('')
    output.write_text('\n'.join(lines))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--visual', type=Path, help='Also write the inline mind-map fragment')
    parser.add_argument('--layout', choices=['canvas', 'list'], default='canvas', help='Interactive preview layout')
    parser.add_argument('--check', action='store_true', help='Validate source without writing outputs')
    args = parser.parse_args()
    data = json.loads(SOURCE.read_text())
    cases = validate(data)
    if not args.check:
        mindmap(data, SOURCE.with_suffix('.mm'))
        markdown(data, SOURCE.with_name('test-cases-detailed.md'))
        if args.visual or args.layout == 'canvas':
            name = 'test-mindmap-canvas.fragment.html' if args.layout == 'canvas' else 'test-mindmap.fragment.html'
            fragment = (ROOT / 'scripts' / name).read_text()
            assert fragment.count('<!--__CASE_DATA__-->') == 1
            payload = json.dumps(data, ensure_ascii=False, separators=(',', ':')).replace('<', '\\u003c')
            fragment = fragment.replace('<!--__CASE_DATA__-->', payload)
            assert len(fragment.encode()) < 1_000_000
            if args.visual:
                args.visual.parent.mkdir(parents=True, exist_ok=True)
                args.visual.write_text(fragment)
            if args.layout == 'canvas':
                wrapper = (ROOT / 'scripts/test-mindmap-standalone.html').read_text()
                assert wrapper.count('<!--__FRAGMENT__-->') == 1
                SOURCE.with_name('test-cases-interactive.html').write_text(wrapper.replace('<!--__FRAGMENT__-->', fragment))
    print(json.dumps({'modules': len(data['modules']), 'cases': len(cases),
                      'states': dict(Counter(c['execution']['status'] for c in cases))}, ensure_ascii=False))


if __name__ == '__main__':
    main()
