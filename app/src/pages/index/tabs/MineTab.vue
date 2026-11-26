<template>
  <!-- 我的(Visora 设计稿 12)。登录、每日目标、学习提醒在后面的版本做 -->
  <scroll-view class="tab mine" :scroll-y="true">
    <view class="tab__head mine__head" :style="{ paddingTop: store.statusBarHeight + 18 + 'px', paddingRight: (store.capsuleRight || 20) + 'px' }">
      <view class="mine__avatar"><text>学</text></view>
      <view class="mine__id">
        <text class="mine__name">同学</text>
        <text class="mine__line">{{ store.stage?.name }} · 已学 {{ learnedCount }} 个知识点</text>
      </view>
    </view>

    <view class="tab__body">
      <view class="card-w mine__stats">
        <view class="mine__stat"><text class="mine__num">{{ learnedCount }}</text><text class="mine__label">已学</text></view>
        <view class="mine__sep" />
        <view class="mine__stat">
          <view class="mine__num-row">
            <AppIcon name="flame" :size="15" :color="c.streak" />
            <text class="mine__num">{{ streak }}</text>
          </view>
          <text class="mine__label">连续天数</text>
        </view>
        <view class="mine__sep" />
        <view class="mine__stat"><text class="mine__num">{{ learnedToday }}</text><text class="mine__label">今天学完</text></view>
      </view>

      <view class="card-w mine__list">
        <view class="mine__item press-sm" @tap="go('/pages/welcome/index')">
          <text class="mine__item-name">我的学段</text>
          <text class="mine__item-val">{{ store.stage?.name }}</text>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>
        <view class="mine__item press-sm" @tap="clearAll">
          <text class="mine__item-name">清空学习记录</text>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>
        <view class="mine__item">
          <text class="mine__item-name">版本</text>
          <text class="mine__item-val">第一版 · 开发中</text>
        </view>
      </view>

      <text class="mine__note">学习记录现在只存在这台设备上。登录功能上线后,换手机也能接着学。</text>
    </view>
  </scroll-view>
</template>

<script setup lang="ts">
import Taro from '@tarojs/taro'
import AppIcon from '../../../components/AppIcon.vue'
import { store, learnedCount, learnedToday, streak, clearLearned } from '../../../store'
import { c } from '../../../theme'
import { go, toast } from '../../../utils/nav'

async function clearAll () {
  const res = await Taro.showModal({ title: '清空学习记录?', content: '已学完的标记和连续天数都会清掉,不能恢复。', confirmText: '清空' })
  if (res.confirm) {
    clearLearned()
    toast('已清空')
  }
}
</script>

<style lang="scss">
.mine {
  // 和 .tab__head(两端对齐)同一个元素,多带一层类名压过它,头像和名字靠左排
  &__head.tab__head { align-items: center; justify-content: flex-start; gap: 14px; }
  &__avatar {
    width: 64px;
    height: 64px;
    border-radius: 32px;
    flex: none;
    background: $tint;
    color: $accent-text;
    font-size: 24px;
    font-weight: 700;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__id { display: flex; flex-direction: column; gap: 6px; }
  &__name { font-size: 20px; font-weight: 700; color: $text; }
  &__line { font-size: 13px; color: $sub; }

  &__stats { padding: 16px 8px; display: flex; align-items: center; }
  &__stat { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 6px; }
  &__num-row { display: flex; align-items: center; gap: 4px; }
  &__num { font-size: 20px; font-weight: 700; color: $text; }
  &__label { font-size: 12px; color: $sub; }
  &__sep { width: 1px; height: 32px; background: $line; }

  &__list { padding: 0 16px; }
  &__item {
    height: 52px;
    display: flex;
    align-items: center;
    gap: 8px;

    & + & { border-top: 1px solid $line; }
  }
  &__item-name { flex: 1; font-size: 15px; color: $text; }
  &__item-val { font-size: 13px; color: $sub; }
  &__note { font-size: 12px; line-height: 1.6; color: $muted; padding: 0 4px; }
}
</style>
