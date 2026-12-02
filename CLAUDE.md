# CLAUDE.md — english_wiki 项目约定

面向中国用户的**英语学习百科全书**:左侧知识模块树(语法/时态/从句/音标/词汇…),右侧内容按用户水平过滤展示。骨架复制自 db_tool(go-admin 全家桶),数据存后端 SQLite,媒体文件放服务本地目录。

## 架构

```
english_wiki/
├── server/   go-admin 后端(Gin + GORM + SQLite),业务模块在 app/wiki/
├── web/      定制精简版 go-admin-ui(Arco Design Vue3):硬编码路由 + 顶栏壳,不走 sys_menu 动态菜单;也是内容后台
├── app/      手机 App + 微信小程序(Taro 4 + Vue 3 + TS),骨架复制自 /Users/dev/go/love/app
└── docs/     产品文档(01)、执行计划(02);高保真设计在 Visora,见 02 的阶段 0
```

### 等级体系(核心设计)

**内容只打 CEFR 标**(整数 rank:1=Pre-A1 … 7=C2,存 `wiki_entry.cefr_min/cefr_max` 区间);
学段(小学一年级…大学)与考试(CET4/雅思/KET…)是 `wiki_level` 里映射到 CEFR 区间的档位,**不直接标在内容上**。
用户在阅读页选"我的水平"(任一体系档位)→ 前端换算成 CEFR 区间 → 后端按**区间有交集**过滤条目。
加新体系(如考研、剑桥少儿细分)= 插 `wiki_level_system`/`wiki_level` 数据,内容零改动。

### 表(app/wiki/models/wiki.go,启动时 AutoMigrate + 幂等 seed)

- `wiki_category` 分类树(parent_id;code 唯一)
- `wiki_entry` 条目(Markdown 正文、cefr_min/max、status draft/published)
- `wiki_level_system` / `wiki_level` 等级体系与档位(seed 三套:cefr/grade/exam)
- `wiki_card` 讲解卡(models/learn.go):知识点 × 学段唯一一张,`screens` 存"屏 → 内容块"JSON(块类型见 `service/card.go`);没卡的学段 App 回落到 Markdown 正文。"没看懂 → 换个更简单的讲法"= 取更低学段里最近的一张卡,不单独存简单版
- `wiki_question` 练习题:choice / fill / order 三种,`stage` 为空 = 通用;选项和答案按题型存 JSON(`service/question.go`)
- `wiki_media` 媒体:文件在 `server/static/uploads/年月/`,DB 存相对路径,对外 `/api/v1/media/<path>`(不用登录)。**uploads 目录随仓库提交**(和 go-admin-db.db 一样是内容的一部分)
- 学员(阶段 3,models/member.go):`wiki_member`(手机号只存哈希 + 打码,小程序存 openid)、`wiki_sms_code`、`wiki_progress`(学完 / 看懂了吗)、`wiki_quiz_attempt`(错题本 = 每题最近一次答错)、`wiki_ask`(AI 提问,按它数每日次数)、`wiki_review`(间隔复习进度:档位、下次复习日期、最近一次复习)、`wiki_word_progress`(背单词进度,规则同复习)。`wiki_member` 还存学习提醒的开关和时间(以后推送用)**这些是用户数据,不能跟着 go-admin-db.db 提交**:提交数据库前跑 `make db-clean-members`
- `wiki_word` 单词卡词库(models/word.go):一个词只放在它第一次该学的学段,带音标、词性、释义、例句、主题和朗读(media);内容在 `content/words/words.json`,`content/words/import.py` 导入(先跑 `check_words.py`)
- seed 数据在 `app/wiki/service/seed_levels.go`、`seed_content.go`(仅空库兜底样例);**内容主库是仓库自带的 go-admin-db.db**(16 时态 + 从句三类等全量内容,经管理后台/API 维护)

## 启动(根目录 Makefile)

```bash
make dev        # 一键:后端(:739)+ Web(:1798)+ App H5(:1799),Ctrl+C 一起退出
make backend    # 仅后端(先构建再运行);make frontend 仅 Web;make app 仅 App 的 H5
make app-weapp  # 小程序开发版,用微信开发者工具打开 app/ 目录
make app-android  # 安卓 debug APK(H5 打进包,接口默认电脑局域网 IP:739;模拟器 WIKI_API_BASE=http://10.0.2.2:739)
make test       # 后端测试(内容拆块、登录/进度合并/AI 假回答,都对仓库数据库的拷贝跑)
make db-clean-members  # 清空库里的学员数据;提交 go-admin-db.db 前必须跑
make stop       # 停掉占用 739/1798/1799 的进程
make deps       # go mod download + Web 的 pnpm install + App 的 npm install(首次)
```

后端 :739 是刻意避开本机 db_tool 的 :8000;构建必须带 `sqlite3` build tag(Makefile 已带)。
自带 `go-admin-db.db` 已 seed;登录 **admin / 123456**(dev 模式验证码随便填)。vite 已代理 `/api/v1` → :739。

## 页面与路由(硬编码在 web/src/router/index.js)

- `/wiki` 阅读页(views/wiki/reader):左分类树 + 顶部水平切换(cascader) + 条目卡片/详情(marked 渲染 Markdown)
  - 分类点击约定:分类**直挂恰好 1 篇**条目 → 直接铺开正文(介绍页/单篇模式,如「英语时态」总览、各具体时态);直挂 0 篇 → 汇总子分类内容出卡片列表;多篇 → 卡片列表。介绍页正文里可嵌 SVG(v-html 直出,配色用 arco CSS 变量适配暗色)。
- `/admin/entry`、`/admin/category` 管理页(入口在右上角头像下拉,仅超管)
- `/admin/card?entryId=&stage=` 讲解卡与练习题:左边按屏/块编辑、右边手机预览(`CardPreview.vue`,样式要和 App 的 `CardBlocks.vue` 同步改);`/admin/media` 媒体库。条目列表每行有"讲解卡"入口
- 登录后跳 `/wiki`(views/login/index.vue)

## App / 小程序(app/)

- 页面:`pages/index`(四个标签常驻一页:首页 / 知识地图 / 复习 / 我的,加悬浮底栏和右侧 AI 按钮)、`pages/welcome`(选学段)、`pages/lesson`(讲解页:有讲解卡就分屏 + "看懂了吗",没有就是 Markdown 拆块)、`pages/quiz`(练习 → 反馈 → 小结;`?mode=review` 每日复习、`?mode=wrong` 只练错题)、`pages/login`(手机号验证码 / 小程序微信登录)、`pages/ai`(AI 老师对话,从讲解页进来带知识点)、`pages/agreement`(用户协议 / 隐私政策,开发版草稿)、`pages/words`(背单词:今日复习 + 新词,词表;`?id=` 看单个词)、`pages/search`(搜知识点和单词)、`pages/share`(学习成就海报:Canvas 2D 画,H5 下载、小程序存相册;首页、讲解页、海报页都接了小程序转发)。首页有搜索框和"今日目标"(学几个知识点、背几个词、做完复习,目标数在"我的"里改);学习提醒的设置会同步到账号,真的推送要正式小程序的订阅消息模板(`WIKI_SUBSCRIBE_TMPL`,构建时注入)。首次打开或协议改版要先同意(`components/Consent.vue`,版本号 `AGREE_VERSION` 在 store)。
- 学段决定主题:小学 kids 橙、初中/高中 teen 蓝、大学/研究生 pro 青绿。色板在 `src/app.scss` 的 `.theme-*`,JS 里用的在 `src/theme/index.ts`,两边一起改。
- 不登录也能学:学段、学完的知识点、最近在学、错题本(`wiki.wrong`)、"看懂了吗"(`wiki.feedback`)先存在本机(`src/store/index.ts`,键 `wiki.*`)。登录后每次记录顺手上报;启动和登录时调 `POST /app/progress/merge` 把本机整体合并进账号再拉回(合并可重复:学完取早、看懂了吗取晚、学段和最近在学以本机为准)。退出登录清本机;令牌过期只丢令牌、跳登录页。
- 讲解和知识地图有本机缓存(`utils/cache.ts`):先显示缓存再刷新,没网时缓存兜底。
- 复习(阶段 4,"复习"标签页 `tabs/ReviewTab.vue`):学完的知识点在第 1、3、7、15、30 天回来,答对推一档、答错从第 1 天重来、过完最后一档算掌握(规则只在 `utils/review.ts`,后端只存结果)。进度存本机 `wiki.review`,学完没复习过的没有记录、按学完时间推出第一次复习;登录后上报 `POST /app/review`,合并时取最近一次复习的那份。每日复习 = 到期知识点各抽一道题(知识地图的 `quizCount` > 0 的)+ 今天之前错的错题;没题的知识点在复习页直接点"记得 / 忘了"。题从 `GET /app/review/pack?stage=&entries=&wrong=` 一次取(不用登录)。
- 背单词和知识点复习用同一套间隔规则(`store.words`,键 `wiki.words`;新词认识 → 3 天后、不认识 → 明天),`GET /app/words?stage=&lower=1` 取词,登录后 `POST /app/words/progress` 上报、合并时取最近一次。搜索 `GET /app/search?q=&stage=`(`service/search.go`:标题 > 分类名 > 导读 > 正文打分,当前学段的同分靠前,带正文片段;单词按拼写和释义)。
- 数据接口是后端 `/api/v1/app/*`(`server/app/wiki/router/app.go` 挂在 routerNoCheckRole)。读内容不用登录;学员接口(`/me`、`/progress*`、`/quiz/attempt`、`/ask*`)挂 `apis.MemberAuth`,用**学员令牌**(HS256,密钥 `WIKI_MEMBER_SECRET`,和后台管理员的 jwt 分开,互不通用),失败返回 code 401:
  - `GET /app/stages` 五个学段及 CEFR 区间(年级来自 `wiki_level` 的 grade 体系,启动时补了"研究生"档 GRAD)
  - `GET /app/map?stage=` 知识地图:章 → 知识点;直接挂在章上的条目是该章总览(intro)
  - `GET /app/lesson/:id?stage=&card=` 正文拆成内容块(`service/blocks.go`,goldmark 解析),按 `##` 分段;另带该学段的讲解卡 `card`(`card=` 可指定别的学段)、`simpler`、`quizCount`
  - `GET /app/quiz/:id?stage=` 该学段的题 + 通用题,答案一起下发(第一版没账号,App 里判分)
  - 知识地图里,某学段写了已发布讲解卡的知识点不看 CEFR 也会出现(如小学的"现在完成时"),带"讲解卡"标签
  - `GET /app/figure/:id/:idx` 正文里第 idx 张内嵌 SVG,颜色变量换成兜底色后单独输出
  - 登录:`POST /app/login/sms` → `POST /app/login/code`;`POST /app/login/weapp`。账号相关配置全走环境变量(`service/member.go` 顶部):开发期验证码固定 `1234`(`WIKI_SMS_FIXED_CODE`),没配 `WIKI_WEAPP_APPID/SECRET` 时小程序是模拟登录(openid = 本机随机 mockId);**application.mode=prod 时固定验证码和模拟登录都会拒绝**
  - AI 老师 `POST /app/ask {entryId, stage, intent, question}`,intent = example / simpler / quiz / 空(自由提问);每人每天 `WIKI_ASK_DAILY_LIMIT` 次(默认 20)。`service/teacher.go`:先把知识点整理成 `Grounding`(讲义分段、例句、各学段大白话、题),再交给 `Teacher` 接口回答;现在只有 `MockTeacher`(从讲义里摘,开发期假回答),接大模型 = 新写一个 Teacher 把 Grounding 放进提示词,`NewTeacher` 按 `WIKI_TEACHER` 选
- 请求层(`src/api/request.ts`):go-admin 永远返回 HTTP 200,要看返回体 `code`,不是 200 就是出错、`msg` 给用户看。这点和 love 不一样。
- 正文里的图是按网页宽度(约 860)画的,手机上按 3/4 显示、可横滑、点开放大;阶段 2 的讲解卡图要按手机尺寸画。

## 关键约定 / 坑

- **种子只补缺**:`seed_content.go` / `content_catalog.go` 按九章树(`catalogNodes`)补分类和默认正文,分类按 code 判断存在(含软删除),存在就原样保留、不复活被删的分类和条目;`catalog_test.go` 对仓库数据库的拷贝跑 Migrate 验证幂等。新增迁移放在 `Migrate()` 里。
- **arco 树组件**:节点数据里的 `icon` 字段会被当成**渲染函数**,字符串会让整棵树渲染崩溃——所有 a-tree / a-tree-select 的 `field-names` 必须带 `icon: '_icon'` 把它挡掉。
- **arco cascader** 默认只回传**叶子值**(非路径数组),reader 里 cefrRange 已兼容两种形态。
- 新增接口照 `app/wiki/router/wiki.go` 注册;模块经 `cmd/api/wiki.go` 挂进 AppRouters;写操作在 API 内部校验超管(`user.GetRoleName(c) == "admin"`)。
- 后端端口改动要同步三处:`server/config/settings.sqlite.yml`、`web/vite.config.js` 代理、`app/config/index.ts`(H5 代理和小程序的 API_BASE)。
- 讲解卡内容的来源在 `content/`,按批次一个目录:`present-perfect/`(样板间,五个学段)、`tenses/`(第五章动词时态)、`clauses-nonfinite/`(第七章从句 + 第六章非谓语)、`word-class/`(第一章词类)、`sentence-elements/`(第二章句子成分)、`sentence-patterns/`(第三章句型 + 第四章句子种类)、`phonics-vocab/`(预备篇语音 + 附录词汇)、`stage-primary-a/b`、`stage-college-a/b`、`stage-graduate`(小学、大学、研究生)。**五个学段的知识地图全部有讲解卡**(222 张、666 道题)。写卡看 `content/_lib/WRITING_GUIDE.md`(格式、硬规则、各学段语气)。每个目录:`cards.json` 写卡和题,`make_media.py` 画动图(PIL),`import.py` 走后台接口导入(`python3 content/<批次>/import.py <素材目录> [--dry]`),可重复跑。公共部分在 `content/_lib/kit.py`:例句朗读(macOS `say`,按句子哈希命名,cards.json 里不用写 audio)、导入(按 entryId 核对标题、同名媒体复用、题目没变就不动)。写完卡先跑 `python3 content/_lib/check_cards.py content/<批次> [--media <批次>/media.json]`(块字段、加粗位置、formula 误用、题目答案等前几批踩过的坑)。
  - 动图模板:`tenses/` 是时间轴,`clauses-nonfinite/` 是"句子积木"(从句 / 非谓语掉进空位、弧线指向修饰的词),`_lib/highlight.py` 是"高亮句子"(按顺序给词或成分上色、标名字,词类和句子成分用;句子成分配色固定在 `ROLE`)。**首帧要能看懂**(慢网、只显示首帧时不能是空的)。音标:积木和标签里的英文 / 音标用 Helvetica Neue 粗体(细体和苹方缺部分 IPA 字符),highlight 的标签会按字切字体。语音卡的朗读句(sentence / examples 的 en)不能写音标,音标放 zh;同形异读词(present / record)别指望 TTS 读出重音区别。媒体按文件名复用,改了已上传的图要么换文件名,要么覆盖 `server/static/uploads/` 里那个文件并更新 `wiki_media.size`
  - 后台删题是软删除;`present-perfect/import.py` 还是先删后建,跑完会留已删的旧题,提交前清:`sqlite3 server/go-admin-db.db "delete from wiki_question where deleted_at is not null"`
  - 讲解卡块的约定:`formula` 各段之间会自动显示"+",只用来写"主语 + 关键部分 + 后面跟什么";并列的几种说法用 `chips`。`**加粗**` 只在 sentence、examples 的英文和 formula 里生效
- 本机 1798 / 1799 常被别的项目占着(dartvm、mcp-hub 的 vite),别去杀;`.claude/launch.json` 里有 `backend`、`web-1800`,预览工具会自动换端口。
- 后端冒烟:`POST /api/v1/login {username:admin,password:123456,code:0,uuid:x}` 拿 token 打 `/api/v1/wiki/*`。

## 下一步(未做)

- 按 docs/02-执行计划.md 推进;阶段 1、2 完成(阶段 2 剩真人试看、量真人制作成本)。阶段 3 的功能部分已做(账号、进度同步、AI 老师假回答、协议、缓存),等外部服务:短信服务商、小程序 AppID、大模型选型。安卓 debug APK 能打(`app/capacitor.config.ts`、`app/scripts/android.sh`,页面打进包、接口走 `WIKI_API_BASE` 绝对地址),还没在真机上装过。阶段 4、5 完成(复习、单词、搜索、目标、提醒设置、分享;五个学段讲解卡全覆盖)。
- 在微信开发者工具里跑小程序(GIF、m4a 点读、进度环、登录)还没验证。
