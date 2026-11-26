<template>
  <!-- 后端拆好的内容块(server/app/wiki/service/blocks.go),三端都用原生组件画,不用富文本 -->
  <view class="blocks" :class="{ 'blocks--nested': nested }">
    <template v-for="(b, bi) in blocks" :key="bi">
      <view v-if="b.type === 'paragraph'" class="b-p"><Spans :spans="b.spans || []" /></view>

      <text v-else-if="b.type === 'heading'" class="b-h">{{ b.text }}</text>

      <view v-else-if="b.type === 'list'" class="b-list">
        <view v-for="(it, ii) in b.items" :key="ii" class="b-li">
          <text class="b-li__mark" :class="{ 'b-li__mark--num': b.ordered }">{{ b.ordered ? ((b.start || 1) + ii) + '.' : '•' }}</text>
          <view class="b-li__body">
            <Spans :spans="it.spans" />
            <Blocks v-if="it.blocks && it.blocks.length" :blocks="it.blocks" :nested="true" />
          </view>
        </view>
      </view>

      <!-- 表格:列多的时候横向滑动;每列按最长那格估宽度,窄表格自动撑满 -->
      <scroll-view v-else-if="b.type === 'table'" class="b-table" :scroll-x="true">
        <view class="b-table__inner">
          <view class="b-tr b-tr--head">
            <view v-for="(cell, ci) in b.head" :key="ci" class="b-td" :style="colStyle(b, ci)"><Spans :spans="cell" /></view>
          </view>
          <view v-for="(row, ri) in b.rows" :key="ri" class="b-tr">
            <view v-for="(cell, ci) in row" :key="ci" class="b-td" :style="colStyle(b, ci)"><Spans :spans="cell" /></view>
          </view>
        </view>
      </scroll-view>

      <!--
        正文里的图解是按网页宽度(860 左右)画的,缩到手机宽度字太小。过渡做法:宽图按 3/4 显示、可以左右滑,
        点一下全屏放大。阶段 2 讲解卡里的图按手机尺寸重画,就不需要这样了。
      -->
      <view v-else-if="b.type === 'image'" class="b-img">
        <scroll-view class="b-img__scroll" :scroll-x="isWide(b)">
          <image class="b-img__pic" :src="assetUrl(b.url || '')" :style="imgStyle(b)" mode="widthFix" @tap="preview(b)" />
        </scroll-view>
        <text v-if="isWide(b)" class="b-img__hint">图比较宽,左右滑动看全图 · 点一下放大</text>
      </view>

      <view v-else-if="b.type === 'quote'" class="b-quote"><Blocks :blocks="b.blocks || []" :nested="true" /></view>

      <text v-else-if="b.type === 'code'" class="b-code">{{ b.text }}</text>

      <view v-else-if="b.type === 'divider'" class="b-hr" />
    </template>
  </view>
</template>

<script setup lang="ts">
import Taro from '@tarojs/taro'
import Spans from './Spans.vue'
import type { Block, Span } from '../api/app'
import { assetUrl } from '../api/request'

defineOptions({ name: 'Blocks' })
defineProps<{ blocks: Block[]; nested?: boolean }>()

const textOf = (spans: Span[]) => spans.map(s => s.text).join('')

/** 估一格字的宽度:中文按一个字 14px,其余按 7.5px,再加内边距 */
function textWidth (s: string) {
  let w = 0
  for (const ch of s) w += ch.charCodeAt(0) > 0x2e80 ? 14 : 7.5
  return w + 24
}

const widthCache = new WeakMap<Block, number[]>()
function colWidths (b: Block) {
  let ws = widthCache.get(b)
  if (ws) return ws
  const rows = [b.head || [], ...(b.rows || [])]
  const n = (b.head || []).length
  ws = []
  for (let ci = 0; ci < n; ci++) {
    let longest = 0
    for (const r of rows) {
      // 一格里有换行时按最长那一行算
      const lines = textOf(r[ci] || []).split('\n')
      for (const l of lines) longest = Math.max(longest, textWidth(l))
    }
    ws.push(Math.max(72, Math.min(200, Math.round(longest))))
  }
  // 超出卡片宽度时先按比例压窄(格子里的字会换行),每列最窄 64;还放不下才左右滑
  const total = ws.reduce((a, w) => a + w, 0)
  const avail = contentWidth()
  if (total > avail) {
    const k = avail / total
    ws = ws.map(w => Math.max(64, Math.floor(w * k)))
  }
  widthCache.set(b, ws)
  return ws
}

/** 正文卡片里能放内容的宽度:屏宽减去页面左右 20、卡片左右 16 的内边距,再减表格边框 */
let cw = 0
function contentWidth () {
  if (!cw) {
    let win = 375
    try { win = (Taro as any).getWindowInfo ? (Taro as any).getWindowInfo().windowWidth : Taro.getSystemInfoSync().windowWidth } catch (e) { /* 用 375 */ }
    cw = Math.max(240, Math.min(win, 480) - 74)
  }
  return cw
}

const WIDE = 480
const WIDE_SCALE = 0.75
const isWide = (b: Block) => (b.width || 0) > WIDE
function imgStyle (b: Block) {
  if (!isWide(b) || !b.height) return { width: '100%', height: 'auto' }
  return {
    width: Taro.pxTransform(Math.round((b.width || 0) * WIDE_SCALE)),
    height: Taro.pxTransform(Math.round(b.height * WIDE_SCALE))
  }
}
function preview (b: Block) {
  const url = assetUrl(b.url || '')
  Taro.previewImage({ urls: [url], current: url }).catch(() => {})
}

const colStyle = (b: Block, ci: number) => {
  const w = colWidths(b)[ci] || 96
  return { flex: `1 0 ${Taro.pxTransform(w)}`, width: Taro.pxTransform(w) }
}
</script>

<style lang="scss">
.blocks {
  display: flex;
  flex-direction: column;
  gap: 12px;

  &--nested { gap: 6px; margin-top: 6px; }
}

.b-p {
  font-size: 15px;
  line-height: 1.75;
  color: $text-2;
}

.b-h {
  font-size: 15px;
  font-weight: 700;
  color: $text;
  margin-top: 4px;
}

.b-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.b-li {
  display: flex;
  gap: 8px;
  font-size: 15px;
  line-height: 1.7;
  color: $text-2;

  &__mark {
    flex: none;
    width: 14px;
    color: $accent-text;
    font-weight: 700;

    &--num { width: 20px; font-size: 14px; }
  }
  &__body {
    flex: 1;
    min-width: 0;
  }
}

.b-table {
  width: 100%;
  border-radius: 12px;
  border: 1px solid $border;
  background: #fff;

  &__inner {
    display: inline-flex;
    flex-direction: column;
    min-width: 100%;
  }
}
.b-tr {
  display: flex;
  border-top: 1px solid $line;

  &--head {
    border-top: 0;
    background: $tint;

    .b-td {
      font-weight: 600;
      color: $text;
    }
  }
}
.b-td {
  padding: 9px 12px;
  font-size: 13.5px;
  line-height: 1.55;
  color: $text-2;

  & + & { border-left: 1px solid $line; }
}

.b-img {
  border-radius: 14px;
  background: #fff;
  border: 1px solid $border;
  padding: 10px;
  overflow: hidden;

  &__scroll { width: 100%; }
  &__pic {
    display: block;
    // H5 的图片组件默认 320×240,宽高都由行内样式或 widthFix 决定
    height: auto;
    max-width: none;
  }
  &__hint {
    display: block;
    margin-top: 8px;
    font-size: 11.5px;
    color: $muted;
    text-align: center;
  }
}

.b-quote {
  border-left: 3px solid $primary-soft;
  background: $tint-weak;
  border-radius: 0 10px 10px 0;
  padding: 8px 12px;
}

.b-code {
  display: block;
  white-space: pre-wrap;
  font-family: Menlo, Consolas, monospace;
  font-size: 13px;
  line-height: 1.6;
  background: $chip;
  border-radius: 10px;
  padding: 10px 12px;
  color: $text;
}

.b-hr {
  height: 1px;
  background: $line;
  margin: 4px 0;
}
</style>
