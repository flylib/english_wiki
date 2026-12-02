<template>
  <view class="shell" :class="themeClass">
    <view v-if="ready" class="shell__body">
      <view class="pane" :class="paneClass(0)"><HomeTab /></view>
      <view class="pane" :class="paneClass(1)"><MapTab /></view>
      <view class="pane" :class="paneClass(2)"><ReviewTab /></view>
      <view class="pane" :class="paneClass(3)"><MineTab /></view>
    </view>
    <TabBar v-if="ready" @change="switchTab" @ai="openAI()" />
    <Consent />
  </view>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Taro, { useDidShow, useShareAppMessage, useShareTimeline } from '@tarojs/taro'
import TabBar from '../../components/TabBar.vue'
import HomeTab from './tabs/HomeTab.vue'
import MapTab from './tabs/MapTab.vue'
import ReviewTab from './tabs/ReviewTab.vue'
import MineTab from './tabs/MineTab.vue'
import Consent from '../../components/Consent.vue'
import { store, loadMap, syncAccount } from '../../store'
import { usePageTheme } from '../../theme'
import { tap } from '../../utils/nav'
import { openAI } from '../../utils/lesson'

const ready = ref(false)

useShareAppMessage(() => ({ title: '英语百科:大白话讲语法,每天 10 分钟', path: '/pages/index/index' }))
useShareTimeline(() => ({ title: '英语百科:大白话讲语法,每天 10 分钟' }))

// 第一次打开还没选学段:先去欢迎页
onMounted(() => {
  if (!store.stage) {
    Taro.reLaunch({ url: '/pages/welcome/index' })
    return
  }
  ready.value = true
  // 登录了:把本机记录合并到账号,再拉回来(换了设备、上次上报失败都能补上)
  syncAccount()
})
// 从讲解页回来、改了学段回来,都按当前学段刷新知识地图(学段没变不会重复请求)
useDidShow(() => { if (store.stage) loadMap() })

/**
 * 四个标签放在同一个页面里常驻,切换只做透明度和位移(做法来自 love/app):
 * 切换没有白屏,各标签的滚动位置也留着。
 */
function switchTab (i: number) {
  if (i === store.tab) return
  tap()
  store.tab = i
}
const paneClass = (i: number) => (i === store.tab ? 'pane--on' : i < store.tab ? 'pane--left' : 'pane--right')

const { themeClass } = usePageTheme()
</script>

<style lang="scss">
.shell {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;
  overflow: hidden;

  &__body {
    flex: 1;
    height: 0;
    position: relative;
    overflow: hidden;
  }
}

.pane {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: $bg;
  opacity: 0;
  pointer-events: none;
  transform: translateX(0);
  // 旧屏先退干净,新屏再进来,避免两屏叠在一起的重影
  transition: opacity .1s ease, transform $dur-slow $ease-out;

  &--on {
    opacity: 1;
    pointer-events: auto;
    z-index: 2;
    transition: opacity $dur-base ease .05s, transform $dur-slow $ease-out;
  }
  &--left  { transform: translateX(-22px); }
  &--right { transform: translateX(22px); }
}

@media (prefers-reduced-motion: reduce) {
  .pane { transition: opacity .12s linear; transform: none !important; }
}

// ── 四个标签页共用 ──
.tab {
  height: 100%;
  box-sizing: border-box;

  &__head {
    padding: 14px 20px 0;
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
  }
  &__title { font-size: 24px; font-weight: 700; color: $text; }
  &__sub { display: block; margin-top: 6px; font-size: 13px; color: $sub; }
  &__body {
    padding: 18px 20px 120px; // 底部给悬浮底栏让位
    display: flex;
    flex-direction: column;
    gap: 14px;
  }
}

.sec-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  margin-top: 6px;

  &__title { font-size: 18px; font-weight: 700; color: $text; }
  &__more { font-size: 13px; color: $accent-text; }
}

.card-w {
  background: #fff;
  border-radius: $r-card;
  box-shadow: 0 2px 10px rgba(31, 41, 55, .06);
}

.chip-sm {
  display: inline-flex;
  align-items: center;
  height: 18px;
  padding: 0 8px;
  border-radius: 9px;
  background: $tint;
  color: $accent-text;
  font-size: 10.5px;
  font-weight: 600;
}

.empty-card {
  padding: 28px 20px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  text-align: center;

  &__icon {
    width: 56px;
    height: 56px;
    border-radius: 28px;
    background: $tint;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__title { font-size: 16px; font-weight: 600; color: $text; }
  &__text { font-size: 13px; line-height: 1.6; color: $sub; }
  &__btn {
    margin-top: 6px;
    padding: 8px 22px;
    border-radius: 999px;
    background: $tint;
    color: $accent-text;
    font-size: 14px;
    font-weight: 600;
  }
}
</style>
