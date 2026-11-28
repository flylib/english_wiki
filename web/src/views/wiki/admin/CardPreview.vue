<template>
  <!-- 讲解卡手机预览:和 App 的讲解页(app/src/components/CardBlocks.vue)同一套块,样式按 Visora 设计稿 04/05/15/17 -->
  <div class="phone" :style="vars">
    <div class="phone__nav">
      <span class="phone__back">‹</span>
      <span class="phone__title">{{ title || '讲解卡' }}</span>
      <span class="phone__ai">AI</span>
    </div>
    <div class="phone__steps">
      <span v-for="(s, i) in screens" :key="i" class="phone__step" :class="{ on: i <= current }" @click="$emit('update:current', i)" />
    </div>
    <div class="phone__body">
      <template v-for="(b, bi) in screen.blocks" :key="bi">
        <div v-if="b.type === 'media'" class="c-media">
          <span v-if="b.caption" class="c-media__chip">{{ b.caption }}</span>
          <template v-if="b.media">
            <video v-if="b.media.kind === 'video'" :src="b.media.url" controls muted />
            <img v-else :src="b.media.url" />
          </template>
          <div v-else class="c-empty">还没选媒体</div>
        </div>

        <div v-else-if="b.type === 'plain'" class="c-card">
          <span class="c-chip">大白话</span>
          <div class="c-plain">{{ b.text }}</div>
        </div>

        <div v-else-if="b.type === 'sentence'" class="c-card c-sent">
          <div class="c-sent__en"><Emph :s="b.en" /></div>
          <div class="c-sub">{{ b.zh }}</div>
          <span class="c-speaker" :class="{ off: !b.audioUrl }" @click="play(b.audioUrl)">🔊</span>
        </div>

        <div v-else-if="b.type === 'formula'" class="c-card c-formula">
          <template v-for="(p, pi) in b.parts" :key="pi">
            <span v-if="pi" class="c-formula__plus">+</span>
            <span class="c-pill" :class="{ strong: /\*\*/.test(p) }">{{ p.replace(/\*\*/g, '') }}</span>
          </template>
        </div>

        <div v-else-if="b.type === 'examples'" class="c-group">
          <div v-if="b.title" class="c-h">{{ b.title }}</div>
          <div v-for="(it, ii) in b.items" :key="ii" class="c-card c-ex">
            <div class="c-ex__en"><Emph :s="it.en" /></div>
            <div class="c-sub">{{ it.zh }}</div>
            <span class="c-speaker sm" :class="{ off: !it.audioUrl }" @click="play(it.audioUrl)">🔊</span>
          </div>
        </div>

        <div v-else-if="b.type === 'mistake'" class="c-group">
          <div class="c-h">{{ b.title || '容易错' }}</div>
          <div class="c-card c-mis">
            <div class="c-mis__row bad">✕ {{ b.wrong }}</div>
            <div class="c-mis__row good">✓ {{ b.right }}</div>
            <div class="c-sub pre">{{ b.why }}</div>
          </div>
        </div>

        <div v-else-if="b.type === 'compare'" class="c-card">
          <div class="c-h sm">{{ b.title }}</div>
          <div v-for="(it, ii) in b.items" :key="ii" class="c-cmp" :class="{ first: ii === 0 }">
            <b>{{ it.en }}</b><span>→</span><em>{{ it.zh }}</em>
          </div>
        </div>

        <div v-else-if="b.type === 'chips'" class="c-card">
          <div class="c-h sm">{{ b.title }}</div>
          <div class="c-chips"><span v-for="(it, ii) in b.items" :key="ii" class="c-chip lg">{{ it.en }}</span></div>
        </div>

        <div v-else-if="b.type === 'hint'" class="c-hint">💡 {{ b.text }}</div>

        <div v-else-if="b.type === 'text'" class="c-text">{{ b.text }}</div>
      </template>

      <div v-if="isLast" class="c-ask">
        <div>看懂了吗?</div>
        <div class="c-ask__btns"><span class="ghost">没看懂</span><span class="cta">看懂了</span></div>
        <div class="c-sub">“没看懂”会换成更低学段的讲法</div>
      </div>
    </div>
    <div class="phone__foot">
      <template v-if="!isLast">
        <span class="ghost" @click="current > 0 && $emit('update:current', current - 1)">上一屏</span>
        <span class="cta" @click="$emit('update:current', current + 1)">下一屏</span>
      </template>
      <span v-else class="cta full">去做 {{ quizCount }} 道题</span>
    </div>
  </div>
</template>

<script setup>
import { computed, h } from 'vue';

const props = defineProps({
  screens: { type: Array, default: () => [] },
  current: { type: Number, default: 0 },
  title: { type: String, default: '' },
  theme: { type: String, default: 'teen' },
  quizCount: { type: Number, default: 0 },
});
defineEmits(['update:current']);

const THEMES = {
  kids: { p: '#FF8A3D', s: '#FFB27A', bg: '#FFF9F2', tint: '#FFF1E3', border: '#F6E6D6', acc: '#E86A1A' },
  teen: { p: '#4C6FFF', s: '#7C96FF', bg: '#F6F8FF', tint: '#EEF2FF', border: '#E6EBFA', acc: '#3553E0' },
  pro: { p: '#0F9D8A', s: '#4FC2B2', bg: '#F5FAF9', tint: '#E6F5F2', border: '#DCEEEA', acc: '#0B7F70' },
};
const vars = computed(() => {
  const t = THEMES[props.theme] || THEMES.teen;
  return { '--p': t.p, '--s': t.s, '--bg': t.bg, '--tint': t.tint, '--border': t.border, '--acc': t.acc };
});
const screen = computed(() => props.screens[props.current] || { blocks: [] });
const isLast = computed(() => props.current >= props.screens.length - 1);

// **重点** 标成主题色
const Emph = (p) => (p.s || '').split(/(\*\*[^*]+\*\*)/).filter(Boolean)
  .map((x) => (x.startsWith('**') ? h('b', { class: 'emph' }, x.slice(2, -2)) : x));
Emph.props = ['s'];

let audio = null;
function play(url) {
  if (!url) return;
  if (audio) audio.pause();
  audio = new Audio(url);
  audio.play();
}
</script>

<style lang="scss" scoped>
.phone {
  width: 375px;
  height: 740px;
  border-radius: 36px;
  border: 10px solid #1f2937;
  background: var(--bg);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  color: #1f2937;
  font-size: 14px;
  box-sizing: content-box;

  &__nav { display: flex; align-items: center; padding: 14px 16px 8px; gap: 8px; }
  &__back { font-size: 24px; line-height: 1; width: 20px; }
  &__title { flex: 1; text-align: center; font-weight: 600; font-size: 17px; }
  &__ai { width: 32px; height: 32px; border-radius: 16px; background: linear-gradient(135deg, var(--p), var(--s)); color: #fff; font-weight: 700; font-size: 13px; display: flex; align-items: center; justify-content: center; }
  &__steps { display: flex; gap: 6px; padding: 4px 20px 10px; }
  &__step { flex: 1; height: 4px; border-radius: 2px; background: var(--border); cursor: pointer; &.on { background: var(--p); } }
  &__body { flex: 1; overflow-y: auto; padding: 6px 20px 16px; display: flex; flex-direction: column; gap: 12px; }
  &__foot { display: flex; gap: 12px; padding: 12px 20px 18px; background: #fff; box-shadow: 0 -4px 16px rgba(31, 41, 55, 0.06); }
}
.ghost, .cta { height: 46px; border-radius: 23px; display: flex; align-items: center; justify-content: center; font-weight: 600; font-size: 15px; cursor: pointer; }
.ghost { width: 100px; border: 1px solid var(--border); color: #4b5563; background: #fff; }
.cta { flex: 1; color: #fff; background: linear-gradient(135deg, var(--p), var(--s)); &.full { width: 100%; } }

.c-card { background: #fff; border-radius: 18px; box-shadow: 0 2px 10px rgba(31, 41, 55, 0.06); padding: 14px; position: relative; }
.c-media { position: relative; border-radius: 20px; overflow: hidden; background: var(--tint); img, video { width: 100%; display: block; } }
.c-media__chip { position: absolute; left: 10px; top: 10px; background: rgba(255, 255, 255, 0.25); color: #fff; font-size: 11px; font-weight: 600; padding: 2px 10px; border-radius: 11px; backdrop-filter: blur(4px); }
.c-empty { height: 160px; display: flex; align-items: center; justify-content: center; color: #9ca3af; }
.c-chip { display: inline-block; background: var(--tint); color: var(--acc); font-size: 11px; font-weight: 600; padding: 2px 10px; border-radius: 11px; &.lg { font-size: 12px; padding: 4px 12px; border-radius: 13px; } }
.c-plain { margin-top: 10px; font-size: 16px; font-weight: 600; line-height: 1.6; white-space: pre-line; }
.c-sent__en { font-size: 21px; font-weight: 700; padding-right: 44px; line-height: 1.35; }
.c-sub { font-size: 12px; color: #6b7280; margin-top: 4px; &.pre { white-space: pre-line; margin-top: 10px; font-size: 13px; color: #4b5563; } }
:deep(.emph) { color: var(--p); }
.c-speaker { position: absolute; right: 12px; top: 50%; transform: translateY(-50%); width: 38px; height: 38px; border-radius: 19px; background: var(--tint); display: flex; align-items: center; justify-content: center; cursor: pointer; &.sm { width: 30px; height: 30px; font-size: 12px; } &.off { opacity: 0.3; } }
.c-formula { display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: 6px; }
.c-formula__plus { color: #9ca3af; font-weight: 600; }
.c-pill { background: var(--tint); color: var(--acc); font-weight: 600; font-size: 13px; padding: 6px 12px; border-radius: 15px; &.strong { background: var(--p); color: #fff; } }
.c-group { display: flex; flex-direction: column; gap: 8px; }
.c-h { font-size: 17px; font-weight: 700; &.sm { font-size: 15px; font-weight: 600; margin-bottom: 8px; } }
.c-ex { padding-right: 52px; }
.c-ex__en { font-size: 15px; font-weight: 600; }
.c-mis__row { border-radius: 12px; padding: 9px 12px; font-weight: 600; margin-bottom: 8px; &.bad { background: #fef2f2; color: #b91c1c; } &.good { background: #f0fdf4; color: #15803d; } }
.c-cmp { display: flex; align-items: center; gap: 8px; padding: 7px 10px; border-radius: 10px; font-size: 13px; margin-top: 6px; b { font-weight: 600; } em { font-style: normal; color: #4b5563; } span { color: var(--p); } &.first { background: var(--tint); } }
.c-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.c-hint { background: var(--tint); border-radius: 16px; padding: 12px 14px; font-weight: 600; font-size: 14px; white-space: pre-line; }
.c-text { line-height: 1.7; white-space: pre-line; }
.c-ask { text-align: center; font-weight: 600; font-size: 15px; margin-top: 6px; &__btns { display: flex; gap: 12px; margin: 10px 0 6px; span { flex: 1; width: auto; } } }
</style>
