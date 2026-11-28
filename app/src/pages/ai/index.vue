<template>
  <!--
    AI 老师(Visora 设计稿 11)。从讲解页进来带着知识点(entryId),回答以那一篇的讲义为依据;
    从底栏进来不带知识点,可以一键改成问"最近在学"的那一篇。
    快捷回复:再举个例子 / 还是没懂 / 出道题考我。要登录;每天的次数由后端限制。
    开发期还没接大模型,后端给的是从讲义里摘的"假回答",顶部有一行说明。
  -->
  <view class="ai" :class="themeClass">
    <NavBar title="AI 老师">
      <template #right>
        <text v-if="quota" class="ai__quota">剩 {{ Math.max(0, quota.limit - quota.used) }} 次</text>
      </template>
    </NavBar>

    <view class="ai__ctx">
      <template v-if="topic">
        <view class="ai__topic">
          <AppIcon name="book" :size="14" :color="c.primaryDeep" />
          <text class="ai__topic-name">正在问:{{ topic.name }}</text>
          <view class="ai__topic-x press" @tap="topic = null"><AppIcon name="close" :size="13" :color="c.muted" /></view>
        </view>
      </template>
      <view v-else-if="store.last" class="ai__topic ai__topic--ghost press" @tap="topic = { ...store.last! }">
        <AppIcon name="sparkles" :size="14" :color="c.primaryDeep" />
        <text class="ai__topic-name">问问最近在学的「{{ store.last.name }}」</text>
      </view>
      <text v-if="quota?.notice" class="ai__notice">{{ quota.notice }}</text>
    </view>

    <scroll-view class="ai__scroll" :scroll-y="true" :scroll-into-view="into" :scroll-with-animation="true">
      <view class="ai__list">
        <view v-for="(m, i) in msgs" :id="'m' + i" :key="i" class="msg" :class="'msg--' + m.who">
          <view v-if="m.who === 'ai'" class="msg__avatar"><text>AI</text></view>
          <view class="msg__bubble">
            <text v-for="(line, li) in lines(m.text)" :key="li" class="msg__line" :class="{ 'msg__line--gap': !line.length }"><text
              v-for="(s, si) in line"
              :key="si"
              :class="{ 'msg__b': s.bold }"
            >{{ s.text }}</text></text>
            <view v-if="m.suggest" class="msg__link press" @tap="openSuggest(m.suggest)">
              <text>打开「{{ m.suggest.name }}」</text>
              <AppIcon name="chevRight" :size="14" :color="c.primaryDeep" />
            </view>
          </view>
        </view>
        <view v-if="busy" id="mbusy" class="msg msg--ai">
          <view class="msg__avatar"><text>AI</text></view>
          <view class="msg__bubble msg__bubble--busy"><view class="dot" /><view class="dot" /><view class="dot" /></view>
        </view>
        <view id="mend" class="ai__end" />
      </view>
    </scroll-view>

    <view class="ai__foot" :style="{ paddingBottom: (store.safeBottom || 10) + 'px' }">
      <template v-if="store.token">
        <view v-if="topic" class="quick">
          <view v-for="q in QUICK" :key="q.intent" class="quick__chip press" :class="{ 'quick__chip--off': busy }" @tap="askQuick(q)">
            <text>{{ q.label }}</text>
          </view>
        </view>
        <view class="bar">
          <input
            class="bar__input"
            :value="text"
            :maxlength="300"
            confirm-type="send"
            :placeholder="topic ? '哪里没懂?直接问' : '想问什么英语问题?'"
            placeholder-class="bar__ph"
            @input="text = ($event as any).detail.value"
            @confirm="askText"
          />
          <view class="bar__send press" :class="{ 'bar__send--off': !text.trim() || busy }" @tap="askText">
            <AppIcon name="send" :size="18" color="#fff" />
          </view>
        </view>
      </template>
      <view v-else class="need-login">
        <text class="need-login__text">登录后就能问 AI 老师,每天 {{ quota?.limit || 20 }} 次</text>
        <view class="need-login__btn cta press" @tap="go('/pages/login/index')">去登录</view>
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useDidShow, useRouter } from '@tarojs/taro'
import NavBar from '../../components/NavBar.vue'
import AppIcon from '../../components/AppIcon.vue'
import { ask, fetchQuota, type Intent, type LastItem, type Quota } from '../../api/member'
import { errorText } from '../../api/request'
import { store } from '../../store'
import { c, usePageTheme } from '../../theme'
import { go, tap, toast } from '../../utils/nav'
import { openLesson } from '../../utils/lesson'

interface Msg { who: 'me' | 'ai'; text: string; suggest?: LastItem | null }

const QUICK: { intent: Intent; label: string }[] = [
  { intent: 'example', label: '再举个例子' },
  { intent: 'simpler', label: '还是没懂' },
  { intent: 'quiz', label: '出道题考我' }
]

const router = useRouter()
const entryId = Number(router.params.entryId || 0)
const topic = ref<LastItem | null>(entryId ? { entryId, name: decodeURIComponent(router.params.name || '这个知识点') } : null)

const msgs = ref<Msg[]>([{
  who: 'ai',
  text: topic.value
    ? `你好,我是 AI 老师。关于「${topic.value.name}」,哪里没懂就问我,也可以点下面的快捷按钮。`
    : '你好,我是 AI 老师。在讲解页右上角点 AI 进来,我会按那一篇给你讲;也可以直接问我。'
}])
const text = ref('')
const busy = ref(false)
const quota = ref<Quota | null>(null)
const into = ref('')

async function loadQuota () {
  if (!store.token) return
  try { quota.value = await fetchQuota() } catch (e) { /* 401 会自动回登录页 */ }
}
useDidShow(loadQuota)

function scrollEnd () {
  nextTick(() => {
    into.value = ''
    nextTick(() => { into.value = busy.value ? 'mbusy' : 'mend' })
  })
}

async function send (intent: Intent, question: string, shown: string) {
  if (busy.value) return
  tap()
  msgs.value.push({ who: 'me', text: shown })
  busy.value = true
  scrollEnd()
  try {
    const r = await ask({ entryId: topic.value?.entryId, stage: store.stage?.code || '', intent, question })
    msgs.value.push({ who: 'ai', text: r.answer, suggest: r.suggest })
    quota.value = r.quota
  } catch (e) {
    msgs.value.push({ who: 'ai', text: errorText(e) })
  } finally {
    busy.value = false
    scrollEnd()
  }
}

function askQuick (q: { intent: Intent; label: string }) {
  send(q.intent, '', q.label)
}

function askText () {
  const q = text.value.trim()
  if (!q) return toast('先输入问题')
  text.value = ''
  send('', q, q)
}

function openSuggest (s: LastItem) {
  tap()
  openLesson(s)
}

/** 回答文字按行拆开,**加粗** 换成加粗片段 */
function lines (t: string) {
  return t.split('\n').map(line => {
    if (!line.trim()) return []
    return line.split('**').map((part, i) => ({ text: part, bold: i % 2 === 1 })).filter(s => s.text)
  })
}

const { themeClass } = usePageTheme()
</script>

<style lang="scss">
.ai {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__quota { font-size: 12px; color: $sub; white-space: nowrap; }
  &__ctx { flex: none; padding: 4px 16px 8px; display: flex; flex-direction: column; align-items: flex-start; gap: 6px; }
  &__topic {
    max-width: 100%;
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 8px 6px 12px;
    border-radius: 999px;
    background: $tint;

    &--ghost { background: $card; border: 1px dashed $tint-line; padding-right: 12px; }
  }
  &__topic-name { font-size: 13px; color: $tint-deep; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  &__topic-x { width: 22px; height: 22px; border-radius: 11px; display: flex; align-items: center; justify-content: center; }
  &__notice { font-size: 11.5px; color: $muted; padding-left: 4px; }

  &__scroll { flex: 1; height: 0; }
  &__list { padding: 6px 16px 12px; display: flex; flex-direction: column; gap: 14px; }
  &__end { height: 1px; }

  &__foot {
    flex: none;
    padding: 10px 16px 0;
    background: $card;
    box-shadow: 0 -4px 16px rgba(31, 41, 55, .06);
  }
}

.msg {
  display: flex;
  align-items: flex-start;
  gap: 8px;

  &--me { justify-content: flex-end; }
  &__avatar {
    flex: none;
    width: 32px;
    height: 32px;
    border-radius: 16px;
    background: $grad;
    color: #fff;
    font-size: 12px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__bubble {
    max-width: 78%;
    padding: 10px 14px;
    border-radius: 18px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  &--ai &__bubble { background: $card; border-top-left-radius: 6px; box-shadow: $shadow-soft; }
  &--me &__bubble { background: $grad; border-top-right-radius: 6px; box-shadow: $shadow-bubble; }
  &__line { display: block; font-size: 15px; line-height: 1.6; color: $text; word-break: break-word; }
  &--me &__line { color: #fff; }
  &__line--gap { height: 8px; }
  &__b { font-weight: 700; color: $accent-text; }
  &--me &__b { color: #fff; }
  &__link {
    margin-top: 8px;
    align-self: flex-start;
    display: flex;
    align-items: center;
    gap: 2px;
    padding: 6px 12px;
    border-radius: 999px;
    background: $tint;
    color: $tint-deep;
    font-size: 13px;
    font-weight: 600;
  }
  &__bubble--busy { flex-direction: row; gap: 5px; padding: 14px 16px; }
}

.dot {
  width: 7px;
  height: 7px;
  border-radius: 4px;
  background: $tint-line;
  animation: ai-dot 1s infinite ease-in-out;

  &:nth-child(2) { animation-delay: .15s; }
  &:nth-child(3) { animation-delay: .3s; }
}
@keyframes ai-dot {
  0%, 80%, 100% { transform: translateY(0); opacity: .5; }
  40% { transform: translateY(-4px); opacity: 1; }
}

.quick {
  display: flex;
  gap: 8px;
  margin-bottom: 10px;

  &__chip {
    padding: 7px 12px;
    border-radius: 999px;
    background: $tint;
    color: $tint-deep;
    font-size: 13px;
    font-weight: 600;

    &--off { opacity: .5; }
  }
}

.bar {
  display: flex;
  align-items: center;
  gap: 10px;

  &__input {
    flex: 1;
    height: 44px;
    padding: 0 16px;
    border-radius: 22px;
    background: $bg;
    font-size: 15px;
    color: $text;
  }
  &__ph { color: $faint; }
  &__send {
    flex: none;
    width: 44px;
    height: 44px;
    border-radius: 22px;
    background: $grad;
    box-shadow: $shadow-send;
    display: flex;
    align-items: center;
    justify-content: center;

    &--off { opacity: .45; box-shadow: none; }
  }
}

.need-login {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 4px;

  &__text { flex: 1; font-size: 13.5px; color: $sub; line-height: 1.5; }
  &__btn { flex: none; width: 96px; height: 42px; font-size: 15px; }
}
</style>
