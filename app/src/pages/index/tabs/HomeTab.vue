<template>
  <!-- 首页(Visora 设计稿 02) -->
  <scroll-view class="tab home" :scroll-y="true">
    <view class="tab__head" :style="headStyle">
      <view>
        <text class="tab__title">{{ hello }},同学</text>
        <text class="tab__sub">{{ subline }}</text>
      </view>
      <view class="home__stage press" @tap="changeStage">
        <text>{{ store.stage?.name }}</text>
        <AppIcon name="chevDown" :size="14" :color="c.primary" :weight="2.2" />
      </view>
    </view>

    <view class="tab__body">
      <view class="home__search press-sm" @tap="go('/pages/search/index')">
        <AppIcon name="search" :size="17" :color="c.muted" />
        <text>搜知识点、单词</text>
      </view>
      <!-- 首次加载 -->
      <template v-if="!store.map.length && store.mapLoading">
        <Skel :h="150" :r="22" />
        <view class="home__stats"><Skel v-for="i in 3" :key="i" :h="78" :r="18" /></view>
        <Skel v-for="i in 3" :key="'r' + i" :h="82" :r="18" />
      </template>

      <view v-else-if="!store.map.length && store.mapError" class="card-w empty-card">
        <text class="empty-card__title">没加载出来</text>
        <text class="empty-card__text">{{ store.mapError }}</text>
        <view class="empty-card__btn press" @tap="loadMap(true)">重试</view>
      </view>

      <template v-else>
        <!-- 继续学 -->
        <view v-if="cont" class="hero press" @tap="openLesson(cont)">
          <view class="hero__deco" />
          <view class="hero__main">
            <text class="hero__label">{{ heroLabel }}</text>
            <text class="hero__title">{{ cont.name }}</text>
            <text class="hero__sub">{{ cont.summary }}</text>
            <view class="hero__progress">
              <view class="hero__track"><view class="hero__fill" :style="{ width: pct + '%' }" /></view>
              <text class="hero__pct">{{ pct }}%</text>
            </view>
          </view>
          <view class="hero__play"><AppIcon name="play" :size="22" :color="c.primary" /></view>
        </view>
        <view v-else-if="store.map.length" class="hero hero--done">
          <view class="hero__main">
            <text class="hero__label">太棒了</text>
            <text class="hero__title">这个学段学完啦</text>
            <text class="hero__sub">可以去"我的"换一个学段,看看更深一层的讲法</text>
          </view>
        </view>

        <!-- 三个数字:都是这台设备上的真实记录 -->
        <view class="home__stats">
          <view class="stat card-w">
            <view class="stat__row">
              <AppIcon name="flame" :size="16" :color="c.streak" />
              <text class="stat__num">{{ streak }}</text><text class="stat__unit">天</text>
            </view>
            <text class="stat__label">连续学习</text>
          </view>
          <view class="stat card-w">
            <view class="stat__row"><text class="stat__num">{{ learnedToday }}</text><text class="stat__unit">个</text></view>
            <text class="stat__label">今天学完</text>
          </view>
          <view class="stat card-w">
            <view class="stat__row"><text class="stat__num">{{ learnedCount }}</text><text class="stat__unit">/ {{ total }}</text></view>
            <text class="stat__label">已学知识点</text>
          </view>
        </view>

        <!-- 今日目标:学知识点、背单词、做复习,目标数在"我的"里调 -->
        <view class="card-w goal">
          <view class="goal__head">
            <text class="goal__title">{{ goalDone ? '今日目标达成 🎉' : '今日目标' }}</text>
            <text class="goal__edit press" @tap="store.tab = 3">调整</text>
          </view>
          <view class="goal__row press-sm" @tap="cont && openLesson(cont)">
            <text class="goal__label">学 {{ store.goal.lessons }} 个知识点</text>
            <view class="goal__track"><view class="goal__fill" :style="{ width: pctOf(learnedToday, store.goal.lessons) + '%' }" /></view>
            <text class="goal__n">{{ Math.min(learnedToday, store.goal.lessons) }}/{{ store.goal.lessons }}</text>
          </view>
          <view class="goal__row press-sm" @tap="go('/pages/words/index')">
            <text class="goal__label">背 {{ store.goal.words }} 个单词</text>
            <view class="goal__track"><view class="goal__fill" :style="{ width: pctOf(wordsLearnedToday, store.goal.words) + '%' }" /></view>
            <text class="goal__n">{{ Math.min(wordsLearnedToday, store.goal.words) }}/{{ store.goal.words }}</text>
          </view>
          <view class="goal__row press-sm" @tap="store.tab = 2">
            <text class="goal__label">完成今天的复习</text>
            <view class="goal__track"><view class="goal__fill" :style="{ width: (reviewLeft ? 0 : 100) + '%' }" /></view>
            <text class="goal__n">{{ reviewLeft ? `剩 ${reviewLeft}` : '完成' }}</text>
          </view>
        </view>

        <template v-if="recs.length">
          <view class="sec-head">
            <text class="sec-head__title">今日推荐</text>
            <text v-if="pool.length > 3" class="sec-head__more press" @tap="shuffle">换一批</text>
          </view>
          <view v-for="(it, i) in recs" :key="it.entryId" class="rec card-w press" @tap="openLesson(it)">
            <view class="rec__tile" :class="'rec__tile--' + (i % 3)" :style="{ fontSize: tileFont(tileText(it)) }"><text>{{ tileText(it) }}</text></view>
            <view class="rec__body">
              <text class="rec__name">{{ it.name }}</text>
              <text class="rec__sum">{{ it.summary }}</text>
              <view class="rec__meta">
                <text v-for="t in it.tags || []" :key="t" class="chip-sm">{{ t }}</text>
                <text class="rec__cefr">{{ cefrText(it.cefrMin, it.cefrMax) }}</text>
              </view>
            </view>
            <AppIcon name="chevRight" :size="18" :color="c.muted" />
          </view>
        </template>
      </template>
    </view>
  </scroll-view>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import Taro from '@tarojs/taro'
import AppIcon from '../../../components/AppIcon.vue'
import Skel from '../../../components/Skel.vue'
import { cefrText } from '../../../api/app'
import { store, loadMap, knowledgeItems, learnedCount, learnedToday, streak, isLearned, wordsLearnedToday, dueReviews, wrongDue } from '../../../store'
import { c } from '../../../theme'
import { go } from '../../../utils/nav'
import { openLesson, tileText, continueItem as cont } from '../../../utils/lesson'

const headStyle = computed(() => ({
  paddingTop: store.statusBarHeight + 14 + 'px',
  paddingRight: (store.capsuleRight || 20) + 'px'
}))

const hello = computed(() => {
  const h = new Date().getHours()
  return h < 11 ? '早上好' : h < 13 ? '中午好' : h < 18 ? '下午好' : '晚上好'
})
const subline = computed(() => (streak.value > 0 ? `已经连续学了 ${streak.value} 天,继续保持` : '今天学 10 分钟就够'))

const total = computed(() => knowledgeItems.value.length)
const pct = computed(() => (total.value ? Math.round((learnedCount.value / total.value) * 100) : 0))
const heroLabel = computed(() => {
  if (store.last && cont.value && store.last.entryId === cont.value.entryId) return '继续学'
  return learnedCount.value ? '下一个' : '从这里开始'
})

// 今日推荐:还没学的知识点,按学习顺序,一次三个,"换一批"往后翻
const offset = ref(0)
const pool = computed(() => knowledgeItems.value.filter(i => !isLearned(i.entryId) && i.entryId !== cont.value?.entryId))
const recs = computed(() => {
  const list = pool.value
  if (list.length <= 3) return list
  const start = offset.value % list.length
  return [...list, ...list].slice(start, start + 3)
})
const shuffle = () => { offset.value += 3 }

// 今日目标
const pctOf = (n: number, goal: number) => Math.min(100, Math.round((n / Math.max(1, goal)) * 100))
/** 今天还要复习的:到期知识点 + 之前的错题(没题的知识点在复习页点一下也算) */
const reviewLeft = computed(() => dueReviews.value.length + wrongDue.value.length)
const goalDone = computed(() => learnedToday.value >= store.goal.lessons && wordsLearnedToday.value >= store.goal.words && !reviewLeft.value)

const changeStage = () => go('/pages/welcome/index')

/** 方块里的字越长字号越小,58 宽的方块放得下 Adjective、第5章 */
const tileFont = (t: string) => Taro.pxTransform(t.length <= 4 ? 17 : t.length <= 5 ? 15 : t.length <= 7 ? 12.5 : 11)
</script>

<style lang="scss">
.home {
  &__stage {
    flex: none;
    height: 32px;
    padding: 0 12px 0 14px;
    border-radius: 16px;
    background: $tint;
    color: $accent-text;
    font-size: 13px;
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 4px;
  }
  &__stats {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }
}

.hero {
  position: relative;
  overflow: hidden;
  min-height: 150px;
  padding: 20px;
  border-radius: 22px;
  background: $grad;
  box-shadow: $shadow-banner;
  display: flex;
  align-items: center;
  gap: 12px;

  &__deco {
    position: absolute;
    right: -45px;
    top: -20px;
    width: 150px;
    height: 150px;
    border-radius: 75px;
    background: rgba(255, 255, 255, .1);
  }
  &__main {
    position: relative;
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }
  &__label { font-size: 12px; font-weight: 600; color: rgba(255, 255, 255, .85); }
  &__title { margin-top: 4px; font-size: 24px; font-weight: 700; color: #fff; }
  &__sub {
    margin-top: 6px;
    font-size: 13px;
    color: rgba(255, 255, 255, .92);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  &__progress { margin-top: 18px; display: flex; align-items: center; gap: 10px; }
  &__track {
    flex: 1;
    height: 6px;
    border-radius: 3px;
    background: rgba(255, 255, 255, .3);
    overflow: hidden;
  }
  &__fill { height: 100%; border-radius: 3px; background: #fff; transition: width $dur-slow $ease; }
  &__pct { font-size: 12px; font-weight: 600; color: #fff; }
  &__play {
    position: relative;
    flex: none;
    width: 52px;
    height: 52px;
    border-radius: 26px;
    background: #fff;
    box-shadow: 0 4px 10px rgba(31, 41, 55, .12);
    display: flex;
    align-items: center;
    justify-content: center;
  }
}

.stat {
  height: 78px;
  padding: 12px 14px;
  border-radius: 18px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;

  &__row { display: flex; align-items: baseline; gap: 4px; }
  &__num { font-size: 22px; font-weight: 700; color: $text; }
  &__unit { font-size: 12px; color: $sub; }
  &__label { font-size: 12px; color: $sub; }
}

.rec {
  padding: 12px 12px 12px 12px;
  display: flex;
  align-items: center;
  gap: 12px;

  &__tile {
    width: 58px;
    height: 58px;
    border-radius: 14px;
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 15px;
    font-weight: 700;
    font-style: italic;

    &--0 { background: $tint; color: $accent-text; }
    &--1 { background: #F0FDF4; color: #16A34A; }
    &--2 { background: #FFF7E6; color: #D97706; }
  }
  &__body { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; }
  &__name { font-size: 16px; font-weight: 600; color: $text; }
  &__sum {
    font-size: 12px;
    color: $sub;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  &__meta { display: flex; align-items: center; gap: 8px; margin-top: 2px; }
  &__cefr { font-size: 10.5px; color: $muted; }
}

.home__search {
  height: 42px;
  padding: 0 16px;
  border-radius: 21px;
  background: #fff;
  box-shadow: 0 2px 10px rgba(31, 41, 55, .05);
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  color: $muted;
}

.goal {
  padding: 14px 16px 6px;

  &__head { display: flex; align-items: baseline; justify-content: space-between; margin-bottom: 4px; }
  &__title { font-size: 16px; font-weight: 700; color: $text; }
  &__edit { font-size: 13px; color: $accent-text; }
  &__row { height: 40px; display: flex; align-items: center; gap: 10px; }
  &__label { flex: none; width: 118px; font-size: 13.5px; color: $text-2; }
  &__track { flex: 1; height: 8px; border-radius: 4px; background: $ring-track; overflow: hidden; }
  &__fill { height: 100%; border-radius: 4px; background: $grad; transition: width $dur-slow $ease; }
  &__n { flex: none; width: 44px; text-align: right; font-size: 12.5px; font-weight: 600; color: $sub; }
}
</style>
