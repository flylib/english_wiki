"""
第三章"五大基本句型"和第四章"句子种类"初中 / 高中讲解卡的媒体:每个知识点一张"高亮句子"动图 + 例句朗读。
模板在 content/_lib/highlight.py,朗读和导入在 content/_lib/kit.py。

    python3 content/sentence-patterns/make_media.py out_dir [只生成某几张 gif 的文件名…]
"""
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import highlight  # noqa: E402
import kit  # noqa: E402

R = highlight.ROLE

GIFS = {
    'sp-sv.gif': {
        'title': '句型① 主谓:最短的完整句',
        'rows': [
            {'tiles': ['Birds', 'fly.'], 'marks': [(0, '主语', R['主语']), (1, '谓语(不及物)', R['谓语'])]},
            {'tiles': ['The meeting', 'began', 'at nine.'], 'marks': [(1, '谓语', R['谓语']), (2, '状语:可以加修饰', R['状语'])]},
        ],
        'caption': '不及物动词后面不跟宾语',
    },
    'sp-svp.gif': {
        'title': '句型② 主系表:说主语是什么、怎么样',
        'rows': [
            {'tiles': ['The music', 'sounds', 'beautiful.'], 'marks': [(0, '主语', R['主语']), (1, '系动词', R['谓语']), (2, '表语', R['表语'])]},
            {'tiles': ['He', 'became', 'a doctor.'], 'marks': [(1, '系动词', R['谓语']), (2, '表语', R['表语'])]},
        ],
        'caption': '系动词 + 表语',
    },
    'sp-svo.gif': {
        'title': '句型③ 主谓宾:最常用的句型',
        'rows': [
            {'tiles': ['I', 'like', 'English.'], 'marks': [(0, '主语', R['主语']), (1, '谓语', R['谓语']), (2, '宾语', R['宾语'])]},
            {'tiles': ['She', 'is reading', 'a novel.'], 'marks': [(1, '谓语', R['谓语']), (2, '宾语', R['宾语'])]},
        ],
        'caption': '及物动词后面一定要有宾语',
    },
    'sp-svoo.gif': {
        'title': '句型④ 双宾语:给谁什么',
        'rows': [
            {'tiles': ['Mom', 'bought', 'me', 'a new bag.'], 'marks': [(2, '间接宾语:给谁', R['宾语']), (3, '直接宾语:给什么', R['宾语'])]},
            {'tiles': ['Mom', 'bought', 'a new bag', 'for me.'], 'marks': [(2, '物在前', R['宾语']), (3, '人放后面加 for', R['状语'])]},
        ],
        'caption': '人在前、物在后;物提前,人前面要加 to / for',
    },
    'sp-svoc.gif': {
        'title': '句型⑤ 复合宾语:宾语 + 补语',
        'rows': [
            {'tiles': ['They', 'made', 'him', 'captain.'], 'marks': [(2, '宾语', R['宾语']), (3, '宾补', R['补语'], 2)]},
            {'tiles': ['Keep', 'the room', 'clean.'], 'marks': [(1, '宾语', R['宾语']), (2, '宾补', R['补语'], 1)]},
        ],
        'caption': '宾补说明宾语“成了什么、处于什么状态”',
    },
    'st-declarative.gif': {
        'title': '陈述句:把事情说清楚',
        'rows': [
            {'tiles': ['She', 'likes', 'music.'], 'marks': [(0, '主语在前', R['主语']), (1, '谓语在后', R['谓语'])]},
            {'tiles': ['She', "doesn't like", 'music.'], 'marks': [(1, '否定:助动词 + not', 'pink')]},
        ],
        'caption': '正常语序,句末用句号',
    },
    'st-interrogative.gif': {
        'title': '疑问句:有问有答',
        'rows': [
            {'tiles': ['Do', 'you', 'like', 'music?'], 'marks': [(0, '助动词提前', 'gold'), (3, '句末问号', 'gold')]},
            {'tiles': ['What', 'do', 'you', 'like?'], 'marks': [(0, '疑问词开头', 'pink'), (1, '再接助动词', 'gold')]},
        ],
        'caption': '一般疑问句答 Yes / No,特殊疑问句不能',
    },
    'st-imperative.gif': {
        'title': '祈使句:请别人做或不做',
        'rows': [
            {'tiles': ['Open', 'the door,', 'please.'], 'marks': [(0, '动词原形开头', R['谓语'])]},
            {'tiles': ["Don't", 'be', 'late!'], 'marks': [(0, "否定:Don't", 'pink'), (1, '动词原形', R['谓语'])]},
        ],
        'caption': '主语 you 省掉了',
    },
    'st-exclamatory.gif': {
        'title': '感叹句:What 还是 How?',
        'rows': [
            {'tiles': ['What', 'a beautiful flower', 'it is!'], 'marks': [(0, 'What', 'gold'), (1, '后面跟名词', 'cyan')]},
            {'tiles': ['How', 'beautiful', 'the flower is!'], 'marks': [(0, 'How', 'gold'), (1, '后面跟形容词', 'cyan')]},
        ],
        'caption': 'What 跟名词,How 跟形容词或副词',
    },
}

if __name__ == '__main__':
    out = sys.argv[1] if len(sys.argv) > 1 else 'out'
    only = set(sys.argv[2:])
    highlight.build(GIFS, out, only)
    if not only and os.path.exists(os.path.join(HERE, 'cards.json')):
        kit.make_audio(kit.load_cards(HERE), out)
