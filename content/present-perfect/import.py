"""
把 cards.json(五个学段的"现在完成时"讲解卡和题目)经后台接口导入,顺便把接口走一遍:
登录 → 上传媒体(同名的已有就复用)→ 按学段保存讲解卡(已发布)→ 题目先清掉该学段的再重新加。

    python3 content/present-perfect/make_media.py /tmp/pp-media   # 先生成素材
    python3 content/present-perfect/import.py /tmp/pp-media [http://localhost:739]

可以重复跑,结果一样。
"""
import json
import mimetypes
import os
import subprocess
import sys
import urllib.parse
import urllib.request
import uuid

from PIL import Image

HERE = os.path.dirname(os.path.abspath(__file__))


class Api:
    def __init__(self, base):
        self.base = base.rstrip('/') + '/api/v1'
        self.token = ''

    def call(self, method, path, body=None, raw=None, ctype=None):
        headers = {}
        data = None
        if body is not None:
            data = json.dumps(body).encode()
            headers['Content-Type'] = 'application/json'
        if raw is not None:
            data, headers['Content-Type'] = raw, ctype
        if self.token:
            headers['Authorization'] = 'Bearer ' + self.token
        req = urllib.request.Request(self.base + path, data=data, headers=headers, method=method)
        with urllib.request.urlopen(req) as r:
            res = json.loads(r.read())
        if res.get('code') != 200:
            raise SystemExit(f'{method} {path} 失败:{res.get("msg")}')
        return res

    def login(self):
        res = self.call('POST', '/login', {'username': 'admin', 'password': '123456', 'code': '0', 'uuid': 'x'})
        self.token = res['token']

    def upload(self, path, extra):
        boundary = uuid.uuid4().hex
        parts = []
        for k, v in extra.items():
            parts.append(f'--{boundary}\r\nContent-Disposition: form-data; name="{k}"\r\n\r\n{v}\r\n'.encode())
        name = os.path.basename(path)
        mime = mimetypes.guess_type(name)[0] or 'application/octet-stream'
        with open(path, 'rb') as f:
            parts.append(f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="{name}"\r\nContent-Type: {mime}\r\n\r\n'.encode() + f.read() + b'\r\n')
        parts.append(f'--{boundary}--\r\n'.encode())
        return self.call('POST', '/wiki/media', raw=b''.join(parts), ctype='multipart/form-data; boundary=' + boundary)


def duration(path):
    """秒数:GIF 把每帧时长加起来,音频用 macOS 的 afinfo"""
    if path.endswith('.gif'):
        im = Image.open(path)
        total = 0
        for i in range(im.n_frames):
            im.seek(i)
            total += im.info.get('duration', 100)
        return round(total / 1000)
    out = subprocess.run(['afinfo', path], capture_output=True, text=True).stdout
    for line in out.splitlines():
        if 'estimated duration' in line:
            return max(1, round(float(line.split(':')[1].split()[0])))
    return 0


def main(media_dir, base):
    spec = json.load(open(os.path.join(HERE, 'cards.json'), encoding='utf-8'))
    api = Api(base)
    api.login()

    entries = api.call('GET', '/wiki/entry?pageSize=500&keyword=' + urllib.parse.quote('现在完成时'))['data']['list']
    entry = next(e for e in entries if e['title'] == spec['entryTitle'])
    eid = entry['id']
    print('知识点', eid, entry['title'])

    have = {m['name']: m['id'] for m in api.call('GET', '/wiki/media?pageSize=500')['data']['list']}
    ids = {}

    def media_id(name):
        if name in ids:
            return ids[name]
        if name not in have:
            p = os.path.join(media_dir, name)
            res = api.upload(p, {'name': name, 'duration': duration(p)})
            have[name] = res['data']['media']['id']
            print('  上传', name)
        ids[name] = have[name]
        return ids[name]

    for card in spec['cards']:
        screens = []
        for sc in card['screens']:
            blocks = []
            for b in sc['blocks']:
                b = dict(b)
                if 'media' in b:
                    b['mediaId'] = media_id(b.pop('media'))
                if 'audio' in b:
                    b['audioId'] = media_id(b.pop('audio'))
                if 'items' in b:
                    items = []
                    for it in b['items']:
                        it = dict(it)
                        if 'audio' in it:
                            it['audioId'] = media_id(it.pop('audio'))
                        items.append(it)
                    b['items'] = items
                blocks.append(b)
            screens.append({'blocks': blocks})
        api.call('POST', '/wiki/card', {'entryId': eid, 'stage': card['stage'], 'title': card['title'], 'screens': screens, 'status': 'published'})

        old = api.call('GET', f'/wiki/question?entryId={eid}&stage={card["stage"]}')['data']
        for q in old:
            api.call('DELETE', f'/wiki/question/{q["id"]}')
        for i, q in enumerate(card['questions']):
            body = dict(q, entryId=eid, stage=card['stage'], sort=i + 1, status='published')
            api.call('POST', '/wiki/question', body)
        print(f'{card["stage"]}: {len(screens)} 屏,{len(card["questions"])} 道题')


if __name__ == '__main__':
    main(sys.argv[1], sys.argv[2] if len(sys.argv) > 2 else 'http://localhost:739')
