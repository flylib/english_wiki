<template>
  <!-- 首次打开(或协议改版后)必须同意用户协议和隐私政策才能继续用。欢迎页和首页都挂了它 -->
  <view v-if="needAgree" class="consent">
    <view class="consent__card">
      <text class="consent__title">欢迎来到英语百科</text>
      <text class="consent__p">在开始之前,请花一分钟看看我们怎么对待你的信息:</text>
      <text class="consent__p">· 不登录也能学,学习记录只存在这台设备上;</text>
      <text class="consent__p">· 登录后才把学习记录保存到账号,手机号不存明文;</text>
      <text class="consent__p">· 14 岁以下的同学请和家长一起阅读。</text>
      <text class="consent__p">
        详细内容见<text class="consent__link" @tap="go('/pages/agreement/index?type=terms')">《用户协议》</text>和<text class="consent__link" @tap="go('/pages/agreement/index?type=privacy')">《隐私政策》</text>。
      </text>
      <view class="consent__ok cta press" @tap="ok">同意并继续</view>
      <text class="consent__no press" @tap="no">不同意</text>
    </view>
  </view>
</template>

<script setup lang="ts">
import { needAgree, agree } from '../store'
import { go, tap, toast } from '../utils/nav'

function ok () {
  tap()
  agree()
}

function no () {
  toast('需要同意后才能使用,可以先看看协议内容')
}
</script>

<style lang="scss">
.consent {
  position: fixed;
  left: 0;
  right: 0;
  top: 0;
  bottom: 0;
  z-index: 100;
  background: rgba(17, 24, 39, .45);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 0 28px;

  &__card {
    width: 100%;
    background: $card;
    border-radius: 24px;
    padding: 24px 22px 14px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  &__title { font-size: 19px; font-weight: 700; color: $text; margin-bottom: 4px; }
  &__p { font-size: 14px; line-height: 1.7; color: $text-2; }
  &__link { color: $accent-text; font-weight: 600; }
  &__ok { margin-top: 12px; }
  &__no { align-self: center; padding: 10px 20px; font-size: 14px; color: $muted; }
}
</style>
