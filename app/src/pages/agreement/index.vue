<template>
  <!-- 用户协议 / 隐私政策(?type=terms|privacy)。开发版草稿,上线前要请法务审定并补上运营主体和联系方式 -->
  <view class="doc" :class="themeClass">
    <NavBar :title="d.title" />
    <scroll-view class="doc__scroll" :scroll-y="true">
      <view class="doc__body" :style="{ paddingBottom: (store.safeBottom || 20) + 20 + 'px' }">
        <text class="doc__draft">开发版草稿 · 版本 {{ AGREE_VERSION }} · 正式上线前会由法务审定</text>
        <view v-for="(s, i) in d.sections" :key="i" class="doc__sec">
          <text class="doc__h">{{ s.h }}</text>
          <text v-for="(p, j) in s.p" :key="j" class="doc__p">{{ p }}</text>
        </view>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from '@tarojs/taro'
import NavBar from '../../components/NavBar.vue'
import { store, AGREE_VERSION } from '../../store'
import { usePageTheme } from '../../theme'

interface Sec { h: string; p: string[] }

const TERMS: Sec[] = [
  { h: '一、这是什么', p: ['英语百科是一个英语学习工具:按学段讲解语法、语音和词汇,配练习题和 AI 老师答疑。'] },
  { h: '二、账号', p: [
    '不登录也能使用全部学习内容,学习记录只存在你的设备上。',
    '登录后(手机号验证码,或小程序里的微信登录)学习记录会保存到账号,换设备也能接着学。',
    '14 岁以下的同学,请在家长或监护人同意并陪同下注册和使用。'
  ] },
  { h: '三、AI 老师', p: [
    'AI 老师根据当前知识点的讲义回答问题,回答可能有错误或不完整,请以讲义和老师的讲解为准。',
    '为了控制成本,每人每天的提问次数有限制。请不要提交与学习无关或违法违规的内容。'
  ] },
  { h: '四、内容', p: ['讲义、例句、图片、动图和音频由我们制作或获得授权,仅供个人学习使用,未经许可不要转载或商用。'] },
  { h: '五、变更', p: ['协议有重要变化时,会在你下次打开时请你重新确认。'] }
]

const PRIVACY: Sec[] = [
  { h: '一、我们收集什么', p: [
    '不登录时:不收集任何个人信息。学段、学习记录存在你的设备上。',
    '手机号登录:手机号只保存加密后的哈希值和打码后的形式(如 138****5678),不保存明文。',
    '微信登录:保存微信提供的 openid,用来识别同一个账号,不获取昵称、头像、手机号。',
    '学习记录:学完了哪些知识点、"看懂了吗"的选择、做题对错、最近在学的知识点。',
    '向 AI 老师的提问和回答:用来统计每天的次数、改进回答质量。'
  ] },
  { h: '二、用来做什么', p: [
    '保存和同步你的学习进度;统计每日提问次数;改进讲解内容和 AI 老师。',
    '不会用于广告,不会出售或提供给第三方。'
  ] },
  { h: '三、第三方服务', p: [
    '短信验证码、微信登录、AI 老师的大模型服务上线后,会在这里列出服务商名称和用途,并只提供完成该功能所必需的信息。'
  ] },
  { h: '四、未成年人', p: [
    '我们尽量少收集信息:不登录也能学。14 岁以下的同学登录前,请家长或监护人阅读本政策并同意。'
  ] },
  { h: '五、你的权利', p: [
    '在"我的"里可以清空学习记录、退出登录。需要注销账号或导出数据,可以联系我们(正式上线时补充联系方式)。'
  ] }
]

const router = useRouter()
const d = computed(() => (router.params.type === 'privacy'
  ? { title: '隐私政策', sections: PRIVACY }
  : { title: '用户协议', sections: TERMS }))

const { themeClass } = usePageTheme()
</script>

<style lang="scss">
.doc {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__scroll { flex: 1; height: 0; }
  &__body { padding: 8px 22px; display: flex; flex-direction: column; gap: 18px; }
  &__draft { font-size: 12px; color: $muted; }
  &__sec { display: flex; flex-direction: column; gap: 8px; }
  &__h { font-size: 16px; font-weight: 700; color: $text; }
  &__p { font-size: 14.5px; line-height: 1.75; color: $text-2; }
}
</style>
