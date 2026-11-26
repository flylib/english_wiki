<template>
  <!-- 一段行内文字:加粗的关键词用主题色,和网页端的讲法一致 -->
  <text class="spans"><text
    v-for="(s, i) in spans"
    :key="i"
    :class="{ 'sp-b': s.bold, 'sp-i': s.italic, 'sp-c': s.code }"
  >{{ s.text }}</text></text>
</template>

<script setup lang="ts">
import type { Span } from '../api/app'

defineProps<{ spans: Span[] }>()
</script>

<style lang="scss">
.spans {
  white-space: pre-wrap;
  word-break: break-word;
}
.sp-b {
  font-weight: 700;
  color: $accent-text;
}
.sp-i { font-style: italic; }
.sp-c {
  font-family: Menlo, Consolas, monospace;
  font-size: .92em;
  background: $chip;
  border-radius: 4px;
  padding: 0 3px;
}
</style>
