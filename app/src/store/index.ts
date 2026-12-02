import { reactive, computed } from 'vue'
import Taro from '@tarojs/taro'
import type { Stage, MapChapter, MapItem } from '../api/app'
import { fetchMap } from '../api/app'
import { cacheGet, cacheSet } from '../utils/cache'
import { setAuth } from '../api/request'
import { initialReview, gradeReview as nextReview, isDue, isMastered, dayStart, type ReviewState } from '../utils/review'
import {
  mergeLocal, postProgress, postAttempt, postReview, postWordProgress, clearProgress, updateMe,
  type Member, type Snapshot, type LocalState, type LoginResp
} from '../api/member'

/**
 * 全局状态。学段和学习记录先存在本机,不登录也能学;
 * 登录后每次记录都顺手上报,启动和登录时再把本机记录整体合并到账号(合并可重复,上报失败也能补上)。
 */
const STAGE_KEY = 'wiki.stage'
const LEARNED_KEY = 'wiki.learned'
const LAST_KEY = 'wiki.last'
const WRONG_KEY = 'wiki.wrong'
const FEEDBACK_KEY = 'wiki.feedback'
const TOKEN_KEY = 'wiki.token'
const MEMBER_KEY = 'wiki.member'
const MOCK_KEY = 'wiki.mockId'
const AGREE_KEY = 'wiki.agree'
const REVIEW_KEY = 'wiki.review'
const WORDS_KEY = 'wiki.words'
const GOAL_KEY = 'wiki.goal'
const REMIND_KEY = 'wiki.remind'
const SEARCH_KEY = 'wiki.searches'

/** 用户协议和隐私政策的版本;改了内容就换版本号,用户要重新同意 */
export const AGREE_VERSION = '2026-11-28'

function read<T> (key: string, fallback: T): T {
  try {
    const v = Taro.getStorageSync(key)
    return v === '' || v === undefined || v === null ? fallback : v
  } catch (e) {
    return fallback
  }
}
function write (key: string, v: unknown) {
  try { Taro.setStorageSync(key, v) } catch (e) { /* 存不上下次重来 */ }
}

export const store = reactive({
  /** 状态栏高度(自定义导航时页面顶部要让出来)、底部安全区 */
  statusBarHeight: 0,
  safeBottom: 0,
  /** 小程序右上角胶囊按钮占的宽度,顶栏右侧的按钮要让开;H5 是 0 */
  capsuleRight: 0,

  /** 当前标签:0 首页 1 知识地图 2 复习 3 我的 */
  tab: 0,

  stage: read<Stage | null>(STAGE_KEY, null),
  /** 学完的知识点:entryId → 学完时间(毫秒) */
  learned: read<Record<string, number>>(LEARNED_KEY, {}),
  /** 最近打开的知识点 */
  last: read<{ entryId: number; name: string } | null>(LAST_KEY, null),
  /** 错题本:题目 id → 哪个知识点、什么时候错的。阶段 4 的复习从这里出题 */
  wrong: read<Record<string, { entryId: number; at: number }>>(WRONG_KEY, {}),
  /** 讲解卡底部"看懂了吗":entryId → got / not,和看的是哪个学段的卡 */
  feedback: read<Record<string, { v: 'got' | 'not'; card: string; at: number }>>(FEEDBACK_KEY, {}),
  /** 间隔复习:entryId → 第几档、下次哪天、最近一次复习(规则见 utils/review.ts);学完没复习过的没有 */
  review: read<Record<string, ReviewState>>(REVIEW_KEY, {}),
  /** 背单词:wordId → 进度(规则和知识点复习一样);没背过的没有 */
  words: read<Record<string, ReviewState>>(WORDS_KEY, {}),
  /** 每日目标:每天学几个知识点、背几个新词 */
  goal: read<{ lessons: number; words: number }>(GOAL_KEY, { lessons: 2, words: 10 }),
  /** 学习提醒:开没开、几点(小程序要正式 AppID 和订阅消息模板才真的能推送) */
  remind: read<{ on: boolean; time: string }>(REMIND_KEY, { on: false, time: '20:00' }),
  /** 最近搜过的词 */
  searches: read<string[]>(SEARCH_KEY, []),

  /** 学员登录令牌和账号信息;没登录是空 */
  token: read<string>(TOKEN_KEY, ''),
  member: read<Member | null>(MEMBER_KEY, null),
  syncing: false,
  /** 同意过的协议版本 */
  agreed: read<string>(AGREE_KEY, ''),

  /** 知识地图(按当前学段) */
  map: [] as MapChapter[],
  mapStage: '',
  mapLoading: false,
  mapError: ''
})

/** 登录了就上报;失败不提示,下次启动合并时会补上 */
function remote (fn: () => Promise<unknown>) {
  if (store.token) fn().catch(() => {})
}

export function setStage (s: Stage) {
  store.stage = s
  write(STAGE_KEY, s)
  remote(() => updateMe({ stage: s.code }))
}

export function markLearned (entryId: number) {
  if (store.learned[entryId]) return
  store.learned = { ...store.learned, [entryId]: Date.now() }
  write(LEARNED_KEY, store.learned)
  remote(() => postProgress({ entryId, learned: true }))
}

function clearLocal () {
  store.learned = {}
  store.last = null
  store.wrong = {}
  store.feedback = {}
  store.review = {}
  store.words = {}
  write(WORDS_KEY, {})
  write(LEARNED_KEY, {})
  write(LAST_KEY, null)
  write(WRONG_KEY, {})
  write(FEEDBACK_KEY, {})
  write(REVIEW_KEY, {})
}

/** 清空学习记录;登录了连账号里的一起清 */
export async function clearLearned () {
  if (store.token) await clearProgress()
  clearLocal()
}

export function setLast (entryId: number, name: string) {
  const same = store.last?.entryId === entryId
  store.last = { entryId, name }
  write(LAST_KEY, store.last)
  if (!same) remote(() => postProgress({ entryId, name }))
}

export const isLearned = (entryId: number) => !!store.learned[entryId]

/** 记一道题的对错:错了进错题本,后来做对了就移出 */
export function recordAnswer (questionId: number, entryId: number, right: boolean) {
  remote(() => postAttempt(questionId, entryId, right))
  const has = !!store.wrong[questionId]
  if (right === !has) return
  const next = { ...store.wrong }
  if (right) delete next[questionId]
  else next[questionId] = { entryId, at: Date.now() }
  store.wrong = next
  write(WRONG_KEY, next)
}

export const wrongCount = computed(() => Object.keys(store.wrong).length)

export function setFeedback (entryId: number, v: 'got' | 'not', card: string) {
  store.feedback = { ...store.feedback, [entryId]: { v, card, at: Date.now() } }
  write(FEEDBACK_KEY, store.feedback)
  remote(() => postProgress({ entryId, feedback: v, card }))
}

// ---------- 账号 ----------

function localState (): LocalState {
  return {
    stage: store.stage?.code || '',
    learned: store.learned,
    feedback: store.feedback,
    wrong: store.wrong,
    last: store.last,
    review: store.review,
    words: store.words
  }
}

/** 用账号里的记录覆盖本机(服务器那边已经合并过本机的了) */
function applySnapshot (s: Snapshot) {
  store.member = s.member
  write(MEMBER_KEY, s.member)
  store.learned = s.learned || {}
  store.feedback = s.feedback || {}
  store.wrong = s.wrong || {}
  store.last = s.last
  store.review = s.review || {}
  write(REVIEW_KEY, store.review)
  store.words = s.words || {}
  write(WORDS_KEY, store.words)
  write(LEARNED_KEY, store.learned)
  write(FEEDBACK_KEY, store.feedback)
  write(WRONG_KEY, store.wrong)
  write(LAST_KEY, store.last)
}

/** 把本机记录合并到账号,再拉回合并后的结果。启动、登录后各调一次 */
export async function syncAccount () {
  if (!store.token || store.syncing) return
  store.syncing = true
  try {
    applySnapshot(await mergeLocal(localState()))
  } catch (e) {
    /* 网络不好下次再同步;401 由 onExpired 处理 */
  } finally {
    store.syncing = false
  }
}

export async function loginWith (res: LoginResp) {
  store.token = res.token
  store.member = res.member
  write(TOKEN_KEY, res.token)
  write(MEMBER_KEY, res.member)
  await syncAccount()
}

/** 退出登录:学习记录已经在账号里了,本机的一起清掉,换人登录不会串 */
export function logout () {
  store.token = ''
  store.member = null
  write(TOKEN_KEY, '')
  write(MEMBER_KEY, null)
  clearLocal()
}

/** 小程序没配 AppID 时模拟登录用的设备标识 */
export function mockId () {
  let id = read<string>(MOCK_KEY, '')
  if (!id) {
    id = 'dev' + Date.now().toString(36) + Math.random().toString(36).slice(2, 10)
    write(MOCK_KEY, id)
  }
  return id
}

export function agree () {
  store.agreed = AGREE_VERSION
  write(AGREE_KEY, AGREE_VERSION)
}
export const needAgree = computed(() => store.agreed !== AGREE_VERSION)

// 令牌过期:只丢令牌,本机记录留着(重新登录时还会合并上去),然后去登录页
let expiring = false
setAuth(() => store.token, (msg) => {
  if (!store.token || expiring) return
  expiring = true
  store.token = ''
  write(TOKEN_KEY, '')
  Taro.showToast({ title: msg || '登录已过期', icon: 'none' })
  setTimeout(() => {
    expiring = false
    Taro.navigateTo({ url: '/pages/login/index?expired=1' }).catch(() => {})
  }, 600)
})

/** 加载当前学段的知识地图;学段没变且已经加载过就不重复请求。先用缓存秒开,再拉新的;没网时用缓存 */
export async function loadMap (force = false) {
  const code = store.stage?.code || ''
  if (!force && store.mapStage === code && store.map.length) return
  if (store.mapStage !== code) {
    const cached = cacheGet<MapChapter[]>('map:' + code)
    store.map = cached || []
    store.mapStage = cached ? code : ''
  }
  store.mapLoading = true
  store.mapError = ''
  try {
    const res = await fetchMap(code)
    store.map = res.chapters
    store.mapStage = code
    cacheSet('map:' + code, res.chapters, 5)
  } catch (e: any) {
    store.mapError = e?.msg || '加载失败'
  } finally {
    store.mapLoading = false
  }
}

/** 按学习顺序排好的全部知识点(每章先总览,再各知识点),"下一个学什么"用 */
export const orderedItems = computed<MapItem[]>(() => {
  const out: MapItem[] = []
  for (const ch of store.map) {
    if (ch.intro) out.push(ch.intro)
    out.push(...ch.items)
  }
  return out
})

/** 只算知识点、不算各章总览,用来统计"已学 x / 共 y" */
export const knowledgeItems = computed<MapItem[]>(() => store.map.flatMap(ch => ch.items))

export const learnedCount = computed(() => knowledgeItems.value.filter(i => isLearned(i.entryId)).length)

/** 今天学完的知识点个数(和"已学知识点"一样只算知识点,不算各章总览) */
export const learnedToday = computed(() => {
  const start = new Date(); start.setHours(0, 0, 0, 0)
  return knowledgeItems.value.filter(i => (store.learned[i.entryId] || 0) >= start.getTime()).length
})

/** 连续学习天数:从今天(今天没学就从昨天)往前数,每天至少学完一个 */
export const streak = computed(() => {
  const days = new Set(Object.values(store.learned).map(t => new Date(t).toDateString()))
  const d = new Date()
  if (!days.has(d.toDateString())) d.setDate(d.getDate() - 1)
  let n = 0
  while (days.has(d.toDateString())) {
    n++
    d.setDate(d.getDate() - 1)
  }
  return n
})

// ---------- 间隔复习 ----------

/** 一个知识点的复习进度;学完没复习过的按学完时间推出来;没学完的是 null */
export function reviewOf (entryId: number): ReviewState | null {
  const r = store.review[entryId]
  if (r) return r
  const at = store.learned[entryId]
  return at ? initialReview(at) : null
}

/** 复习了一次:记得(答对)往后推一档,忘了(答错)从第 1 天重来 */
export function gradeReview (entryId: number, ok: boolean) {
  const cur = reviewOf(entryId) || initialReview(Date.now())
  const next = nextReview(cur, ok)
  store.review = { ...store.review, [entryId]: next }
  write(REVIEW_KEY, store.review)
  remote(() => postReview(entryId, next))
}

export interface ReviewEntry { item: MapItem; state: ReviewState }

/** 当前学段学完的知识点(不算各章总览)和它们的复习进度 */
export const reviewPool = computed<ReviewEntry[]>(() => {
  const out: ReviewEntry[] = []
  for (const item of knowledgeItems.value) {
    const state = reviewOf(item.entryId)
    if (state) out.push({ item, state })
  }
  return out
})

/** 今天该复习的,早到期的排前面 */
export const dueReviews = computed(() =>
  reviewPool.value.filter(r => isDue(r.state)).sort((a, b) => a.state.due - b.state.due))

export const masteredCount = computed(() => reviewPool.value.filter(r => isMastered(r.state)).length)

/** 明天到期的、未来 7 天(不含今天)到期的 */
export const upcoming = computed(() => {
  const today = dayStart(Date.now())
  const day = 24 * 60 * 60 * 1000
  const later = reviewPool.value.filter(r => !isMastered(r.state) && r.state.due > today)
  return {
    tomorrow: later.filter(r => r.state.due <= today + day).length,
    week: later.filter(r => r.state.due <= today + 7 * day).length
  }
})

/** 错题本:最早错的排前面 */
export const wrongList = computed(() =>
  Object.entries(store.wrong)
    .map(([id, w]) => ({ questionId: Number(id), entryId: w.entryId, at: w.at }))
    .sort((a, b) => a.at - b.at))

/** 进每日复习的错题:今天之前错的(今天刚错的明天再考,和做题反馈里说的一致);"只练错题"不受这个限制 */
export const wrongDue = computed(() => wrongList.value.filter(w => w.at < dayStart(Date.now())))

// ---------- 背单词 ----------

/** 背了一个词:认识往后推一档,不认识明天再来。新词第一次就认识 → 3 天后再见;不认识 → 明天 */
export function gradeWord (wordId: number, known: boolean) {
  const cur = store.words[wordId] || { step: 0, due: 0, last: 0 }
  const next = nextReview(cur, known)
  store.words = { ...store.words, [wordId]: next }
  write(WORDS_KEY, store.words)
  remote(() => postWordProgress(wordId, next))
}

/** 今天到期要复习的单词数(只看本机记录,不用词库) */
export const wordsDue = computed(() => Object.values(store.words).filter(w => isDue(w)).length)

/** 今天背过的词(新词和复习的都算,对应每日目标"背 N 个词") */
export const wordsLearnedToday = computed(() => {
  const start = dayStart(Date.now())
  return Object.values(store.words).filter(w => w.last >= start).length
})

// ---------- 每日目标、提醒、搜索记录 ----------

export function setGoal (g: { lessons: number; words: number }) {
  store.goal = g
  write(GOAL_KEY, g)
}

export function setRemind (r: { on: boolean; time: string }) {
  store.remind = r
  write(REMIND_KEY, r)
  remote(() => updateMe({ remind: r }))
}

export function rememberSearch (q: string) {
  const t = q.trim()
  if (!t) return
  store.searches = [t, ...store.searches.filter(x => x !== t)].slice(0, 8)
  write(SEARCH_KEY, store.searches)
}

export function clearSearches () {
  store.searches = []
  write(SEARCH_KEY, [])
}
