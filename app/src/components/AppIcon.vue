<template>
  <view class="app-icon" :style="style" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import Taro from '@tarojs/taro'

/**
 * 图标统一走内联 SVG 转 data URI 的背景图(做法来自 love/app):
 * 小程序里 <view> 渲染不了内联 svg 标签,但 background-image 的 data URI 是可以的,
 * 这样 H5 和小程序拿到的是同一套图形,颜色在生成时注入。
 * 图形和 Visora 设计稿里用的一致(24×24)。
 */
const props = withDefaults(defineProps<{
  name: string
  size?: number
  color?: string
  weight?: number
}>(), { size: 22, color: '#6B7280', weight: 1.8 })

type Icon = { body: string; mode?: 'fill' }

const ICONS: Record<string, Icon> = {
  home: { body: '<path d="M3 11 L12 3 l9 8 v9 a1 1 0 0 1 -1 1 h-5 v-6 h-6 v6 H4 a1 1 0 0 1 -1 -1z"/>' },
  homeFill: { mode: 'fill', body: '<path d="M3 11 L12 3 l9 8 v9 a1 1 0 0 1 -1 1 h-5 v-6 h-6 v6 H4 a1 1 0 0 1 -1 -1z"/>' },
  book: { body: '<path d="M4 5 a2 2 0 0 1 2 -2 h13 v16 H6 a2 2 0 0 0 -2 2z M4 5 v16 M8 8 h7 M8 12 h7"/>' },
  history: { body: '<path d="M4.5 9 a8 8 0 1 1 -0.5 3 M4 4 v5 h5 M12 8 v4 l3 2"/>' },
  user: { body: '<path d="M12 12 a4 4 0 1 0 0 -8 a4 4 0 0 0 0 8z M4 21 a8 8 0 0 1 16 0"/>' },
  chevLeft: { body: '<path d="M15 6 l-6 6 6 6"/>' },
  chevRight: { body: '<path d="M9 6 l6 6 -6 6"/>' },
  chevDown: { body: '<path d="M6 9 l6 6 6 -6"/>' },
  check: { body: '<path d="M5 12.5 l4.5 4.5 L19 7.5"/>' },
  close: { body: '<path d="M6 6 l12 12 M18 6 L6 18"/>' },
  play: { mode: 'fill', body: '<path d="M8.2 5.6v12.8a.8.8 0 0 0 1.2.7l10.2-6.4a.8.8 0 0 0 0-1.4L9.4 4.9a.8.8 0 0 0-1.2.7z"/>' },
  sparkles: { body: '<path d="M12 3.5l1.9 4.6 4.6 1.9-4.6 1.9L12 16.5l-1.9-4.6L5.5 10l4.6-1.9z"/><path d="M18.5 16.5l.8 2 2 .8-2 .8-.8 2-.8-2-2-.8 2-.8z"/>' },
  bulb: { body: '<path d="M9 18 h6 M10 21 h4 M12 3 a6 6 0 0 0 -4 10.5 c.7 .7 1 1.5 1 2.5 h6 c0 -1 .3 -1.8 1 -2.5 A6 6 0 0 0 12 3z"/>' },
  flame: { mode: 'fill', body: '<path d="M12 2 c1 4 5 5 5 10 a5 5 0 0 1 -10 0 c0 -2 1 -3 2 -4 c0 2 1 3 2 3 c0 -3 -1 -5 1 -9z"/>' },
  target: { body: '<circle cx="12" cy="12" r="8.2"/><circle cx="12" cy="12" r="4.2"/><circle cx="12" cy="12" r=".8"/>' },
  layers: { body: '<path d="M12 3 l9 5 -9 5 -9 -5z M3 13 l9 5 9 -5"/>' },
  refresh: { body: '<path d="M19.5 12 a7.5 7.5 0 1 1 -2.2 -5.3 M19.5 4.5 v4 h-4"/>' },
  info: { body: '<circle cx="12" cy="12" r="8.4"/><path d="M12 11 v5 M12 8 v.1"/>' },
  speaker: { body: '<path d="M4 9.5 h3.5 L12 5.5 v13 L7.5 14.5 H4z M15.5 9 a4 4 0 0 1 0 6 M18 6.5 a7.5 7.5 0 0 1 0 11"/>' },
  trash: { body: '<path d="M5 7 h14 M10 4 h4 M7 7 l1 12.5 a1.5 1.5 0 0 0 1.5 1.5 h5 a1.5 1.5 0 0 0 1.5 -1.5 L17 7"/>' },
  send: { mode: 'fill', body: '<path d="M3.4 20.4 21 12.8a.9.9 0 0 0 0-1.6L3.4 3.6a.9.9 0 0 0-1.2 1.1L4.5 11h8a1 1 0 0 1 0 2h-8l-2.3 6.3a.9.9 0 0 0 1.2 1.1z"/>' },
  logout: { body: '<path d="M14 4 h4 a2 2 0 0 1 2 2 v12 a2 2 0 0 1 -2 2 h-4 M10 16 l-4 -4 4 -4 M6 12 h10"/>' },
  search: { body: '<circle cx="11" cy="11" r="6.5"/><path d="M16 16 l4.5 4.5"/>' },
  share: { body: '<path d="M12 3 v12 M7.5 7.5 L12 3 l4.5 4.5 M5 13 v6 a2 2 0 0 0 2 2 h10 a2 2 0 0 0 2 -2 v-6"/>' },
  bell: { body: '<path d="M6 16 V11 a6 6 0 0 1 12 0 v5 l1.5 2 h-15z M10 20.5 a2 2 0 0 0 4 0"/>' },
  words: { body: '<path d="M4 6 h7 v12 H4z M13 6 h7 v12 h-7z M6.5 10 h2 M15.5 10 h2 M6.5 13 h2 M15.5 13 h2"/>' },
  doc: { body: '<path d="M7 3 h7 l5 5 v12 a1 1 0 0 1 -1 1 H7 a2 2 0 0 1 -2 -2 V5 a2 2 0 0 1 2 -2z M14 3 v5 h5 M9 13 h6 M9 17 h6"/>' }
}

const svg = computed(() => {
  const icon = ICONS[props.name] || ICONS.close
  const head = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="${props.size}" height="${props.size}"`
  return icon.mode === 'fill'
    ? `${head} fill="${props.color}">${icon.body}</svg>`
    : `${head} fill="none" stroke="${props.color}" stroke-width="${props.weight}" stroke-linecap="round" stroke-linejoin="round">${icon.body}</svg>`
})

// 行内样式不走构建期的 px 换算,尺寸要用 pxTransform 自己换,
// 否则图标和旁边用 CSS 写的文字、间距不在同一个比例上
const style = computed(() => {
  const size = Taro.pxTransform(props.size)
  return {
    width: size,
    height: size,
    backgroundImage: `url("data:image/svg+xml,${encodeURIComponent(svg.value)}")`
  }
})
</script>

<style lang="scss">
.app-icon {
  display: block;
  flex: none;
  background-repeat: no-repeat;
  background-position: center;
  background-size: 100% 100%;
}
</style>
