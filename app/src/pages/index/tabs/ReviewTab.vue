<template>
  <!--
    复习(Visora 设计稿 09)。两块:
    - 间隔复习:学完的知识点在第 1、3、7、15、30 天回来(规则在 utils/review.ts)。有题的知识点进"开始复习"
      (做题页的复习模式,每个知识点抽一道题),没题的在这里直接点"记得 / 忘了"。
    - 错题本:做错的题,复习时一起出;答对就移出。
  -->
  <scroll-view class="tab" :scroll-y="true">
    <view class="tab__head" :style="{ paddingTop: store.statusBarHeight + 14 + 'px', paddingRight: (store.capsuleRight || 20) + 'px' }">
      <view>
        <text class="tab__title">复习</text>
        <text class="tab__sub">学过的东西,隔几天再看一遍才记得牢</text>
      </view>
    </view>

    <view class="tab__body">
      <!-- 什么都还没学 -->
      <view v-if="!reviewPool.length && !wrongList.length && !Object.keys(store.words).length" class="card-w empty-card">
        <view class="empty-card__icon"><AppIcon name="history" :size="26" :color="c.primary" /></view>
        <text class="empty-card__title">还没有要复习的</text>
        <text class="empty-card__text">学完的知识点会在第 1、3、7、15、30 天回到这里,做错的题也会进来,每天花几分钟过一遍。</text>
        <view class="empty-card__btn press" @tap="store.tab = 1">先去学新内容</view>
      </view>

      <template v-else>
        <!-- 今天的复习 -->
        <view v-if="todayCount" class="rv-hero press" @tap="startReview">
          <view class="rv-hero__deco" />
          <view class="rv-hero__main">
            <text class="rv-hero__label">今天要复习</text>
            <view class="rv-hero__nums">
              <text class="rv-hero__num">{{ todayCount }}</text>
              <text class="rv-hero__unit">道题</text>
            </view>
            <text class="rv-hero__sub">{{ heroSub }}</text>
          </view>
          <view class="rv-hero__play"><AppIcon name="play" :size="22" :color="c.primary" /></view>
        </view>
        <view v-else class="rv-hero rv-hero--done">
          <view class="rv-hero__main">
            <text class="rv-hero__label">{{ recallList.length ? '只剩下面几个,点一下就好' : '今天的复习做完了' }}</text>
            <text class="rv-hero__title">{{ recallList.length ? '回想一下' : '明天见' }}</text>
            <text class="rv-hero__sub">{{ recallList.length ? '这几个还没有练习题,想一想还记不记得,点“记得”或“忘了”' : upcoming.tomorrow ? `明天有 ${upcoming.tomorrow} 个知识点要复习` : '可以去学点新内容' }}</text>
          </view>
        </view>

        <!-- 没题的知识点:自己回想 -->
        <template v-if="recallList.length">
          <view class="sec-head">
            <text class="sec-head__title">自己回想一下</text>
            <text class="sec-head__more">{{ recallList.length }} 个</text>
          </view>
          <view v-for="r in recallList" :key="r.item.entryId" class="card-w recall">
            <view class="recall__main press-sm" @tap="openLesson(r.item)">
              <text class="recall__name">{{ r.item.name }}</text>
              <text class="recall__sum">{{ r.item.summary }}</text>
            </view>
            <view class="recall__btns">
              <view class="recall__btn recall__btn--ghost press" @tap="recall(r.item.entryId, false)">忘了</view>
              <view class="recall__btn press" @tap="recall(r.item.entryId, true)">记得</view>
            </view>
          </view>
        </template>

        <!-- 单词 -->
        <view class="card-w wordrow press-sm" @tap="go('/pages/words/index')">
          <AppIcon name="words" :size="20" :color="c.primary" />
          <view class="wordrow__main">
            <text class="wordrow__title">背单词</text>
            <text class="wordrow__sub">{{ wordsDue ? `${wordsDue} 个单词今天该复习了` : `今天背了 ${wordsLearnedToday} 个,目标 ${store.goal.words} 个` }}</text>
          </view>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>

        <!-- 错题本 -->
        <template v-if="wrongList.length">
          <view class="sec-head">
            <text class="sec-head__title">错题本</text>
            <text class="sec-head__more press" @tap="go('/pages/quiz/index?mode=wrong')">只练错题</text>
          </view>
          <view class="card-w wrong">
            <view v-for="g in wrongGroups" :key="g.entryId" class="wrong__row">
              <text class="wrong__name">{{ g.name }}</text>
              <text class="wrong__n">{{ g.count }} 道</text>
            </view>
          </view>
        </template>

        <!-- 复习计划 -->
        <view class="sec-head"><text class="sec-head__title">复习计划</text></view>
        <view class="card-w plan">
          <view class="plan__stat"><text class="plan__num">{{ reviewing }}</text><text class="plan__label">复习中</text></view>
          <view class="plan__sep" />
          <view class="plan__stat"><text class="plan__num">{{ upcoming.week }}</text><text class="plan__label">未来 7 天</text></view>
          <view class="plan__sep" />
          <view class="plan__stat"><text class="plan__num">{{ masteredCount }}</text><text class="plan__label">已掌握</text></view>
        </view>
        <text class="rv-note">复习时答对就往后推:第 1、3、7、15、30 天;答错从第 1 天重来;五次都过就算掌握了。</text>
      </template>
    </view>
  </scroll-view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from '../../../components/AppIcon.vue'
import { store, reviewPool, dueReviews, wrongList, wrongDue, masteredCount, upcoming, gradeReview, orderedItems, wordsDue, wordsLearnedToday } from '../../../store'
import { isMastered } from '../../../utils/review'
import { c } from '../../../theme'
import { go, tap, toast } from '../../../utils/nav'
import { openLesson } from '../../../utils/lesson'

/** 一次复习最多出几道:到期知识点各一道 + 错题 */
const MAX_DUE = 10
const MAX_WRONG = 10

const dueWithQuiz = computed(() => dueReviews.value.filter(r => (r.item.quizCount || 0) > 0))
const recallList = computed(() => dueReviews.value.filter(r => !r.item.quizCount))
const todayCount = computed(() => Math.min(MAX_DUE, dueWithQuiz.value.length) + Math.min(MAX_WRONG, wrongDue.value.length))
const heroSub = computed(() => {
  const parts: string[] = []
  if (dueWithQuiz.value.length) parts.push(`${dueWithQuiz.value.length} 个知识点到期`)
  if (wrongDue.value.length) parts.push(`${wrongDue.value.length} 道错题`)
  return parts.join(' · ') + ',几分钟就能做完'
})
const reviewing = computed(() => reviewPool.value.filter(r => !isMastered(r.state)).length)

const nameOf = (entryId: number) => orderedItems.value.find(i => i.entryId === entryId)?.name || '其他学段的知识点'
const wrongGroups = computed(() => {
  const m = new Map<number, number>()
  wrongList.value.forEach(w => m.set(w.entryId, (m.get(w.entryId) || 0) + 1))
  return [...m.entries()].map(([entryId, count]) => ({ entryId, count, name: nameOf(entryId) }))
})

function startReview () {
  tap()
  go('/pages/quiz/index?mode=review')
}

function recall (entryId: number, ok: boolean) {
  tap()
  gradeReview(entryId, ok)
  toast(ok ? '好,过几天再来看它' : '没关系,明天再复习一次')
}
</script>

<style lang="scss">
.rv-hero {
  position: relative;
  overflow: hidden;
  padding: 20px;
  border-radius: 22px;
  background: $grad;
  box-shadow: $shadow-banner;
  display: flex;
  align-items: center;
  gap: 12px;

  &--done { background: $card; box-shadow: 0 2px 10px rgba(31, 41, 55, .06); }
  &__deco {
    position: absolute;
    right: -45px;
    top: -20px;
    width: 150px;
    height: 150px;
    border-radius: 75px;
    background: rgba(255, 255, 255, .1);
  }
  &__main { position: relative; flex: 1; min-width: 0; display: flex; flex-direction: column; }
  &__label { font-size: 12px; font-weight: 600; color: rgba(255, 255, 255, .85); }
  &__nums { margin-top: 4px; display: flex; align-items: baseline; gap: 6px; }
  &__num { font-size: 36px; font-weight: 800; color: #fff; }
  &__unit { font-size: 15px; font-weight: 600; color: #fff; }
  &__title { margin-top: 4px; font-size: 22px; font-weight: 700; color: $text; }
  &__sub { margin-top: 6px; font-size: 13px; color: rgba(255, 255, 255, .92); }
  &--done &__label { color: $accent-text; }
  &--done &__sub { color: $sub; }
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

.recall {
  padding: 14px 16px;
  display: flex;
  align-items: center;
  gap: 12px;

  &__main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; }
  &__name { font-size: 15.5px; font-weight: 600; color: $text; }
  &__sum { font-size: 12.5px; color: $sub; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  &__btns { flex: none; display: flex; gap: 8px; }
  &__btn {
    padding: 7px 14px;
    border-radius: 999px;
    background: $grad;
    color: #fff;
    font-size: 13.5px;
    font-weight: 600;

    &--ghost { background: $chip; color: $text-2; }
  }
}

.wrong {
  padding: 4px 16px;

  &__row {
    height: 46px;
    display: flex;
    align-items: center;
    gap: 8px;

    & + & { border-top: 1px solid $line; }
  }
  &__name { flex: 1; font-size: 15px; color: $text; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  &__n { font-size: 13px; font-weight: 600; color: #E5484D; }
}

.plan {
  padding: 16px 8px;
  display: flex;
  align-items: center;

  &__stat { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 6px; }
  &__num { font-size: 20px; font-weight: 700; color: $text; }
  &__label { font-size: 12px; color: $sub; }
  &__sep { width: 1px; height: 32px; background: $line; }
}

.wordrow {
  padding: 14px 16px;
  display: flex;
  align-items: center;
  gap: 12px;

  &__main { flex: 1; display: flex; flex-direction: column; gap: 4px; }
  &__title { font-size: 15.5px; font-weight: 600; color: $text; }
  &__sub { font-size: 12.5px; color: $sub; }
}

.rv-note { font-size: 12px; line-height: 1.6; color: $muted; padding: 0 4px; }
</style>
