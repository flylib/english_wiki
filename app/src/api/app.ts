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

export interface Lesson {
  id: number
  title: string
  summary: string
  cefrMin: number
  cefrMax: number
  sections: Section[]
}

export const fetchStages = () => get<Stage[]>('/api/v1/app/stages')
export const fetchMap = (stage: string) => get<{ stage: Stage | null; chapters: MapChapter[] }>('/api/v1/app/map', { stage })
export const fetchLesson = (id: number, stage?: string) => get<Lesson>(`/api/v1/app/lesson/${id}`, { stage })

const CEFR = ['', 'Pre-A1', 'A1', 'A2', 'B1', 'B2', 'C1', 'C2']
export const cefrText = (min: number, max: number) =>
  !min ? '' : min === max ? CEFR[min] : `${CEFR[min]}–${CEFR[max]}`
