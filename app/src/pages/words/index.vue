<template>
  <!--
    单词卡(Visora 设计稿 10)。
    - 今日:先复习到期的词,再学新词(数量按每日目标 store.goal.words);卡片正面是单词、音标、朗读,
      点一下翻到释义和例句;"认识 / 不认识"按间隔复习的规则排下次(utils/review.ts,和知识点复习同一套)。
    - 词表:这个学段的全部单词和各自的状态。
    - ?id=:只看某一个词(搜索结果点进来)。
  -->
  <view class="words" :class="themeClass">
    <NavBar :title="single ? '单词' : '背单词'" />

    <view v-if="!single" class="seg">
      <view class="seg__item press-sm" :class="{ 'seg__item--on': view === 'today' }" @tap="view = 'today'"><text>今日</text></view>
      <view class="seg__item press-sm" :class="{ 'seg__item--on': view === 'list' }" @tap="view = 'list'"><text>词表</text></view>
    </view>

    <view v-if="loading" class="words__body">
      <Skel :h="300" :r="24" />
    </view>
    <view v-else-if="error" class="words__body words__empty">
      <text class="words__empty-title">没加载出来</text>
      <text class="words__empty-text">{{ error }}</text>
      <view class="words__btn press" @tap="load">重试</view>
    </view>

    <!-- 今日 -->
    <template v-else-if="view === 'today'">
      <view v-if="!deck.length" class="words__body words__empty">
        <text class="words__empty-title">{{ stageWords.length ? '今天的单词背完了' : '这个学段的单词还在准备' }}</text>
        <text class="words__empty-text">{{ stageWords.length ? `明天还有 ${dueTomorrow} 个要复习` : '先去学知识点吧' }}</text>
        <view v-if="stageWords.length && newLeft" class="words__btn press" @tap="more">再学 {{ Math.min(newLeft, 5) }} 个新词</view>
      </view>

      <view v-else-if="done" class="words__body words__empty">
        <text class="words__big">{{ known }} / {{ deck.length }}</text>
        <text class="words__empty-title">这一组背完了</text>
        <text class="words__empty-text">认识的过几天再见,不认识的明天再来。</text>
        <view class="words__btns">
          <view v-if="newLeft" class="words__btn words__btn--ghost press" @tap="more">再学 {{ Math.min(newLeft, 5) }} 个新词</view>
          <view class="words__btn press" @tap="back()">完成</view>
        </view>
      </view>

      <template v-else>
        <view class="words__body">
          <view class="track"><view class="track__fill" :style="{ width: (idx / deck.length) * 100 + '%' }" /></view>
          <text class="words__count">{{ idx + 1 }} / {{ deck.length }} · {{ isNew(cur) ? '新词' : '复习' }}</text>
          <view :key="cur.id" class="card press-sm card-in" @tap="flipped = true">
            <text class="card__word">{{ cur.word }}</text>
            <view class="card__ph-row">
              <text class="card__ph">{{ cur.phonetic }}</text>
              <view v-if="cur.audioUrl" class="card__say press" @tap.stop="say(cur)">
                <AppIcon name="speaker" :size="18" :color="c.primaryDeep" />
              </view>
            </view>
            <view v-if="flipped" class="card__back">
              <text class="card__meaning"><text class="card__pos">{{ cur.pos }}</text> {{ cur.meaning }}</text>
              <text class="card__ex">{{ cur.example }}</text>
              <text class="card__exzh">{{ cur.exampleZh }}</text>
            </view>
            <text v-else class="card__tip">先想一想是什么意思,再点一下看答案</text>
          </view>
        </view>
        <view class="words__foot" :style="{ paddingBottom: (store.safeBottom || 12) + 'px' }">
          <view class="words__no press" @tap="grade(false)">不认识</view>
          <view class="words__yes cta press" @tap="grade(true)">认识</view>
        </view>
      </template>
    </template>

    <!-- 词表 -->
    <scroll-view v-else class="words__scroll" :scroll-y="true">
      <view class="words__list">
        <text class="words__list-head">{{ store.stage?.name }} · {{ stageWords.length }} 个词 · 已掌握 {{ masteredN }}</text>
        <view v-for="w in stageWords" :key="w.id" class="row press-sm" @tap="say(w)">
          <view class="row__main">
            <view class="row__top"><text class="row__word">{{ w.word }}</text><text class="row__ph">{{ w.phonetic }}</text></view>
            <text class="row__meaning">{{ w.pos }} {{ w.meaning }}</text>
          </view>
          <text class="row__tag" :class="'row__tag--' + statusOf(w)">{{ STATUS[statusOf(w)] }}</text>
        </view>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from '@tarojs/taro'
import NavBar from '../../components/NavBar.vue'
import AppIcon from '../../components/AppIcon.vue'
import Skel from '../../components/Skel.vue'
import { fetchWords, type Word } from '../../api/app'
import { errorText } from '../../api/request'
import { store, gradeWord, wordsLearnedToday } from '../../store'
import { isDue, isMastered, dayStart } from '../../utils/review'
import { usePageTheme } from '../../theme'
import { back, tap } from '../../utils/nav'
import { playAudio, stopAudio } from '../../utils/audio'

const router = useRouter()
const singleId = Number(router.params.id || 0)
const single = !!singleId

const view = ref<'today' | 'list'>(router.params.view === 'list' ? 'list' : 'today')
const all = ref<Word[]>([])
const loading = ref(true)
const error = ref('')
const deck = ref<Word[]>([])
const idx = ref(0)
const flipped = ref(false)
const done = ref(false)
const known = ref(0)

const MAX_REVIEW = 30
const stage = computed(() => store.stage?.code || 'junior')
/** 当前学段的词(词表、新词从这里出) */
const stageWords = computed(() => all.value.filter(w => w.stage === stage.value))
const stateOf = (w: Word) => store.words[w.id]
const isNew = (w?: Word) => !!w && !stateOf(w)
const cur = computed(() => deck.value[idx.value])

const STATUS: Record<string, string> = { new: '没学', learning: '学习中', mastered: '已掌握' }
const statusOf = (w: Word) => (!stateOf(w) ? 'new' : isMastered(stateOf(w)!) ? 'mastered' : 'learning')
const masteredN = computed(() => stageWords.value.filter(w => statusOf(w) === 'mastered').length)

const newLeft = computed(() => stageWords.value.filter(w => !stateOf(w) && !deck.value.includes(w)).length)
const dueTomorrow = computed(() => {
  const tomorrow = dayStart(Date.now()) + 24 * 3600 * 1000
  return all.value.filter(w => stateOf(w) && !isMastered(stateOf(w)!) && stateOf(w)!.due <= tomorrow).length
})

async function load () {
  loading.value = true
  error.value = ''
  try {
    // 连更低学段的一起取:以前学段背过的词到期了也要复习
    all.value = (await fetchWords(stage.value, true)).words
    if (single) {
      const w = all.value.find(x => x.id === singleId)
      deck.value = w ? [w] : []
    } else {
      buildDeck()
    }
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)
onUnmounted(stopAudio)

/** 今日这一组:到期的复习词 + 新词(补到每日目标为止,今天已经背过的算进去) */
function buildDeck () {
  const due = all.value.filter(w => stateOf(w) && isDue(stateOf(w)!)).slice(0, MAX_REVIEW)
  const quota = Math.max(0, store.goal.words - wordsLearnedToday.value)
  const fresh = stageWords.value.filter(w => !stateOf(w)).slice(0, quota)
  start([...due, ...fresh])
}

function start (list: Word[]) {
  deck.value = list
  idx.value = 0
  known.value = 0
  done.value = false
  flipped.value = false
  if (list[0]) say(list[0])
}

function more () {
  tap()
  start(stageWords.value.filter(w => !stateOf(w)).slice(0, 5))
}

function say (w: Word) {
  if (w.audioUrl) playAudio(w.audioUrl)
}

function grade (ok: boolean) {
  tap()
  const w = cur.value
  if (!w) return
  if (single) {
    gradeWord(w.id, ok)
    back()
    return
  }
  gradeWord(w.id, ok)
  if (ok) known.value++
  if (idx.value + 1 < deck.value.length) {
    idx.value++
    flipped.value = false
    say(deck.value[idx.value])
  } else {
    done.value = true
  }
}

const { themeClass, c } = usePageTheme()
</script>

<style lang="scss">
.words {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__body { flex: 1; padding: 12px 20px; display: flex; flex-direction: column; gap: 12px; }
  &__scroll { flex: 1; height: 0; }
  &__count { font-size: 13px; color: $sub; }
  &__empty { align-items: center; justify-content: center; text-align: center; gap: 10px; padding-bottom: 120px; }
  &__empty-title { font-size: 18px; font-weight: 700; color: $text; }
  &__empty-text { font-size: 14px; color: $sub; line-height: 1.6; }
  &__big { font-size: 40px; font-weight: 800; color: $accent-text; }
  &__btns { display: flex; gap: 12px; margin-top: 8px; }
  &__btn {
    margin-top: 6px;
    padding: 10px 24px;
    border-radius: 999px;
    background: $grad;
    color: #fff;
    font-size: 15px;
    font-weight: 600;

    &--ghost { background: $tint; color: $tint-deep; }
  }
  &__foot {
    flex: none;
    padding: 12px 20px 0;
    background: #fff;
    box-shadow: 0 -4px 16px rgba(31, 41, 55, .06);
    display: flex;
    gap: 12px;
  }
  &__no {
    flex: none;
    width: 120px;
    height: 52px;
    border-radius: 26px;
    border: 1px solid $border;
    color: $text-2;
    font-size: 16px;
    font-weight: 600;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__yes { flex: 1; height: 52px; border-radius: 26px; font-size: 16px; }
  &__list { padding: 8px 20px 40px; display: flex; flex-direction: column; gap: 10px; }
  &__list-head { font-size: 13px; color: $sub; padding: 0 4px; }
}

.seg {
  margin: 4px 20px 6px;
  padding: 4px;
  border-radius: 14px;
  background: $chip;
  display: flex;

  &__item {
    flex: 1;
    height: 34px;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    color: $sub;

    &--on { background: #fff; color: $text; font-weight: 600; box-shadow: $shadow-soft; }
  }
}

.track {
  height: 6px;
  border-radius: 3px;
  background: $ring-track;
  overflow: hidden;

  &__fill { height: 100%; background: $grad; border-radius: 3px; transition: width $dur-base $ease; }
}

.card {
  flex: 1;
  min-height: 320px;
  max-height: 460px;
  padding: 28px 24px;
  border-radius: 28px;
  background: #fff;
  box-shadow: $shadow-card;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  text-align: center;

  &__word { font-size: 38px; font-weight: 800; color: $text; word-break: break-word; }
  &__ph-row { display: flex; align-items: center; gap: 10px; }
  &__ph { font-size: 17px; color: $sub; }
  &__say {
    width: 36px;
    height: 36px;
    border-radius: 18px;
    background: $tint;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__tip { margin-top: 18px; font-size: 13px; color: $muted; }
  &__back { margin-top: 14px; display: flex; flex-direction: column; gap: 8px; align-items: center; }
  &__meaning { font-size: 19px; font-weight: 700; color: $text; }
  &__pos { font-size: 14px; color: $accent-text; font-weight: 600; }
  &__ex { margin-top: 8px; font-size: 15.5px; line-height: 1.5; color: $text-2; }
  &__exzh { font-size: 13.5px; color: $sub; }
}
.card-in { animation: card-in $dur-base $ease-out both; }
@keyframes card-in {
  from { opacity: 0; transform: translateY(10px) scale(.98); }
  to { opacity: 1; transform: none; }
}

.row {
  padding: 12px 16px;
  border-radius: 16px;
  background: #fff;
  display: flex;
  align-items: center;
  gap: 10px;

  &__main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 4px; }
  &__top { display: flex; align-items: baseline; gap: 8px; }
  &__word { font-size: 16px; font-weight: 700; color: $text; }
  &__ph { font-size: 13px; color: $sub; }
  &__meaning { font-size: 13px; color: $text-2; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  &__tag {
    flex: none;
    font-size: 12px;
    padding: 3px 10px;
    border-radius: 999px;
    background: $chip;
    color: $sub;

    &--learning { background: $tint; color: $tint-deep; }
    &--mastered { background: #E7F7EE; color: #16803D; }
  }
}
</style>
