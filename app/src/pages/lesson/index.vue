<template>
  <!--
    讲解页(Visora 设计稿 04/05)。现在的内容是后端从 Markdown 正文拆出来的块,按"## 介绍 / 句子结构 / …"分段成卡片;
    阶段 2 有了按学段写的讲解卡(视频、动图、分屏)之后,这一页换成分屏的"上一屏 / 下一屏"。
  -->
  <view class="lesson" :class="themeClass">
    <NavBar :title="navTitle">
      <template #right>
        <view class="lesson__ai press" @tap="openAI"><text>AI</text></view>
      </template>
    </NavBar>

    <scroll-view class="lesson__scroll" :scroll-y="true">
      <view class="lesson__body">
        <template v-if="loading">
          <Skel :w="'70%'" :h="26" />
          <Skel :h="96" :r="18" />
          <Skel :h="220" :r="18" />
          <Skel :h="160" :r="18" />
        </template>

        <view v-else-if="error" class="card-w empty-card">
          <text class="empty-card__title">没加载出来</text>
          <text class="empty-card__text">{{ error }}</text>
          <view class="empty-card__btn press" @tap="load">重试</view>
        </view>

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

    <view v-if="lesson" class="lesson__foot" :style="{ paddingBottom: (store.safeBottom || 12) + 'px' }">
      <view class="lesson__prev press" :class="{ 'lesson__prev--off': !prev }" @tap="goTo(prev)">上一篇</view>
      <view class="lesson__next cta press" @tap="finish">{{ nextLabel }}</view>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import Taro, { useRouter } from '@tarojs/taro'
import NavBar from '../../components/NavBar.vue'
import Skel from '../../components/Skel.vue'
import Blocks from '../../components/Blocks.vue'
import { fetchLesson, cefrText, type Lesson, type MapItem } from '../../api/app'
import { errorText } from '../../api/request'
import { store, loadMap, orderedItems, markLearned, setLast, isLearned } from '../../store'
import { usePageTheme } from '../../theme'
import { back, toast, tap } from '../../utils/nav'
import { openAI } from '../../utils/lesson'

const router = useRouter()
const id = Number(router.params.id)

const lesson = ref<Lesson | null>(null)
const loading = ref(true)
const error = ref('')

async function load () {
  loading.value = true
  error.value = ''
  try {
    // 知识地图用来算上一篇 / 下一篇;直接打开(刷新、分享)时这里补加载
    const [l] = await Promise.all([fetchLesson(id, store.stage?.code), loadMap()])
    lesson.value = l
    setLast(id, mapItem.value?.name || l.title)
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)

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

const navTitle = computed(() => mapItem.value?.name || lesson.value?.title || '')
const hasFigure = computed(() => !!lesson.value?.sections.some(s => s.blocks.some(b => b.type === 'image')))
const learned = computed(() => isLearned(id))
const nextLabel = computed(() => (learned.value ? (next.value ? '下一篇' : '回知识地图') : next.value ? '学完了,下一篇' : '学完了'))

function goTo (item: MapItem | null) {
  if (!item) return
  tap()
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

const { themeClass } = usePageTheme()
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
