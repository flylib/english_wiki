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
- seed 数据在 `app/wiki/service/seed_levels.go`、`seed_content.go`(仅空库兜底样例);**内容主库是仓库自带的 go-admin-db.db**(16 时态 + 从句三类等全量内容,经管理后台/API 维护)

## 启动(根目录 Makefile)

```bash
make dev        # 一键:后端(:739)+ Web(:1798)+ App H5(:1799),Ctrl+C 一起退出
make backend    # 仅后端(先构建再运行);make frontend 仅 Web;make app 仅 App 的 H5
make app-weapp  # 小程序开发版,用微信开发者工具打开 app/ 目录
make test       # 后端测试(内容拆块对仓库数据库里全部条目做回归)
make stop       # 停掉占用 739/1798/1799 的进程
make deps       # go mod download + Web 的 pnpm install + App 的 npm install(首次)
```

后端 :739 是刻意避开本机 db_tool 的 :8000;构建必须带 `sqlite3` build tag(Makefile 已带)。
自带 `go-admin-db.db` 已 seed;登录 **admin / 123456**(dev 模式验证码随便填)。vite 已代理 `/api/v1` → :739。

## 页面与路由(硬编码在 web/src/router/index.js)

- `/wiki` 阅读页(views/wiki/reader):左分类树 + 顶部水平切换(cascader) + 条目卡片/详情(marked 渲染 Markdown)
  - 分类点击约定:分类**直挂恰好 1 篇**条目 → 直接铺开正文(介绍页/单篇模式,如「英语时态」总览、各具体时态);直挂 0 篇 → 汇总子分类内容出卡片列表;多篇 → 卡片列表。介绍页正文里可嵌 SVG(v-html 直出,配色用 arco CSS 变量适配暗色)。
- `/admin/entry`、`/admin/category` 管理页(入口在右上角头像下拉,仅超管)
- 登录后跳 `/wiki`(views/login/index.vue)

## App / 小程序(app/)

- 页面:`pages/index`(四个标签常驻一页:首页 / 知识地图 / 复习 / 我的,加悬浮底栏和右侧 AI 按钮)、`pages/welcome`(选学段)、`pages/lesson`(讲解页)。
- 学段决定主题:小学 kids 橙、初中/高中 teen 蓝、大学/研究生 pro 青绿。色板在 `src/app.scss` 的 `.theme-*`,JS 里用的在 `src/theme/index.ts`,两边一起改。
- 第一版没有账号:学段、学完的知识点、最近在学都存在本机(`src/store/index.ts`,键 `wiki.*`)。
- 数据接口是后端 `/api/v1/app/*`,**不需要登录**(`server/app/wiki/router/app.go` 挂在 routerNoCheckRole):
  - `GET /app/stages` 五个学段及 CEFR 区间(年级来自 `wiki_level` 的 grade 体系,启动时补了"研究生"档 GRAD)
  - `GET /app/map?stage=` 知识地图:章 → 知识点;直接挂在章上的条目是该章总览(intro)
  - `GET /app/lesson/:id` 正文拆成内容块(`service/blocks.go`,goldmark 解析),按 `##` 分段
  - `GET /app/figure/:id/:idx` 正文里第 idx 张内嵌 SVG,颜色变量换成兜底色后单独输出
- 请求层(`src/api/request.ts`):go-admin 永远返回 HTTP 200,要看返回体 `code`,不是 200 就是出错、`msg` 给用户看。这点和 love 不一样。
- 正文里的图是按网页宽度(约 860)画的,手机上按 3/4 显示、可横滑、点开放大;阶段 2 的讲解卡图要按手机尺寸画。

## 关键约定 / 坑

- **种子只补缺**:`seed_content.go` / `content_catalog.go` 按九章树(`catalogNodes`)补分类和默认正文,分类按 code 判断存在(含软删除),存在就原样保留、不复活被删的分类和条目;`catalog_test.go` 对仓库数据库的拷贝跑 Migrate 验证幂等。新增迁移放在 `Migrate()` 里。
- **arco 树组件**:节点数据里的 `icon` 字段会被当成**渲染函数**,字符串会让整棵树渲染崩溃——所有 a-tree / a-tree-select 的 `field-names` 必须带 `icon: '_icon'` 把它挡掉。
- **arco cascader** 默认只回传**叶子值**(非路径数组),reader 里 cefrRange 已兼容两种形态。
- 新增接口照 `app/wiki/router/wiki.go` 注册;模块经 `cmd/api/wiki.go` 挂进 AppRouters;写操作在 API 内部校验超管(`user.GetRoleName(c) == "admin"`)。
- 后端端口改动要同步三处:`server/config/settings.sqlite.yml`、`web/vite.config.js` 代理、`app/config/index.ts`(H5 代理和小程序的 API_BASE)。
- 媒体文件(规划中):落 `server/static/uploads/`,DB 只存相对路径(已 gitignore)。
- 后端冒烟:`POST /api/v1/login {username:admin,password:123456,code:0,uuid:x}` 拿 token 打 `/api/v1/wiki/*`。

## 下一步(未做)

- 按 docs/02-执行计划.md 推进;阶段 1(底座)已完成,下一步是阶段 2 样板间(讲解卡表、媒体上传、题目、五个学段的"现在完成时")。
