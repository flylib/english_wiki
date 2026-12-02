# english_wiki — 启动 / 构建
# 用法:make(看帮助) / make dev(后端 + Web + App 一起) / make backend / make frontend / make app
SHELL := /bin/bash

SERVER_DIR := server
WEB_DIR    := web
CONFIG     := config/settings.sqlite.yml
GO_TAGS    := sqlite3
BIN        := english-wiki
BACKEND_PORT  := 739
FRONTEND_PORT := 1798
APP_PORT      := 1799
APP_DIR       := app

.DEFAULT_GOAL := help
.PHONY: help dev backend run-server frontend app app-weapp app-android app-build test db-clean-members build-server deps stop

help: ## 显示可用命令
	@echo "english_wiki 命令:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) \
	  | awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

# ---------- 一起启动 ----------
dev: ## 同时启动后端(:739)+ Web(:1798)+ App H5(:1799),Ctrl+C 一起退出
	@echo "▶ 启动 后端:$(BACKEND_PORT) + Web:$(FRONTEND_PORT) + App:$(APP_PORT)  (Ctrl+C 退出)"
	@trap 'kill 0' EXIT INT TERM; \
	  $(MAKE) --no-print-directory backend & \
	  $(MAKE) --no-print-directory frontend & \
	  $(MAKE) --no-print-directory app & \
	  wait

# ---------- 分别启动 ----------
backend: build-server ## 仅启动后端(先构建再运行,:739)
	@cd $(SERVER_DIR) && mkdir -p temp/logs && ./$(BIN) server -c $(CONFIG)

run-server: ## 仅运行后端(不重新构建)
	@cd $(SERVER_DIR) && mkdir -p temp/logs && ./$(BIN) server -c $(CONFIG)

frontend: ## 仅启动 Web(:1798,代理 /api/v1 -> :739)
	@cd $(WEB_DIR) && corepack pnpm dev

app: ## 仅启动 App 的 H5 版(:1799,代理 /api/v1 -> :739),手机尺寸看效果
	@cd $(APP_DIR) && npm run dev:h5

app-weapp: ## 小程序开发版(监听改动),用微信开发者工具打开 app/ 目录
	@cd $(APP_DIR) && npm run dev:weapp

app-android: ## 安卓开发版 APK(H5 打进包里;接口默认电脑局域网 IP:739,模拟器用 WIKI_API_BASE=http://10.0.2.2:739),连着手机就装上
	@cd $(APP_DIR) && npm run android

app-build: ## 构建 App:H5 和小程序各打一次包(产物在 app/dist)
	@cd $(APP_DIR) && npm run build:weapp && npm run build:h5

test: ## 后端测试(内容拆块对仓库数据库里全部条目做回归)
	@cd $(SERVER_DIR) && CGO_ENABLED=1 go test ./app/wiki/...

# go-admin-db.db 是随仓库提交的内容主库,本地测试登录产生的学员数据不能跟着提交
db-clean-members: ## 清空数据库里的学员数据(账号、验证码、进度、作答、AI 提问);提交 go-admin-db.db 前跑
	@cd $(SERVER_DIR) && sqlite3 go-admin-db.db "DELETE FROM wiki_member; DELETE FROM wiki_sms_code; DELETE FROM wiki_progress; DELETE FROM wiki_quiz_attempt; DELETE FROM wiki_ask; DELETE FROM wiki_review; DELETE FROM wiki_word_progress; DELETE FROM sqlite_sequence WHERE name IN ('wiki_member','wiki_sms_code','wiki_progress','wiki_quiz_attempt','wiki_ask','wiki_review','wiki_word_progress'); VACUUM;" \
	  && echo "✔ 学员数据已清空"

# ---------- 构建 / 其他 ----------
build-server: ## 构建后端二进制(必带 sqlite3 tag + CGO)
	@cd $(SERVER_DIR) && CGO_ENABLED=1 go build -tags $(GO_TAGS) -o $(BIN) .

deps: ## 安装依赖(go mod download + Web 的 pnpm install + App 的 npm install)
	@cd $(SERVER_DIR) && go mod download
	@cd $(WEB_DIR) && corepack pnpm install
	@cd $(APP_DIR) && npm install

stop: ## 停掉占用 739/1798/1799 端口的进程
	@for p in $(BACKEND_PORT) $(FRONTEND_PORT) $(APP_PORT); do \
	  pid=$$(lsof -ti tcp:$$p -sTCP:LISTEN 2>/dev/null); \
	  if [ -n "$$pid" ]; then echo "✖ kill :$$p (pid $$pid)"; kill $$pid; else echo "· :$$p 没有进程"; fi; \
	done
