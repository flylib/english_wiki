"""
检查一个批次目录的 cards.json 写得对不对(不连后台、不写库,只读仓库数据库核对知识点标题)。

    python3 content/_lib/check_cards.py content/<批次> [--media 媒体映射.json]

查的是前几批踩过的坑:块类型和必填字段、**加粗** 放在不渲染的字段里、formula 当成"并列 / 箭头"用
(各段之间会自动显示 +)、每张卡 3 屏 3 题、选择题答案越界、填空题空的个数、连词成句选项和答案对不上、
第 1 屏第 1 块必须是动图、同一个知识点同一个学段只能一张卡。
"""
import json
import os
import re
import sqlite3
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

BLOCKS = {
    'media': ['media'], 'plain': ['text'], 'sentence': ['en', 'zh'], 'formula': ['parts'], 'examples': ['items'],
    'compare': ['items'], 'mistake': ['wrong', 'right', 'why'], 'chips': ['items'], 'hint': ['text'], 'text': ['text'],
}
BOLD_OK = {('sentence', 'en'), ('examples', 'item.en'), ('formula', 'parts')}
STAGES = {'primary', 'junior', 'senior', 'college', 'graduate'}


def main(batch, media_map=None):
    path = os.path.join(batch, 'cards.json')
    cards = json.load(open(path, encoding='utf-8'))['cards']
    db = sqlite3.connect('file:' + os.path.join(ROOT, 'server', 'go-admin-db.db') + '?mode=ro', uri=True)
    titles = dict(db.execute('select id, title from wiki_entry where deleted_at is null'))
    errs = []
    seen = set()

    def err(card, msg):
        errs.append(f'[{card.get("stage")} #{card.get("entryId")} {card.get("entryTitle", "")[:12]}] {msg}')

    for c in cards:
        eid = c.get('entryId')
        if titles.get(eid) != c.get('entryTitle'):
            err(c, f'entryTitle 和库里的不一致:库里是「{titles.get(eid)}」')
        if c.get('stage') not in STAGES:
            err(c, f'stage 不对:{c.get("stage")}')
        key = (eid, c.get('stage'))
        if key in seen:
            err(c, '同一个知识点同一个学段重复了')
        seen.add(key)
        screens = c.get('screens', [])
        if len(screens) != 3:
            err(c, f'应该 3 屏,实际 {len(screens)}')
        for si, sc in enumerate(screens):
            blocks = sc.get('blocks', [])
            if not blocks:
                err(c, f'第 {si + 1} 屏是空的')
            for bi, b in enumerate(blocks):
                where = f'第 {si + 1} 屏第 {bi + 1} 块({b.get("type")})'
                t = b.get('type')
                if t not in BLOCKS:
                    err(c, f'{where}:不认识的类型')
                    continue
                for f in BLOCKS[t]:
                    if not b.get(f):
                        err(c, f'{where}:缺 {f}')
                if t in ('examples', 'compare', 'chips'):
                    for it in b.get('items', []):
                        if not str(it.get('en', '')).strip():
                            err(c, f'{where}:有一项英文是空的')
                        if t != 'chips' and not str(it.get('zh', '')).strip():
                            err(c, f'{where}:「{it.get("en")}」缺中文')
                        if '**' in str(it.get('en', '')) and t != 'examples':
                            err(c, f'{where}:{t} 里的 ** 不会渲染成加粗')
                        if '**' in str(it.get('zh', '')):
                            err(c, f'{where}:中文里的 ** 不会渲染')
                for f in ('text', 'zh', 'wrong', 'right', 'why', 'title', 'caption'):
                    if '**' in str(b.get(f, '')):
                        err(c, f'{where}:{f} 里的 ** 不会渲染成加粗')
                if t == 'formula':
                    parts = b.get('parts', [])
                    if len(parts) < 2:
                        err(c, f'{where}:公式至少两段')
                    for p in parts:
                        if p.strip() in ('+', '→', '->', '=', '/') or p.strip().startswith('→'):
                            err(c, f'{where}:formula 各段之间会自动加 +,段里不要写「{p}」;并列的说法用 chips')
                if t == 'sentence' and '**' not in b.get('en', ''):
                    err(c, f'{where}:重点例句要用 ** 标出关键部分')
                if t == 'media':
                    if (si, bi) != (0, 0):
                        err(c, f'{where}:动图应该是第 1 屏第 1 块')
                    if media_map and b.get('media') != media_map.get(str(eid)):
                        err(c, f'{where}:动图文件名应该是 {media_map.get(str(eid))}')
        if not screens or not screens[0].get('blocks') or screens[0]['blocks'][0].get('type') != 'media':
            err(c, '第 1 屏第 1 块必须是动图(media)')
        qs = c.get('questions', [])
        if len(qs) != 3:
            err(c, f'应该 3 道题,实际 {len(qs)}')
        for qi, q in enumerate(qs):
            where = f'第 {qi + 1} 题({q.get("type")})'
            if not q.get('prompt') or not q.get('explanation'):
                err(c, f'{where}:缺 prompt 或 explanation')
            if q.get('type') == 'choice':
                opts = q.get('options', [])
                if not (2 <= len(opts) <= 4):
                    err(c, f'{where}:选项要 2~4 个')
                if not isinstance(q.get('answer'), int) or not (0 <= q['answer'] < len(opts)):
                    err(c, f'{where}:answer 是选项下标,越界了')
                if len(set(opts)) != len(opts):
                    err(c, f'{where}:有重复选项')
                if not q.get('stem') and not q.get('context'):
                    err(c, f'{where}:选择题要有 stem 或 context')
            elif q.get('type') == 'fill':
                stem = q.get('stem', '')
                if stem.count('___') != 1:
                    err(c, f'{where}:填空题的 stem 要有且只有一个 ___')
                if not isinstance(q.get('answer'), list) or not q['answer']:
                    err(c, f'{where}:answer 是可接受答案的数组')
            elif q.get('type') == 'order':
                if sorted(q.get('options', [])) != sorted(q.get('answer', [])):
                    err(c, f'{where}:options 必须正好是 answer 打乱顺序')
                if q.get('options') == q.get('answer'):
                    err(c, f'{where}:options 没打乱')
                if not q.get('context'):
                    err(c, f'{where}:连词成句要有中文 context')
            else:
                err(c, f'{where}:题型只能是 choice / fill / order')
        text = json.dumps(c, ensure_ascii=False)
        if re.search(r'[，：；（）]', text):
            err(c, '有全角 , : ; ( ),仓库约定用半角(句号用 。、顿号用 、)')

    for e in errs:
        print('✗', e)
    print(f'{len(cards)} 张卡,{len(errs)} 个问题')
    return not errs


if __name__ == '__main__':
    mm = None
    if '--media' in sys.argv:
        mm = json.load(open(sys.argv[sys.argv.index('--media') + 1], encoding='utf-8'))
    sys.exit(0 if main(sys.argv[1], mm) else 1)
