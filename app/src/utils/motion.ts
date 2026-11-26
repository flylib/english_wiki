import { computed, nextTick, ref, watch, type Ref } from 'vue'

/**
 * 动效（docs/15）。和 styles/tokens.scss 的 $dur-* 一一对应：JS 里要等动画播完再做事时用这几个数，不要另写。
 */
export const DUR = { fast: 160, base: 240, slow: 320 }

/** 系统开了「减少动态效果」：弹层、切换都不做位移 */
export const reducedMotion = () => {
  try {
    return typeof window !== 'undefined' && !!window.matchMedia?.('(prefers-reduced-motion: reduce)').matches
  } catch (e) {
    return false
  }
}

/**
 * 内容切换的方向动画：value 变了，按它在 order 里的前后，新内容从右边 / 左边轻轻滑进来（同时淡入）。
 * 返回一个 class，挂在要切换的内容外层；动画只改 transform 和 opacity，不引起重排。
 */
export function useSwapClass<T> (value: Ref<T> | (() => T), order: () => readonly T[]) {
  const cls = ref('')
  const get = typeof value === 'function' ? value as () => T : () => (value as Ref<T>).value
  watch(get, (now, before) => {
    const list = order()
    const dir = list.indexOf(now) >= list.indexOf(before) ? 'swap-in--next' : 'swap-in--prev'
    // 先摘掉再加上，连续切换时动画能重新开始
    cls.value = ''
    nextTick(() => { cls.value = 'swap-in ' + dir })
  })
  return cls
}

/**
 * 底部弹层往下拖关闭：手按在顶部（把手、标题栏）往下拖，弹层跟着手走；
 * 松手时拖过 1/4 高度、或者往下甩得够快就关，否则弹回去。
 * 用法：sheet 上 :style 合并 drag.style，把手和标题栏上 v-bind="drag.handle"
 */
export function useSheetDrag (onClose: () => void) {
  const dy = ref(0)
  const dragging = ref(false)
  let startY = 0
  let lastY = 0
  let lastT = 0
  let speed = 0
  let height = 600

  const y = (e: any) => { const t = e.touches?.[0] || e.changedTouches?.[0] || e; return t.clientY ?? t.pageY ?? 0 }

  function start (e: any) {
    dragging.value = true
    startY = lastY = y(e)
    lastT = Date.now()
    speed = 0
    // 弹层高度：拿不到（小程序）就按 600 算
    const el = e.currentTarget?.closest?.('[data-sheet]') || null
    height = el?.getBoundingClientRect?.().height || 600
  }
  function move (e: any) {
    if (!dragging.value) return
    const cur = y(e)
    const now = Date.now()
    if (now > lastT) speed = (cur - lastY) / (now - lastT)       // px / ms，往下为正
    lastY = cur
    lastT = now
    const d = cur - startY
    // 往下跟手；往上拉只给一点阻力感，不让弹层离开底部
    dy.value = d > 0 ? d : d / 6
  }
  function end () {
    if (!dragging.value) return
    dragging.value = false
    const close = dy.value > height / 4 || (dy.value > 24 && speed > 0.5)
    dy.value = 0
    if (close) onClose()
  }

  /** 拖的时候跟手（不要过渡）；松手后交还给 class 上的过渡，弹回去或者收下去 */
  const style = computed(() => (dragging.value
    ? { transform: `translateY(${Math.max(dy.value, -12)}px)`, transition: 'none' }
    : {}))
  const handle = { onTouchstart: start, onTouchmove: move, onTouchend: end, onTouchcancel: end }
  return { style, handle, dragging }
}

/**
 * 键盘高度（H5，docs/15）：键盘弹出时页面本身不缩的环境（iOS 的 Safari / WebView）里，固定在底部的弹层会被键盘盖住。
 * 用 visualViewport 算出被键盘挡住的高度，写到 CSS 变量 --kb；底部弹层（data-sheet）的 bottom 跟着它平滑上移。
 * 键盘弹出时整个页面会缩的环境（安卓 WebView 默认）算出来是 0，什么都不做。
 */
export function watchKeyboard () {
  if (process.env.TARO_ENV !== 'h5' || typeof window === 'undefined') return
  const vv = (window as any).visualViewport
  if (!vv) return
  let last = -1
  const update = () => {
    const kb = Math.max(0, Math.round(window.innerHeight - vv.height - vv.offsetTop))
    if (kb === last) return
    last = kb
    document.documentElement.style.setProperty('--kb', kb + 'px')
  }
  vv.addEventListener('resize', update)
  vv.addEventListener('scroll', update)
  update()
}
