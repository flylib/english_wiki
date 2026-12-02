import type { CapacitorConfig } from '@capacitor/cli'

/**
 * 安卓 App(Capacitor 外壳)。和 love 不一样,这里把 H5 打进 APK(native/www),不连开发服务器:
 * 讲解和知识地图有本机缓存,没网也能看学过的内容。接口走构建时写死的 API_BASE(WIKI_API_BASE),
 * 后端开了 CORS(server/common/middleware/header.go)。打包见 scripts/android.sh。
 */
const config: CapacitorConfig = {
  appId: 'com.flylib.englishwiki',
  appName: '英语百科',
  webDir: 'native/www',
  server: {
    // 开发期后端是 http:页面也用 http 协议加载,才不会被当成混合内容拦掉
    androidScheme: 'http',
    cleartext: true
  },
  android: {
    allowMixedContent: true
  }
}

export default config
