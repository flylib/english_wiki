# 讲解卡写作指南

给 App 讲解卡写内容的人(或 AI)看。一张卡 = 一个知识点 × 一个学段,3 屏 + 3 道题,写在 `content/<批次>/cards.json`。
写完先跑检查:`python3 content/_lib/check_cards.py content/<批次> --media content/<批次>/media.json`,0 个问题再导入。

## 先读范本

- 结构和长度:`content/clauses-nonfinite/cards.json`、`content/word-class/cards.json`
- 各学段语气:`content/present-perfect/cards.json`(同一个知识点"现在完成时"写了小学、初中、高中、大学、研究生五个版本)
- 每个知识点的讲义:`sqlite3 server/go-admin-db.db "select content_md from wiki_entry where id=<entryId>"`(只读),卡片讲法要和讲义一致,但更短更口语

## cards.json 结构

```json
{ "cards": [ {
  "entryId": 25, "entryTitle": "名词 (Noun)", "stage": "junior", "title": "",
  "screens": [ { "blocks": [ … ] }, { "blocks": [ … ] }, { "blocks": [ … ] } ],
  "questions": [ … 3 道 … ]
} ] }
```

- `entryTitle` 必须和库里的标题一字不差(检查脚本会核对)
- `title` 一般留空(顶栏显示知识点名);小学可以起故事名,比如"小熊的蜂蜜罐"

## 三屏怎么排

- 第 1 屏:`media`(动图,文件名见批次的 media.json,`"caption": "动图"`,**必须是第 1 屏第 1 块**)→ `plain` 大白话(两行左右,`\n` 换行)→ `sentence` 重点例句 → `formula` 或 `chips`
- 第 2 屏:`examples`(2~4 句)+ `hint` 或 `compare`
- 第 3 屏:`mistake`(最常见的错)+ `chips` / `examples` / `compare`

## 块类型

| 类型 | 字段 | 说明 |
|---|---|---|
| media | media, caption | 动图 |
| plain | text | 大白话 |
| sentence | en, zh | 大号例句,会朗读 |
| formula | parts[] | 公式条,**各段之间 App 自动显示"+"** |
| examples | title, items[{en, zh}] | 例句列表,每句会朗读 |
| compare | title, items[{en, zh}] | 对比,左英右中 |
| mistake | title, wrong, right, why | 容易错 |
| chips | title, items[{en}] | 标签(可以是中文) |
| hint | text | 小提示(`\n` 换行) |

## 硬规则

- `**加粗**` 只在 sentence 的 en、examples 每项的 en、formula 的各段里生效;别的地方不要写 **
- formula 只写"主语 + 关键部分 + 后面跟什么"这种真公式;并列的几种说法、箭头、对比,用 chips 或 compare
- sentence 和 examples 的 en 会被 TTS 朗读:必须是能读出来的英文;音标写在 zh;几个词放一项用逗号隔开(不要斜杠);别指望 TTS 读出同形异读词的重音区别
- 中文里用半角标点 , : ; ( ) ? !,句号用 。、顿号用 、
- 题目三种,每张卡 3 道:
  - choice:prompt、stem(含 ___)或 context、options 2~4 个不重复、answer 是正确选项下标。**只能有一个正确答案**
  - fill:stem 里正好一个 ___;answer 是所有可接受写法的数组(App 判分时不分大小写、统一引号)
  - order:context 是中文句子;answer 是正确顺序的词块(句末标点单独一块);options 是同样的词块打乱顺序
  - explanation 用大白话说清为什么,短
- 例句自然、贴近中国学生生活,不写敏感内容;语法必须正确

## 各学段的语气

| 学段 | 等级 | 怎么讲 |
|---|---|---|
| 小学 primary(1~6 年级) | CEFR Pre-A1~A2 | 讲故事、打比方,句子极短,词汇用小学课本里的(动物、颜色、家人、学校、食物);大白话像跟小朋友聊天;题目简单(2~3 个选项、连词成句),少出填空;不讲术语,非讲不可时先打比方 |
| 初中 junior | A1~B1 | 是什么、怎么用、怎么变、哪里容易错;中考常考点 |
| 高中 senior | A2~B2 | 默认会初中的;讲高考考点、易混辨析、语法填空 |
| 大学 college(四六级) | B1~C1 | 四六级写作、翻译、阅读里怎么用;场景英语(邮件、面试、讨论);和中式英语的区别;题目可以用四六级的句子 |
| 研究生 graduate(考研、论文) | B2~C2 | 考研阅读长难句、学术写作(论文、摘要、文献综述)里的用法;正式语体、委婉语气、学术常用表达;题目用学术语境 |

同一知识点不同学段的卡不要重复同样的例句和题。
