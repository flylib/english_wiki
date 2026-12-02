<template>
  <!--
    练习(Visora 设计稿 06 答题、07 反馈、08 小结)。三种题型:选择、填空、连词成句。
    第一版没有账号,答案随题下发、当场判;错题记进本机的错题本(store.wrong),阶段 4 的复习从那里出题。
    复习模式(?mode=review / ?mode=wrong,从"复习"标签页进来):到期的知识点各抽一道题 + 错题本里的题;
    答完按对错更新那个知识点的复习进度(utils/review.ts),同一次复习里一个知识点只算一次。
  -->
  <view class="quiz" :class="themeClass">
    <view class="quiz__top" :style="{ paddingTop: store.statusBarHeight + 'px' }">
      <view class="quiz__row" :style="{ paddingRight: (store.capsuleRight || 20) + 'px' }">
        <view class="quiz__close press" @tap="onClose">
          <AppIcon name="close" :size="20" :color="c.text" :weight="2" />
        </view>
        <template v-if="!done && questions.length">
          <view class="track"><view class="track__fill" :style="{ width: progress + '%' }" /></view>
          <text class="quiz__count">{{ idx + 1 }} / {{ questions.length }}</text>
        </template>
      </view>
    </view>

    <!-- 加载 / 出错 / 没题 -->
    <view v-if="loading" class="quiz__body">
      <Skel :w="'30%'" :h="24" />
      <Skel :w="'70%'" :h="28" />
      <Skel :h="60" :r="16" />
      <Skel :h="60" :r="16" />
      <Skel :h="60" :r="16" />
    </view>
    <view v-else-if="error || !questions.length" class="quiz__body quiz__empty">
      <text class="quiz__empty-title">{{ error ? '没加载出来' : mode ? '今天没有要复习的题' : '这个知识点还没有练习题' }}</text>
      <text class="quiz__empty-text">{{ error || (mode ? '学完的知识点过一天就会回来' : '先去看看下一个知识点吧') }}</text>
      <view class="quiz__empty-btn press" @tap="error ? load() : back()">{{ error ? '重试' : '返回' }}</view>
    </view>

    <!-- 小结 -->
    <scroll-view v-else-if="done" class="quiz__scroll" :scroll-y="true">
      <view class="sum">
        <view class="ring" :style="{ backgroundImage: ringBg }">
          <view class="ring__in">
            <text class="ring__num">{{ rightCount }} / {{ questions.length }}</text>
            <text class="ring__label">答对</text>
          </view>
        </view>
        <text class="sum__title">{{ verdict }}</text>
        <view class="stats">
          <view class="stat">
            <view class="stat__v"><text class="stat__n">{{ mins }}</text><text class="stat__u">分</text><text class="stat__n">{{ secs }}</text><text class="stat__u">秒</text></view>
            <text class="stat__k">用时</text>
          </view>
          <view class="stat">
            <view class="stat__v"><text class="stat__n">{{ rate }}%</text></view>
            <text class="stat__k">正确率</text>
          </view>
          <view class="stat">
            <view class="stat__v">
              <AppIcon name="flame" :size="16" :color="c.streak" />
              <text class="stat__n">{{ streak }}</text><text class="stat__u">天</text>
            </view>
            <text class="stat__k">连续学习</text>
          </view>
        </view>
        <view v-if="mode && graded.size" class="sum-card">
          <view class="sum-card__main">
            <text class="sum-card__title">复习了 {{ graded.size }} 个知识点</text>
            <text class="sum-card__sub">答对的过几天再来,答错的明天再复习一次</text>
          </view>
        </view>
        <view v-if="wrongIds.length" class="sum-card">
          <view class="sum-card__main">
            <text class="sum-card__title">{{ wrongIds.length }} 道题进了错题本</text>
            <text class="sum-card__sub">明天会出现在"复习"里</text>
          </view>
        </view>
        <view v-if="next" class="sum-card press" @tap="goNext">
          <view class="sum-card__thumb"><text>{{ tileText(next) }}</text></view>
          <view class="sum-card__main">
            <text class="sum-card__title">下一个:{{ next.name }}</text>
            <text class="sum-card__sub">{{ next.summary }}</text>
          </view>
          <AppIcon name="chevRight" :size="16" :color="c.muted" />
        </view>
        <view class="sum__btns">
          <view v-if="wrongIds.length" class="sum__btn sum__btn--ghost press" @tap="retryWrong">再做一遍错题</view>
          <view v-if="next" class="sum__btn cta press" @tap="goNext">学下一个</view>
          <view v-if="mode" class="sum__btn cta press" @tap="back()">回复习页</view>
          <view v-else class="sum__btn sum__btn--ghost press" @tap="home">回首页</view>
        </view>
      </view>
    </scroll-view>

    <!-- 答题 -->
    <template v-else>
      <scroll-view class="quiz__scroll" :scroll-y="true">
        <view :key="q.id + '-' + round" class="quiz__body q-in">
          <text v-if="mode" class="q-from">{{ nameOf(q.entryId) }}</text>
          <text class="type-chip">{{ q.typeName }}</text>
          <text class="q-prompt">{{ q.prompt }}</text>
          <text v-if="q.context" class="q-context">{{ q.context }}</text>

          <!-- 选择 -->
          <template v-if="q.type === 'choice'">
            <view v-if="q.stem" class="q-stem"><text>{{ q.stem }}</text></view>
            <view
              v-for="(o, oi) in q.options"
              :key="oi"
              class="opt press-sm"
              :class="optClass(oi)"
              @tap="pick(oi)"
            >
              <text class="opt__badge">{{ 'ABCDEF'[oi] }}</text>
              <text class="opt__text">{{ o }}</text>
              <AppIcon v-if="judged && oi === q.answer" name="check" :size="18" :color="c.success" :weight="2.4" />
              <AppIcon v-else-if="judged && oi === chosen" name="close" :size="16" :color="c.danger" :weight="2.4" />
            </view>
          </template>

          <!-- 填空 -->
          <template v-else-if="q.type === 'fill'">
            <view class="q-stem q-stem--fill">
              <text v-for="(p, pi) in stemParts" :key="pi" :class="{ 'q-blank': p.blank, 'q-blank--right': p.blank && judged && isRight, 'q-blank--wrong': p.blank && judged && !isRight }">{{ p.blank ? (typed || '____') : p.t }}</text>
            </view>
            <input
              class="fill-input"
              :class="{ 'fill-input--right': judged && isRight, 'fill-input--wrong': judged && !isRight }"
              :value="typed"
              :disabled="judged"
              placeholder="在这里输入答案"
              :adjust-position="true"
              confirm-type="done"
              @input="(e: any) => (typed = e.detail.value)"
              @confirm="submit"
            />
          </template>

          <!-- 连词成句 -->
          <template v-else>
            <view class="order-ans" :class="{ 'order-ans--right': judged && isRight, 'order-ans--wrong': judged && !isRight }">
              <text v-if="!placed.length" class="order-ans__ph">点下面的词块,按顺序拼成一句话</text>
              <text v-for="(t, ti) in placed" :key="ti" class="tok tok--placed press-sm" @tap="unplace(ti)">{{ q.options![t] }}</text>
            </view>
            <view class="order-bank">
              <text
                v-for="(t, ti) in q.options"
                :key="ti"
                class="tok press-sm"
                :class="{ 'tok--used': placed.includes(ti) }"
                @tap="place(ti)"
              >{{ t }}</text>
            </view>
          </template>
        </view>
      </scroll-view>

      <view v-if="!judged" class="quiz__foot" :style="{ paddingBottom: (store.safeBottom || 12) + 'px' }">
        <view class="quiz__submit cta press" :class="{ 'quiz__submit--off': !canSubmit }" @tap="submit">提交</view>
      </view>

      <!-- 反馈 -->
      <view v-else class="sheet" :style="{ paddingBottom: (store.safeBottom || 12) + 'px' }">
        <view class="sheet__head">
          <view class="sheet__icon" :class="isRight ? 'sheet__icon--right' : 'sheet__icon--wrong'">
            <AppIcon :name="isRight ? 'check' : 'close'" :size="18" :color="isRight ? c.success : c.danger" :weight="2.6" />
          </view>
          <text class="sheet__title" :class="isRight ? 'sheet__title--right' : 'sheet__title--wrong'">{{ isRight ? rightWord : '差一点' }}</text>
        </view>
        <text v-if="!isRight" class="sheet__answer">正确答案:{{ answerText }}</text>
        <text class="sheet__exp">{{ q.explanation }}</text>
        <text v-if="!isRight" class="sheet__note">已加入错题本,明天会再考你</text>
        <view class="sheet__btn cta press" @tap="nextQ">{{ idx + 1 < questions.length ? '下一题' : '看小结' }}</view>
      </view>
    </template>
  </view>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import Taro, { useRouter } from '@tarojs/taro'
import AppIcon from '../../components/AppIcon.vue'
import Skel from '../../components/Skel.vue'
import { fetchQuiz, fetchReviewPack, type MapItem, type Question } from '../../api/app'
import { errorText } from '../../api/request'
import { store, loadMap, orderedItems, markLearned, recordAnswer, setLast, streak, dueReviews, wrongList, wrongDue, gradeReview } from '../../store'
import { usePageTheme } from '../../theme'
import { back, tap } from '../../utils/nav'
import { tileText } from '../../utils/lesson'

const router = useRouter()
const id = Number(router.params.id)
/** 复习模式:review = 到期知识点 + 错题;wrong = 只练错题;不传 = 做某个知识点的题 */
const mode = (router.params.mode === 'review' || router.params.mode === 'wrong') ? router.params.mode : ''
const MAX_DUE = 10
const MAX_WRONG = 10
/** 这次复习要更新进度的知识点,和已经更新过的 */
const dueIds = ref(new Set<number>())
const graded = ref(new Set<number>())

const all = ref<Question[]>([])
const questions = ref<Question[]>([])
const loading = ref(true)
const error = ref('')
const idx = ref(0)
const round = ref(0)
const done = ref(false)
const results = ref<Record<number, boolean>>({})
const started = ref(Date.now())
const elapsed = ref(0)

// 当前题的作答
const chosen = ref(-1)
const typed = ref('')
const placed = ref<number[]>([])
const judged = ref(false)
const isRight = ref(false)

async function load () {
  loading.value = true
  error.value = ''
  try {
    if (mode) {
      const list = await buildReview()
      all.value = list
      start(list)
      return
    }
    const [res] = await Promise.all([fetchQuiz(id, store.stage?.code), loadMap()])
    all.value = res.questions
    start(res.questions)
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)

/** 复习这一组题:到期的知识点各抽一道(优先不在错题本里的,按复习档位轮换),再接上错题 */
async function buildReview (): Promise<Question[]> {
  await loadMap()
  const due = mode === 'review' ? dueReviews.value.filter(r => (r.item.quizCount || 0) > 0).slice(0, MAX_DUE) : []
  const wrongs = mode === 'wrong' ? wrongList.value.slice(0, 30) : wrongDue.value.slice(0, MAX_WRONG)
  if (!due.length && !wrongs.length) return []
  const res = await fetchReviewPack(store.stage?.code || '', due.map(r => r.item.entryId), wrongs.map(w => w.questionId))
  const wrongSet = new Set(wrongs.map(w => w.questionId))
  const list: Question[] = []
  for (const r of due) {
    const mine = res.questions.filter(q => q.entryId === r.item.entryId)
    const fresh = mine.filter(q => !wrongSet.has(q.id))
    const pool = fresh.length ? fresh : mine
    if (pool.length) list.push(pool[r.state.step % pool.length])
  }
  const byId = new Map(res.questions.map(q => [q.id, q]))
  for (const w of wrongs) {
    const q = byId.get(w.questionId)
    if (q && !list.includes(q)) list.push(q)
  }
  dueIds.value = new Set(due.map(r => r.item.entryId))
  graded.value = new Set()
  return list
}

const nameOf = (entryId: number) => orderedItems.value.find(i => i.entryId === entryId)?.name || '错题'

function start (list: Question[]) {
  questions.value = list
  idx.value = 0
  results.value = {}
  done.value = false
  started.value = Date.now()
  round.value++
  reset()
}

function reset () {
  chosen.value = -1
  typed.value = ''
  placed.value = []
  judged.value = false
  isRight.value = false
}

const q = computed(() => questions.value[idx.value])
const progress = computed(() => ((idx.value + (judged.value ? 1 : 0)) / Math.max(1, questions.value.length)) * 100)

const stemParts = computed(() => {
  const parts = (q.value?.stem || '').split('___')
  const out: { t: string; blank: boolean }[] = []
  parts.forEach((t, i) => {
    if (i) out.push({ t: '', blank: true })
    if (t) out.push({ t, blank: false })
  })
  return out
})

const canSubmit = computed(() => {
  const t = q.value?.type
  if (t === 'choice') return chosen.value >= 0
  if (t === 'fill') return typed.value.trim() !== ''
  return placed.value.length === (q.value?.options?.length || 0)
})

function pick (i: number) {
  if (judged.value) return
  tap()
  chosen.value = i
}
function place (i: number) {
  if (judged.value || placed.value.includes(i)) return
  tap()
  placed.value = [...placed.value, i]
}
function unplace (pos: number) {
  if (judged.value) return
  placed.value = placed.value.filter((_, i) => i !== pos)
}

/** 比较填空答案:不分大小写,多余空格、中英文撇号都不算错 */
const norm = (s: string) => s.trim().toLowerCase().replace(/[’‘`]/g, "'").replace(/\s+/g, ' ').replace(/[.。]$/, '')

function check (): boolean {
  const qq = q.value
  if (qq.type === 'choice') return chosen.value === qq.answer
  if (qq.type === 'fill') return (qq.answer as string[]).some(a => norm(a) === norm(typed.value))
  const words = placed.value.map(i => qq.options![i])
  return words.join('\u0001') === (qq.answer as string[]).join('\u0001')
}

function submit () {
  if (!canSubmit.value || judged.value) return
  tap()
  isRight.value = check()
  judged.value = true
  results.value = { ...results.value, [q.value.id]: isRight.value }
  const eid = q.value.entryId || id
  recordAnswer(q.value.id, eid, isRight.value)
  // 复习:这个知识点这次第一次被考到,按对错更新复习进度
  if (mode && dueIds.value.has(eid) && !graded.value.has(eid)) {
    gradeReview(eid, isRight.value)
    graded.value = new Set([...graded.value, eid])
  }
}

function nextQ () {
  tap()
  if (idx.value + 1 < questions.value.length) {
    idx.value++
    reset()
    return
  }
  elapsed.value = Math.round((Date.now() - started.value) / 1000)
  done.value = true
  if (!mode) markLearned(id)
}

function optClass (i: number) {
  if (!judged.value) return { 'opt--on': chosen.value === i }
  if (i === q.value.answer) return { 'opt--right': true }
  if (i === chosen.value) return { 'opt--wrong': true }
  return { 'opt--dim': true }
}

const answerText = computed(() => {
  const qq = q.value
  if (!qq) return ''
  if (qq.type === 'choice') return `${'ABCDEF'[qq.answer as number]}. ${qq.options![qq.answer as number]}`
  if (qq.type === 'fill') return (qq.answer as string[])[0]
  return (qq.answer as string[]).join(' ').replace(/\s+([?.!,])/g, '$1')
})

const RIGHT_WORDS = ['答对了', '漂亮', '没错', '真棒']
const rightWord = computed(() => RIGHT_WORDS[idx.value % RIGHT_WORDS.length])

// ---- 小结 ----
const rightCount = computed(() => Object.values(results.value).filter(Boolean).length)
const wrongIds = computed(() => Object.entries(results.value).filter(([, v]) => !v).map(([k]) => Number(k)))
const rate = computed(() => Math.round((rightCount.value / Math.max(1, questions.value.length)) * 100))
const mins = computed(() => Math.floor(elapsed.value / 60))
const secs = computed(() => elapsed.value % 60)
const verdict = computed(() => (rate.value === 100 ? '全对,太厉害了' : rate.value >= 60 ? '不错,再巩固一下' : '别灰心,错题再练一遍'))
const ringBg = computed(() => {
  const deg = (rightCount.value / Math.max(1, questions.value.length)) * 360
  return `conic-gradient(var(--c-primary) ${deg}deg, var(--c-ring-track) ${deg}deg)`
})

const next = computed<MapItem | null>(() => {
  const list = orderedItems.value
  const i = list.findIndex(it => it.entryId === id)
  return i >= 0 && i + 1 < list.length ? list[i + 1] : null
})

function retryWrong () {
  tap()
  const ids = new Set(wrongIds.value)
  start(all.value.filter(x => ids.has(x.id)))
}
function goNext () {
  if (!next.value) return
  tap()
  setLast(next.value.entryId, next.value.name)
  Taro.redirectTo({ url: `/pages/lesson/index?id=${next.value.entryId}` })
}
function home () {
  tap()
  Taro.reLaunch({ url: '/pages/index/index' })
}

function onClose () {
  if (done.value || !judged.value && idx.value === 0) return back()
  Taro.showModal({ title: '先不做了?', content: '这次的进度不会保存', confirmText: '退出', cancelText: '接着做' })
    .then(r => r.confirm && back())
    .catch(() => {})
}

const { themeClass, c } = usePageTheme()
</script>

<style lang="scss">
.quiz {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__top { flex: none; }
  &__row { height: 48px; display: flex; align-items: center; gap: 14px; padding-left: 16px; }
  &__close { width: 32px; height: 32px; display: flex; align-items: center; justify-content: center; flex: none; }
  &__count { font-size: 13px; color: $sub; flex: none; }
  &__scroll { flex: 1; height: 0; }
  &__body { padding: 12px 20px 24px; display: flex; flex-direction: column; gap: 12px; }
  &__foot { flex: none; padding: 12px 20px 0; background: #fff; box-shadow: 0 -4px 16px rgba(31, 41, 55, .06); }
  &__submit { height: 52px; border-radius: 26px; font-size: 16px; &--off { opacity: .45; box-shadow: none; } }

  &__empty { align-items: center; padding-top: 80px; gap: 10px; }
  &__empty-title { font-size: 17px; font-weight: 600; color: $text; }
  &__empty-text { font-size: 13px; color: $sub; }
  &__empty-btn { margin-top: 8px; padding: 8px 24px; border-radius: 999px; background: $tint; color: $accent-text; font-weight: 600; }
}

.track {
  flex: 1;
  height: 6px;
  border-radius: 3px;
  background: $border;
  overflow: hidden;
  &__fill { height: 100%; border-radius: 3px; background: $grad; transition: width $dur-slow $ease; }
}

.q-in { animation: q-in $dur-slow $ease-out both; }
@keyframes q-in {
  from { opacity: 0; transform: translateX(16px); }
  to { opacity: 1; transform: none; }
}

.type-chip {
  align-self: flex-start;
  height: 24px;
  line-height: 24px;
  padding: 0 12px;
  border-radius: 12px;
  background: $tint;
  color: $accent-text;
  font-size: 12px;
  font-weight: 600;
}
.q-prompt { font-size: 20px; font-weight: 700; color: $text; line-height: 1.4; }
.q-context { font-size: 14px; color: $sub; margin-top: -4px; }
.q-stem {
  background: #fff;
  border-radius: 16px;
  padding: 14px 16px;
  font-size: 16px;
  font-weight: 600;
  color: $text;
  line-height: 1.6;
  white-space: pre-line;
  border: 1px solid $border;
  &--fill { font-size: 17px; }
}
.q-blank {
  display: inline-block;
  min-width: 60px;
  margin: 0 4px;
  padding: 0 6px;
  border-bottom: 2px solid $primary;
  color: $primary;
  text-align: center;
  &--right { color: $success-fg; border-color: $success; }
  &--wrong { color: #DC2626; border-color: #EF4444; }
}

.opt {
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 60px;
  padding: 10px 16px;
  border-radius: 16px;
  background: #fff;
  border: 1px solid $border;
  box-sizing: border-box;
  transition: background $dur-base $ease, border-color $dur-base $ease, opacity $dur-base $ease;

  &__badge {
    flex: none;
    width: 28px;
    height: 28px;
    line-height: 28px;
    text-align: center;
    border-radius: 14px;
    background: #F3F4F6;
    color: $text-2;
    font-size: 13px;
    font-weight: 600;
  }
  &__text { flex: 1; font-size: 15px; color: $text; line-height: 1.4; }

  &--on { background: $tint; border: 2px solid $primary; .opt__badge { background: $primary; color: #fff; } .opt__text { font-weight: 600; } }
  &--right { background: $success-bg; border: 2px solid $success; .opt__badge { background: $success; color: #fff; } .opt__text { font-weight: 600; color: $success-fg; } }
  &--wrong { background: #FEF2F2; border: 2px solid #EF4444; .opt__badge { background: #EF4444; color: #fff; } .opt__text { font-weight: 600; } }
  &--dim { opacity: .5; }
}

.fill-input {
  height: 52px;
  padding: 0 16px;
  border-radius: 16px;
  background: #fff;
  border: 2px solid $border;
  font-size: 17px;
  color: $text;
  &--right { border-color: $success; background: $success-bg; }
  &--wrong { border-color: #EF4444; background: #FEF2F2; }
}

.order-ans {
  min-height: 110px;
  padding: 14px;
  border-radius: 16px;
  background: #fff;
  border: 2px dashed $tint-dash;
  display: flex;
  flex-wrap: wrap;
  align-content: flex-start;
  gap: 8px;
  box-sizing: border-box;
  &__ph { font-size: 13px; color: $muted; }
  &--right { border: 2px solid $success; background: $success-bg; }
  &--wrong { border: 2px solid #EF4444; background: #FEF2F2; }
}
.order-bank { display: flex; flex-wrap: wrap; gap: 10px; padding-top: 6px; }
.tok {
  height: 40px;
  line-height: 40px;
  padding: 0 16px;
  border-radius: 12px;
  background: #fff;
  border: 1px solid $border;
  box-shadow: $shadow-soft;
  font-size: 16px;
  font-weight: 600;
  color: $text;
  &--placed { background: $tint; border-color: $tint-line; color: $tint-deep; box-shadow: none; }
  &--used { opacity: .25; box-shadow: none; }
}

.sheet {
  flex: none;
  background: #fff;
  border-radius: 24px 24px 0 0;
  box-shadow: 0 -8px 28px rgba(31, 41, 55, .10);
  padding: 22px 20px 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  animation: sheet-in $dur-slow $ease-out both;

  &__head { display: flex; align-items: center; gap: 10px; }
  &__icon {
    width: 36px;
    height: 36px;
    border-radius: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    &--right { background: $success-bg; }
    &--wrong { background: #FEF2F2; }
  }
  &__title { font-size: 18px; font-weight: 700; &--right { color: $success-fg; } &--wrong { color: #EF4444; } }
  &__answer { font-size: 14px; font-weight: 600; color: $text; }
  &__exp { font-size: 14px; color: $text-2; line-height: 1.65; white-space: pre-line; }
  &__note { font-size: 12px; color: $muted; }
  &__btn { margin-top: 8px; height: 52px; border-radius: 26px; font-size: 16px; }
}
@keyframes sheet-in {
  from { transform: translateY(40%); opacity: 0; }
  to { transform: none; opacity: 1; }
}

.sum {
  padding: 24px 20px 32px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;

  &__title { font-size: 22px; font-weight: 700; color: $text; }
  &__btns { width: 100%; display: flex; flex-direction: column; gap: 12px; margin-top: 4px; }
  &__btn {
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
  }
}
.ring {
  width: 130px;
  height: 130px;
  border-radius: 65px;
  background-color: $ring-track;
  display: flex;
  align-items: center;
  justify-content: center;
  &__in {
    width: 110px;
    height: 110px;
    border-radius: 55px;
    background: $bg;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
  }
  &__num { font-size: 32px; font-weight: 700; color: $text; }
  &__label { font-size: 13px; color: $sub; }
}
.stats { width: 100%; display: flex; gap: 10px; }
.stat {
  flex: 1;
  background: #fff;
  border-radius: 18px;
  box-shadow: $shadow-card;
  padding: 14px 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  &__v { display: flex; align-items: baseline; gap: 2px; }
  &__n { font-size: 22px; font-weight: 700; color: $text; }
  &__u { font-size: 12px; color: $sub; margin-right: 2px; }
  &__k { font-size: 12px; color: $sub; }
}
.sum-card {
  width: 100%;
  box-sizing: border-box;
  background: #fff;
  border-radius: 18px;
  box-shadow: $shadow-card;
  padding: 14px 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  &__thumb {
    width: 44px;
    height: 44px;
    border-radius: 12px;
    background: $tint;
    color: $accent-text;
    font-size: 13px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
    flex: none;
  }
  &__main { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 3px; }
  &__title { font-size: 16px; font-weight: 600; color: $text; }
  &__sub { font-size: 13px; color: $sub; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
}

.q-from {
  align-self: flex-start;
  font-size: 12.5px;
  font-weight: 600;
  color: $accent-text;
  margin-bottom: -4px;
}
</style>
