"""
"高亮句子"动图模板(词类、句子成分用):一句话拆成几块积木,按顺序把要讲的那几块上色,
下面标出它是什么;修饰关系画一条弧线指过去。一张图最多两行。第一帧就把整句摆好(首帧要能看懂)。

    spec = {
        'title': '名词:人、事、物的名字',
        'rows': [{'tiles': ['My', 'sister', 'bought', 'two', 'apples.'],
                  'marks': [(1, '名词', 'cyan'), (4, '复数', 'cyan', None)]}],   # (积木下标, 标签, 颜色[, 弧线指向的积木下标])
        'caption': '可数名词有单复数',
    }
    frames = frames_of(spec)
"""
from PIL import Image, ImageDraw

import kit

d_ = kit.draw
zh, en, hexrgb, seg, gradient, ctext, alpha, layer, save_gif, durations = (
    d_.zh, d_.en, d_.hexrgb, d_.seg, d_.gradient, d_.ctext, d_.alpha, d_.layer, d_.save_gif, d_.durations)

W, H = 670, 400
TILE_H, PAD, GAP = 46, 14, 10
WHITE = hexrgb('#FFFFFF')
SOFT = hexrgb('#FFD38A')
INK = hexrgb('#1F2B6C')
COLORS = {
    'gold': hexrgb('#FFB020'), 'cyan': hexrgb('#38BDF8'), 'green': hexrgb('#34D399'), 'pink': hexrgb('#F472B6'),
    'purple': hexrgb('#A78BFA'), 'orange': hexrgb('#FB923C'), 'teal': hexrgb('#2DD4BF'),
}
# 句子成分的固定配色,两章、各张图保持一致
ROLE = {'主语': 'cyan', '谓语': 'green', '宾语': 'pink', '表语': 'purple', '定语': 'gold', '状语': 'orange', '补语': 'teal'}


def _is_cjk(ch):
    o = ord(ch)
    return 0x2E80 <= o <= 0x9FFF or 0xFF00 <= o <= 0xFFEF or 0x3000 <= o <= 0x303F or ch in '“”‘’…、'


def _runs(s):
    """按字体切段:中文用苹方,其余(英文、音标)用 Helvetica——苹方缺一部分音标字符"""
    out = []
    for ch in s:
        cjk = _is_cjk(ch) or (ch == ' ' and out and out[-1][0])
        if out and out[-1][0] == cjk:
            out[-1][1] += ch
        else:
            out.append([cjk, ch])
    return out


def label_width(s, size=17):
    zf, ef = zh(size, 'medium'), en(size)
    return sum((zf if cjk else ef).getlength(t) for cjk, t in _runs(s))


def draw_label(d, center, s, color, size=17):
    zf, ef = zh(size, 'medium'), en(size)
    x = center[0] - label_width(s, size) / 2
    for cjk, t in _runs(s):
        f = zf if cjk else ef
        d.text((x, center[1]), t, font=f, fill=color, anchor='lm')
        x += f.getlength(t)


def _fit(tiles):
    for size in (26, 24, 22, 20, 18, 16):
        font = en(size)
        widths = [font.getlength(t) + PAD * 2 for t in tiles]
        total = sum(widths) + GAP * (len(widths) - 1)
        if total <= W - 40:
            break
    x = (W - total) / 2
    boxes = []
    for w in widths:
        boxes.append((x, w))
        x += w + GAP
    return boxes, font


def _arc(d, x0, x1, y, k, color):
    if k <= 0:
        return
    h, n = 30, 24
    pts = []
    for i in range(int(n * k) + 1):
        u = i / n
        pts.append((x0 + (x1 - x0) * u, y - h * 4 * u * (1 - u)))
    if len(pts) > 1:
        d.line(pts, fill=color, width=3)
    if k > .95:
        ex, ey = pts[-1]
        d.polygon([(ex, ey + 2), (ex - 7, ey - 10), (ex + 7, ey - 10)], fill=color)


def frames_of(spec, n=48):
    bg = gradient(W, H, '#1F2B6C', '#4C6FFF')
    rows = spec['rows']
    ys = [182] if len(rows) == 1 else [112, 244]
    # 所有标记按出现顺序排开,在 0.12~0.76 之间依次亮起
    order = [(ri, m) for ri, row in enumerate(rows) for m in row['marks']]
    step = 0.64 / max(1, len(order))
    start = {}
    for i, (ri, m) in enumerate(order):
        start[(ri, m[0])] = 0.12 + i * step
    layouts = [_fit(r['tiles']) for r in rows]
    # 标签位置:同一行相邻两个标签会撞上时,后一个往下错开一行
    lab_y = {}
    for ri, row in enumerate(rows):
        boxes, _ = layouts[ri]
        placed = []   # (左, 右, 行号)
        for m in sorted(row['marks'], key=lambda m: boxes[m[0]][0]):
            x, w = boxes[m[0]]
            half = label_width(m[1]) / 2
            l, r = x + w / 2 - half, x + w / 2 + half
            level = 0
            while any(pl < r + 6 and l < pr + 6 and lv == level for pl, pr, lv in placed):
                level += 1
            placed.append((l, r, level))
            lab_y[(ri, m[0])] = ys[ri] + TILE_H + 20 + level * 22
    out = []
    for fi in range(n):
        t = fi / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        ctext(d, (W / 2, 44), spec['title'], zh(24, 'semibold'), WHITE)
        for ri, (row, y) in enumerate(zip(rows, ys)):
            boxes, font = layouts[ri]
            marks = {m[0]: m for m in row['marks']}
            for ti, (x, w) in enumerate(boxes):
                m = marks.get(ti)
                k = seg(t, start[(ri, ti)], start[(ri, ti)] + step * .8) if m else 0
                col = COLORS[m[2]] if m else WHITE
                d.rounded_rectangle([x, y, x + w, y + TILE_H], radius=10, fill=alpha(WHITE, .16 * (1 - k)), outline=alpha(WHITE, .35 * (1 - k)), width=1)
                if k > 0:
                    d.rounded_rectangle([x, y, x + w, y + TILE_H], radius=10, fill=alpha(col, k))
                txt = INK if k > .5 else WHITE
                ctext(d, (x + w / 2, y + TILE_H / 2), row['tiles'][ti], font, txt)
                if m and k > 0:
                    draw_label(d, (x + w / 2, lab_y[(ri, ti)]), m[1], alpha(col, k))
                    if len(m) > 3 and m[3] is not None:
                        tx, tw = boxes[m[3]]
                        _arc(d, x + w / 2, tx + tw / 2, y - 4, seg(t, start[(ri, ti)] + step * .5, start[(ri, ti)] + step * 1.2), col)
        k = seg(t, .84, .94)
        if k > 0 and spec.get('caption'):
            ctext(d, (W / 2, H - 32), spec['caption'], zh(20, 'medium'), alpha(SOFT, k))
        out.append(Image.alpha_composite(im, lay))
    return out


def build(specs, out, only=()):
    """按 specs 生成 GIF(和最后一帧的 png 方便检查)"""
    import os
    os.makedirs(out, exist_ok=True)
    for name, spec in specs.items():
        if only and name not in only:
            continue
        frames = frames_of(spec)
        save_gif(frames, durations(len(frames)), os.path.join(out, name))
        frames[-1].convert('RGB').save(os.path.join(out, name.replace('.gif', '-last.png')))
        frames[0].convert('RGB').save(os.path.join(out, name.replace('.gif', '-first.png')))
        print(name, os.path.getsize(os.path.join(out, name)) // 1024, 'KB')
