"""
第七章"从句"和第六章"非谓语动词"初中 / 高中讲解卡的媒体:句子积木动图(GIF)+ 例句朗读(m4a)。

句子积木模板:先摆出一句话的几块积木,中间留一个虚线空位;然后把从句 / 非谓语那一块
从上面"掉"进空位,下面标出它当什么成分;它修饰某个词时,再从它画一条弧线指向那个词。
一张图最多两行,用来对比两种用法。朗读和导入的公共部分在 content/_lib/kit.py。

    python3 content/clauses-nonfinite/make_media.py out_dir [只生成某几张 gif 的文件名…]
"""
import os
import sys

from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import kit  # noqa: E402

d_ = kit.draw
zh, en, hexrgb, seg, gradient, ctext, alpha, layer, save_gif, durations = (
    d_.zh, d_.en, d_.hexrgb, d_.seg, d_.gradient, d_.ctext, d_.alpha, d_.layer, d_.save_gif, d_.durations)

W, H = 670, 400
WHITE = hexrgb('#FFFFFF')
GOLD = hexrgb('#FFB020')
SOFT = hexrgb('#FFD38A')
INK = hexrgb('#1F2B6C')
TILE_H, PAD, GAP = 46, 14, 10
GAP_MARK = '[]'


def layout(tiles, insert, size):
    """各块的 (x, 宽);空位按插入块的宽度留"""
    font = en(size)
    widths = [font.getlength(insert if t == GAP_MARK else t) + PAD * 2 for t in tiles]
    total = sum(widths) + GAP * (len(widths) - 1)
    x = (W - total) / 2
    out = []
    for w in widths:
        out.append((x, w))
        x += w + GAP
    return out, total


def fit(tiles, insert):
    for size in (26, 24, 22, 20, 18):
        boxes, total = layout(tiles, insert, size)
        if total <= W - 40:
            return boxes, size
    return layout(tiles, insert, 18)[0], 18


def dashed_rect(d, box, color, dash=8):
    x0, y0, x1, y1 = box
    for x in range(int(x0), int(x1), dash * 2):
        d.line([(x, y0), (min(x + dash, x1), y0)], fill=color, width=2)
        d.line([(x, y1), (min(x + dash, x1), y1)], fill=color, width=2)
    for y in range(int(y0), int(y1), dash * 2):
        d.line([(x0, y), (x0, min(y + dash, y1))], fill=color, width=2)
        d.line([(x1, y), (x1, min(y + dash, y1))], fill=color, width=2)


def arc(d, x0, x1, y, k, color):
    """从 x0 上方画到 x1 上方的弧线(k = 画到多少)"""
    if k <= 0:
        return
    h = 34
    pts = []
    n = 24
    for i in range(int(n * k) + 1):
        u = i / n
        x = x0 + (x1 - x0) * u
        yy = y - h * 4 * u * (1 - u)
        pts.append((x, yy))
    if len(pts) > 1:
        d.line(pts, fill=color, width=3)
    if k > .95:
        ex, ey = pts[-1]
        d.polygon([(ex, ey + 2), (ex - 7, ey - 10), (ex + 7, ey - 10)], fill=color)


def draw_row(d, row, y, t, t0):
    """一行积木。t0 = 这一行动画开始的时间(0~1)"""
    tiles, insert = row['tiles'], row['insert']
    boxes, size = fit(tiles, insert)
    font = en(size)
    gi = tiles.index(GAP_MARK)
    # 第一行从第一帧起就摆好(动图还没播、只显示首帧时也看得懂),第二行再渐入
    k_in = 1.0 if t0 < .1 else seg(t, t0, t0 + .12)
    for i, (x, w) in enumerate(boxes):
        if i == gi:
            continue
        hl = row.get('target') == i and t >= t0 + .42
        d.rounded_rectangle([x, y, x + w, y + TILE_H], radius=10, fill=alpha(WHITE, .16 * k_in),
                            outline=alpha(GOLD if hl else WHITE, (1 if hl else .35) * k_in), width=3 if hl else 1)
        ctext(d, (x + w / 2, y + TILE_H / 2), tiles[i], font, alpha(WHITE, k_in))
    # 空位:虚线框 + 问号(或者提示字)
    x, w = boxes[gi]
    k_drop = seg(t, t0 + .16, t0 + .32)
    if k_drop < 1:
        dashed_rect(d, (x, y, x + w, y + TILE_H), alpha(WHITE, .55 * k_in * (1 - k_drop)))
        ctext(d, (x + w / 2, y + TILE_H / 2), row.get('slot', '?'), zh(18, 'regular'), alpha(WHITE, .7 * k_in * (1 - k_drop)))
    if k_drop > 0:
        yy = y - 80 * (1 - k_drop)
        d.rounded_rectangle([x, yy, x + w, yy + TILE_H], radius=10, fill=alpha(GOLD, k_drop))
        ctext(d, (x + w / 2, yy + TILE_H / 2), insert, font, alpha(INK, k_drop))
    k_lab = seg(t, t0 + .32, t0 + .42)
    if k_lab > 0:
        ctext(d, (x + w / 2, y + TILE_H + 22), row['label'], zh(18, 'medium'), alpha(SOFT, k_lab))
    if row.get('target') is not None:
        tx, tw = boxes[row['target']]
        arc(d, x + w / 2, tx + tw / 2, y - 4, seg(t, t0 + .32, t0 + .46), SOFT)


def frames_of(spec, n=48):
    bg = gradient(W, H, '#1F2B6C', '#4C6FFF')
    rows = spec['rows']
    ys = [196] if len(rows) == 1 else [118, 248]
    starts = [0.02] if len(rows) == 1 else [0.02, 0.4]
    out = []
    for i in range(n):
        t = i / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        ctext(d, (W / 2, 46), spec['title'], zh(24, 'semibold'), WHITE)
        for row, y, t0 in zip(rows, ys, starts):
            draw_row(d, row, y, t, t0)
        k = seg(t, .84, .94)
        if k > 0 and spec.get('caption'):
            ctext(d, (W / 2, H - 34), spec['caption'], zh(20, 'medium'), alpha(SOFT, k))
        out.append(Image.alpha_composite(im, lay))
    return out


G = GAP_MARK
GIFS = {
    'clause-attributive.gif': {
        'title': '定语从句:跟在名词后面,修饰它',
        'rows': [{'tiles': ['The man', G, 'is my teacher.'], 'insert': 'who lives next door', 'target': 0, 'label': '修饰 the man:哪个人?'}],
        'caption': '先说名词,再用 who / which / that 补充说明',
    },
    'clause-adverbial.gif': {
        'title': '状语从句:给主句加个背景',
        'rows': [{'tiles': [G, 'I was reading.'], 'insert': 'When he came in,', 'target': 1, 'label': '什么时候?——时间状语从句'}],
        'caption': 'when / if / because … 开头,说明时间、条件、原因',
    },
    'clause-object.gif': {
        'title': '宾语从句:一整句话当宾语',
        'rows': [{'tiles': ['I know', G], 'insert': 'that he is right.', 'slot': '宾语 ?', 'label': '知道什么?——一整句话'}],
        'caption': '从句用陈述语序:主语 + 谓语',
    },
    'clause-noun.gif': {
        'title': '名词性从句:一整句话当名词用',
        'rows': [
            {'tiles': ['I know', G], 'insert': 'that he is right.', 'slot': '宾语 ?', 'label': '当宾语 → 宾语从句'},
            {'tiles': [G, 'is true.'], 'insert': 'What he said', 'slot': '主语 ?', 'label': '当主语 → 主语从句'},
        ],
        'caption': '放在名词的位置:主语、宾语、表语、同位语',
    },
    'clause-if.gif': {
        'title': '条件状语从句:如果……就……',
        'rows': [{'tiles': [G, 'we will stay at home.'], 'insert': 'If it rains tomorrow,', 'target': 1, 'label': '条件:if 后面用一般现在时'}],
        'caption': '主句用将来时,if 从句用现在时(主将从现)',
    },
    'clause-conditional.gif': {
        'title': '条件句:真的可能,还是只是假设?',
        'rows': [
            {'tiles': [G, 'we will stay home.'], 'insert': 'If it rains,', 'target': 1, 'label': '真实条件:真可能发生'},
            {'tiles': [G, 'I would go.'], 'insert': 'If I were you,', 'target': 1, 'label': '虚拟条件:不是真的,时态往后退'},
        ],
        'caption': '时态往过去退一步,就表示“不太可能”',
    },
    'nonfinite-infinitive.gif': {
        'title': '不定式 to do:还没做、要去做的事',
        'rows': [
            {'tiles': ['I want', G], 'insert': 'to swim.', 'slot': '想做什么 ?', 'label': '当宾语:想做的事'},
            {'tiles': ['I have a lot of homework', G], 'insert': 'to do.', 'target': 0, 'label': '当定语:要做的作业'},
        ],
        'caption': 'to + 动词原形,能放在好几个位置上',
    },
    'nonfinite-gerund.gif': {
        'title': '动名词 doing:动词当名词用',
        'rows': [
            {'tiles': [G, 'is fun.'], 'insert': 'Swimming', 'slot': '主语 ?', 'label': '当主语:游泳这件事'},
            {'tiles': ['I am good at', G], 'insert': 'drawing.', 'slot': '介词后 ?', 'label': '介词后面用 doing'},
        ],
        'caption': 'doing = “做某事”这件事本身',
    },
    'nonfinite-present-participle.gif': {
        'title': '现在分词 doing:主动、正在',
        'rows': [
            {'tiles': ['the', G, 'baby'], 'insert': 'sleeping', 'target': 2, 'label': '正在睡的宝宝(宝宝自己在睡)'},
            {'tiles': [G, 'he fell asleep.'], 'insert': 'Reading a book,', 'target': 1, 'label': '当状语:看着书,他睡着了'},
        ],
        'caption': '和它修饰的人 / 物是主动关系',
    },
    'nonfinite-past-participle.gif': {
        'title': '过去分词 done:被动、完成',
        'rows': [
            {'tiles': ['a', G, 'window'], 'insert': 'broken', 'target': 2, 'label': '被打破的窗户'},
            {'tiles': ['the language', G], 'insert': 'spoken in Brazil', 'target': 0, 'label': '在巴西被说的语言'},
        ],
        'caption': '和它修饰的人 / 物是被动关系',
    },
    'nonfinite-compare.gif': {
        'title': 'to do 还是 doing?意思可能完全不同',
        'rows': [
            {'tiles': ['He stopped', G], 'insert': 'to smoke.', 'slot': '?', 'label': '停下手里的事,去抽烟'},
            {'tiles': ['He stopped', G], 'insert': 'smoking.', 'slot': '?', 'label': '不再抽烟了'},
        ],
        'caption': 'to do 是“接下来要做”,doing 是“正在做 / 做过”',
    },
}


def main(out):
    os.makedirs(out, exist_ok=True)
    only = set(sys.argv[2:])
    for name, spec in GIFS.items():
        if only and name not in only:
            continue
        frames = frames_of(spec)
        save_gif(frames, durations(len(frames)), os.path.join(out, name))
        frames[-1].convert('RGB').save(os.path.join(out, name.replace('.gif', '-last.png')))
        print(name, os.path.getsize(os.path.join(out, name)) // 1024, 'KB')
    if not only and os.path.exists(os.path.join(HERE, 'cards.json')):
        kit.make_audio(kit.load_cards(HERE), out)


if __name__ == '__main__':
    main(sys.argv[1] if len(sys.argv) > 1 else 'out')
