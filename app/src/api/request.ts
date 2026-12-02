import Taro from '@tarojs/taro'
import { devSlow } from '../utils/devSlow'

/**
 * 请求后端的入口。
 *
 * - H5:用相对路径,dev server 把 /api/v1 代理到后端(config/index.ts),没有跨域。
 * - 小程序、安卓 App(页面打在 APK 里,NATIVE_APP):直接请求 API_BASE,后端开了 CORS。
 * - 返回格式是 go-admin 的约定:HTTP 永远 200,看返回体 {code, data, msg},code 不是 200 就是出错,
 *   msg 是能直接给用户看的中文。(love 的后端按 HTTP 状态码报错,这里和它不一样。)
 * - 学员接口(auth: true)带上登录令牌;返回 401 说明令牌过期或无效,交给 store 退出登录、回登录页。
 */
export class ApiError extends Error {
  constructor (public code: number, public msg: string) {
    super(msg)
  }
}

const base = process.env.TARO_ENV === 'h5' && !NATIVE_APP ? '' : API_BASE

/** 后端给的相对地址(图片)补成能直接加载的地址:H5 走代理不用改,小程序要带上后端域名 */
export const assetUrl = (path: string) => (/^https?:\/\//.test(path) ? path : base + path)

/** store 启动时注册:怎么拿令牌、令牌失效了怎么办(避免 request 和 store 互相引用) */
let getToken: () => string = () => ''
let onExpired: (msg: string) => void = () => {}
export function setAuth (token: () => string, expired: (msg: string) => void) {
  getToken = token
  onExpired = expired
}

type Method = 'GET' | 'POST' | 'PUT' | 'DELETE'
interface Opts {
  params?: Record<string, string | number | undefined>
  data?: unknown
  auth?: boolean
}

export async function request<T> (method: Method, path: string, opts: Opts = {}): Promise<T> {
  const query = Object.entries(opts.params || {})
    .filter(([, v]) => v !== undefined && v !== '')
    .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`)
    .join('&')
  const url = base + path + (query ? '?' + query : '')

  const header: Record<string, string> = {}
  if (opts.auth) {
    const t = getToken()
    if (!t) throw new ApiError(401, '请先登录')
    header.Authorization = 'Bearer ' + t
  }
  if (opts.data !== undefined) header['Content-Type'] = 'application/json'

  const slow = devSlow()
  if (slow) await new Promise(r => setTimeout(r, slow))

  let res: Taro.request.SuccessCallbackResult<any>
  try {
    res = await Taro.request({ url, method, header, data: opts.data as any, timeout: 10000 })
  } catch (e) {
    throw new ApiError(0, '网络不太好,稍后再试')
  }
  const body = typeof res.data === 'string' ? safeJSON(res.data) : res.data
  if (res.statusCode >= 200 && res.statusCode < 300 && body && body.code === 200) return body.data as T
  const code = Number(body?.code || res.statusCode)
  const msg = body?.msg || '服务开小差了,稍后再试'
  if (opts.auth && code === 401) onExpired(msg)
  throw new ApiError(code, msg)
}

export const get = <T>(path: string, params?: Opts['params']) => request<T>('GET', path, { params })

function safeJSON (s: string) {
  try { return JSON.parse(s) } catch (e) { return null }
}

export function errorText (e: unknown) {
  if (e instanceof ApiError) return e.msg
  return '出了点问题,稍后再试'
}
