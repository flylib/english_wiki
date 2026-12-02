import { request } from './request'

/** 学员账号、进度、AI 老师(后端 server/app/wiki/apis/member.go) */

export interface Member {
  id: number
  phoneMask: string
  nickname: string
  stage: string
  lastEntryId: number
  lastName: string
}

export interface FeedbackItem { v: 'got' | 'not'; card: string; at: number }
export interface WrongItem { entryId: number; at: number }
export interface LastItem { entryId: number; name: string }
export interface ReviewItem { step: number; due: number; last: number }

/** 账号里的全部学习记录,结构和本机存储一样(时间都是毫秒) */
export interface Snapshot {
  member: Member
  learned: Record<string, number>
  feedback: Record<string, FeedbackItem>
  wrong: Record<string, WrongItem>
  last: LastItem | null
  review: Record<string, ReviewItem>
  words: Record<string, ReviewItem>
}

export interface LocalState {
  stage: string
  learned: Record<string, number>
  feedback: Record<string, FeedbackItem>
  wrong: Record<string, WrongItem>
  last: LastItem | null
  review: Record<string, ReviewItem>
  words: Record<string, ReviewItem>
}

export interface LoginResp { token: string; expire: number; member: Member }

export const sendSms = (phone: string) =>
  request<{ interval: number; hint: string }>('POST', '/api/v1/app/login/sms', { data: { phone } })

export const loginByCode = (phone: string, code: string) =>
  request<LoginResp>('POST', '/api/v1/app/login/code', { data: { phone, code } })

export const loginByWeapp = (code: string, mockId: string) =>
  request<LoginResp>('POST', '/api/v1/app/login/weapp', { data: { code, mockId } })

export const fetchMe = () => request<Snapshot>('GET', '/api/v1/app/me', { auth: true })

export const updateMe = (data: { nickname?: string; stage?: string; remind?: { on: boolean; time: string } }) =>
  request<null>('PUT', '/api/v1/app/me', { data, auth: true })

export const mergeLocal = (local: LocalState) =>
  request<Snapshot>('POST', '/api/v1/app/progress/merge', { data: local, auth: true })

export const postProgress = (data: { entryId: number; learned?: boolean; feedback?: string; card?: string; name?: string }) =>
  request<null>('POST', '/api/v1/app/progress', { data, auth: true })

export const postReview = (entryId: number, r: ReviewItem) =>
  request<null>('POST', '/api/v1/app/review', { data: { entryId, ...r }, auth: true })

export const postWordProgress = (wordId: number, r: ReviewItem) =>
  request<null>('POST', '/api/v1/app/words/progress', { data: { wordId, ...r }, auth: true })

export const clearProgress = () => request<null>('DELETE', '/api/v1/app/progress', { auth: true })

export const postAttempt = (questionId: number, entryId: number, right: boolean) =>
  request<null>('POST', '/api/v1/app/quiz/attempt', { data: { questionId, entryId, right }, auth: true })

// ---------- AI 老师 ----------

export type Intent = '' | 'example' | 'simpler' | 'quiz'

export interface Quota { limit: number; used: number; provider: string; notice?: string }

export interface AskResp {
  answer: string
  suggest?: LastItem | null
  quota: Quota
}

export const fetchQuota = () => request<Quota>('GET', '/api/v1/app/ask/quota', { auth: true })

export const ask = (data: { entryId?: number; stage: string; intent: Intent; question: string }) =>
  request<AskResp>('POST', '/api/v1/app/ask', { data, auth: true })
