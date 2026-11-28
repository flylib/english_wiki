<template>
  <!--
    登录(Visora 设计稿 13)。手机号 + 验证码;小程序里多一个"微信一键登录"。
    不登录也能学:这一页只在"我的"、AI 老师、令牌过期时进来。登录后本机记录合并到账号,然后回上一页。
    开发期:验证码固定(后端 WIKI_SMS_FIXED_CODE,默认 1234),小程序没配 AppID 时是模拟登录。
  -->
  <view class="login" :class="themeClass">
    <NavBar title="" />
    <scroll-view class="login__scroll" :scroll-y="true">
      <view class="login__body">
        <view class="login__head">
          <view class="login__brand"><text>Aa</text></view>
          <text class="login__title">{{ expired ? '登录过期了,重新登录一下' : '登录英语百科' }}</text>
          <text class="login__sub">登录后学习记录存到账号里,换手机也能接着学</text>
        </view>

        <view v-if="isWeapp" class="login__wx press" @tap="wxLogin">
          <text>微信一键登录</text>
        </view>
        <view v-if="isWeapp" class="login__or"><view class="login__line" /><text>或者用手机号</text><view class="login__line" /></view>

        <view class="field">
          <text class="field__pre">+86</text>
          <input
            class="field__input"
            type="number"
            :maxlength="11"
            placeholder="手机号"
            placeholder-class="field__ph"
            :value="phone"
            @input="phone = ($event as any).detail.value"
          />
        </view>
        <view class="field">
          <input
            class="field__input"
            type="number"
            :maxlength="6"
            placeholder="验证码"
            placeholder-class="field__ph"
            :value="code"
            @input="code = ($event as any).detail.value"
          />
          <view class="field__btn press" :class="{ 'field__btn--off': !canSend }" @tap="send">
            <text>{{ left > 0 ? left + ' 秒后重发' : sent ? '重新获取' : '获取验证码' }}</text>
          </view>
        </view>
        <text v-if="hint" class="login__hint">{{ hint }}</text>

        <view class="login__cta cta press" :class="{ 'login__cta--off': !canLogin }" @tap="submit">
          <text>{{ busy ? '登录中…' : '登录' }}</text>
        </view>

        <view class="agree" @tap="agreed = !agreed">
          <view class="agree__box" :class="{ 'agree__box--on': agreed }">
            <AppIcon v-if="agreed" name="check" :size="11" color="#fff" :weight="3" />
          </view>
          <text class="agree__text">
            我已阅读并同意<text class="agree__link" @tap.stop="openDoc('terms')">《用户协议》</text>和<text class="agree__link" @tap.stop="openDoc('privacy')">《隐私政策》</text>
          </text>
        </view>
        <text class="login__note">未注册的手机号验证后自动创建账号。14 岁以下的同学请在家长同意后登录。</text>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import Taro, { useRouter } from '@tarojs/taro'
import NavBar from '../../components/NavBar.vue'
import AppIcon from '../../components/AppIcon.vue'
import { sendSms, loginByCode, loginByWeapp } from '../../api/member'
import { errorText } from '../../api/request'
import { loginWith, mockId } from '../../store'
import { usePageTheme } from '../../theme'
import { back, go, tap, toast } from '../../utils/nav'

const router = useRouter()
const expired = router.params.expired === '1'
const isWeapp = process.env.TARO_ENV === 'weapp'

const phone = ref('')
const code = ref('')
const hint = ref('')
const sent = ref(false)
const left = ref(0)
const busy = ref(false)
const agreed = ref(false)
let timer: any = null

const phoneOk = computed(() => /^1[3-9]\d{9}$/.test(phone.value))
const canSend = computed(() => phoneOk.value && left.value <= 0)
const canLogin = computed(() => phoneOk.value && /^\d{4,6}$/.test(code.value) && !busy.value)

function countdown (n: number) {
  left.value = n
  clearInterval(timer)
  timer = setInterval(() => {
    left.value--
    if (left.value <= 0) clearInterval(timer)
  }, 1000)
}
onUnmounted(() => clearInterval(timer))

async function send () {
  if (!phoneOk.value) return toast('先填 11 位手机号')
  if (left.value > 0) return
  tap()
  try {
    const r = await sendSms(phone.value)
    sent.value = true
    hint.value = r.hint
    countdown(r.interval || 60)
    toast('验证码已发送')
  } catch (e) {
    toast(errorText(e))
  }
}

function needAgree () {
  if (agreed.value) return false
  toast('请先勾选同意用户协议和隐私政策')
  return true
}

async function done (p: Promise<any>) {
  busy.value = true
  try {
    await loginWith(await p)
    toast('登录成功', 'success')
    setTimeout(() => back(), 500)
  } catch (e) {
    toast(errorText(e))
  } finally {
    busy.value = false
  }
}

function submit () {
  if (!canLogin.value || needAgree()) return
  tap()
  done(loginByCode(phone.value, code.value))
}

async function wxLogin () {
  if (busy.value || needAgree()) return
  tap()
  let wxCode = ''
  try {
    wxCode = (await Taro.login()).code
  } catch (e) {
    /* 没配 AppID 时可能拿不到 code,后端是模拟登录,不影响 */
  }
  done(loginByWeapp(wxCode, mockId()))
}

const openDoc = (type: string) => go(`/pages/agreement/index?type=${type}`)

const { themeClass } = usePageTheme()
</script>

<style lang="scss">
.login {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__scroll { flex: 1; height: 0; }
  &__body { padding: 12px 28px 40px; display: flex; flex-direction: column; gap: 14px; }
  &__head { display: flex; flex-direction: column; align-items: flex-start; gap: 8px; margin-bottom: 14px; }
  &__brand {
    width: 56px;
    height: 56px;
    border-radius: 18px;
    background: $grad;
    box-shadow: $shadow-cta;
    color: #fff;
    font-size: 22px;
    font-weight: 800;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 10px;
  }
  &__title { font-size: 24px; font-weight: 700; color: $text; }
  &__sub { font-size: 14px; color: $sub; line-height: 1.5; }

  &__wx {
    height: 50px;
    border-radius: 16px;
    background: #07C160;
    color: #fff;
    font-size: 16px;
    font-weight: 600;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  &__or { display: flex; align-items: center; gap: 10px; font-size: 12px; color: $muted; margin: 4px 0; }
  &__line { flex: 1; height: 1px; background: $line; }

  &__hint { font-size: 12.5px; color: $accent-text; padding: 0 4px; margin-top: -4px; }
  &__cta { height: 50px; margin-top: 8px; }
  &__cta--off { opacity: .45; box-shadow: none; }
  &__note { font-size: 12px; line-height: 1.6; color: $muted; }
}

.field {
  height: 52px;
  border-radius: 16px;
  background: $card;
  border: 1px solid $border;
  display: flex;
  align-items: center;
  padding: 0 6px 0 16px;
  gap: 10px;

  &__pre { font-size: 15px; font-weight: 600; color: $text-2; padding-right: 10px; border-right: 1px solid $line; }
  &__input { flex: 1; height: 50px; font-size: 16px; color: $text; }
  &__ph { color: $faint; }
  &__btn {
    flex: none;
    height: 38px;
    padding: 0 14px;
    border-radius: 12px;
    background: $tint;
    color: $tint-deep;
    font-size: 13.5px;
    font-weight: 600;
    display: flex;
    align-items: center;

    &--off { opacity: .5; }
  }
}

.agree {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 4px 2px;

  &__box {
    flex: none;
    width: 16px;
    height: 16px;
    margin-top: 2px;
    border-radius: 8px;
    border: 1.5px solid $control-ring;
    display: flex;
    align-items: center;
    justify-content: center;

    &--on { background: $primary; border-color: $primary; }
  }
  &__text { font-size: 12.5px; line-height: 1.6; color: $sub; }
  &__link { color: $accent-text; }
}
</style>
