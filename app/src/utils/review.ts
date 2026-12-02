/**
 * 间隔复习的规则。学完一个知识点后,在第 1、3、7、15、30 天回到复习页:
 * 复习时答对(或者自己觉得记得)→ 往后推一档;答错(忘了)→ 从第 1 天重来;最后一档也答对 → 已掌握,不再出现。
 *
 * 状态存在本机(store.review),登录后同步到账号(后端只存结果,不重新计算)。
 * 学完但还没复习过的知识点没有状态,按学完时间推出第一次复习:学完的第二天。
 */
export const INTERVALS = [1, 3, 7, 15, 30] // 天
export const MASTERED = INTERVALS.length

const DAY = 24 * 60 * 60 * 1000

export interface ReviewState {
  /** 第几档:0 ~ INTERVALS.length - 1;等于 MASTERED 表示已掌握 */
  step: number
  /** 下次复习的那一天(当天 0 点,毫秒);已掌握时为 0 */
  due: number
  /** 最近一次复习的时间(毫秒);还没复习过是 0 */
  last: number
}

export const dayStart = (t: number) => {
  const d = new Date(t)
  d.setHours(0, 0, 0, 0)
  return d.getTime()
}

/** 学完但没复习过:第二天复习 */
export const initialReview = (learnedAt: number): ReviewState => ({ step: 0, due: dayStart(learnedAt) + INTERVALS[0] * DAY, last: 0 })

/** 复习一次之后的新状态 */
export function gradeReview (s: ReviewState, ok: boolean, now = Date.now()): ReviewState {
  const today = dayStart(now)
  if (!ok) return { step: 0, due: today + INTERVALS[0] * DAY, last: now }
  const step = s.step + 1
  if (step >= MASTERED) return { step: MASTERED, due: 0, last: now }
  return { step, due: today + INTERVALS[step] * DAY, last: now }
}

export const isMastered = (s: ReviewState) => s.step >= MASTERED

/** 今天(或更早)该复习了 */
export const isDue = (s: ReviewState, now = Date.now()) => !isMastered(s) && s.due <= dayStart(now)

/** 还有几天到期(0 = 今天或已经过期) */
export const daysLeft = (s: ReviewState, now = Date.now()) => Math.max(0, Math.round((s.due - dayStart(now)) / DAY))
