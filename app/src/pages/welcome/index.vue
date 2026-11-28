<template>
  <!-- 欢迎选学段(Visora 设计稿 01)。选中哪个学段,页面就先换成那个学段的配色 -->
  <view class="welcome" :class="'theme-' + previewTheme" :style="{ paddingTop: store.statusBarHeight + 'px' }">
    <scroll-view class="welcome__scroll" :scroll-y="true">
      <view class="welcome__head">
        <view class="welcome__brand"><text class="welcome__brand-text">Aa</text></view>
        <text class="welcome__title">你现在在哪个阶段?</text>
        <text class="welcome__sub">选一个,内容和讲法会跟着变。以后随时能改。</text>
      </view>

      <view v-if="loading" class="welcome__list">
        <Skel v-for="i in 5" :key="i" :h="84" :r="20" />
      </view>
      <view v-else-if="error" class="welcome__error">
        <text>{{ error }}</text>
        <view class="welcome__retry press" @tap="load">重试</view>
      </view>
      <view v-else class="welcome__list">
        <view
          v-for="s in stages"
          :key="s.code"
          class="stage-card press"
          :class="{ 'stage-card--on': picked === s.code }"
          @tap="pick(s)"
        >
          <view class="stage-card__letter" :style="{ background: PALETTES[s.theme].primary }">
            <text>{{ s.letter }}</text>
          </view>
          <view class="stage-card__body">
            <text class="stage-card__name">{{ s.name }}</text>
            <text class="stage-card__desc">{{ s.desc }}</text>
          </view>
          <view class="stage-card__radio" :class="{ 'stage-card__radio--on': picked === s.code }">
            <AppIcon v-if="picked === s.code" name="check" :size="14" color="#fff" :weight="2.6" />
          </view>
        </view>
      </view>
    </scroll-view>

    <view class="welcome__foot" :style="{ paddingBottom: (store.safeBottom || 16) + 'px' }">
      <view class="welcome__cta cta press" :class="{ 'welcome__cta--off': !picked }" @tap="start">开始学习</view>
      <text class="welcome__note">不用登录也能学</text>
    </view>
    <Consent />
  </view>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import Taro from '@tarojs/taro'
import AppIcon from '../../components/AppIcon.vue'
import Skel from '../../components/Skel.vue'
import Consent from '../../components/Consent.vue'
import { fetchStages, type Stage } from '../../api/app'
import { errorText } from '../../api/request'
import { store, setStage, loadMap } from '../../store'
import { PALETTES, applyPageBackground } from '../../theme'
import { tap } from '../../utils/nav'

const stages = ref<Stage[]>([])
const loading = ref(true)
const error = ref('')
// 改学段时默认选中现在的;第一次打开默认选初中(首发学段)
const picked = ref(store.stage?.code || 'junior')

const previewTheme = computed(() => stages.value.find(s => s.code === picked.value)?.theme || store.stage?.theme || 'teen')

async function load () {
  loading.value = true
  error.value = ''
  try {
    stages.value = await fetchStages()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
}

function pick (s: Stage) {
  tap()
  picked.value = s.code
}

async function start () {
  const s = stages.value.find(x => x.code === picked.value)
  if (!s) return
  tap()
  setStage(s)
  loadMap(true)
  Taro.reLaunch({ url: '/pages/index/index' })
}

onMounted(load)
// 页面外的底色也跟着选中的学段变
watch(previewTheme, (t) => {
  if (process.env.TARO_ENV === 'h5' && typeof document !== 'undefined') {
    document.body.style.background = PALETTES[t].bg
  }
})
onMounted(applyPageBackground)
</script>

<style lang="scss">
.welcome {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;
  transition: background $dur-base ease;

  &__scroll { flex: 1; height: 0; }
  &__head {
    padding: 24px 20px 20px;
    display: flex;
    flex-direction: column;
  }
  &__brand {
    width: 48px;
    height: 48px;
    border-radius: 14px;
    background: $grad;
    box-shadow: $shadow-cta;
    display: flex;
    align-items: center;
    justify-content: center;
    margin-bottom: 18px;
  }
  &__brand-text { color: #fff; font-size: 20px; font-weight: 700; }
  &__title { font-size: 26px; font-weight: 700; color: $text; }
  &__sub { margin-top: 8px; font-size: 14px; color: $sub; }

  &__list {
    padding: 0 20px 24px;
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  &__error {
    margin: 24px 20px;
    font-size: 14px;
    color: $sub;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
  }
  &__retry {
    padding: 8px 22px;
    border-radius: 999px;
    background: $tint;
    color: $accent-text;
    font-weight: 600;
  }

  &__foot {
    flex: none;
    padding: 12px 20px 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
  }
  &__cta {
    width: 100%;
    height: 52px;
    border-radius: 26px;
    font-size: 16px;

    &--off { opacity: .5; }
  }
  &__note { font-size: 12px; color: $muted; }
}

.stage-card {
  height: 84px;
  padding: 0 18px 0 16px;
  border-radius: 20px;
  background: #fff;
  border: 2px solid transparent;
  box-shadow: $shadow-soft;
  display: flex;
  align-items: center;
  gap: 14px;
  transition: border-color $dur-base ease, background $dur-base ease;

  &--on {
    border-color: $primary;
    background: $tint;
  }
  &__letter {
    width: 48px;
    height: 48px;
    border-radius: 24px;
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    font-size: 22px;
    font-weight: 700;
  }
  &__body {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  &__name { font-size: 17px; font-weight: 600; color: $text; }
  &__desc { font-size: 12.5px; color: $sub; }
  &__radio {
    width: 24px;
    height: 24px;
    border-radius: 12px;
    border: 1.5px solid $control-ring;
    flex: none;
    display: flex;
    align-items: center;
    justify-content: center;

    &--on {
      border-color: $primary;
      background: $primary;
    }
  }
}
</style>
