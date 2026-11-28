"""
第一章"词类"初中 / 高中讲解卡的媒体:每个词类一张"高亮句子"动图 + 卡片例句朗读。
模板在 content/_lib/highlight.py,朗读和导入在 content/_lib/kit.py。

    python3 content/word-class/make_media.py out_dir [只生成某几张 gif 的文件名…]
"""
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import highlight  # noqa: E402
import kit  # noqa: E402

GIFS = {
    'wc-noun.gif': {
        'title': '名词:人、事、物的名字',
        'rows': [
            {'tiles': ['My', 'sister', 'bought', 'two', 'apples.'], 'marks': [(1, '名词', 'cyan'), (4, '复数名词', 'cyan')]},
            {'tiles': ['Water', 'is', 'important.'], 'marks': [(0, '不可数名词', 'gold')]},
        ],
        'caption': '可数名词有单复数,不可数名词没有复数',
    },
    'wc-pronoun.gif': {
        'title': '代词:替名词站岗',
        'rows': [
            {'tiles': ['Tom', 'is', 'my', 'friend.'], 'marks': [(2, '物主代词', 'gold')]},
            {'tiles': ['He', 'often', 'helps', 'me.'], 'marks': [(0, '主格:代替 Tom', 'cyan'), (3, '宾格', 'pink')]},
        ],
        'caption': '主语用主格,动词、介词后面用宾格',
    },
    'wc-verb.gif': {
        'title': '动词:句子的发动机',
        'rows': [
            {'tiles': ['She', 'plays', 'the piano.'], 'marks': [(1, '实义动词:做什么', 'green')]},
            {'tiles': ['She', 'can', 'play', 'very well.'], 'marks': [(1, '情态动词', 'purple'), (2, '动词原形', 'green')]},
        ],
        'caption': '动词四大类:实义动词、系动词、助动词、情态动词',
    },
    'wc-adjective.gif': {
        'title': '形容词:说“什么样的”',
        'rows': [
            {'tiles': ['a', 'tall', 'boy'], 'marks': [(1, '修饰名词', 'gold', 2)]},
            {'tiles': ['The boy', 'is', 'tall.'], 'marks': [(2, '放在系动词后面', 'gold')]},
        ],
        'caption': '形容词放在名词前,或者系动词后',
    },
    'wc-adverb.gif': {
        'title': '副词:说“怎么样地”',
        'rows': [
            {'tiles': ['He', 'runs', 'fast.'], 'marks': [(2, '修饰动词:怎么跑', 'orange', 1)]},
            {'tiles': ['It', 'is', 'very', 'cold.'], 'marks': [(2, '修饰形容词:多冷', 'orange', 3)]},
        ],
        'caption': '副词修饰动词、形容词,也能修饰整句',
    },
    'wc-numeral.gif': {
        'title': '数词:数个数,排顺序',
        'rows': [
            {'tiles': ['I', 'have', 'three', 'books.'], 'marks': [(2, '基数词:几个', 'cyan')]},
            {'tiles': ['It is my', 'first', 'time.'], 'marks': [(1, '序数词:第几', 'gold')]},
        ],
        'caption': '基数词 one, two…  序数词 first, second…',
    },
    'wc-article.gif': {
        'title': '冠词:a / an / the',
        'rows': [
            {'tiles': ['a book', 'an apple', 'an hour'], 'marks': [(0, '辅音音开头', 'cyan'), (1, '元音音开头', 'gold'), (2, 'h 不发音', 'gold')]},
            {'tiles': ['The', 'sun', 'is hot.'], 'marks': [(0, '独一无二的用 the', 'pink', 1)]},
        ],
        'caption': 'a / an 看读音,不看字母;the 指特定的那一个',
    },
    'wc-preposition.gif': {
        'title': '介词:把名词挂到句子上',
        'rows': [
            {'tiles': ['at', '7:00', 'on', 'Monday', 'in', 'May'], 'marks': [(0, '钟点', 'cyan'), (2, '某一天', 'gold'), (4, '月、年', 'pink')]},
            {'tiles': ['The cat', 'is', 'under', 'the table.'], 'marks': [(2, '地点:在下面', 'green', 3)]},
        ],
        'caption': '介词后面跟名词、代词或 doing',
    },
    'wc-conjunction.gif': {
        'title': '连词:把词和句子连起来',
        'rows': [
            {'tiles': ['I like tea', 'and', 'she likes coffee.'], 'marks': [(1, '并列:和', 'cyan')]},
            {'tiles': ['I stayed home', 'because', 'it rained.'], 'marks': [(1, '原因:因为', 'gold')]},
        ],
        'caption': '并列连词连两个平等的部分,从属连词引出从句',
    },
    'wc-interjection.gif': {
        'title': '感叹词:情绪的出口',
        'rows': [
            {'tiles': ['Wow,', 'what a big cake!'], 'marks': [(0, '惊喜', 'gold')]},
            {'tiles': ['Oops,', 'I dropped it.'], 'marks': [(0, '哎呀,出错了', 'pink')]},
        ],
        'caption': '感叹词后面常跟逗号或感叹号',
    },
}

if __name__ == '__main__':
    out = sys.argv[1] if len(sys.argv) > 1 else 'out'
    only = set(sys.argv[2:])
    highlight.build(GIFS, out, only)
    if not only and os.path.exists(os.path.join(HERE, 'cards.json')):
        kit.make_audio(kit.load_cards(HERE), out)
