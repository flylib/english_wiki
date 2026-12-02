"""
第五章"动词时态"初中 / 高中讲解卡的媒体:每种时态一张时间轴动图(GIF)+ 卡片里全部英文例句的朗读(m4a)。

时间轴动图用同一个模板画:一条"过去 → 现在 → 将来"的轴,每种时态只描述轴上发生了什么
(点 = 一下子的动作,条 = 一段时间在进行,箭头 = 从某个时刻往将来看,竖线 = 参照时刻)。
朗读和导入的公共部分在 content/_lib/kit.py。

    python3 content/tenses/make_media.py out_dir [只生成某几张 gif 的文件名…]
"""
import math
import os
import sys

from PIL import Image, ImageDraw

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import kit  # noqa: E402

ppm = kit.draw
zh, en, hexrgb, seg, gradient, ctext, alpha, layer, save_gif, durations = (
    ppm.zh, ppm.en, ppm.hexrgb, ppm.seg, ppm.gradient, ppm.ctext, ppm.alpha, ppm.layer, ppm.save_gif, ppm.durations)

W, H = 670, 400
Y = 262                      # 时间轴的高度
PAST, NOW, FUT = 150, 335, 520
WHITE = hexrgb('#FFFFFF')
GOLD = hexrgb('#FFB020')
SOFT = hexrgb('#FFD38A')


def axis(d):
    d.line([(46, Y), (624, Y)], fill=alpha(WHITE, .45), width=3)
    d.line([(610, Y - 12), (624, Y), (610, Y + 12)], fill=alpha(WHITE, .6), width=3)
    for x, label, strong in ((PAST, '过去', False), (NOW, '现在', True), (FUT, '将来', False)):
        d.line([(x, Y - 8), (x, Y + 8)], fill=alpha(WHITE, .8 if strong else .45), width=3 if strong else 2)
        ctext(d, (x, Y + 40), label, zh(24, 'semibold' if strong else 'regular'), alpha(WHITE, .95 if strong else .75))


def dot(d, x, k, color=WHITE, r=14):
    d.ellipse([x - r, Y - r, x + r, Y + r], fill=alpha(color, k))


def label(d, x, k, word, sub=None, y=None, color=WHITE):
    y = Y - 62 if y is None else y
    ctext(d, (x, y + 10 * (1 - k)), word, en(30), alpha(color, k))
    if sub:
        ctext(d, (x, y + 32), sub, zh(18, 'regular'), alpha(SOFT, k))


def bar(d, x0, x1, k, color=GOLD, h=7):
    if k <= 0:
        return
    xe = x0 + (x1 - x0) * k
    d.rounded_rectangle([x0, Y - h, max(x0 + 2 * h, xe), Y + h], radius=h, fill=color)


def marker(d, x, k, text):
    if k <= 0:
        return
    top = Y - 120
    for yy in range(int(top), Y - 10, 12):
        d.line([(x, yy), (x, yy + 6)], fill=alpha(WHITE, .7 * k), width=2)
    ctext(d, (x, top - 14), text, zh(18, 'medium'), alpha(WHITE, k))


def arrow(d, x0, x1, k, y=None):
    if k <= 0:
        return
    y = Y - 26 if y is None else y
    xe = x0 + (x1 - x0) * k
    d.line([(x0, y), (xe, y)], fill=alpha(SOFT, 1), width=4)
    if k > .9:
        d.polygon([(xe, y), (xe - 14, y - 9), (xe - 14, y + 9)], fill=SOFT)


def pulse(d, x, t, k, color=GOLD):
    if k <= 0:
        return
    r = 18 * (1 + 0.18 * math.sin(t * 40))
    d.ellipse([x - r - 4, Y - r - 4, x + r + 4, Y + r + 4], fill=alpha(WHITE, k))
    d.ellipse([x - r, Y - r, x + r, Y + r], fill=alpha(color, k))


def caption(d, t, en_text, zh_text):
    k = seg(t, .82, .94)
    if k > 0:
        ctext(d, (W / 2, 58), en_text, en(26), alpha(WHITE, k))
        ctext(d, (W / 2, 98), zh_text, zh(22, 'medium'), alpha(SOFT, k))


def frames_of(draw, n=44):
    bg = gradient(W, H, '#1F2B6C', '#4C6FFF')
    out = []
    for i in range(n):
        t = i / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        axis(d)
        draw(d, t)
        out.append(Image.alpha_composite(im, lay))
    return out


# ---------- 各时态 ----------

def present_simple(d, t):
    xs = [90, 170, 250, 335, 420, 500, 580]
    for i, x in enumerate(xs):
        k = seg(t, .04 + i * .07, .1 + i * .07)
        dot(d, x, k, GOLD if x == NOW else WHITE, 11)
    label(d, NOW, seg(t, .55, .65), 'get up', 'every day')
    caption(d, t, 'I get up at 6:30 every day.', '天天如此 → 一般现在时')


def past_simple(d, t):
    marker(d, PAST, seg(t, .04, .16), 'yesterday')
    k = seg(t, .18, .32)
    dot(d, PAST, k)
    label(d, PAST, k, 'play' if t < .42 else 'played', None)
    ctext(d, (NOW, Y - 62), '结束了', zh(22, 'regular'), alpha(WHITE, .6 * seg(t, .48, .6)))
    caption(d, t, 'I played football yesterday.', '过去某时做的,已经结束')


def future_simple(d, t):
    dot(d, NOW, seg(t, .02, .12), WHITE, 9)
    arrow(d, NOW + 14, FUT - 18, seg(t, .14, .4))
    marker(d, FUT, seg(t, .38, .5), 'tomorrow')
    k = seg(t, .5, .62)
    dot(d, FUT, k, GOLD)
    label(d, FUT, k, 'will visit', None, y=Y - 70)
    caption(d, t, 'I will visit Grandma tomorrow.', '还没发生、将来要做')


def present_progressive(d, t):
    bar(d, NOW - 70, NOW + 70, seg(t, .1, .36))
    pulse(d, NOW, t, seg(t, .34, .44))
    label(d, NOW, seg(t, .45, .58), 'am reading', '此刻', y=Y - 70)
    caption(d, t, 'Look! I am reading now.', '此刻正在做')


def past_progressive(d, t):
    marker(d, PAST, seg(t, .04, .16), 'at 8 last night')
    bar(d, PAST - 70, PAST + 70, seg(t, .18, .42))
    pulse(d, PAST, t, seg(t, .4, .5))
    label(d, PAST + 120, seg(t, .5, .62), 'was doing', '正在做', y=Y - 62)
    caption(d, t, 'I was doing homework at 8 last night.', '过去某一刻,正在做')


def past_future(d, t):
    x0, x1 = 110, 250
    k = seg(t, .04, .16)
    dot(d, x0, k)
    label(d, x0, k, 'said', '那时说', y=Y - 62)
    arrow(d, x0 + 16, x1 - 18, seg(t, .2, .44), y=Y)
    k = seg(t, .46, .58)
    dot(d, x1, k, GOLD)
    label(d, x1, k, 'would come', '那时的将来', y=Y - 62)
    caption(d, t, 'He said he would come.', '站在过去,说那时的将来')


def future_progressive(d, t):
    marker(d, FUT, seg(t, .04, .16), 'this time tomorrow')
    bar(d, FUT - 70, FUT + 60, seg(t, .18, .42))
    pulse(d, FUT, t, seg(t, .4, .5))
    label(d, FUT - 150, seg(t, .5, .62), 'will be flying', '那时正在做', y=Y - 62)
    caption(d, t, 'I will be flying at this time tomorrow.', '将来某一刻,正在做')


def present_perfect_continuous(d, t):
    marker(d, PAST, seg(t, .02, .12), 'two hours ago')
    bar(d, PAST, NOW, seg(t, .14, .5))
    pulse(d, NOW, t, seg(t, .5, .58))
    k = seg(t, .58, .7)
    if k > 0:   # 还在继续:往将来方向的虚线
        for xx in range(NOW + 26, NOW + 26 + int(100 * k), 16):
            d.line([(xx, Y), (xx + 8, Y)], fill=alpha(GOLD, .8), width=6)
    label(d, (PAST + NOW) / 2, seg(t, .44, .56), 'have been waiting', None, y=Y - 70)
    caption(d, t, 'I have been waiting for two hours.', '从过去一直做到现在,还在做')


def past_perfect(d, t):
    x1, x2 = 95, 225
    marker(d, x2, seg(t, .02, .12), '过去的某个时候')
    k = seg(t, .14, .26)
    dot(d, x2, k)
    label(d, x2, k, 'arrived', '后', y=Y - 62)
    k = seg(t, .32, .46)
    dot(d, x1, k, GOLD)
    label(d, x1, k, 'had left', '更早', y=Y - 62)
    arrow(d, x1 + 16, x2 - 16, seg(t, .5, .62), y=Y)
    caption(d, t, 'When I arrived, the train had left.', '过去的过去 → had done')


def future_perfect(d, t):
    marker(d, FUT, seg(t, .02, .14), 'by Friday')
    dot(d, NOW, seg(t, .02, .1), WHITE, 9)
    bar(d, NOW, 450, seg(t, .16, .4))
    k = seg(t, .42, .54)
    dot(d, 450, k, GOLD)
    label(d, 430, k, 'will have finished', '那时已经做完', y=Y - 62)
    arrow(d, 466, FUT - 16, seg(t, .56, .68), y=Y)
    caption(d, t, 'I will have finished it by Friday.', '到将来某时,已经完成了')


def past_perfect_continuous(d, t):
    x0, x1 = 70, 240
    marker(d, x1, seg(t, .02, .14), 'when he arrived')
    bar(d, x0, x1, seg(t, .16, .46))
    pulse(d, x1, t, seg(t, .46, .56))
    label(d, (x0 + x1) / 2 + 10, seg(t, .5, .62), 'had been waiting', '一直在等', y=Y - 62)
    caption(d, t, 'I had been waiting for an hour.', '到过去某时,已经持续了一段时间')


def future_perfect_continuous(d, t):
    marker(d, FUT, seg(t, .02, .14), 'by next June')
    bar(d, PAST, FUT, seg(t, .16, .5))
    pulse(d, FUT, t, seg(t, .5, .6))
    label(d, NOW, seg(t, .54, .66), 'will have been working', '到那时,一直在做', y=Y - 70)
    caption(d, t, 'I will have been working here for ten years.', '持续到将来某时,还在继续')


def past_future_continuous(d, t):
    x0, x1 = 100, 250
    k = seg(t, .04, .16)
    dot(d, x0, k)
    label(d, x0, k, 'said', '那时说', y=Y - 62)
    arrow(d, x0 + 16, x1 - 46, seg(t, .2, .4), y=Y)
    bar(d, x1 - 40, x1 + 40, seg(t, .42, .56))
    pulse(d, x1, t, seg(t, .54, .62))
    label(d, x1 + 30, seg(t, .58, .7), 'would be doing', '那时的将来,正在做', y=Y - 62)
    caption(d, t, 'She said she would be studying then.', '站在过去,说那时的将来正在做')


def past_future_perfect(d, t):
    x0, x1, x2 = 90, 210, 285
    k = seg(t, .04, .16)
    dot(d, x0, k)
    label(d, x0, k, 'said', '那时说', y=Y - 62)
    k = seg(t, .34, .48)
    dot(d, x1, k, GOLD)
    label(d, 275, k, 'would have finished', '到那时已完成', y=Y - 62)
    arrow(d, x1 + 16, x2 - 14, seg(t, .5, .62), y=Y)
    caption(d, t, 'He said he would have finished by then.', '过去看将来:到那时已经完成')


def past_future_perfect_continuous(d, t):
    x0, x1, x2 = 80, 150, 285
    k = seg(t, .04, .16)
    dot(d, x0, k)
    label(d, x0, k, 'said', '那时说', y=Y - 62)
    bar(d, x1, x2, seg(t, .32, .56))
    label(d, 300, seg(t, .58, .7), 'would have been working', '到那时一直在做', y=Y - 62)
    caption(d, t, 'He said he would have been working there for years.', '过去看将来:到那时一直在做(很少用)')


GIFS = {
    'tense-present-simple.gif': present_simple,
    'tense-past-simple.gif': past_simple,
    'tense-future-simple.gif': future_simple,
    'tense-present-progressive.gif': present_progressive,
    'tense-past-progressive.gif': past_progressive,
    'tense-past-future.gif': past_future,
    'tense-future-progressive.gif': future_progressive,
    'tense-present-perfect-continuous.gif': present_perfect_continuous,
    'tense-past-perfect.gif': past_perfect,
    'tense-future-perfect.gif': future_perfect,
    'tense-past-perfect-continuous.gif': past_perfect_continuous,
    'tense-future-perfect-continuous.gif': future_perfect_continuous,
    'tense-past-future-continuous.gif': past_future_continuous,
    'tense-past-future-perfect.gif': past_future_perfect,
    'tense-past-future-perfect-continuous.gif': past_future_perfect_continuous,
}


def main(out):
    os.makedirs(out, exist_ok=True)
    only = set(sys.argv[2:])
    for name, fn in GIFS.items():
        if only and name not in only:
            continue
        frames = frames_of(fn)
        save_gif(frames, durations(len(frames)), os.path.join(out, name))
        frames[-1].convert('RGB').save(os.path.join(out, name.replace('.gif', '-last.png')))
        print(name, os.path.getsize(os.path.join(out, name)) // 1024, 'KB')
    if only:
        return
    kit.make_audio(kit.load_cards(HERE), out)


if __name__ == '__main__':
    main(sys.argv[1] if len(sys.argv) > 1 else 'out')
