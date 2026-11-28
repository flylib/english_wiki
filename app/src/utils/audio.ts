import Taro from '@tarojs/taro'
import { ref } from 'vue'
import { assetUrl } from '../api/request'
import { toast } from './nav'

/**
 * 例句点读。三端都用 Taro 的 InnerAudioContext(H5 里是 <audio>,小程序、App 是原生播放器);
 * 同一时间只放一条,点别的句子先停掉上一条。playing 是正在放的地址,喇叭按钮据此显示"正在读"。
 */
let ctx: Taro.InnerAudioContext | null = null
export const playing = ref('')

function player () {
  if (ctx) return ctx
  ctx = Taro.createInnerAudioContext()
  ctx.onEnded(() => { playing.value = '' })
  ctx.onStop(() => { playing.value = '' })
  ctx.onError(() => {
    playing.value = ''
    toast('朗读没放出来,检查一下网络')
  })
  return ctx
}

export function playAudio (url?: string) {
  if (!url) return
  const p = player()
  p.stop()
  p.src = assetUrl(url)
  playing.value = url
  p.play()
}

export function stopAudio () {
  ctx?.stop()
  playing.value = ''
}
