#!/usr/bin/env python3
"""Render the casebook hierarchy to a portable PNG preview (requires Pillow)."""
import argparse
import json
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parents[1]
FONT = '/usr/share/fonts/google-noto-sans-cjk-fonts/NotoSansCJK-Regular.ttc'


# 读取测试数据并生成概览，作为检查场景覆盖情况的可视化入口。
def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--font', default=FONT, help='Path to a local CJK font')
    args = parser.parse_args()
    data = json.loads((ROOT / 'docs/testing/test-cases.json').read_text())
    fonts = {size: ImageFont.truetype(args.font, size) for size in (18, 20, 23, 26, 32)}
    probe = ImageDraw.Draw(Image.new('RGB', (1, 1)))

    def wrap(text, width, size):
        lines, line = [], ''
        for character in text:
            if line and probe.textlength(line + character, font=fonts[size]) > width:
                lines.append(line)
                line = ''
            line += character
        if line:
            lines.append(line)
        return lines

    y, positions = 146, []
    for module in data['modules']:
        groups, top = [], y
        for group in module['groups']:
            label = f'{group["title"]} · {len(group["cases"])}例'
            lines = wrap(label, 308, 20)
            height = max(46, 28 * len(lines) + 8)
            groups.append((lines, y + height / 2))
            y += height + 10
        count = sum(len(g['cases']) for g in module['groups'])
        children_height = y - 10 - top
        module_height = (len(wrap(module['title'], 253, 23)) + 1) * 31 + 20
        block_height = max(children_height, module_height)
        shift = (block_height - children_height) / 2
        groups = [(label, gy + shift) for label, gy in groups]
        positions.append((module['title'], count, top + block_height / 2, groups))
        y = top + block_height + 28

    image = Image.new('RGB', (1000, int(y + 32)), '#ffffff')
    draw = ImageDraw.Draw(image)
    ink, muted, edge = '#172b45', '#475569', '#b8c7d9'

    def text(lines, center, size, color=ink):
        x, cy = center
        height = size + 8
        top = cy - len(lines) * height / 2
        for line in lines:
            width = draw.textlength(line, font=fonts[size])
            draw.text((x - width / 2, top), line, font=fonts[size], fill=color)
            top += height

    def curve(start, finish):
        x1, y1 = start
        x2, y2 = finish
        middle = (x1 + x2) / 2
        points = []
        for i in range(41):
            t = i / 40
            u = 1 - t
            points.append((u**3*x1 + 3*u*u*t*middle + 3*u*t*t*middle + t**3*x2,
                           u**3*y1 + 3*u*u*t*y1 + 3*u*t*t*y2 + t**3*y2))
        draw.line(points, fill=edge, width=2)

    draw.text((30, 22), '个人陪伴助手 · 测试思维导图总览', font=fonts[32], fill=ink)
    total = sum(count for _, count, _, _ in positions)
    group_count = sum(len(groups) for _, _, _, groups in positions)
    draw.text((30, 75), f'{len(positions)} 个模块 · {group_count} 个场景 · {total} 条用例（设计范围）', font=fonts[18], fill=muted)
    center = (positions[0][2] + positions[-1][2]) / 2
    for _, _, cy, groups in positions:
        curve((235, center), (300, cy))
        for _, gy in groups:
            curve((585, cy), (650, gy))

    draw.rounded_rectangle((25, center - 76, 235, center + 76), radius=18, fill=ink)
    text(['个人陪伴助手', '详细测试用例', f'{total} 条'], (130, center), 23, '#ffffff')
    for title, count, cy, groups in positions:
        lines = wrap(title, 253, 23) + [f'{count} 条用例']
        height = len(lines) * 31 + 20
        draw.rounded_rectangle((300, cy - height / 2, 585, cy + height / 2), radius=12, fill='#edf3fa')
        text(lines, (442, cy), 23)
        for label, gy in groups:
            text(label, (808, gy), 20)

    target = ROOT / 'docs/testing/test-cases-overview.png'
    image.save(target)
    print(json.dumps({'path': str(target), 'size': image.size, 'cases': total}, ensure_ascii=False))


if __name__ == '__main__':
    main()
