"""
把 cards.json(第三章 五大基本句型 + 第四章 句子种类 的初中 / 高中讲解卡和题目)经后台接口导入,逻辑在 content/_lib/kit.py。

    python3 content/sentence-patterns/make_media.py /tmp/sentence-patterns-media      # 先生成素材
    python3 content/_lib/check_cards.py content/sentence-patterns --media content/sentence-patterns/media.json
    python3 content/sentence-patterns/import.py /tmp/sentence-patterns-media [http://localhost:739] [--dry]

可以重复跑;题目没变时不动题目。
"""
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, '..', '_lib'))
import kit  # noqa: E402

if __name__ == '__main__':
    args = [a for a in sys.argv[1:] if a != '--dry']
    kit.import_cards(HERE, args[0], args[1] if len(args) > 1 else 'http://localhost:739', dry='--dry' in sys.argv)
