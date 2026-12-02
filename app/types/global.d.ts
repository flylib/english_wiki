declare module '*.png' {
  const src: string
  export default src
}

/** config/index.ts 的 defineConstants */
declare const API_BASE: string
declare const SUBSCRIBE_TMPL: string
declare const NATIVE_APP: boolean
