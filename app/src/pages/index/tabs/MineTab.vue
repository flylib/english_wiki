<template>
  <!-- 我的(Visora 设计稿 12)。登录在这里进;每日目标、学习提醒在后面的版本做 -->
  <scroll-view class="tab mine" :scroll-y="true">
    <view class="tab__head mine__head" :style="{ paddingTop: store.statusBarHeight + 18 + 'px', paddingRight: (store.capsuleRight || 20) + 'px' }">
      <view class="mine__avatar"><text>{{ (store.member?.nickname || '学').slice(0, 1) }}</text></view>
      <view class="mine__id">
        <text class="mine__name">{{ store.member?.nickname || '同学' }}</text>
        <text class="mine__line">{{ store.stage?.name }} · {{ store.member ? (store.member.phoneMask || '微信登录') : '未登录' }}</text>
      </view>
    </view>

    <view class="tab__body">
      <view v-if="!store.token" class="card-w mine__login press-sm" @tap="go('/pages/login/index')">
        <view class="mine__login-text">
          <text class="mine__login-title">登录,换手机也能接着学</text>
          <text class="mine__login-sub">手机号验证码登录{{ isWeapp ? ',或微信一键登录' : '' }}</text>
        </view>
        <view class="mine__login-btn"><text>登录</text></view>
      </view>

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
      </view>

      <view class="card-w mine__list">
        <view class="mine__item press-sm" @tap="pickGoal">
          <AppIcon name="target" :size="18" :color="c.primary" />
          <text class="mine__item-name">每日目标</text>
          <text class="mine__item-val">{{ store.goal.lessons }} 个知识点 · {{ store.goal.words }} 个单词</text>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>
        <view class="mine__item">
          <AppIcon name="bell" :size="18" :color="c.primary" />
          <text class="mine__item-name">学习提醒</text>
          <picker v-if="store.remind.on" mode="time" :value="store.remind.time" @change="onTime">
            <text class="mine__item-val mine__item-val--link">{{ store.remind.time }}</text>
          </picker>
          <switch :checked="store.remind.on" :color="c.primary" @change="onRemind" />
        </view>
        <view class="mine__item press-sm" @tap="go('/pages/words/index?view=list')">
          <AppIcon name="words" :size="18" :color="c.primary" />
          <text class="mine__item-name">我的词表</text>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>
        <view class="mine__item press-sm" @tap="go('/pages/share/index')">
          <AppIcon name="share" :size="18" :color="c.primary" />
          <text class="mine__item-name">分享学习成就</text>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>
      </view>

      <view class="card-w mine__list">
        <view class="mine__item press-sm" @tap="go('/pages/agreement/index?type=terms')">
          <text class="mine__item-name">用户协议</text>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>
        <view class="mine__item press-sm" @tap="go('/pages/agreement/index?type=privacy')">
          <text class="mine__item-name">隐私政策</text>
          <AppIcon name="chevRight" :size="18" :color="c.muted" />
        </view>
        <view class="mine__item">
          <text class="mine__item-name">版本</text>
          <text class="mine__item-val">第一版 · 开发中</text>
        </view>
        <view v-if="store.token" class="mine__item press-sm" @tap="signOut">
          <text class="mine__item-name mine__item-name--warn">退出登录</text>
        </view>
      </view>

      <text class="mine__note">{{ store.token ? '学习记录已保存到账号,换手机登录同一个账号就能接着学。' : '没登录时,学习记录只存在这台设备上。' }}</text>
    </view>
  </scroll-view>
</template>

<script setup lang="ts">
import Taro from '@tarojs/taro'
import AppIcon from '../../../components/AppIcon.vue'
import { store, learnedCount, learnedToday, streak, clearLearned, logout, setGoal, setRemind } from '../../../store'
import { errorText } from '../../../api/request'
import { c } from '../../../theme'
import { go, toast } from '../../../utils/nav'

const isWeapp = process.env.TARO_ENV === 'weapp'

const LESSON_GOALS = [1, 2, 3, 5]
const WORD_GOALS = [5, 10, 20, 30]

/** 每日目标:先选知识点数,再选单词数 */
async function pickGoal () {
  try {
    const a = await Taro.showActionSheet({ itemList: LESSON_GOALS.map(n => `每天学 ${n} 个知识点`) })
    const b = await Taro.showActionSheet({ itemList: WORD_GOALS.map(n => `每天背 ${n} 个单词`) })
    setGoal({ lessons: LESSON_GOALS[a.tapIndex], words: WORD_GOALS[b.tapIndex] })
    toast('目标改好了')
  } catch (e) {
    /* 取消了 */
  }
}

/** 学习提醒。小程序要用户授权订阅消息;没配模板(还没有正式小程序)时只记下设置 */
async function onRemind (e: any) {
  const on = !!e.detail.value
  if (on && isWeapp && SUBSCRIBE_TMPL) {
    try {
      const r: any = await (Taro as any).requestSubscribeMessage({ tmplIds: [SUBSCRIBE_TMPL] })
      if (r[SUBSCRIBE_TMPL] !== 'accept') {
        setRemind({ ...store.remind, on: false })
        return toast('没有授权,提醒发不出来')
      }
    } catch (err) {
      setRemind({ ...store.remind, on: false })
      return toast('提醒授权失败')
    }
  }
  setRemind({ ...store.remind, on })
  if (on) toast(SUBSCRIBE_TMPL && isWeapp ? `每天 ${store.remind.time} 提醒你` : '已记下,正式版上线后按这个时间提醒')
}

function onTime (e: any) {
  setRemind({ ...store.remind, time: e.detail.value })
}

async function clearAll () {
  const content = store.token
    ? '这台设备和账号里的学习记录(已学完的标记、错题、连续天数)都会清掉,不能恢复。'
    : '已学完的标记、错题和连续天数都会清掉,不能恢复。'
  const res = await Taro.showModal({ title: '清空学习记录?', content, confirmText: '清空' })
  if (!res.confirm) return
  try {
    await clearLearned()
    toast('已清空')
  } catch (e) {
    toast(errorText(e))
  }
}

async function signOut () {
  const res = await Taro.showModal({ title: '退出登录?', content: '学习记录已经保存在账号里,下次登录还在。退出后这台设备上的记录会清掉。', confirmText: '退出' })
  if (!res.confirm) return
  logout()
  toast('已退出登录')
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
  &__item-name--warn { color: #E5484D; }
  &__item-val--link { color: $accent-text; font-weight: 600; padding: 0 6px; }

  &__login { padding: 16px; display: flex; align-items: center; gap: 12px; background: $grad-soft; }
  &__login-text { flex: 1; display: flex; flex-direction: column; gap: 4px; }
  &__login-title { font-size: 15.5px; font-weight: 700; color: $text; }
  &__login-sub { font-size: 12.5px; color: $sub; }
  &__login-btn {
    flex: none;
    height: 36px;
    padding: 0 18px;
    border-radius: 18px;
    background: $grad;
    box-shadow: $shadow-cta;
    color: #fff;
    font-size: 14px;
    font-weight: 600;
    display: flex;
    align-items: center;
  }
}
</style>
