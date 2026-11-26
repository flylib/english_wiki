<template>
  <!-- 复习(Visora 设计稿 09)。错题本和间隔复习在后面的版本做,这里先说清楚它会做什么 -->
  <scroll-view class="tab" :scroll-y="true">
    <view class="tab__head" :style="{ paddingTop: store.statusBarHeight + 14 + 'px', paddingRight: (store.capsuleRight || 20) + 'px' }">
      <view>
        <text class="tab__title">复习</text>
        <text class="tab__sub">学过的东西,隔几天再看一遍才记得牢</text>
      </view>
    </view>
    <view class="tab__body">
      <view class="card-w empty-card">
        <view class="empty-card__icon"><AppIcon name="history" :size="26" :color="c.primary" /></view>
        <text class="empty-card__title">复习功能还在做</text>
        <text class="empty-card__text">做好以后,学完的知识点会在第 1、3、7、15 天回到这里,做错的题也会进来,每天花几分钟过一遍。</text>
        <view class="empty-card__btn press" @tap="store.tab = 1">先去学新内容</view>
      </view>
    </view>
  </scroll-view>
</template>

<script setup lang="ts">
import AppIcon from '../../../components/AppIcon.vue'
import { store } from '../../../store'
import { c } from '../../../theme'
</script>
