"""
检查 content/words/words.json(单词卡词库)写得对不对。

    python3 content/words/check_words.py

格式:{"words": [{word, phonetic, pos, meaning, example, exampleZh, stage, theme}]}
- word:单词或常用词组(小写,专有名词除外)
- phonetic:英式音标,两边带斜线,比如 /ˈæp.l/ 或 /ˈæpl/
- pos:词性缩写 n. / v. / adj. / adv. / prep. / pron. / conj. / num. / int. / phr.,多个用 & 连
- meaning:中文释义,简短(多个义项用 ; 分开)
- example / exampleZh:一个例句和翻译,例句里要出现这个词(或它的变形)
- stage:这个词第一次该学的学段 primary / junior / senior / college / graduate
- theme:主题,见 THEMES
"""
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
STAGES = ['primary', 'junior', 'senior', 'college', 'graduate']
THEMES = {'family', 'school', 'food', 'body', 'animal', 'weather', 'time', 'place', 'daily', 'feeling', 'hobby',
          'travel', 'health', 'nature', 'society', 'technology', 'culture', 'work', 'study', 'academic', 'abstract'}
POS = {'n.', 'v.', 'adj.', 'adv.', 'prep.', 'pron.', 'conj.', 'num.', 'int.', 'phr.', 'art.', 'aux.'}
WANT = {'primary': 80, 'junior': 120, 'senior': 120, 'college': 80, 'graduate': 60}


def main():
    words = json.load(open(os.path.join(HERE, 'words.json'), encoding='utf-8'))['words']
    errs, seen, count = [], set(), {s: 0 for s in STAGES}
    for i, w in enumerate(words):
        tag = f'#{i + 1} {w.get("word")}'
        for f in ('word', 'phonetic', 'pos', 'meaning', 'example', 'exampleZh', 'stage', 'theme'):
            if not str(w.get(f, '')).strip():
                errs.append(f'{tag}:缺 {f}')
        key = w.get('word', '').strip().lower()
        if key in seen:
            errs.append(f'{tag}:重复')
        seen.add(key)
        if w.get('stage') not in STAGES:
            errs.append(f'{tag}:stage 不对')
        else:
            count[w['stage']] += 1
        if w.get('theme') not in THEMES:
            errs.append(f'{tag}:theme 不在列表里:{w.get("theme")}')
        if not re.fullmatch(r'/[^/\s][^/]*/', w.get('phonetic', '')):
            errs.append(f'{tag}:音标要写成 /…/')
        for p in str(w.get('pos', '')).split('&'):
            if p.strip() not in POS:
                errs.append(f'{tag}:词性 {p} 不认识')
        stem = key.split()[0][:4] if key else ''
        if stem and stem not in w.get('example', '').lower():
            errs.append(f'{tag}:例句里没看到这个词')
        if re.search(r'[，：；（）]', w.get('meaning', '') + w.get('exampleZh', '')):
            errs.append(f'{tag}:中文用半角 , : ; ( )')
    for s in STAGES:
        if count[s] < WANT[s]:
            errs.append(f'{s} 只有 {count[s]} 个,要 {WANT[s]} 个')
    for e in errs:
        print('✗', e)
    print(f'{len(words)} 个词,{len(errs)} 个问题;各学段:{count}')
    return not errs


if __name__ == '__main__':
    sys.exit(0 if main() else 1)
