<template>
  <!--
    分享学习成就:用 Canvas 2D 画一张海报(学段、连续天数、已学知识点、已掌握、背过的单词),
    H5 直接下载图片;小程序存到相册,也可以点"转发给好友"(useShareAppMessage)。
  -->
  <view class="share" :class="themeClass">
    <NavBar title="分享学习成就" />
    <scroll-view class="share__scroll" :scroll-y="true">
      <view class="share__body">
        <image v-if="img" class="share__img" :src="img" mode="aspectFit" />
        <view v-else class="share__ph"><text>海报生成中…</text></view>
        <text class="share__tip">{{ isWeapp ? '保存到相册,发朋友圈或者发给同学' : '长按或者点下面的按钮保存图片' }}</text>
      </view>
    </scroll-view>
    <view class="share__foot" :style="{ paddingBottom: (store.safeBottom || 12) + 'px' }">
      <button v-if="isWeapp" class="share__ghost" open-type="share">转发给好友</button>
      <view class="share__save cta press" :class="{ 'share__save--off': !img }" @tap="save">保存图片</view>
    </view>
    <!-- 小程序的 Canvas 2D 要一个真实节点,放到屏幕外 -->
    <canvas v-if="isWeapp" id="poster" type="2d" class="share__canvas" />
  </view>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Taro, { useShareAppMessage, useShareTimeline } from '@tarojs/taro'
import NavBar from '../../components/NavBar.vue'
import { store, streak, learnedCount, knowledgeItems, masteredCount, loadMap } from '../../store'
import { PALETTES, usePageTheme } from '../../theme'
import { toast } from '../../utils/nav'

const isWeapp = process.env.TARO_ENV === 'weapp'
const img = ref('')
const W = 600
const H = 820
const DPR = 2

const title = () => `我在英语百科连续学了 ${streak.value} 天,一起来吗?`
useShareAppMessage(() => ({ title: title(), path: '/pages/index/index' }))
useShareTimeline(() => ({ title: title() }))

async function canvasNode (): Promise<any> {
  if (!isWeapp) {
    const cv = document.createElement('canvas')
    cv.width = W * DPR
    cv.height = H * DPR
    return cv
  }
  const res: any = await new Promise(resolve => Taro.createSelectorQuery().select('#poster').fields({ node: true, size: true }).exec(resolve))
  const cv = res && res[0] && res[0].node
  if (!cv) throw new Error('canvas')
  cv.width = W * DPR
  cv.height = H * DPR
  return cv
}

function roundRect (ctx: any, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

async function draw () {
  await loadMap()
  const pal = PALETTES[store.stage?.theme || 'teen']
  const cv = await canvasNode()
  const ctx = cv.getContext('2d')
  ctx.scale(DPR, DPR)
  const font = (size: number, weight = 600) => `${weight} ${size}px "PingFang SC", "Helvetica Neue", sans-serif`

  // 背景
  const g = ctx.createLinearGradient(0, 0, W, H)
  g.addColorStop(0, pal.primaryDeep)
  g.addColorStop(1, pal.primarySoft)
  ctx.fillStyle = g
  ctx.fillRect(0, 0, W, H)
  ctx.fillStyle = 'rgba(255,255,255,.10)'
  ctx.beginPath(); ctx.arc(W - 40, 60, 160, 0, Math.PI * 2); ctx.fill()
  ctx.beginPath(); ctx.arc(60, H - 40, 120, 0, Math.PI * 2); ctx.fill()

  // 头部
  ctx.fillStyle = '#fff'
  ctx.font = font(26, 700)
  ctx.fillText('英语百科 · 学习成就', 48, 86)
  ctx.font = font(20, 500)
  ctx.fillStyle = 'rgba(255,255,255,.88)'
  const who = store.member?.nickname || '同学'
  ctx.fillText(`${who} · ${store.stage?.name || ''}`, 48, 124)

  // 连续天数
  ctx.fillStyle = '#fff'
  ctx.font = font(120, 800)
  const days = String(streak.value)
  ctx.fillText(days, 48, 280)
  const dw = ctx.measureText(days).width
  ctx.font = font(28, 600)
  ctx.fillText('天', 48 + dw + 10, 280)
  ctx.font = font(22, 500)
  ctx.fillStyle = 'rgba(255,255,255,.9)'
  ctx.fillText('连续学习', 52, 320)

  // 三个数字卡片
  const total = knowledgeItems.value.length
  const words = Object.keys(store.words).length
  const stats = [
    { n: `${learnedCount.value}`, sub: total ? `/ ${total}` : '', label: '已学知识点' },
    { n: `${masteredCount.value}`, sub: '', label: '已掌握' },
    { n: `${words}`, sub: '', label: '背过的单词' }
  ]
  const cw = (W - 48 * 2 - 16 * 2) / 3
  stats.forEach((s, i) => {
    const x = 48 + i * (cw + 16)
    ctx.fillStyle = 'rgba(255,255,255,.95)'
    roundRect(ctx, x, 370, cw, 140, 22)
    ctx.fill()
    ctx.fillStyle = pal.primaryDeep
    ctx.font = font(44, 800)
    ctx.fillText(s.n, x + 20, 440)
    if (s.sub) {
      const w = ctx.measureText(s.n).width
      ctx.font = font(18, 600)
      ctx.fillText(s.sub, x + 24 + w, 440)
    }
    ctx.fillStyle = '#6B7280'
    ctx.font = font(18, 500)
    ctx.fillText(s.label, x + 20, 482)
  })

  // 学段进度条
  const pct = total ? learnedCount.value / total : 0
  ctx.fillStyle = 'rgba(255,255,255,.35)'
  roundRect(ctx, 48, 560, W - 96, 16, 8); ctx.fill()
  ctx.fillStyle = '#fff'
  roundRect(ctx, 48, 560, Math.max(16, (W - 96) * pct), 16, 8); ctx.fill()
  ctx.font = font(20, 500)
  ctx.fillText(`${store.stage?.name || ''}的知识点学了 ${Math.round(pct * 100)}%`, 48, 614)

  // 底部
  ctx.fillStyle = 'rgba(255,255,255,.95)'
  roundRect(ctx, 48, 680, W - 96, 92, 22); ctx.fill()
  ctx.fillStyle = '#1F2937'
  ctx.font = font(24, 700)
  ctx.fillText('每天 10 分钟,把英语学明白', 76, 722)
  ctx.fillStyle = '#6B7280'
  ctx.font = font(18, 500)
  ctx.fillText('大白话讲语法 · 动图 · 练习 · 间隔复习', 76, 752)

  if (!isWeapp) {
    img.value = cv.toDataURL('image/png')
    return
  }
  const r: any = await Taro.canvasToTempFilePath({ canvas: cv, x: 0, y: 0, width: W * DPR, height: H * DPR, destWidth: W * DPR, destHeight: H * DPR } as any)
  img.value = r.tempFilePath
}

onMounted(() => {
  // 等页面里的 canvas 节点挂上
  setTimeout(() => draw().catch(() => toast('海报没画出来,稍后再试')), 50)
})

async function save () {
  if (!img.value) return
  if (!isWeapp) {
    const a = document.createElement('a')
    a.href = img.value
    a.download = '英语百科-学习成就.png'
    a.click()
    return
  }
  try {
    await Taro.saveImageToPhotosAlbum({ filePath: img.value })
    toast('已保存到相册', 'success')
  } catch (e) {
    toast('没保存上,检查一下相册权限')
  }
}

const { themeClass } = usePageTheme()
</script>

<style lang="scss">
.share {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__scroll { flex: 1; height: 0; }
  &__body { padding: 8px 32px 24px; display: flex; flex-direction: column; align-items: center; gap: 12px; }
  // 海报 600×820;H5 的 image 组件对 data URL 算不出 widthFix 的高度,按比例写死
  &__img { width: 340px; height: 465px; border-radius: 20px; box-shadow: $shadow-card; }
  &__ph { width: 340px; height: 465px; border-radius: 20px; background: $tint; display: flex; align-items: center; justify-content: center; color: $sub; font-size: 14px; }
  &__tip { font-size: 12.5px; color: $muted; }
  &__foot { flex: none; padding: 12px 20px 0; background: #fff; display: flex; gap: 12px; }
  &__ghost {
    flex: 1;
    height: 50px;
    line-height: 50px;
    border-radius: 25px;
    background: $tint;
    color: $tint-deep;
    font-size: 16px;
    font-weight: 600;
    &::after { border: none; }
  }
  &__save { flex: 1; height: 50px; border-radius: 25px; }
  &__save--off { opacity: .5; }
  &__canvas { position: fixed; left: -9999px; top: 0; width: 600px; height: 820px; }
}
</style>
