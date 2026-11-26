<template>
  <view class="navbar" :style="{ paddingTop: store.statusBarHeight + 'px' }">
    <view class="navbar__row" :style="{ paddingRight: (store.capsuleRight || 16) + 'px' }">
      <view class="navbar__side">
        <view class="navbar__back press" @tap="onBack">
          <AppIcon name="chevLeft" :size="24" :color="c.text" :weight="1.9" />
        </view>
      </view>
      <text class="navbar__title">{{ title }}</text>
      <view class="navbar__side navbar__side--right">
        <slot name="right" />
      </view>
    </view>
  </view>
</template>

<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import { store } from '../store'
import { c } from '../theme'
import { back } from '../utils/nav'

const props = defineProps<{ title: string; intercept?: boolean }>()
const emit = defineEmits<{ (e: 'back'): void }>()

/** intercept 为真时返回交给页面处理,否则直接返回 */
const onBack = () => (props.intercept ? emit('back') : back())
</script>

<style lang="scss">
.navbar {
  flex: none;
  background: $bg;

  &__row {
    height: 52px;
    padding-left: 12px;
    display: flex;
    align-items: center;
  }
  &__side {
    width: 56px;
    flex: none;
    display: flex;
    align-items: center;

    &--right { justify-content: flex-end; }
  }
  &__back {
    width: 36px;
    height: 36px;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__title {
    flex: 1;
    min-width: 0;
    text-align: center;
    font-size: 17px;
    font-weight: 600;
    color: $text;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
}
</style>
