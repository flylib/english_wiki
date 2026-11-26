import { computed, onMounted, watch } from 'vue'
import Taro from '@tarojs/taro'
import { store } from '../store'

export type ThemeKey = 'kids' | 'teen' | 'pro'

/**
 * 三套主题跟着学段走:小学 kids 暖橙,初中/高中 teen 蓝,大学/研究生 pro 青绿。
 * 学段由用户在欢迎页选,存在本机(store.stage),主题是学段的一个属性(后端 /app/stages 给出)。
 *
 * 这里只放需要在 JS 里用到的颜色(图标、内联样式)。
 * 完整色板在 app.scss 的 .theme-kids / .theme-teen / .theme-pro 里,两边要一起改。
 */
export const PALETTES: Record<ThemeKey, Record<string, string>> = {
  kids: { key: 'kids', primary: '#FF8A3D', primarySoft: '#FFB27A', primaryDeep: '#E86A1A', tint: '#FFF1E3', border: '#F6E6D6', bg: '#FFF9F2' },
  teen: { key: 'teen', primary: '#4C6FFF', primarySoft: '#7C96FF', primaryDeep: '#3553E0', tint: '#EEF2FF', border: '#E6EBFA', bg: '#F6F8FF' },
  pro: { key: 'pro', primary: '#0F9D8A', primarySoft: '#4FC2B2', primaryDeep: '#0B7F70', tint: '#E6F5F2', border: '#DCEEEA', bg: '#F5FAF9' }
}

/** 与主题无关的中性色。集中在这里,页面里不要再写这些字面量 */
export const NEUTRAL = {
  text: '#1F2937',
  text2: '#4B5563',
  sub: '#6B7280',
  muted: '#9CA3AF',
  white: '#FFFFFF',
  success: '#22C55E',
  successFg: '#16803D',
  danger: '#EF4444',
  streak: '#FFB020'
}

const themeOf = (k?: string): ThemeKey => (k === 'kids' || k === 'pro' ? k : 'teen')

export const palette = computed(() => PALETTES[themeOf(store.stage?.theme)])

/** 加在每个页面根节点上,CSS 变量由它往下层层继承 */
export const themeClass = computed(() => 'theme-' + palette.value.key)

/** 给模板里的图标用:c.primary / c.sub / c.success … */
export const c = computed(() => ({ ...NEUTRAL, ...palette.value }))

/** 页面元素本身在根节点之外,回弹时会露出来,单独刷一次背景色 */
export function applyPageBackground () {
  const bg = palette.value.bg
  try {
    ;(Taro as any).setBackgroundColor?.({ backgroundColor: bg })
  } catch (e) {
    /* 不支持的平台忽略 */
  }
  if (process.env.TARO_ENV === 'h5' && typeof document !== 'undefined') {
    document.body.style.background = bg
    // 弹窗、toast 挂在 body 下、页面根节点之外:body 也带上当前主题,它们才能用主题色
    document.body.classList.remove('theme-kids', 'theme-teen', 'theme-pro')
    document.body.classList.add('theme-' + palette.value.key)
  }
}

export function usePageTheme () {
  onMounted(applyPageBackground)
  watch(() => palette.value.key, applyPageBackground)
  return { themeClass, c }
}
