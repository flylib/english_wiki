import { computed } from 'vue'
import type { MapItem } from '../api/app'
import { store, setLast, orderedItems, isLearned } from '../store'
import { go } from './nav'

/** 打开一个知识点,并记成"最近在学" */
export function openLesson (item: Pick<MapItem, 'entryId' | 'name'>) {
  setLast(item.entryId, item.name)
  go(`/pages/lesson/index?id=${item.entryId}`)
}

/** 打开 AI 老师;从讲解页进来带上当前知识点 */
export function openAI (item?: Pick<MapItem, 'entryId' | 'name'>) {
  go(item ? `/pages/ai/index?entryId=${item.entryId}&name=${encodeURIComponent(item.name)}` : '/pages/ai/index')
}

/** entryId → 它所在的章是第几章(从 1 开始) */
export const chapterNo = computed(() => {
  const m = new Map<number, number>()
  store.map.forEach((ch, i) => {
    if (ch.intro) m.set(ch.intro.entryId, i + 1)
    ch.items.forEach(it => m.set(it.entryId, i + 1))
  })
  return m
})

/** 卡片左边小方块里的字:标题括号里的英文够短就用它(Noun、S+V、Adjective),不然用"第 N 章" */
export function tileText (item: MapItem) {
  const m = item.title.match(/\(([^)]+)\)\s*$/)
  if (m && m[1].length <= 9) return m[1]
  const n = chapterNo.value.get(item.entryId)
  return n ? `第${n}章` : 'Aa'
}

/** "继续学"的那一个:最近打开但还没学完的;没有就是按顺序第一个没学完的 */
export const continueItem = computed<MapItem | null>(() => {
  const list = orderedItems.value
  if (store.last && !isLearned(store.last.entryId)) {
    const hit = list.find(i => i.entryId === store.last!.entryId)
    if (hit) return hit
  }
  return list.find(i => !isLearned(i.entryId)) || null
})
