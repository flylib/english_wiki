"""
讲解卡内容脚本的公共部分(content/<批次>/make_media.py、import.py 共用):

- 画图小工具:复用 content/present-perfect/make_media.py 里的字体、渐变、缓动、存 GIF
- 例句朗读:sentence 块和 examples 每一项的英文都配朗读,文件名按句子哈希(audio_name)
- 导入:按 entryId 核对知识点 → 上传媒体(同名复用)→ 保存讲解卡(已发布)→ 题目有变化才换

批次目录里的 cards.json 结构:{"cards": [{entryId, entryTitle, stage, title, screens, questions}]},
media 块写 "media": "文件名.gif",朗读不用写。
"""
import hashlib
import importlib.util
import json
import os
import subprocess

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def _load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


# 样板间的画图工具和导入用的 Api(登录、上传、调接口)
draw = _load('pp_media', os.path.join(ROOT, 'present-perfect', 'make_media.py'))
_pp_import = _load('pp_import', os.path.join(ROOT, 'present-perfect', 'import.py'))
Api, duration = _pp_import.Api, _pp_import.duration


def load_cards(batch_dir):
    return json.load(open(os.path.join(batch_dir, 'cards.json'), encoding='utf-8'))['cards']


# ---------- 朗读 ----------

def audio_name(sentence):
    """朗读文件名:去掉 ** 后按句子算哈希"""
    s = sentence.replace('**', '').strip()
    return 't-' + hashlib.sha1(s.encode()).hexdigest()[:10] + '.m4a'


def sentences(cards):
    out = []
    for c in cards:
        for sc in c['screens']:
            for b in sc['blocks']:
                if b['type'] == 'sentence':
                    out.append(b['en'])
                if b['type'] == 'examples':
                    out.extend(it['en'] for it in b['items'])
    return list(dict.fromkeys(out))


def make_audio(cards, out):
    """用 macOS 的 say(Samantha 美音)给所有例句出朗读,已有的跳过"""
    os.makedirs(out, exist_ok=True)
    done = 0
    for s in sentences(cards):
        path = os.path.join(out, audio_name(s))
        if not os.path.exists(path):
            subprocess.run(['say', '-v', 'Samantha', '-r', '165', '-o', path, '--file-format=m4af', '--data-format=aac',
                            s.replace('**', '')], check=True)
            done += 1
    print(done, 'audio files')


# ---------- 导入 ----------

_Q_FIELDS = ('type', 'prompt', 'context', 'stem', 'options', 'answer', 'explanation')


def _q_key(q):
    """比较题目内容用:后台存的是 JSON 字符串,cards.json 里是对象,统一成同一种样子"""
    out = []
    for f in _Q_FIELDS:
        v = q.get(f)
        if isinstance(v, str) and f in ('options', 'answer'):
            try:
                v = json.loads(v) if v else None
            except ValueError:
                pass
        if v in ('', [], None):
            v = None
        out.append(json.dumps(v, ensure_ascii=False, sort_keys=True))
    return tuple(out)


def import_cards(batch_dir, media_dir, base='http://localhost:739', dry=False):
    cards = load_cards(batch_dir)
    api = Api(base)
    api.login()
    have = {m['name']: m['id'] for m in api.call('GET', '/wiki/media?pageSize=2000')['data']['list']}

    def media_id(name):
        if name not in have:
            p = os.path.join(media_dir, name)
            if not os.path.exists(p):
                raise SystemExit(f'缺素材 {p}:先跑 make_media.py')
            if dry:
                return 0
            res = api.upload(p, {'name': name, 'duration': duration(p)})
            have[name] = res['data']['media']['id']
            print('  上传', name)
        return have[name]

    for card in cards:
        eid = card['entryId']
        entry = api.call('GET', f'/wiki/entry/{eid}')['data']
        if entry['title'] != card['entryTitle']:
            raise SystemExit(f'知识点 {eid} 的标题是「{entry["title"]}」,和 cards.json 里的「{card["entryTitle"]}」对不上')

        screens = []
        for sc in card['screens']:
            blocks = []
            for b in sc['blocks']:
                b = dict(b)
                if 'media' in b:
                    b['mediaId'] = media_id(b.pop('media'))
                if b['type'] == 'sentence':
                    b['audioId'] = media_id(audio_name(b['en']))
                if 'items' in b:
                    items = []
                    for it in b['items']:
                        it = dict(it)
                        if b['type'] == 'examples':
                            it['audioId'] = media_id(audio_name(it['en']))
                        items.append(it)
                    b['items'] = items
                blocks.append(b)
            screens.append({'blocks': blocks})
        if dry:
            print(f'(dry) {card["stage"]:7s} {entry["title"]}: {len(screens)} 屏,{len(card["questions"])} 道题')
            continue
        api.call('POST', '/wiki/card', {'entryId': eid, 'stage': card['stage'], 'title': card['title'], 'screens': screens, 'status': 'published'})

        old = api.call('GET', f'/wiki/question?entryId={eid}&stage={card["stage"]}')['data']
        same = [_q_key(q) for q in old] == [_q_key(q) for q in card['questions']]
        if not same:
            # 后台删除是软删除;只在题目真的变了时才换,免得每次导入都在库里留一批已删的旧题
            for q in old:
                api.call('DELETE', f'/wiki/question/{q["id"]}')
            for i, q in enumerate(card['questions']):
                api.call('POST', '/wiki/question', dict(q, entryId=eid, stage=card['stage'], sort=i + 1, status='published'))
        print(f'{card["stage"]:7s} {entry["title"]}: {len(screens)} 屏,{len(card["questions"])} 道题' + ('' if not same else '(题目没变)'))
