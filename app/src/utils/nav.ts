import Taro from '@tarojs/taro'
import { DUR, reducedMotion } from './motion'

const silence = (p: any) => {
  if (p && typeof p.catch === 'function') p.catch(() => {})
  return p
}

export const go = (url: string) => silence(Taro.navigateTo({ url }))
export const replace = (url: string) => silence(Taro.redirectTo({ url }))

/** 没有「上一页」可回的根页面:首页、欢迎页(它们都是 reLaunch 进来的) */
const ROOTS = ['pages/index/index', 'pages/welcome/index']
const routeOf = (page: any) => String(page?.route || page?.path || '').replace(/^\//, '').replace(/\?.*/, '')
export const isRootPage = () => {
  const pages = Taro.getCurrentPages()
  return ROOTS.includes(routeOf(pages[pages.length - 1]))
}

/**
 * 返回上一页。页面栈里只剩当前这一页时（刷新、分享链接、App 里 WebView 重载后直接打开的页面），
 * Taro 的 H5 路由会把 navigateBack 变成 history.go(0)，也就是把当前页重新加载一遍、不报错，
 * 看上去就是「返回没反应」——所以这种情况自己判断，回首页。
 */
export const back = (delta = 1) => {
  if (Taro.getCurrentPages().length <= delta) {
    if (!isRootPage()) silence(Taro.reLaunch({ url: '/pages/index/index' }))
    return
  }
  playPageOut(delta, () => {
    const p: any = Taro.navigateBack({ delta })
    if (p && typeof p.catch === 'function') {
      p.catch(() => silence(Taro.reLaunch({ url: '/pages/index/index' })))
    }
  })
}

/**
 * 页面退场（docs/15）：H5 的路由返回时直接把当前页拿掉，没有动画。这里先把要回到的那一页露出来垫在下面，
 * 当前页往右滑出、淡出，播完再真正返回。小程序、App 里的系统返回自带动画，不走这里；
 * 安卓返回键、浏览器后退走的是路由本身，也不经过这里（直接切）。
 */
let leaving = false
function playPageOut (delta: number, done: () => void) {
  if (process.env.TARO_ENV !== 'h5' || typeof document === 'undefined' || reducedMotion()) return done()
  if (leaving) return               // 退场动画播放中又点了一次返回：忽略，不叠加
  const pages = document.querySelectorAll('.taro_page')
  const cur = pages[pages.length - 1] as HTMLElement | undefined
  const under = pages[pages.length - 1 - delta] as HTMLElement | undefined
  if (!cur || !under) return done()
  leaving = true
  under.classList.add('page-under')
  cur.classList.add('page-out')
  setTimeout(() => {
    done()
    // 返回之后 Taro 会把下面那页正常显示出来，这里的临时样式撤掉
    setTimeout(() => { under.classList.remove('page-under'); leaving = false }, 50)
  }, DUR.base)
}

export const toast = (title: string, icon: 'none' | 'success' = 'none') =>
  silence(Taro.showToast({ title, icon, duration: 1600 }))

/** 轻震动让按压有实感；H5 和不支持的机型上静默忽略 */
export const tap = () => {
  try {
    silence(Taro.vibrateShort({ type: 'light' } as any))
  } catch (e) {
    /* 忽略 */
  }
}
