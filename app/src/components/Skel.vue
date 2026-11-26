<template>
  <view class="skel" :style="style" />
</template>

<script setup lang="ts">
import { computed } from 'vue'

/** 骨架占位块。w / h 是数字就按 px，字符串原样（'100%'、'60%'）；circle 画圆 */
const props = defineProps<{
  w?: number | string
  h?: number | string
  r?: number
  circle?: boolean
}>()

const unit = (v?: number | string) => (typeof v === 'number' ? v + 'px' : v)
const style = computed(() => ({
  width: unit(props.w ?? '100%'),
  height: unit(props.h ?? 12),
  borderRadius: props.circle ? '999px' : props.r != null ? props.r + 'px' : undefined
}))
</script>
