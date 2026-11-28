"""
第二章"句子成分"初中 / 高中讲解卡的媒体:每个成分一张"高亮句子"动图 + 卡片例句朗读。
成分配色固定(highlight.ROLE):主语蓝、谓语绿、宾语粉、表语紫、定语金、状语橙、补语青。

    python3 content/sentence-elements/make_media.py out_dir [只生成某几张 gif 的文件名…]
"""
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import highlight  # noqa: E402
import kit  # noqa: E402

R = highlight.ROLE

GIFS = {
    'se-subject.gif': {
        'title': '主语:句子在说谁、说什么',
        'rows': [
            {'tiles': ['The boy', 'is reading.'], 'marks': [(0, '主语', R['主语'])]},
            {'tiles': ['Swimming', 'is fun.'], 'marks': [(0, '动名词作主语', R['主语'])]},
        ],
        'caption': '英语句子不能缺主语',
    },
    'se-predicate.gif': {
        'title': '谓语:主语做什么、怎么样',
        'rows': [
            {'tiles': ['She', 'sings', 'well.'], 'marks': [(1, '谓语', R['谓语'])]},
            {'tiles': ['She', 'has finished', 'her work.'], 'marks': [(1, '谓语可以是几个词', R['谓语'])]},
        ],
        'caption': '谓语里一定有动词,时态、单复数都体现在它身上',
    },
    'se-object.gif': {
        'title': '宾语:动作的对象',
        'rows': [
            {'tiles': ['I', 'love', 'music.'], 'marks': [(1, '谓语', R['谓语']), (2, '宾语', R['宾语'])]},
            {'tiles': ['He', 'gave', 'me', 'a book.'], 'marks': [(2, '间接宾语:给谁', R['宾语']), (3, '直接宾语:给什么', R['宾语'])]},
        ],
        'caption': '宾语放在及物动词或介词后面',
    },
    'se-predicative.gif': {
        'title': '表语:说主语是什么、怎么样',
        'rows': [
            {'tiles': ['The soup', 'tastes', 'good.'], 'marks': [(1, '系动词', R['谓语']), (2, '表语', R['表语'])]},
            {'tiles': ['My dream', 'is', 'to be a doctor.'], 'marks': [(2, '不定式作表语', R['表语'])]},
        ],
        'caption': '表语跟在系动词后面',
    },
    'se-attribute.gif': {
        'title': '定语:修饰名词',
        'rows': [
            {'tiles': ['a', 'red', 'apple'], 'marks': [(1, '定语', R['定语'], 2)]},
            {'tiles': ['the girl', 'in the red dress'], 'marks': [(1, '长定语放后面', R['定语'], 0)]},
        ],
        'caption': '短的定语放名词前,长的放名词后',
    },
    'se-adverbial.gif': {
        'title': '状语:时间、地点、方式、原因……',
        'rows': [
            {'tiles': ['I', 'get up', 'at six', 'every day.'], 'marks': [(2, '时间', R['状语']), (3, '频率', R['状语'])]},
            {'tiles': ['She', 'speaks', 'slowly.'], 'marks': [(2, '方式', R['状语'], 1)]},
        ],
        'caption': '状语修饰动词或整句,位置比较灵活',
    },
    'se-complement.gif': {
        'title': '补语:补充说明宾语',
        'rows': [
            {'tiles': ['We', 'call', 'him', 'Tom.'], 'marks': [(2, '宾语', R['宾语']), (3, '宾补', R['补语'], 2)]},
            {'tiles': ['The news', 'made', 'me', 'happy.'], 'marks': [(2, '宾语', R['宾语']), (3, '宾补', R['补语'], 2)]},
        ],
        'caption': '去掉宾补,意思就不完整了',
    },
    'se-linking-verb.gif': {
        'title': '系动词:连接主语和表语的桥',
        'rows': [
            {'tiles': ['She', 'looks', 'happy.'], 'marks': [(1, '系动词', R['谓语']), (2, '表语', R['表语'])]},
            {'tiles': ['It', 'is getting', 'cold.'], 'marks': [(1, '变化类系动词', R['谓语']), (2, '表语', R['表语'])]},
        ],
        'caption': '系动词后面接形容词,不接副词',
    },
    'se-long-sentence.gif': {
        'title': '长句拆解:先找主干,再挂修饰',
        'rows': [
            {'tiles': ['The book', 'that you gave me', 'is', 'very useful.'],
             'marks': [(2, '谓语', R['谓语']), (0, '主语', R['主语']), (3, '表语', R['表语']), (1, '定语从句', R['定语'], 0)]},
        ],
        'caption': '主干:The book is very useful.',
    },
}

if __name__ == '__main__':
    out = sys.argv[1] if len(sys.argv) > 1 else 'out'
    only = set(sys.argv[2:])
    highlight.build(GIFS, out, only)
    if not only and os.path.exists(os.path.join(HERE, 'cards.json')):
        kit.make_audio(kit.load_cards(HERE), out)
