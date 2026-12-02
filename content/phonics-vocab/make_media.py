"""
预备篇"语音入门"和附录"词汇积累"初中 / 高中讲解卡的媒体:每个知识点一张"高亮句子"动图(音标用 Helvetica Neue,能画 IPA)+ 例句朗读。
模板在 content/_lib/highlight.py,朗读和导入在 content/_lib/kit.py。

    python3 content/phonics-vocab/make_media.py out_dir [只生成某几张 gif 的文件名…]
"""
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import highlight  # noqa: E402
import kit  # noqa: E402

R = highlight.ROLE

GIFS = {
    'ph-phonetics.gif': {
        'title': '音标:单词的“读音说明书”',
        'rows': [
            {'tiles': ['cat', '/kæt/'], 'marks': [(1, '音标', 'gold')]},
            {'tiles': ['/k/', '/æ/', '/t/'], 'marks': [(0, '辅音', 'cyan'), (1, '元音', 'pink'), (2, '辅音', 'cyan')]},
        ],
        'caption': '48 个音标 = 20 个元音 + 28 个辅音',
    },
    'ph-vowels.gif': {
        'title': '元音:长音还是短音?',
        'rows': [
            {'tiles': ['sheep', '/ʃiːp/'], 'marks': [(1, '长音 iː:嘴角咧开、拖长', 'gold')]},
            {'tiles': ['ship', '/ʃɪp/'], 'marks': [(1, '短音 ɪ:放松、短促', 'cyan')]},
        ],
        'caption': '只差一个元音,意思完全不同',
    },
    'ph-consonants.gif': {
        'title': '辅音:中文里没有的 θ',
        'rows': [
            {'tiles': ['think', '/θɪŋk/'], 'marks': [(1, '咬舌音 θ:舌尖在上下牙之间', 'gold')]},
            {'tiles': ['sink', '/sɪŋk/'], 'marks': [(1, 's:舌尖不伸出来', 'cyan')]},
        ],
        'caption': 'θ、ð、v 要专门练',
    },
    'ph-stress.gif': {
        'title': '重音和节奏:有轻有重',
        'rows': [
            {'tiles': ['TEA', 'cher'], 'marks': [(0, '重读音节', 'gold')]},
            {'tiles': ['I', 'WANT', 'a', 'NEW', 'BIKE.'], 'marks': [(1, '重', 'gold'), (3, '重', 'gold'), (4, '重', 'gold')]},
        ],
        'caption': '实词重读,虚词轻轻带过',
    },
    'ph-phonics.gif': {
        'title': '自然拼读:看字母就能读',
        'rows': [
            {'tiles': ['s', 'u', 'n'], 'marks': [(0, '/s/', 'cyan'), (1, '/ʌ/', 'pink'), (2, '/n/', 'cyan')]},
            {'tiles': ['c', 'a', 'k', 'e'], 'marks': [(1, '/eɪ/', 'pink'), (3, '不发音(魔法 e)', 'gold')]},
        ],
        'caption': '字母有“名字”,也有“声音”',
    },
    'vo-high-frequency.gif': {
        'title': '高频小词:先能说完整句子',
        'rows': [
            {'tiles': ['I', 'am', 'happy.'], 'marks': [(0, '人', 'cyan'), (1, 'be 动词', 'gold')]},
            {'tiles': ['She', 'has', 'a cat.'], 'marks': [(0, '人', 'cyan'), (1, 'have → has', 'gold')]},
        ],
        'caption': '最常用的小词,撑起日常英语的一大半',
    },
    'vo-themes.gif': {
        'title': '主题词汇:按话题成组记',
        'rows': [
            {'tiles': ['sunny', 'rainy', 'windy', 'snowy'], 'marks': [(0, '晴', 'gold'), (1, '雨', 'cyan'), (2, '风', 'green'), (3, '雪', 'purple')]},
            {'tiles': ["What's the weather like?"], 'marks': [(0, '带上一个句型', 'pink')]},
        ],
        'caption': '名词 + 动词 + 形容词 + 句型,学完就能聊',
    },
    'vo-word-formation.gif': {
        'title': '构词法:认识一个,猜出一家子',
        'rows': [
            {'tiles': ['un', 'happy', 'ness'], 'marks': [(0, '前缀:不', 'pink'), (1, '词根', 'cyan'), (2, '后缀:变名词', 'gold')]},
            {'tiles': ['care', 'less'], 'marks': [(1, '后缀:没有……的', 'gold')]},
        ],
        'caption': '前缀改意思,后缀改词性',
    },
    'vo-collocations.gif': {
        'title': '词块与搭配:记词也记它的搭档',
        'rows': [
            {'tiles': ['make', 'a decision'], 'marks': [(0, '用 make,不用 do', 'gold', 1)]},
            {'tiles': ['heavy', 'rain'], 'marks': [(0, '大雨用 heavy,不用 big', 'cyan', 1)]},
        ],
        'caption': '整块记、整块用,说出来才地道',
    },
    'vo-phrasal-verbs.gif': {
        'title': '短语动词:动词 + 小词',
        'rows': [
            {'tiles': ['give', 'up'], 'marks': [(0, '动词', 'cyan'), (1, '整体:放弃', 'gold')]},
            {'tiles': ['turn', 'it', 'off.'], 'marks': [(1, '代词放中间', 'pink')]},
        ],
        'caption': '整体记意思,再记宾语放哪',
    },
}

if __name__ == '__main__':
    out = sys.argv[1] if len(sys.argv) > 1 else 'out'
    only = set(sys.argv[2:])
    highlight.build(GIFS, out, only)
    if not only and os.path.exists(os.path.join(HERE, 'cards.json')):
        kit.make_audio(kit.load_cards(HERE), out)
