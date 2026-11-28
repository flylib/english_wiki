"""
把 cards.json(第五章 动词时态的初中 / 高中讲解卡和题目)经后台接口导入:
登录 → 核对知识点 → 上传媒体(同名的已有就复用)→ 按学段保存讲解卡(已发布)→ 该学段的题先清掉再重新加。
sentence 块和 examples 每一项的英文自动配上朗读(文件名规则见 make_media.audio_name)。

    python3 content/tenses/make_media.py /tmp/tense-media      # 先生成素材
    python3 content/tenses/import.py /tmp/tense-media [http://localhost:739]

可以重复跑,结果一样。
"""
import importlib.util
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


pp = load('pp_import', os.path.join(HERE, '..', 'present-perfect', 'import.py'))
media = load('tense_media', os.path.join(HERE, 'make_media.py'))


def main(media_dir, base):
    cards = json.load(open(os.path.join(HERE, 'cards.json'), encoding='utf-8'))['cards']
    api = pp.Api(base)
    api.login()

    have = {m['name']: m['id'] for m in api.call('GET', '/wiki/media?pageSize=1000')['data']['list']}

    def media_id(name):
        if name not in have:
            p = os.path.join(media_dir, name)
            if not os.path.exists(p):
                raise SystemExit(f'缺素材 {p}:先跑 make_media.py')
            res = api.upload(p, {'name': name, 'duration': pp.duration(p)})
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
                    b['audioId'] = media_id(media.audio_name(b['en']))
                if 'items' in b:
                    items = []
                    for it in b['items']:
                        it = dict(it)
                        if b['type'] == 'examples':
                            it['audioId'] = media_id(media.audio_name(it['en']))
                        items.append(it)
                    b['items'] = items
                blocks.append(b)
            screens.append({'blocks': blocks})
        api.call('POST', '/wiki/card', {'entryId': eid, 'stage': card['stage'], 'title': card['title'], 'screens': screens, 'status': 'published'})

        old = api.call('GET', f'/wiki/question?entryId={eid}&stage={card["stage"]}')['data']
        for q in old:
            api.call('DELETE', f'/wiki/question/{q["id"]}')
        for i, q in enumerate(card['questions']):
            api.call('POST', '/wiki/question', dict(q, entryId=eid, stage=card['stage'], sort=i + 1, status='published'))
        print(f'{card["stage"]:7s} {entry["title"]}: {len(screens)} 屏,{len(card["questions"])} 道题')


if __name__ == '__main__':
    main(sys.argv[1], sys.argv[2] if len(sys.argv) > 2 else 'http://localhost:739')
