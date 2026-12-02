<template>
  <!--
    讲解页。两种内容:
    - 有讲解卡(阶段 2,按学段写的):分屏,顶部进度条一格一屏,底部"上一屏 / 下一屏";
      最后一屏问"看懂了吗",没看懂可以换成更低学段的讲法;看完去做题(Visora 设计稿 04/05/15/17)。
    - 没有讲解卡:后端从 Markdown 正文拆出来的块,按"## 介绍 / 句子结构 / …"分段成卡片。
  -->
  <view class="lesson" :class="themeClass">
    <NavBar :title="navTitle">
      <template #right>
        <view class="lesson__ai press" @tap="openAI({ entryId: id, name: mapItem?.name || lesson?.title || '' })"><text>AI</text></view>
      </template>
    </NavBar>

    <view v-if="card" class="steps">
      <view v-for="(s, i) in card.screens" :key="i" class="steps__bar" :class="{ 'steps__bar--on': i <= cur }" />
    </view>

    <scroll-view class="lesson__scroll" :scroll-y="true" :scroll-top="scrollTop" :scroll-with-animation="false">
      <view class="lesson__body">
        <template v-if="loading">
          <Skel :w="'70%'" :h="26" />
          <Skel :h="200" :r="20" />
          <Skel :h="110" :r="18" />
          <Skel :h="90" :r="18" />
        </template>

        <view v-else-if="error" class="card-w empty-card">
          <text class="empty-card__title">没加载出来</text>
          <text class="empty-card__text">{{ error }}</text>
          <view class="empty-card__btn press" @tap="load()">重试</view>
        </view>

        <!-- 讲解卡:一屏 -->
        <template v-else-if="card">
          <view v-if="card.stage !== myStage && cur === 0" class="simpler-note">
            <AppIcon name="sparkles" :size="16" :color="c.primaryDeep" />
            <text>换了个更简单的讲法({{ stageName(card.stage) }}版)</text>
          </view>
          <view :key="card.stage + '-' + cur" class="screen-in">
            <CardBlocks :blocks="card.screens[cur].blocks" />
          </view>

          <view v-if="isLast" class="ask">
            <text class="ask__q">看懂了吗?</text>
            <view class="ask__btns">
              <view class="ask__btn ask__btn--ghost press" :class="{ 'ask__btn--picked': fb === 'not' }" @tap="notYet">没看懂</view>
              <view class="ask__btn cta press" :class="{ 'ask__btn--picked': fb === 'got' }" @tap="gotIt">看懂了</view>
            </view>
            <text class="ask__tip">{{ askTip }}</text>
          </view>

          <!-- 没看懂又没有更简单的卡:把完整的图文讲解铺在下面 -->
          <template v-if="showFull">
            <view class="full-title">
              <view class="sec__bar" />
              <text>完整讲解</text>
            </view>
            <view v-for="(s, si) in lesson!.sections" :key="si" class="card-w sec">
              <view v-if="s.title" class="sec__title">
                <view class="sec__bar" />
                <text>{{ s.title }}</text>
              </view>
              <Blocks :blocks="s.blocks" />
            </view>
          </template>
        </template>

        <!-- 没有讲解卡:Markdown 拆块 -->
        <template v-else-if="lesson">
          <view class="lesson__intro">
            <text class="lesson__title">{{ lesson.title }}</text>
            <view class="lesson__meta">
              <text class="chip-sm">{{ cefrText(lesson.cefrMin, lesson.cefrMax) }}</text>
              <text v-if="hasFigure" class="chip-sm">图解</text>
              <text v-if="pos.index >= 0" class="lesson__pos">第 {{ pos.index + 1 }} / {{ pos.total }} 篇</text>
              <text v-if="learned" class="lesson__learned">已学完</text>
            </view>
          </view>

          <view v-if="lesson.summary" class="card-w plain">
            <text class="chip-sm">大白话</text>
            <text class="plain__text">{{ lesson.summary }}</text>
          </view>

          <view v-for="(s, si) in lesson.sections" :key="si" class="card-w sec">
            <view v-if="s.title" class="sec__title">
              <view class="sec__bar" />
              <text>{{ s.title }}</text>
            </view>
            <Blocks :blocks="s.blocks" />
          </view>
        </template>
      </view>
    </scroll-view>

    <view v-if="lesson && !loading" class="lesson__foot" :style="{ paddingBottom: (store.safeBottom || 12) + 'px' }">
      <template v-if="card && !isLast">
        <view class="lesson__prev press" :class="{ 'lesson__prev--off': cur === 0 }" @tap="step(-1)">上一屏</view>
        <view class="lesson__next cta press" @tap="step(1)">下一屏</view>
      </template>
      <template v-else-if="card && lesson.quizCount > 0">
        <view class="lesson__next cta press" @tap="toQuiz">去做 {{ lesson.quizCount }} 道题</view>
      </template>
      <template v-else>
        <view v-if="!card" class="lesson__prev press" :class="{ 'lesson__prev--off': !prev }" @tap="goTo(prev)">上一篇</view>
        <view class="lesson__next cta press" @tap="finish">{{ nextLabel }}</view>
      </template>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import Taro, { useRouter } from '@tarojs/taro'
import NavBar from '../../components/NavBar.vue'
import Skel from '../../components/Skel.vue'
import Blocks from '../../components/Blocks.vue'
import CardBlocks from '../../components/CardBlocks.vue'
import AppIcon from '../../components/AppIcon.vue'
import { fetchLesson, cefrText, type Lesson, type MapItem } from '../../api/app'
import { errorText } from '../../api/request'
import { store, loadMap, orderedItems, markLearned, setLast, isLearned, setFeedback } from '../../store'
import { usePageTheme } from '../../theme'
import { back, toast, tap, go } from '../../utils/nav'
import { openAI } from '../../utils/lesson'
import { stopAudio } from '../../utils/audio'
import { cacheGet, cacheSet } from '../../utils/cache'
import { useShareAppMessage, useShareTimeline } from '@tarojs/taro'

const router = useRouter()
const id = Number(router.params.id)
const myStage = store.stage?.code || ''

const lesson = ref<Lesson | null>(null)
const loading = ref(true)
const error = ref('')
const cur = ref(0)
const scrollTop = ref(0)
const fb = ref<'got' | 'not' | ''>(store.feedback[id]?.v || '')
const showFull = ref(false)

const STAGE_NAMES: Record<string, string> = { primary: '小学', junior: '初中', senior: '高中', college: '大学', graduate: '研究生' }
const stageName = (code: string) => STAGE_NAMES[code] || code

/**
 * cardStage:不传 = 按自己的学段取;"换个更简单的讲法"时传更低的学段。
 * 有缓存先显示缓存(秒开),后台再拉新的;没网时缓存兜底,连缓存都没有才显示"重试"。
 */
async function load (cardStage?: string) {
  const key = `lesson:${id}:${myStage}:${cardStage || ''}`
  const cached = cacheGet<Lesson>(key)
  error.value = ''
  if (cached) {
    show(cached)
    loading.value = false
  } else {
    loading.value = true
  }
  try {
    // 知识地图用来算上一篇 / 下一篇;直接打开(刷新、分享)时这里补加载
    const [l] = await Promise.all([fetchLesson(id, myStage, cardStage), loadMap()])
    cacheSet(key, l)
    // 正在看缓存的那一版就不打断(不跳回第一屏),内容有变化下次打开生效
    if (!cached) show(l)
    else lesson.value = { ...l, card: cached.card }
  } catch (e) {
    if (cached) toast('网络不太好,先看上次缓存的内容')
    else error.value = errorText(e)
  } finally {
    loading.value = false
  }
}

function show (l: Lesson) {
  lesson.value = l
  cur.value = 0
  toTop()
  setLast(id, mapItem.value?.name || l.title)
}
onMounted(() => load())
onUnmounted(stopAudio)

// 小程序转发:带上这个知识点,打开就是这一篇
useShareAppMessage(() => ({ title: `一张图看懂「${navTitle.value || '英语知识点'}」`, path: `/pages/lesson/index?id=${id}` }))
useShareTimeline(() => ({ title: `一张图看懂「${navTitle.value || '英语知识点'}」`, query: `id=${id}` }))

const card = computed(() => (lesson.value?.card && lesson.value.card.screens.length ? lesson.value.card : null))
const isLast = computed(() => !!card.value && cur.value >= card.value.screens.length - 1)

/** scroll-view 的 scroll-top 值不变就不会滚,先改成一个很小的不同值再置 0 */
function toTop () {
  scrollTop.value = scrollTop.value === 0 ? 0.1 : 0
}

function step (d: number) {
  if (!card.value) return
  const n = cur.value + d
  if (n < 0 || n >= card.value.screens.length) return
  tap()
  stopAudio()
  cur.value = n
  toTop()
}

const askTip = computed(() => {
  if (fb.value === 'got') return '太好了,去做几道题巩固一下'
  if (fb.value === 'not') return lesson.value?.simpler ? '' : '下面是完整的图文讲解,也可以点右上角问 AI 老师'
  return lesson.value?.simpler ? '没看懂的话,换个更简单的讲法' : '没看懂就看看完整讲解'
})

function gotIt () {
  tap()
  fb.value = 'got'
  setFeedback(id, 'got', card.value!.stage)
  if (!lesson.value?.quizCount) markLearned(id)
}

function notYet () {
  tap()
  fb.value = 'not'
  setFeedback(id, 'not', card.value!.stage)
  const simpler = lesson.value?.simpler
  if (simpler) {
    stopAudio()
    load(simpler)
    toast('换了个更简单的讲法')
  } else {
    showFull.value = true
  }
}

function toQuiz () {
  tap()
  stopAudio()
  go(`/pages/quiz/index?id=${id}`)
}

const pos = computed(() => {
  const list = orderedItems.value
  return { index: list.findIndex(i => i.entryId === id), total: list.length }
})
const mapItem = computed(() => (pos.value.index >= 0 ? orderedItems.value[pos.value.index] : null))
const prev = computed<MapItem | null>(() => (pos.value.index > 0 ? orderedItems.value[pos.value.index - 1] : null))
const next = computed<MapItem | null>(() => {
  const i = pos.value.index
  return i >= 0 && i + 1 < orderedItems.value.length ? orderedItems.value[i + 1] : null
})

const navTitle = computed(() => card.value?.title || mapItem.value?.name || lesson.value?.title || '')
const hasFigure = computed(() => !!lesson.value?.sections.some(s => s.blocks.some(b => b.type === 'image')))
const learned = computed(() => isLearned(id))
const nextLabel = computed(() => (learned.value ? (next.value ? '下一篇' : '回知识地图') : next.value ? '学完了,下一篇' : '学完了'))

function goTo (item: MapItem | null) {
  if (!item) return
  tap()
  stopAudio()
  setLast(item.entryId, item.name)
  Taro.redirectTo({ url: `/pages/lesson/index?id=${item.entryId}` })
}

function finish () {
  if (!learned.value) markLearned(id)
  if (next.value) {
    goTo(next.value)
  } else {
    toast('这个学段的内容都学完啦')
    back()
  }
}

const { themeClass, c } = usePageTheme()
</script>

<style lang="scss">
.lesson {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__ai {
    width: 32px;
    height: 32px;
    border-radius: 16px;
    background: $grad;
    box-shadow: $shadow-cta;
    color: #fff;
    font-size: 13px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__scroll { flex: 1; height: 0; }
  &__body {
    padding: 8px 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
  &__intro { display: flex; flex-direction: column; gap: 10px; padding: 0 2px; }
  &__title { font-size: 22px; font-weight: 700; line-height: 1.35; color: $text; }
  &__meta { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; }
  &__pos { font-size: 12px; color: $muted; }
  &__learned { font-size: 12px; font-weight: 600; color: #16803D; }

  &__foot {
    flex: none;
    padding: 12px 20px 0;
    background: #fff;
    box-shadow: 0 -4px 16px rgba(31, 41, 55, .06);
    display: flex;
    gap: 12px;
  }
  &__prev {
    flex: none;
    width: 110px;
    height: 52px;
    border-radius: 26px;
    border: 1px solid $border;
    color: $text-2;
    font-size: 16px;
    font-weight: 600;
    display: flex;
    align-items: center;
    justify-content: center;

    &--off { opacity: .4; }
  }
  &__next {
    flex: 1;
    height: 52px;
    border-radius: 26px;
    font-size: 16px;
  }
}

// 顶部进度条:一格一屏
.steps {
  flex: none;
  display: flex;
  gap: 6px;
  padding: 2px 20px 10px;

  &__bar {
    flex: 1;
    height: 4px;
    border-radius: 2px;
    background: $border;
    transition: background $dur-base $ease;
    &--on { background: $primary; }
  }
}

.screen-in { animation: screen-in $dur-slow $ease-out both; }
@keyframes screen-in {
  from { opacity: 0; transform: translateX(16px); }
  to { opacity: 1; transform: none; }
}

.simpler-note {
  display: flex;
  align-items: center;
  gap: 6px;
  align-self: flex-start;
  padding: 6px 12px;
  border-radius: 14px;
  background: $tint;
  color: $tint-deep;
  font-size: 12px;
  font-weight: 600;
}

.ask {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 8px 0 4px;

  &__q { font-size: 16px; font-weight: 600; color: $text; }
  &__btns { display: flex; gap: 15px; width: 100%; }
  &__btn {
    flex: 1;
    height: 52px;
    border-radius: 26px;
    font-size: 16px;
    &--ghost {
      background: #fff;
      border: 1px solid $border;
      color: $text-2;
      font-weight: 600;
      display: flex;
      align-items: center;
      justify-content: center;
    }
    &--picked { box-shadow: 0 0 0 3px $tint-line; }
  }
  &__tip { font-size: 12px; color: $muted; min-height: 16px; }
}

.full-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 17px;
  font-weight: 700;
  color: $text;
  padding: 6px 2px 0;
}

// 页面根节点外(.tab 之外)也要用到的通用卡片样式
.lesson .card-w {
  background: #fff;
  border-radius: $r-card;
  box-shadow: 0 2px 10px rgba(31, 41, 55, .06);
}
.lesson .chip-sm {
  display: inline-flex;
  align-items: center;
  height: 20px;
  padding: 0 9px;
  border-radius: 10px;
  background: $tint;
  color: $accent-text;
  font-size: 11px;
  font-weight: 600;
}
.lesson .empty-card {
  padding: 28px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;

  &__title { font-size: 16px; font-weight: 600; color: $text; }
  &__text { font-size: 13px; color: $sub; }
  &__btn {
    padding: 8px 22px;
    border-radius: 999px;
    background: $tint;
    color: $accent-text;
    font-weight: 600;
  }
}

.plain {
  padding: 16px;
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;

  &__text { font-size: 17px; font-weight: 600; line-height: 1.6; color: $text; }
}

.sec {
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 12px;

  &__title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 17px;
    font-weight: 700;
    color: $text;
  }
  &__bar { width: 4px; height: 16px; border-radius: 2px; background: $primary; }
}
</style>
