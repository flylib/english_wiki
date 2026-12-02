import { createApp } from 'vue'
import Taro from '@tarojs/taro'
import { store } from './store'
import { watchKeyboard } from './utils/motion'
import './app.scss'

const App = createApp({
  onLaunch () {
    // 自定义导航栏:量一次状态栏高度,页面顶部自己让位;底部安全区给悬浮底栏和底部按钮让位
    try {
      const info: any = (Taro as any).getWindowInfo ? (Taro as any).getWindowInfo() : Taro.getSystemInfoSync()
      store.statusBarHeight = info.statusBarHeight || 0
      store.safeBottom = Math.max(0, (info.screenHeight || 0) - ((info.safeArea && info.safeArea.bottom) || info.screenHeight || 0))
      // 小程序右上角有系统胶囊按钮,顶栏右侧的东西要让开它
      if (process.env.TARO_ENV === 'weapp') {
        const m = Taro.getMenuButtonBoundingClientRect()
        store.capsuleRight = Math.max(0, (info.windowWidth || 0) - m.left + 8)
      }
    } catch (e) {
      store.statusBarHeight = 0
      store.safeBottom = 0
    }
    // H5 拿不到状态栏高度,用 CSS 的安全区量真实的上下留白(安卓 App 里 Capacitor 还会注入 --safe-area-inset-*)
    if (process.env.TARO_ENV === 'h5') {
      measureSafeArea()
      window.addEventListener('resize', measureSafeArea)
      watchKeyboard()
    }
  }
})

const TOP_TIGHTEN = 8

function measureSafeArea () {
  const probe = document.createElement('div')
  probe.style.cssText = 'position:fixed;left:0;top:0;width:0;visibility:hidden;' +
    'padding-top:max(env(safe-area-inset-top,0px),var(--safe-area-inset-top,0px));' +
    'padding-bottom:max(env(safe-area-inset-bottom,0px),var(--safe-area-inset-bottom,0px))'
  document.body.appendChild(probe)
  const cs = getComputedStyle(probe)
  const top = Math.round(parseFloat(cs.paddingTop) || 0)
  store.statusBarHeight = top > 0 ? Math.max(0, top - TOP_TIGHTEN) : 0
  store.safeBottom = Math.round(parseFloat(cs.paddingBottom) || 0)
  probe.remove()
}

export default App
