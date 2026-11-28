import Taro from '@tarojs/taro'

/**
 * 接口数据的本机缓存(讲解、知识地图):先显示上次的内容,后台再刷新;没网时还能看。
 * 每类最多留 max 条,超了删最久没用的。小程序本地存储总共 10MB,一篇讲解十几 KB,够用。
 */
const INDEX = 'wiki.cache.index'

interface Entry<T> { at: number; data: T }

function readIndex (): Record<string, number> {
  try { return Taro.getStorageSync(INDEX) || {} } catch (e) { return {} }
}

export function cacheGet<T> (key: string): T | null {
  try {
    const v = Taro.getStorageSync('wiki.cache.' + key) as Entry<T> | ''
    return v ? v.data : null
  } catch (e) {
    return null
  }
}

export function cacheSet<T> (key: string, data: T, max = 40) {
  try {
    const idx = readIndex()
    idx[key] = Date.now()
    Taro.setStorageSync('wiki.cache.' + key, { at: Date.now(), data })
    const group = key.split(':')[0] + ':'
    const same = Object.keys(idx).filter(k => k.startsWith(group)).sort((a, b) => idx[a] - idx[b])
    while (same.length > max) {
      const old = same.shift()!
      delete idx[old]
      Taro.removeStorageSync('wiki.cache.' + old)
    }
    Taro.setStorageSync(INDEX, idx)
  } catch (e) {
    /* 存储满了就不缓存,不影响使用 */
  }
}
