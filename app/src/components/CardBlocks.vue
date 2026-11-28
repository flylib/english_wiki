<template>
  <!--
    讲解卡一屏里的内容块(server/app/wiki/service/card.go),样式照 Visora 设计稿 04/05(teen)、15(kids)、17(pro)。
    颜色全用主题变量,小学 / 初高中 / 大学研究生三套自动切换。
  -->
  <view class="cb">
    <template v-for="(b, bi) in blocks" :key="bi">
      <view v-if="b.type === 'media' && b.media" class="cb-media">
        <video
          v-if="b.media.kind === 'video'"
          class="cb-media__video"
          :src="assetUrl(b.media.url)"
          :style="ratioStyle(b)"
          :show-center-play-btn="true"
          object-fit="contain"
        />
        <image v-else class="cb-media__img" :src="assetUrl(b.media.url)" :style="ratioStyle(b)" :mode="b.media.width ? 'scaleToFill' : 'widthFix'" @tap="preview(b.media.url)" />
        <text v-if="b.caption" class="cb-media__chip">{{ b.caption }}</text>
      </view>

      <view v-else-if="b.type === 'plain'" class="cb-card cb-plain">
        <text class="cb-chip">大白话</text>
        <text class="cb-plain__text">{{ b.text }}</text>
      </view>

      <view v-else-if="b.type === 'sentence'" class="cb-card cb-sent">
        <view class="cb-sent__main">
          <view class="cb-sent__en"><text v-for="(p, pi) in emph(b.en)" :key="pi" :class="{ 'cb-em': p.em }">{{ p.t }}</text></view>
          <text class="cb-sub">{{ b.zh }}</text>
        </view>
        <view v-if="b.audioUrl" class="cb-speaker press" :class="{ 'cb-speaker--on': playing === b.audioUrl }" @tap="playAudio(b.audioUrl)">
          <AppIcon name="speaker" :size="20" :color="c.primary" />
        </view>
      </view>

      <view v-else-if="b.type === 'formula'" class="cb-card cb-formula">
        <template v-for="(p, pi) in b.parts" :key="pi">
          <text v-if="pi" class="cb-formula__plus">+</text>
          <text class="cb-pill" :class="{ 'cb-pill--strong': isEm(p) }">{{ plain(p) }}</text>
        </template>
      </view>

      <view v-else-if="b.type === 'examples'" class="cb-group">
        <text v-if="b.title" class="cb-h">{{ b.title }}</text>
        <view v-for="(it, ii) in b.items" :key="ii" class="cb-card cb-ex">
          <view class="cb-ex__main">
            <view class="cb-ex__en"><text v-for="(p, pi) in emph(it.en)" :key="pi" :class="{ 'cb-em': p.em }">{{ p.t }}</text></view>
            <text class="cb-sub">{{ it.zh }}</text>
          </view>
          <view v-if="it.audioUrl" class="cb-speaker cb-speaker--sm press" :class="{ 'cb-speaker--on': playing === it.audioUrl }" @tap="playAudio(it.audioUrl)">
            <AppIcon name="speaker" :size="16" :color="c.primary" />
          </view>
        </view>
      </view>

      <view v-else-if="b.type === 'mistake'" class="cb-group">
        <text class="cb-h">{{ b.title || '容易错' }}</text>
        <view class="cb-card cb-mis">
          <view class="cb-mis__row cb-mis__row--bad">
            <AppIcon name="close" :size="14" :color="c.danger" :weight="2.4" />
            <text>{{ b.wrong }}</text>
          </view>
          <view class="cb-mis__row cb-mis__row--good">
            <AppIcon name="check" :size="15" :color="c.success" :weight="2.4" />
            <text>{{ b.right }}</text>
          </view>
          <text v-if="b.why" class="cb-mis__why">{{ b.why }}</text>
        </view>
      </view>

      <view v-else-if="b.type === 'compare'" class="cb-card cb-cmp">
        <text v-if="b.title" class="cb-h cb-h--sm">{{ b.title }}</text>
        <view v-for="(it, ii) in b.items" :key="ii" class="cb-cmp__row" :class="{ 'cb-cmp__row--first': ii === 0 }">
          <text class="cb-cmp__en">{{ it.en }}</text>
          <AppIcon name="chevRight" :size="14" :color="c.primary" :weight="2.2" />
          <text class="cb-cmp__zh">{{ it.zh }}</text>
        </view>
      </view>

      <view v-else-if="b.type === 'chips'" class="cb-card">
        <text v-if="b.title" class="cb-h cb-h--sm">{{ b.title }}</text>
        <view class="cb-chips">
          <text v-for="(it, ii) in b.items" :key="ii" class="cb-chip cb-chip--lg">{{ it.en }}</text>
        </view>
      </view>

      <view v-else-if="b.type === 'hint'" class="cb-hint">
        <AppIcon name="bulb" :size="18" :color="c.primaryDeep" />
        <text>{{ b.text }}</text>
      </view>

      <text v-else-if="b.type === 'text'" class="cb-text">{{ b.text }}</text>
    </template>
  </view>
</template>

<script setup lang="ts">
import Taro from '@tarojs/taro'
import AppIcon from './AppIcon.vue'
import type { CardBlock } from '../api/app'
import { assetUrl } from '../api/request'
import { c } from '../theme'
import { playAudio, playing } from '../utils/audio'

defineProps<{ blocks: CardBlock[] }>()

/** "I **have eaten** the honey." → 普通 / 重点 交替的几段 */
const emph = (s?: string) => (s || '').split(/(\*\*[^*]+\*\*)/).filter(Boolean)
  .map(t => (t.startsWith('**') && t.endsWith('**') ? { t: t.slice(2, -2), em: true } : { t, em: false }))
const isEm = (s: string) => /\*\*/.test(s)
const plain = (s: string) => s.replace(/\*\*/g, '')

/**
 * 图、动图、视频都按素材比例定高(卡片宽 = 屏宽 - 两边 20)。
 * H5 的 image 组件在图片加载完之前不认 widthFix,会先撑成默认高度,所以知道尺寸时直接算好;
 * 不知道尺寸的图片退回 widthFix,视频按 16:10。
 */
const ratioStyle = (b: CardBlock) => {
  const m = b.media
  if (!m?.width || !m?.height) return m?.kind === 'video' ? { height: 'calc((100vw - 40px) * 0.625)' } : {}
  return { width: '100%', height: `calc((100vw - 40px) * ${(m.height / m.width).toFixed(4)})` }
}

const preview = (url: string) => {
  const u = assetUrl(url)
  Taro.previewImage({ urls: [u], current: u }).catch(() => {})
}
</script>

<style lang="scss">
.cb {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
.cb-card {
  background: $card;
  border-radius: $r-card;
  box-shadow: $shadow-card;
  padding: 16px;
}
.cb-group { display: flex; flex-direction: column; gap: 10px; }
.cb-h { font-size: 18px; font-weight: 700; color: $text; padding: 0 2px; }
.cb-h--sm { display: block; font-size: 15px; font-weight: 600; padding: 0 0 10px; }
.cb-sub { display: block; font-size: 13px; color: $sub; line-height: 1.5; margin-top: 4px; }
.cb-em { color: $primary; }

.cb-chip {
  display: inline-flex;
  align-items: center;
  align-self: flex-start;
  height: 22px;
  padding: 0 10px;
  border-radius: 11px;
  background: $tint;
  color: $accent-text;
  font-size: 11px;
  font-weight: 600;
  &--lg { height: 28px; padding: 0 12px; border-radius: 14px; font-size: 13px; }
}

.cb-media {
  position: relative;
  border-radius: 20px;
  overflow: hidden;
  background: $tint;
  box-shadow: $shadow-card;
  &__img { display: block; width: 100%; }
  &__video { display: block; width: 100%; }
  &__chip {
    position: absolute;
    left: 12px;
    top: 12px;
    height: 22px;
    line-height: 22px;
    padding: 0 10px;
    border-radius: 11px;
    background: rgba(255, 255, 255, .24);
    color: #fff;
    font-size: 11px;
    font-weight: 600;
  }
}

.cb-plain {
  display: flex;
  flex-direction: column;
  gap: 10px;
  &__text { font-size: 17px; font-weight: 600; line-height: 1.6; color: $text; white-space: pre-line; }
}

.cb-sent {
  display: flex;
  align-items: center;
  gap: 12px;
  &__main { flex: 1; min-width: 0; }
  &__en { font-size: 22px; font-weight: 700; line-height: 1.35; color: $text; }
}

.cb-speaker {
  flex: none;
  width: 40px;
  height: 40px;
  border-radius: 20px;
  background: $tint;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: box-shadow $dur-base $ease;
  &--sm { width: 32px; height: 32px; border-radius: 16px; }
  &--on { box-shadow: 0 0 0 3px $tint-line; }
}

.cb-formula {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 14px 12px;
  &__plus { color: $muted; font-size: 16px; font-weight: 600; }
}
.cb-pill {
  height: 30px;
  line-height: 30px;
  padding: 0 14px;
  border-radius: 15px;
  background: $tint;
  color: $accent-text;
  font-size: 13px;
  font-weight: 600;
  &--strong { background: $primary; color: #fff; }
}

.cb-ex {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 14px 12px 16px;
  &__main { flex: 1; min-width: 0; }
  &__en { font-size: 15px; font-weight: 600; color: $text; line-height: 1.4; }
}

.cb-mis {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  &__row {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 10px 12px;
    border-radius: 12px;
    font-size: 14px;
    font-weight: 600;
    color: $text;
    &--bad { background: #FEF2F2; }
    &--good { background: $success-bg; }
  }
  &__why { font-size: 13px; color: $text-2; line-height: 1.6; padding: 4px 4px 2px; white-space: pre-line; }
}

.cb-cmp__row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 10px;
  &--first { background: $tint; }
}
.cb-cmp__en { font-size: 14px; font-weight: 600; color: $text; flex: none; max-width: 60%; }
.cb-cmp__zh { font-size: 13px; color: $text-2; flex: 1; }

.cb-chips { display: flex; flex-wrap: wrap; gap: 8px; }

.cb-hint {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  border-radius: 16px;
  background: $tint;
  font-size: 15px;
  font-weight: 600;
  color: $text;
  line-height: 1.5;
  white-space: pre-line;
}

.cb-text { font-size: 15px; color: $text; line-height: 1.75; white-space: pre-line; }
</style>
