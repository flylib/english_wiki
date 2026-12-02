<template>
  <!-- 搜索:知识点(标题、导读、正文)和单词(拼写、释义)。从首页和知识地图顶部的搜索框进来 -->
  <view class="sr" :class="themeClass">
    <NavBar title="搜索" />
    <view class="sr__bar">
      <view class="sr__box">
        <AppIcon name="search" :size="18" :color="c.muted" />
        <input
          class="sr__input"
          :value="q"
          :focus="true"
          confirm-type="search"
          placeholder="搜知识点或单词,比如 定语从句、already"
          placeholder-class="sr__ph"
          @input="onInput"
          @confirm="run(q)"
        />
        <view v-if="q" class="sr__clear press" @tap="q = ''; res = null"><AppIcon name="close" :size="14" :color="c.muted" /></view>
      </view>
    </view>

    <scroll-view class="sr__scroll" :scroll-y="true">
      <view class="sr__body">
        <!-- 还没搜 -->
        <template v-if="!q.trim()">
          <view v-if="store.searches.length" class="sr__sec">
            <view class="sr__sec-head"><text class="sr__sec-title">最近搜过</text><text class="sr__sec-more press" @tap="clearSearches">清空</text></view>
            <view class="sr__chips">
              <text v-for="s in store.searches" :key="s" class="sr__chip press" @tap="pick(s)">{{ s }}</text>
            </view>
          </view>
          <view class="sr__sec">
            <view class="sr__sec-head"><text class="sr__sec-title">大家常搜</text></view>
            <view class="sr__chips">
              <text v-for="s in HOT" :key="s" class="sr__chip press" @tap="pick(s)">{{ s }}</text>
            </view>
          </view>
        </template>

        <text v-else-if="busy && !res" class="sr__hint">搜索中…</text>
        <text v-else-if="error" class="sr__hint">{{ error }}</text>
        <text v-else-if="res && !res.entries.length && !res.words.length" class="sr__hint">没找到“{{ q.trim() }}”,换个说法试试</text>

        <template v-else-if="res">
          <view v-if="res.entries.length" class="sr__sec">
            <view class="sr__sec-head"><text class="sr__sec-title">知识点</text></view>
            <view v-for="h in res.entries" :key="h.entryId" class="hit press-sm" @tap="openHit(h)">
              <view class="hit__top">
                <text class="hit__name">{{ h.name }}</text>
                <text v-if="!h.inStage" class="hit__tag">其他学段</text>
              </view>
              <text class="hit__sum">{{ h.summary }}</text>
              <text v-if="h.snippet" class="hit__snip">{{ h.snippet }}</text>
            </view>
          </view>
          <view v-if="res.words.length" class="sr__sec">
            <view class="sr__sec-head"><text class="sr__sec-title">单词</text></view>
            <view v-for="w in res.words" :key="w.id" class="word press-sm" @tap="openWord(w)">
              <view class="word__top"><text class="word__w">{{ w.word }}</text><text class="word__ph">{{ w.phonetic }}</text></view>
              <text class="word__m">{{ w.pos }} {{ w.meaning }}</text>
            </view>
          </view>
        </template>
      </view>
    </scroll-view>
  </view>
</template>

<script setup lang="ts">
import { onUnmounted, ref } from 'vue'
import NavBar from '../../components/NavBar.vue'
import AppIcon from '../../components/AppIcon.vue'
import { search, type SearchHit, type WordHit } from '../../api/app'
import { errorText } from '../../api/request'
import { store, rememberSearch, clearSearches } from '../../store'
import { c, usePageTheme } from '../../theme'
import { go, tap } from '../../utils/nav'
import { openLesson } from '../../utils/lesson'

const HOT = ['现在完成时', '定语从句', '非谓语', '虚拟语气', 'which 和 that', '主谓一致', '冠词']

const q = ref('')
const res = ref<{ entries: SearchHit[]; words: WordHit[] } | null>(null)
const busy = ref(false)
const error = ref('')
let timer: any = null
let seq = 0

function onInput (e: any) {
  q.value = e.detail.value
  clearTimeout(timer)
  timer = setTimeout(() => run(q.value, false), 300)
}
onUnmounted(() => clearTimeout(timer))

async function run (text: string, remember = true) {
  const t = text.trim()
  if (!t) {
    res.value = null
    return
  }
  const my = ++seq
  busy.value = true
  error.value = ''
  try {
    const r = await search(t, store.stage?.code || '')
    if (my !== seq) return // 打字快时,只用最后一次的结果
    res.value = r
    if (remember) rememberSearch(t)
  } catch (e) {
    if (my === seq) error.value = errorText(e)
  } finally {
    if (my === seq) busy.value = false
  }
}

function pick (s: string) {
  tap()
  q.value = s
  run(s)
}

function openHit (h: SearchHit) {
  tap()
  rememberSearch(q.value)
  openLesson({ entryId: h.entryId, name: h.name })
}

function openWord (w: WordHit) {
  tap()
  rememberSearch(q.value)
  go(`/pages/words/index?id=${w.id}`)
}

const { themeClass } = usePageTheme()
</script>

<style lang="scss">
.sr {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: $bg;

  &__bar { flex: none; padding: 4px 20px 10px; }
  &__box {
    height: 44px;
    padding: 0 12px;
    border-radius: 22px;
    background: #fff;
    border: 1px solid $border;
    display: flex;
    align-items: center;
    gap: 8px;
  }
  &__input { flex: 1; height: 42px; font-size: 15px; color: $text; }
  &__ph { color: $faint; }
  &__clear { width: 26px; height: 26px; border-radius: 13px; display: flex; align-items: center; justify-content: center; background: $chip; }
  &__scroll { flex: 1; height: 0; }
  &__body { padding: 4px 20px 40px; display: flex; flex-direction: column; gap: 18px; }
  &__hint { padding: 30px 0; text-align: center; font-size: 14px; color: $sub; }
  &__sec { display: flex; flex-direction: column; gap: 10px; }
  &__sec-head { display: flex; align-items: baseline; justify-content: space-between; }
  &__sec-title { font-size: 15px; font-weight: 700; color: $text; }
  &__sec-more { font-size: 13px; color: $muted; }
  &__chips { display: flex; flex-wrap: wrap; gap: 8px; }
  &__chip { padding: 7px 14px; border-radius: 999px; background: #fff; border: 1px solid $border; font-size: 13.5px; color: $text-2; }
}

.hit {
  padding: 14px 16px;
  border-radius: 18px;
  background: #fff;
  box-shadow: 0 2px 10px rgba(31, 41, 55, .05);
  display: flex;
  flex-direction: column;
  gap: 6px;

  &__top { display: flex; align-items: center; gap: 8px; }
  &__name { font-size: 16px; font-weight: 700; color: $text; }
  &__tag { font-size: 11px; padding: 2px 8px; border-radius: 999px; background: $chip; color: $sub; }
  &__sum { font-size: 13px; color: $text-2; line-height: 1.5; }
  &__snip { font-size: 12.5px; color: $sub; line-height: 1.5; padding: 8px 10px; border-radius: 10px; background: $bg; }
}

.word {
  padding: 12px 16px;
  border-radius: 16px;
  background: #fff;
  display: flex;
  flex-direction: column;
  gap: 4px;

  &__top { display: flex; align-items: baseline; gap: 8px; }
  &__w { font-size: 17px; font-weight: 700; color: $text; }
  &__ph { font-size: 13px; color: $sub; }
  &__m { font-size: 13.5px; color: $text-2; }
}
</style>
