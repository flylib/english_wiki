import Taro from '@tarojs/taro'

/**
 * 开发用：模拟慢网，看骨架屏。localStorage 里设 wiki.devSlow = 毫秒数（例如 1500），
 * 之后每个接口请求都会晚这么久才回来；删掉这一项就恢复。线上构建永远是 0。
 */
export function devSlow (): number {
  if (process.env.NODE_ENV === 'production') return 0
  try { return Number(Taro.getStorageSync('wiki.devSlow')) || 0 } catch (e) { return 0 }
}
