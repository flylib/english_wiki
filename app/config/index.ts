import path from 'path'
import { defineConfig } from '@tarojs/cli'
import devConfig from './dev'
import prodConfig from './prod'

// 骨架来自 /Users/dev/go/love/app(相亲 App),构建配置原样沿用,只改了项目名、端口和接口代理。
export default defineConfig<'webpack5'>(async (merge) => {
  const baseConfig: any = {
    projectName: 'english-wiki-app',
    date: '2026-11-24',
    // 设计稿按 375pt 宽度标注(Visora「英语百科 App 高保真设计」),源码里直接写 px
    designWidth: 375,
    deviceRatio: { 640: 2.34 / 2, 750: 1, 828: 1.81 / 2, 375: 2 / 1 },
    sourceRoot: 'src',
    // 安卓 App(Capacitor)把 H5 打进 APK,输出到 native/www(见 capacitor.config.ts、scripts/android.sh)
    outputRoot: process.env.WIKI_NATIVE ? 'native/www' : 'dist',
    plugins: [],
    defineConstants: {
      // 小程序请求后端的地址(H5 走下面 devServer 的代理,用相对路径)。
      // 真机调试时改成电脑的局域网地址:WIKI_API_BASE=http://192.168.x.x:739 npm run dev:weapp
      API_BASE: JSON.stringify(process.env.WIKI_API_BASE || 'http://127.0.0.1:739'),
      // 学习提醒用的小程序订阅消息模板 id(在小程序后台申请);没配时提醒只记下设置,不能真的推送
      // 安卓 App 里的 H5:页面在 APK 里,没有 dev server 代理,接口要带上 API_BASE
      NATIVE_APP: JSON.stringify(!!process.env.WIKI_NATIVE),
      SUBSCRIBE_TMPL: JSON.stringify(process.env.WIKI_SUBSCRIBE_TMPL || '')
    },
    copy: { patterns: [], options: {} },
    framework: 'vue3',
    compiler: 'webpack5',
    cache: { enable: false },
    sass: {
      resource: [path.resolve(__dirname, '..', 'src/styles/tokens.scss')]
    },
    mini: {
      postcss: {
        pxtransform: { enable: true, config: {} },
        url: { enable: true, config: { limit: 10240 } },
        cssModules: { enable: false }
      }
    },
    h5: {
      publicPath: '/',
      staticDirectory: 'static',
      devServer: {
        // 后端 739、Web 1798,App 的 H5 用 1799(见根目录 Makefile)
        port: Number(process.env.WIKI_APP_PORT || 1799),
        host: '0.0.0.0',
        // 接口和图片都转给后端,浏览器里没有跨域问题
        proxy: {
          '/api/v1': { target: process.env.WIKI_API_TARGET || 'http://localhost:739', changeOrigin: true }
        }
      },
      output: { filename: 'js/[name].[hash:8].js', chunkFilename: 'js/[name].[chunkhash:8].js' },
      miniCssExtractPluginOption: {
        ignoreOrder: true,
        filename: 'css/[name].[hash].css',
        chunkFilename: 'css/[name].[chunkhash].css'
      },
      postcss: {
        autoprefixer: { enable: true, config: {} },
        cssModules: { enable: false }
      }
    }
  }

  if (process.env.NODE_ENV === 'development') {
    return merge({}, baseConfig, devConfig)
  }
  return merge({}, baseConfig, prodConfig)
})
