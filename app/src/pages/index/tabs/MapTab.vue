<template>
  <!-- 知识地图(Visora 设计稿 03):章节卡片,展开后是这一章的知识点 -->
  <scroll-view class="tab map" :scroll-y="true">
    <view class="tab__head" :style="{ paddingTop: store.statusBarHeight + 14 + 'px', paddingRight: (store.capsuleRight || 20) + 'px' }">
      <text class="tab__title">知识地图</text>
    </view>

    <view class="tab__body">
      <template v-if="!store.map.length && store.mapLoading">
        <Skel :h="64" :r="18" />
        <Skel v-for="i in 5" :key="i" :h="64" :r="18" />
      </template>

      <view v-else-if="!store.map.length && store.mapError" class="card-w empty-card">
        <text class="empty-card__title">没加载出来</text>
        <text class="empty-card__text">{{ store.mapError }}</text>
        <view class="empty-card__btn press" @tap="loadMap(true)">重试</view>
      </view>

      <template v-else>
        <view class="card-w map__progress">
          <text class="map__progress-text">{{ store.stage?.name }} · 已学 {{ learnedCount }} / {{ total }}</text>
          <view class="map__track"><view class="map__fill" :style="{ width: pct + '%' }" /></view>
        </view>

        <view v-for="(ch, ci) in store.map" :key="ch.id" class="chapter card-w">
          <view class="chapter__head press-sm" @tap="toggle(ch.id)">
            <view class="chapter__no" :class="{ 'chapter__no--done': doneOf(ch) === ch.items.length && ch.items.length }">
              <AppIcon v-if="doneOf(ch) === ch.items.length && ch.items.length" name="check" :size="16" :color="c.successFg" :weight="2.4" />
              <text v-else>{{ ci + 1 }}</text>
            </view>
            <view class="chapter__info">
              <text class="chapter__name">{{ chapterName(ch.name) }}</text>
              <text class="chapter__meta">{{ metaOf(ch) }}</text>
            </view>
            <AppIcon :name="open[ch.id] ? 'chevDown' : 'chevRight'" :size="18" :color="open[ch.id] ? c.primary : c.muted" />
          </view>

          <view v-if="open[ch.id]" class="chapter__list">
            <view class="chapter__line" />
            <view v-if="ch.intro" class="row row--intro press-sm" @tap="openLesson({ entryId: ch.intro.entryId, name: '本章总览' })">
              <view v-if="isLearned(ch.intro.entryId)" class="row__icon row__icon--done">
                <AppIcon name="check" :size="12" color="#fff" :weight="3" />
              </view>
              <view v-else class="row__icon row__icon--intro"><AppIcon name="sparkles" :size="14" :color="c.primary" /></view>
              <text class="row__name">本章总览</text>
              <text class="row__hint">先看这一篇</text>
              <AppIcon name="chevRight" :size="16" :color="c.muted" />
            </view>
            <template v-for="(it, ii) in ch.items" :key="it.entryId">
              <text v-if="it.group && it.group !== (ch.items[ii - 1] && ch.items[ii - 1].group)" class="row__group">{{ it.group }}</text>
              <view class="row press-sm" :class="{ 'row--current': isCurrent(it.entryId) }" @tap="openLesson(it)">
                <view v-if="isLearned(it.entryId)" class="row__icon row__icon--done">
                  <AppIcon name="check" :size="12" color="#fff" :weight="3" />
                </view>
                <view v-else-if="isCurrent(it.entryId)" class="row__icon row__icon--current"><view class="row__dot" /></view>
                <view v-else class="row__icon" />
                <text class="row__name">{{ it.name }}</text>
                <text v-for="t in it.tags || []" :key="t" class="chip-sm">{{ t }}</text>
                <AppIcon name="chevRight" :size="16" :color="isCurrent(it.entryId) ? c.primary : c.muted" />
              </view>
            </template>
          </view>
        </view>
      </template>
    </view>
  </scroll-view>
</template>

<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import AppIcon from '../../../components/AppIcon.vue'
import Skel from '../../../components/Skel.vue'
import type { MapChapter } from '../../../api/app'
import { store, loadMap, knowledgeItems, learnedCount, isLearned } from '../../../store'
import { c } from '../../../theme'
import { tap } from '../../../utils/nav'
import { openLesson, continueItem } from '../../../utils/lesson'

const total = computed(() => knowledgeItems.value.length)
const pct = computed(() => (total.value ? Math.round((learnedCount.value / total.value) * 100) : 0))

/** "第一章 · 词类" → "第一章 词类" */
const chapterName = (n: string) => n.replace(/\s*·\s*/, ' ')
const doneOf = (ch: MapChapter) => ch.items.filter(i => isLearned(i.entryId)).length
function metaOf (ch: MapChapter) {
  const n = ch.items.length
  const d = doneOf(ch)
  return `${n} 个知识点 · ${d === 0 ? '还没开始' : d === n ? '已学完' : `已学 ${d} 个`}`
}

const isCurrent = (id: number) => continueItem.value?.entryId === id

// 展开的章:默认展开"继续学"所在的那一章
const open = reactive<Record<number, boolean>>({})
watch(() => store.map, (map) => {
  if (Object.keys(open).length || !map.length) return
  const id = continueItem.value?.entryId
  const ch = map.find(x => x.intro?.entryId === id || x.items.some(i => i.entryId === id)) || map[0]
  open[ch.id] = true
}, { immediate: true })

function toggle (id: number) {
  tap()
  open[id] = !open[id]
}
</script>

<style lang="scss">
.map {
  &__progress {
    padding: 16px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  &__progress-text { font-size: 14px; font-weight: 600; color: $text; }
  &__track { height: 6px; border-radius: 3px; background: $border; overflow: hidden; }
  &__fill { height: 100%; border-radius: 3px; background: $primary; transition: width $dur-slow $ease; }
}

.chapter {
  overflow: hidden;

  &__head {
    min-height: 64px;
    padding: 12px 16px 12px 12px;
    display: flex;
    align-items: center;
    gap: 12px;
  }
  &__no {
    width: 36px;
    height: 36px;
    border-radius: 18px;
    flex: none;
    background: $tint;
    color: $accent-text;
    font-size: 15px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;

    &--done { background: #F0FDF4; }
  }
  &__info { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 3px; }
  &__name { font-size: 16px; font-weight: 600; color: $text; }
  &__meta { font-size: 12px; color: $sub; }
  &__list { padding: 0 8px 8px; }
  &__line { height: 1px; background: $line; margin: 0 8px 4px; }
}

.row {
  min-height: 44px;
  padding: 0 10px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  gap: 10px;

  &--current { background: $tint; }

  &__icon {
    width: 20px;
    height: 20px;
    border-radius: 10px;
    flex: none;
    border: 1.5px solid $control-ring;
    display: flex;
    align-items: center;
    justify-content: center;

    &--done { border: 0; background: #22C55E; }
    &--current { border: 2px solid $primary; }
    &--intro { border: 0; background: $tint; }
  }
  &__dot { width: 8px; height: 8px; border-radius: 4px; background: $primary; }
  &__name {
    flex: 1;
    min-width: 0;
    font-size: 14.5px;
    color: $text;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  &--current &__name { font-weight: 600; }
  &__hint { font-size: 12px; color: $muted; }
  &__group {
    display: block;
    padding: 10px 10px 2px;
    font-size: 12px;
    font-weight: 600;
    color: $muted;
  }
}
</style>
