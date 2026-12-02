import { get } from './request'

/** 后端 /api/v1/app/* 的数据结构(server/app/wiki/service/stages.go、appmap.go、blocks.go) */

export interface Stage {
  code: string
  name: string
  letter: string
  desc: string
  theme: 'kids' | 'teen' | 'pro'
  cefrMin: number
  cefrMax: number
  grades: { code: string; name: string }[]
}

export interface MapItem {
  entryId: number
  name: string
  title: string
  summary: string
  cefrMin: number
  cefrMax: number
  group?: string
  tags?: string[]
  /** 这个学段能做的练习题数;复习时没有题的知识点改成"自己回想" */
  quizCount?: number
}

export interface MapChapter {
  id: number
  name: string
  intro?: MapItem
  items: MapItem[]
}

export interface Span {
  text: string
  bold?: boolean
  italic?: boolean
  code?: boolean
}

export interface ListItem {
  spans: Span[]
  blocks?: Block[]
}

export interface Block {
  type: 'heading' | 'paragraph' | 'list' | 'table' | 'image' | 'quote' | 'code' | 'divider'
  level?: number
  text?: string
  spans?: Span[]
  ordered?: boolean
  start?: number
  items?: ListItem[]
  head?: Span[][]
  rows?: Span[][][]
  url?: string
  width?: number
  height?: number
  blocks?: Block[]
}

export interface Section {
  title: string
  blocks: Block[]
}

/** 讲解卡(server/app/wiki/service/card.go):分屏,每屏一列内容块 */
export interface CardItem {
  en: string
  zh?: string
  audioUrl?: string
}

export interface CardBlock {
  type: 'media' | 'plain' | 'sentence' | 'formula' | 'examples' | 'mistake' | 'compare' | 'chips' | 'hint' | 'text'
  title?: string
  text?: string
  en?: string
  zh?: string
  wrong?: string
  right?: string
  why?: string
  caption?: string
  parts?: string[]
  items?: CardItem[]
  media?: { url: string; kind: 'image' | 'gif' | 'video'; width?: number; height?: number; duration?: number }
  audioUrl?: string
}

export interface Card {
  stage: string
  title: string
  screens: { blocks: CardBlock[] }[]
}

export interface Lesson {
  id: number
  title: string
  summary: string
  cefrMin: number
  cefrMax: number
  sections: Section[]
  /** 当前学段(或"换个讲法"指定学段)的讲解卡;没有时用 sections */
  card: Card | null
  /** 比当前卡更简单的讲法在哪个学段,空 = 没有 */
  simpler: string
  quizCount: number
}

/** 练习题(server/app/wiki/service/question.go)。第一版答案随题下发,App 里判对错 */
export interface Question {
  id: number
  /** 属于哪个知识点(复习时一组题来自不同知识点) */
  entryId: number
  type: 'choice' | 'fill' | 'order'
  typeName: string
  prompt: string
  context?: string
  stem?: string
  options?: string[]
  answer: number | string[]
  explanation: string
}

export const fetchStages = () => get<Stage[]>('/api/v1/app/stages')
export const fetchMap = (stage: string) => get<{ stage: Stage | null; chapters: MapChapter[] }>('/api/v1/app/map', { stage })
export const fetchLesson = (id: number, stage?: string, card?: string) => get<Lesson>(`/api/v1/app/lesson/${id}`, { stage, card })
export const fetchQuiz = (id: number, stage?: string) => get<{ entryId: number; title: string; questions: Question[] }>(`/api/v1/app/quiz/${id}`, { stage })

export interface Word {
  id: number
  word: string
  phonetic: string
  pos: string
  meaning: string
  example: string
  exampleZh: string
  stage: string
  theme: string
  audioUrl?: string
}

/** 某学段的单词(lower 连更低学段的一起) */
export const fetchWords = (stage: string, lower = false) =>
  get<{ words: Word[] }>('/api/v1/app/words', { stage, lower: lower ? 1 : undefined })

export interface SearchHit { entryId: number; name: string; title: string; summary: string; snippet: string; inStage: boolean }
export interface WordHit { id: number; word: string; phonetic: string; pos: string; meaning: string; stage: string }

export const search = (q: string, stage: string) =>
  get<{ entries: SearchHit[]; words: WordHit[] }>('/api/v1/app/search', { q, stage })

/** 复习用的一包题:entries 这些知识点在该学段的题 + wrong 这些错题 */
export const fetchReviewPack = (stage: string, entries: number[], wrong: number[]) =>
  get<{ questions: Question[] }>('/api/v1/app/review/pack', { stage, entries: entries.join(','), wrong: wrong.join(',') })

const CEFR = ['', 'Pre-A1', 'A1', 'A2', 'B1', 'B2', 'C1', 'C2']
export const cefrText = (min: number, max: number) =>
  !min ? '' : min === max ? CEFR[min] : `${CEFR[min]}–${CEFR[max]}`
