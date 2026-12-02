"""
把 words.json(单词卡词库)经后台接口导入:每个词用 macOS say 生成朗读(只读单词本身),
上传成媒体(同名复用),再按拼写新增或更新单词。可以重复跑。

    python3 content/words/check_words.py
    python3 content/words/import.py /tmp/word-audio [http://localhost:739]
"""
import hashlib
import json
import os
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import kit  # noqa: E402


def audio_name(word):
    return 'w-' + hashlib.sha1(word.strip().lower().encode()).hexdigest()[:10] + '.m4a'


def main(out, base):
    words = json.load(open(os.path.join(HERE, 'words.json'), encoding='utf-8'))['words']
    os.makedirs(out, exist_ok=True)
    made = 0
    for w in words:
        p = os.path.join(out, audio_name(w['word']))
        if not os.path.exists(p):
            subprocess.run(['say', '-v', 'Samantha', '-r', '150', '-o', p, '--file-format=m4af', '--data-format=aac', w['word']], check=True)
            made += 1
    print(made, 'word audio files')

    api = kit.Api(base)
    api.login()
    have = {m['name']: m['id'] for m in api.call('GET', '/wiki/media?pageSize=5000')['data']['list']}
    uploaded = 0
    for i, w in enumerate(words):
        name = audio_name(w['word'])
        if name not in have:
            p = os.path.join(out, name)
            res = api.upload(p, {'name': name, 'duration': kit.duration(p)})
            have[name] = res['data']['media']['id']
            uploaded += 1
        body = {k: w[k] for k in ('word', 'phonetic', 'pos', 'meaning', 'example', 'exampleZh', 'stage', 'theme')}
        body.update(audioId=have[name], sort=i + 1, status='published')
        api.call('POST', '/wiki/word', body)
    print(f'{len(words)} 个词已导入,新上传朗读 {uploaded} 个')


if __name__ == '__main__':
    main(sys.argv[1], sys.argv[2] if len(sys.argv) > 2 else 'http://localhost:739')
