"""
"现在完成时"样板间的媒体:五个学段各一张动图(GIF)+ 例句朗读(m4a)。

动图用 PIL 逐帧画,按手机卡片尺寸 335×200(小学 335×230)的 2 倍出图;
朗读用 macOS 自带的 say(Samantha 美音)转成 AAC。

    python3 content/present-perfect/make_media.py out_dir

产物只是素材,入库走后台上传接口(import.py 会调用),不直接写数据库。
"""
import math
import os
import subprocess
import sys

from PIL import Image, ImageDraw, ImageFont

PF = '/System/Library/Fonts/PingFang.ttc'
HN = '/System/Library/Fonts/HelveticaNeue.ttc'


def zh(size, weight='semibold'):
    return ImageFont.truetype(PF, size, index={'regular': 2, 'medium': 5, 'semibold': 8}[weight])


def en(size, bold=True):
    return ImageFont.truetype(HN, size, index=1 if bold else 10)


def hexrgb(h, a=255):
    h = h.lstrip('#')
    return (int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), a)


def ease(t):
    t = max(0.0, min(1.0, t))
    return t * t * (3 - 2 * t)


def seg(t, a, b):
    """t 在 [a, b] 里的进度,0~1"""
    return ease((t - a) / (b - a)) if b > a else float(t >= b)


def gradient(w, h, c1, c2):
    img = Image.new('RGBA', (w, h))
    d = ImageDraw.Draw(img)
    a, b = hexrgb(c1), hexrgb(c2)
    for y in range(h):
        for_x = y / max(1, h - 1)
        col = tuple(int(a[i] + (b[i] - a[i]) * for_x) for i in range(3)) + (255,)
        d.line([(0, y), (w, y)], fill=col)
    # 斜向:再按 x 混一点,和设计稿的 135° 渐变接近
    over = Image.new('RGBA', (w, h))
    od = ImageDraw.Draw(over)
    for x in range(w):
        k = x / max(1, w - 1)
        col = tuple(int(a[i] + (b[i] - a[i]) * k) for i in range(3)) + (110,)
        od.line([(x, 0), (x, h)], fill=col)
    return Image.alpha_composite(img, over)


def ctext(d, xy, s, font, fill, anchor='mm'):
    d.text(xy, s, font=font, fill=fill, anchor=anchor)


def alpha(col, k):
    return col[:3] + (int(col[3] * max(0, min(1, k))),)


def layer(base):
    return Image.new('RGBA', base.size, (0, 0, 0, 0))


def save_gif(frames, durations, path):
    pal = [f.convert('RGB').quantize(colors=128, method=Image.Quantize.MEDIANCUT) for f in frames]
    pal[0].save(path, save_all=True, append_images=pal[1:], duration=durations, loop=0, optimize=True, disposal=1)


def timeline_frames(n=40):
    """初中:过去吃了 → 现在不饿。橙色的"影响"从过去一直连到现在。"""
    W, H = 670, 400
    bg = gradient(W, H, '#1F2B6C', '#4C6FFF')
    white = hexrgb('#FFFFFF')
    streak = hexrgb('#FFB020')
    frames = []
    for i in range(n):
        t = i / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        y, x0, x1, xp, xn = 262, 60, 610, 170, 500
        d.line([(x0, y), (x1, y)], fill=alpha(white, .45), width=3)
        d.line([(x1 - 14, y - 12), (x1, y), (x1 - 14, y + 12)], fill=alpha(white, .6), width=3)
        ctext(d, (xp, y + 42), '过去', zh(24, 'regular'), alpha(white, .85))
        ctext(d, (xn, y + 42), '现在', zh(24, 'regular'), alpha(white, .85))
        # 1. 过去:吃
        k = seg(t, 0.02, 0.2)
        if k > 0:
            r = 14
            d.ellipse([xp - r, y - r, xp + r, y + r], fill=alpha(white, k))
            word = 'eat' if t < 0.32 else 'eaten'
            ctext(d, (xp, y - 70 + 10 * (1 - k)), word, en(40), alpha(white, k))
            if t >= 0.32:
                ctext(d, (xp, y - 30), 'have eaten', en(20, False), alpha(hexrgb('#FFD38A'), seg(t, .32, .4)))
        # 2. 影响一路连到现在
        k = seg(t, 0.36, 0.7)
        if k > 0:
            xe = xp + (xn - xp) * k
            d.rounded_rectangle([xp, y - 4, xe, y + 4], radius=4, fill=streak)
        # 3. 现在:不饿(点一闪一闪)
        k = seg(t, 0.7, 0.8)
        if k > 0:
            pulse = 1 + 0.18 * math.sin((t - 0.7) * 30) * (1 if t < 0.95 else 0)
            r = 18 * pulse
            d.ellipse([xn - r - 4, y - r - 4, xn + r + 4, y + r + 4], fill=alpha(white, k))
            d.ellipse([xn - r, y - r, xn + r, y + r], fill=alpha(streak, k))
            ctext(d, (xn, y - 70 + 10 * (1 - k)), '不饿', zh(40), alpha(white, k))
        k = seg(t, 0.84, 0.95)
        if k > 0:
            ctext(d, (W / 2, 70), 'I have eaten.  →  所以现在不饿', zh(26, 'medium'), alpha(white, k))
        frames.append(Image.alpha_composite(im, lay))
    return frames


def since_for_frames(n=44):
    """高中:since 2020 是起点,for 6 years 是一段时间,线一直连到现在。"""
    W, H = 670, 400
    bg = gradient(W, H, '#1F2B6C', '#4C6FFF')
    white = hexrgb('#FFFFFF')
    streak = hexrgb('#FFB020')
    years = list(range(2020, 2027))
    x0, x1, y = 90, 580, 250
    xs = [x0 + (x1 - x0) * i / (len(years) - 1) for i in range(len(years))]
    frames = []
    for i in range(n):
        t = i / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        d.line([(50, y), (626, y)], fill=alpha(white, .4), width=3)
        d.line([(612, y - 12), (626, y), (612, y + 12)], fill=alpha(white, .55), width=3)
        for yr, x in zip(years, xs):
            d.line([(x, y - 7), (x, y + 7)], fill=alpha(white, .5), width=2)
            ctext(d, (x, y + 34), str(yr) if yr < 2026 else '现在', (zh(20, 'regular') if yr == 2026 else en(20, False)), alpha(white, .8))
        # 起点 since
        k = seg(t, 0.03, 0.18)
        if k > 0:
            d.ellipse([xs[0] - 13, y - 13, xs[0] + 13, y + 13], fill=alpha(streak, k))
            d.rounded_rectangle([xs[0] - 72, y - 108, xs[0] + 72, y - 62], radius=23, fill=alpha(white, k))
            ctext(d, (xs[0], y - 85), 'since 2020', en(24), alpha(hexrgb('#3553E0'), k))
            ctext(d, (xs[0], y - 40), '起点', zh(20, 'regular'), alpha(white, k * .85))
        # 线一年一年往前长
        k = seg(t, 0.2, 0.72)
        if k > 0:
            xe = xs[0] + (xs[-1] - xs[0]) * k
            d.rounded_rectangle([xs[0], y - 5, xe, y + 5], radius=5, fill=streak)
            d.ellipse([xe - 9, y - 9, xe + 9, y + 9], fill=white)
        # for 6 years:上方的大括号
        k = seg(t, 0.74, 0.86)
        if k > 0:
            top = y - 150
            c = alpha(hexrgb('#FFD38A'), k)
            d.line([(xs[0], top + 14), (xs[0], top), (xs[-1], top), (xs[-1], top + 14)], fill=c, width=3)
            ctext(d, ((xs[0] + xs[-1]) / 2, top - 26), 'for 6 years', en(28), alpha(white, k))
            ctext(d, ((xs[0] + xs[-1]) / 2 + 150, top - 26), '一段时间', zh(20, 'regular'), alpha(white, k * .85))
        k = seg(t, 0.88, 0.97)
        if k > 0:
            ctext(d, (W / 2, H - 36), 'I have lived here since 2020 / for 6 years.', en(24, False), alpha(white, k))
        frames.append(Image.alpha_composite(im, lay))
    return frames


def bear_frames(n=44):
    """小学:小熊把一罐蜂蜜吃光啦。罐子从满到空,最后冒出 I have eaten the honey!"""
    W, H = 670, 460
    bg = gradient(W, H, '#FFD9A8', '#FFB27A')
    brown, dark = hexrgb('#A9682F'), hexrgb('#2B1B12')
    honey = hexrgb('#FFB020')
    frames = []
    for i in range(n):
        t = i / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        d.ellipse([500, -60, 760, 200], fill=(255, 255, 255, 40))
        # 小熊
        cx, cy = 220, 250
        bob = 6 * math.sin(t * math.pi * 6) if t < 0.7 else 0
        cy += bob
        d.ellipse([cx - 110, cy + 120, cx + 110, cy + 150], fill=hexrgb('#D97B3A', 90))
        for ex in (-72, 72):
            d.ellipse([cx + ex - 40, cy - 125, cx + ex + 40, cy - 45], fill=brown)
            d.ellipse([cx + ex - 20, cy - 105, cx + ex + 20, cy - 65], fill=hexrgb('#F8E2C4'))
        d.ellipse([cx - 116, cy - 104, cx + 116, cy + 110], fill=brown)
        for ex in (-42, 42):
            d.ellipse([cx + ex - 11, cy - 34, cx + ex + 11, cy - 12], fill=dark)
            d.ellipse([cx + ex - 4, cy - 30, cx + ex + 3, cy - 23], fill=(255, 255, 255, 230))
        for ex in (-74, 74):
            d.ellipse([cx + ex - 16, cy + 4, cx + ex + 16, cy + 28], fill=hexrgb('#FF8A7A', 140))
        d.ellipse([cx - 60, cy - 2, cx + 60, cy + 82], fill=hexrgb('#F8E2C4'))
        d.ellipse([cx - 22, cy + 6, cx + 22, cy + 32], fill=hexrgb('#3B2416'))
        # 嘴:吃的时候张合,吃完咧嘴笑
        if t < 0.72:
            o = 10 + 10 * abs(math.sin(t * math.pi * 6))
            d.ellipse([cx - 16, cy + 44, cx + 16, cy + 44 + o], fill=hexrgb('#7A2E1D'))
        else:
            d.arc([cx - 30, cy + 26, cx + 30, cy + 70], 20, 160, fill=hexrgb('#3B2416'), width=5)
        # 嘴边的蜂蜜
        k = seg(t, 0.25, 0.45)
        if k > 0:
            d.ellipse([cx + 28, cy + 52, cx + 46, cy + 70], fill=alpha(honey, k))
            d.ellipse([cx + 34, cy + 74, cx + 46, cy + 86 + 6 * k], fill=alpha(honey, k))
        # 蜂蜜罐
        jx, jy = 500, 230
        d.ellipse([jx - 84, jy + 150, jx + 84, jy + 178], fill=hexrgb('#D97B3A', 90))
        d.rounded_rectangle([jx - 76, jy - 70, jx + 76, jy + 160], radius=38, fill=hexrgb('#FFFDF7'), outline=hexrgb('#E9A45C'), width=4)
        level = 1 - seg(t, 0.08, 0.72)
        if level > 0.02:
            top = jy + 150 - 200 * level
            mask = Image.new('L', im.size, 0)
            ImageDraw.Draw(mask).rounded_rectangle([jx - 70, jy - 64, jx + 70, jy + 154], radius=34, fill=255)
            hl = Image.new('RGBA', im.size, (0, 0, 0, 0))
            ImageDraw.Draw(hl).rectangle([jx - 70, top, jx + 70, jy + 154], fill=honey)
            lay.paste(hl, (0, 0), Image.composite(mask, Image.new('L', im.size, 0), hl.split()[3]))
            d = ImageDraw.Draw(lay)
        d.rounded_rectangle([jx - 60, jy - 104, jx + 60, jy - 70], radius=10, fill=hexrgb('#FFFDF7'), outline=hexrgb('#E9A45C'), width=4)
        d.rounded_rectangle([jx - 72, jy - 132, jx + 72, jy - 100], radius=14, fill=hexrgb('#8A4B1F'))
        d.rounded_rectangle([jx - 54, jy + 10, jx + 54, jy + 62], radius=18, fill=hexrgb('#FFE3B8'))
        ctext(d, (jx, jy + 36), 'honey', en(28), hexrgb('#E86A1A'))
        # 吃光啦
        k = seg(t, 0.76, 0.88)
        if k > 0:
            fb = en(30)
            a_, b_ = 'I have eaten ', 'the honey!'
            wa, wb = d.textlength(a_, font=fb), d.textlength(b_, font=fb)
            bw, bh = wa + wb + 64, 70
            bx, by = (W - bw) / 2, 22 + 12 * (1 - k)
            d.rounded_rectangle([bx, by, bx + bw, by + bh], radius=35, fill=alpha(hexrgb('#FFFFFF'), k * .95))
            ctext(d, (bx + 32, by + bh / 2), a_, fb, alpha(hexrgb('#E86A1A'), k), anchor='lm')
            ctext(d, (bx + 32 + wa, by + bh / 2), b_, fb, alpha(hexrgb('#1F2937'), k), anchor='lm')
        frames.append(Image.alpha_composite(im, lay))
    return frames


def compare_frames(n=44):
    """大学:worked(已经离开) vs have worked(现在还在)。两条线,一条中途断,一条连到现在。"""
    W, H = 670, 400
    bg = gradient(W, H, '#0B3B36', '#0F9D8A')
    white = hexrgb('#FFFFFF')
    mint = hexrgb('#A7F0E3')
    red = hexrgb('#FF8A7A')
    frames = []
    x0, xnow = 60, 590
    for i in range(n):
        t = i / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        # 现在的竖线
        d.line([(xnow, 40), (xnow, 330)], fill=alpha(white, .35), width=2)
        ctext(d, (xnow, 356), '现在', zh(22, 'regular'), alpha(white, .8))
        rows = [
            (120, 'I worked at Huawei.', '已经离开', 0.08, 0.42, 420, red),
            (250, 'I have worked at Huawei.', '现在还在', 0.46, 0.84, xnow, mint),
        ]
        for y, label, note, a, b, xend, col in rows:
            ka = seg(t, a - 0.06, a)
            if ka <= 0:
                continue
            ctext(d, (x0, y - 42), label, en(26), alpha(white, ka), anchor='lm')
            k = seg(t, a, b)
            xe = x0 + (xend - x0) * k
            d.rounded_rectangle([x0, y - 5, max(x0 + 1, xe), y + 5], radius=5, fill=alpha(col, ka))
            d.ellipse([x0 - 9, y - 9, x0 + 9, y + 9], fill=alpha(white, ka))
            if k >= 1:
                kk = seg(t, b, b + 0.06)
                if xend < xnow:
                    d.line([(xe - 12, y - 12), (xe + 12, y + 12)], fill=alpha(red, kk), width=5)
                    d.line([(xe - 12, y + 12), (xe + 12, y - 12)], fill=alpha(red, kk), width=5)
                    ctext(d, (xe + 22, y), note, zh(22), alpha(red, kk), anchor='lm')
                else:
                    r = 13 + 3 * math.sin(t * 40)
                    d.ellipse([xe - r, y - r, xe + r, y + r], fill=alpha(mint, kk))
                    ctext(d, (xe - 22, y + 36), note, zh(22), alpha(mint, kk), anchor='rm')
        frames.append(Image.alpha_composite(im, lay))
    return frames


def parse_frames(n=48):
    """研究生:逐层拆句。Researchers / have identified / three factors / that affect sleep"""
    W, H = 670, 400
    bg = gradient(W, H, '#0B3B36', '#0F9D8A')
    white = hexrgb('#FFFFFF')
    mint = hexrgb('#A7F0E3')
    text_dark = hexrgb('#0B3B36')
    parts = [
        ('Researchers', '主语', 0.04),
        ('have identified', '谓语', 0.16),
        ('three factors', '宾语', 0.28),
    ]
    f = en(23)
    frames = []
    for i in range(n):
        t = i / (n - 1)
        im = bg.copy()
        lay = layer(im)
        d = ImageDraw.Draw(lay)
        # 第一行:主干三块
        x, y = 28, 100
        boxes = []
        for word, role, at in parts:
            w = d.textlength(word, font=f) + 32
            boxes.append((x, w, word, role, at))
            x += w + 14
        for bx, w, word, role, at in boxes:
            k = seg(t, at, at + 0.1)
            if k <= 0:
                continue
            verb = word.startswith('have')
            glow = verb and t > 0.62
            fill = alpha(white, k) if glow else alpha(hexrgb('#FFFFFF', 46), k)
            yy = y + 14 * (1 - k)
            d.rounded_rectangle([bx, yy - 30, bx + w, yy + 30], radius=16, fill=fill)
            ctext(d, (bx + w / 2, yy), word, f, alpha(text_dark if glow else white, k))
            ctext(d, (bx + w / 2, yy + 52), role, zh(20, 'semibold' if verb else 'regular'), alpha(mint if verb else white, k * .85))
        # 第二行:定语从句挂在 factors 下面
        k = seg(t, 0.42, 0.54)
        if k > 0:
            fx, fw = boxes[2][0], boxes[2][1]
            cx = fx + fw / 2
            d.line([(cx, y + 70), (cx, y + 102)], fill=alpha(mint, k), width=3)
            d.line([(cx - 8, y + 80), (cx, y + 70), (cx + 8, y + 80)], fill=alpha(mint, k), width=3)
            word = 'that affect sleep'
            w = d.textlength(word, font=f) + 32
            bx = min(W - 28 - w, cx - w / 2)
            d.rounded_rectangle([bx, y + 104, bx + w, y + 156], radius=16, fill=alpha(hexrgb('#FFFFFF', 20), k), outline=alpha(hexrgb('#7FD6C8'), k), width=2)
            ctext(d, (bx + w / 2, y + 130), word, f, alpha(white, k))
            ctext(d, (bx + w / 2, y + 178), '定语从句(修饰)', zh(20, 'regular'), alpha(white, k * .8))
        # 最后:谓语亮起来,说明为什么用 have done
        k = seg(t, 0.64, 0.76)
        if k > 0:
            ctext(d, (28, 352), 'have identified = 以前做的研究,结论到现在还算数', zh(24, 'medium'), alpha(white, k), anchor='lm')
        frames.append(Image.alpha_composite(im, lay))
    return frames


def durations(n, hold_ms=1800, step_ms=90):
    return [step_ms] * (n - 1) + [hold_ms]


GIFS = {
    'pp-kids-bear.gif': bear_frames,
    'pp-junior-timeline.gif': timeline_frames,
    'pp-senior-since-for.gif': since_for_frames,
    'pp-college-compare.gif': compare_frames,
    'pp-graduate-parse.gif': parse_frames,
}

# 朗读:文件名 → 句子
AUDIO = {
    'pp-a-honey.m4a': 'I have eaten the honey.',
    'pp-a-picture.m4a': 'I have finished my picture.',
    'pp-a-hands.m4a': 'She has washed her hands.',
    'pp-a-room.m4a': 'We have cleaned the room.',
    'pp-a-eaten.m4a': 'I have eaten.',
    'pp-a-key.m4a': 'She has lost her key.',
    'pp-a-lived.m4a': 'We have lived here for ten years.',
    'pp-a-homework.m4a': 'Have you finished your homework?',
    'pp-a-since.m4a': 'I have lived here since 2020.',
    'pp-a-firsttime.m4a': 'This is the first time I have visited the museum.',
    'pp-a-threeyears.m4a': 'It has been three years since we last met.',
    'pp-a-sofar.m4a': 'So far, we have learned two thousand words.',
    'pp-a-sent.m4a': 'I have just sent you the file.',
    'pp-a-cv.m4a': 'I have attached my CV.',
    'pp-a-review.m4a': 'Have you had a chance to review it?',
    'pp-a-received.m4a': 'We have received your application.',
    'pp-a-shown.m4a': 'Previous studies have shown that sleep affects memory.',
    'pp-a-smith.m4a': 'Smith found that sleep affects memory.',
    'pp-a-attention.m4a': 'Little attention has been paid to rural students.',
    'pp-a-todate.m4a': 'To date, no study has examined this question.',
}


def main(out):
    os.makedirs(out, exist_ok=True)
    only = set(sys.argv[2:])
    for name, fn in GIFS.items():
        if only and name not in only:
            continue
        frames = fn()
        save_gif(frames, durations(len(frames)), os.path.join(out, name))
        frames[-1].convert('RGB').save(os.path.join(out, name.replace('.gif', '-last.png')))
        print(name, os.path.getsize(os.path.join(out, name)) // 1024, 'KB')
    if only:
        return
    for name, sentence in AUDIO.items():
        path = os.path.join(out, name)
        subprocess.run(['say', '-v', 'Samantha', '-r', '165', '-o', path, '--file-format=m4af', '--data-format=aac', sentence], check=True)
    print(len(AUDIO), 'audio files')


if __name__ == '__main__':
    main(sys.argv[1] if len(sys.argv) > 1 else 'out')
