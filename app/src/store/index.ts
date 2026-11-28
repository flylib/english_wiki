import { reactive, computed } from 'vue'
import Taro from '@tarojs/taro'
import type { Stage, MapChapter, MapItem } from '../api/app'
import { fetchMap } from '../api/app'

/**
 * 全局状态。第一版还没有账号,学段和学习记录都存在本机;阶段 3 有了账号之后登录时合并到服务器。
 */
const STAGE_KEY = 'wiki.stage'
const LEARNED_KEY = 'wiki.learned'
const LAST_KEY = 'wiki.last'
const WRONG_KEY = 'wiki.wrong'
const FEEDBACK_KEY = 'wiki.feedback'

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

  /** 知识地图(按当前学段) */
  map: [] as MapChapter[],
  mapStage: '',
  mapLoading: false,
  mapError: ''
})

export function setStage (s: Stage) {
  store.stage = s
  write(STAGE_KEY, s)
}

export function markLearned (entryId: number) {
  if (store.learned[entryId]) return
  store.learned = { ...store.learned, [entryId]: Date.now() }
  write(LEARNED_KEY, store.learned)
}

export function clearLearned () {
  store.learned = {}
  store.last = null
  store.wrong = {}
  store.feedback = {}
  write(LEARNED_KEY, {})
  write(LAST_KEY, null)
  write(WRONG_KEY, {})
  write(FEEDBACK_KEY, {})
}

export function setLast (entryId: number, name: string) {
  store.last = { entryId, name }
  write(LAST_KEY, store.last)
}

export const isLearned = (entryId: number) => !!store.learned[entryId]

/** 记一道题的对错:错了进错题本,后来做对了就移出 */
export function recordAnswer (questionId: number, entryId: number, right: boolean) {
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
}

/** 加载当前学段的知识地图;学段没变且已经加载过就不重复请求 */
export async function loadMap (force = false) {
  const code = store.stage?.code || ''
  if (!force && store.mapStage === code && store.map.length) return
  store.mapLoading = true
  store.mapError = ''
  try {
    const res = await fetchMap(code)
    store.map = res.chapters
    store.mapStage = code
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
