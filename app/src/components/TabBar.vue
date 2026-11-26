<template>
  <!--
    悬浮底栏(Visora 设计稿 02/03/09/12):左边白色胶囊条放四个标签,当前标签展开成"图标 + 文字",
    其余只露图标;右边单独一个渐变圆形按钮,是 AI 老师入口。和 love 的贴底通栏结构不同,所以是重写的。
  -->
  <view class="tabbar" :style="{ bottom: bottomGap + 'px' }">
    <view class="tabbar__pill">
      <view
        v-for="t in TABS"
        :key="t.index"
        class="tabbar__tab press"
        :class="{ 'tabbar__tab--on': store.tab === t.index }"
        @tap="emit('change', t.index)"
      >
        <AppIcon
          :name="store.tab === t.index ? t.on : t.off"
          :size="22"
          :color="store.tab === t.index ? c.primary : c.sub"
          :weight="store.tab === t.index ? 2 : 1.7"
        />
        <text v-if="store.tab === t.index" class="tabbar__label">{{ t.label }}</text>
      </view>
    </view>
    <view class="tabbar__ai press" @tap="emit('ai')">
      <text class="tabbar__ai-text">AI</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import AppIcon from './AppIcon.vue'
import { store } from '../store'
import { c } from '../theme'

const emit = defineEmits<{ (e: 'change', index: number): void; (e: 'ai'): void }>()

const TABS = [
  { index: 0, label: '首页', on: 'homeFill', off: 'home' },
  { index: 1, label: '知识地图', on: 'book', off: 'book' },
  { index: 2, label: '复习', on: 'history', off: 'history' },
  { index: 3, label: '我的', on: 'user', off: 'user' }
]

/** 有底部安全区(全面屏)就贴着安全区上沿,没有就离底 16 */
const bottomGap = computed(() => (store.safeBottom ? store.safeBottom : 16))
</script>

<style lang="scss">
.tabbar {
  position: fixed;
  left: 16px;
  right: 16px;
  z-index: 20;
  display: flex;
  align-items: center;
  gap: 16px;

  &__pill {
    flex: 1;
    height: 56px;
    padding: 0 6px;
    border-radius: 28px;
    background: #fff;
    box-shadow: 0 6px 18px rgba(31, 41, 55, .1);
    display: flex;
    align-items: center;
    justify-content: space-between;
  }
  &__tab {
    height: 44px;
    min-width: 44px;
    padding: 0 11px;
    border-radius: 22px;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    transition: background $dur-base $ease, padding $dur-base $ease;

    &--on {
      background: $tint;
      padding: 0 14px;
    }
  }
  &__label {
    font-size: 13px;
    font-weight: 600;
    color: $accent-text;
    white-space: nowrap;
  }
  &__ai {
    flex: none;
    width: 56px;
    height: 56px;
    border-radius: 28px;
    background: $grad;
    box-shadow: $shadow-fab;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__ai-text {
    color: #fff;
    font-size: 21px;
    font-weight: 700;
  }
}
</style>
