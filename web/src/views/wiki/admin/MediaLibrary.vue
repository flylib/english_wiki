<template>
  <!-- 媒体库:上传、浏览、删除;在讲解卡编辑器里以选择模式打开(pick) -->
  <div class="media-lib">
    <div class="media-lib__bar">
      <a-radio-group v-model="kind" type="button" size="small" @change="load">
        <a-radio value="">全部</a-radio>
        <a-radio v-for="(n, k) in kindsShown" :key="k" :value="k">{{ n }}</a-radio>
      </a-radio-group>
      <a-input-search v-model="keyword" size="small" placeholder="按名字搜" allow-clear style="width: 180px" @search="load" @clear="load" @press-enter="load" />
      <div class="spacer" />
      <input ref="fileInput" type="file" multiple :accept="accept" style="display: none" @change="onFiles" />
      <a-button type="primary" size="small" :loading="uploading" @click="fileInput.click()">
        <template #icon><icon-upload /></template>
        上传
      </a-button>
    </div>
    <div class="media-lib__tip">图片 png/jpg/webp/svg,动图 gif,视频 mp4/mov/webm,音频 mp3/m4a/aac/wav;单个不超过 50MB。动图和讲解卡里的图按手机卡片宽度画(335 宽,出 2 倍图 670)。</div>

    <a-spin :loading="loading" style="width: 100%">
      <div v-if="list.length" class="media-lib__grid">
        <div
          v-for="m in list"
          :key="m.id"
          class="m-item"
          :class="{ 'm-item--pick': pick, 'm-item--on': pick && modelValue === m.id }"
          @click="pick && $emit('pick', m)"
        >
          <div class="m-item__thumb">
            <img v-if="m.kind === 'image' || m.kind === 'gif'" :src="m.url" loading="lazy" />
            <video v-else-if="m.kind === 'video'" :src="m.url" muted preload="metadata" controls />
            <div v-else class="m-item__audio">
              <icon-sound :size="28" />
              <audio :src="m.url" controls preload="none" @click.stop />
            </div>
          </div>
          <div class="m-item__meta">
            <a-tag size="small">{{ MEDIA_KINDS[m.kind] }}</a-tag>
            <span class="m-item__name" :title="m.name">{{ m.name }}</span>
          </div>
          <div class="m-item__sub">
            <span>#{{ m.id }}</span>
            <span v-if="m.width">{{ m.width }}×{{ m.height }}</span>
            <span v-if="m.duration">{{ m.duration }} 秒</span>
            <span>{{ sizeText(m.size) }}</span>
            <a-popconfirm v-if="!pick" content="删除后,用到它的讲解卡那一块在 App 上不显示。确定删除?" type="warning" @ok="onDelete(m)">
              <a-button size="mini" type="text" status="danger" @click.stop>删除</a-button>
            </a-popconfirm>
          </div>
        </div>
      </div>
      <a-empty v-else-if="!loading" description="还没有文件,先上传一个" />
    </a-spin>
    <a-pagination v-if="total > pageSize" class="media-lib__page" :total="total" :current="page" :page-size="pageSize" size="small" @change="(p) => { page = p; load(); }" />
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue';
import { Message } from '@arco-design/web-vue';
import { listMedia, uploadMedia, removeMedia, MEDIA_KINDS } from '@/api/wiki';

const props = defineProps({
  pick: { type: Boolean, default: false },
  // 选择模式下限定种类,如 ['image','gif','video'] 或 ['audio']
  kinds: { type: Array, default: () => [] },
  modelValue: { type: Number, default: 0 },
});
defineEmits(['pick']);

const kindsShown = computed(() => {
  if (!props.kinds.length) return MEDIA_KINDS;
  return Object.fromEntries(Object.entries(MEDIA_KINDS).filter(([k]) => props.kinds.includes(k)));
});
const EXT = { image: '.png,.jpg,.jpeg,.webp,.svg', gif: '.gif', video: '.mp4,.mov,.webm', audio: '.mp3,.m4a,.aac,.wav' };
const accept = computed(() => Object.keys(kindsShown.value).map((k) => EXT[k]).join(','));

const kind = ref('');
const keyword = ref('');
const list = ref([]);
const total = ref(0);
const page = ref(1);
const pageSize = 24;
const loading = ref(false);
const uploading = ref(false);
const fileInput = ref(null);

async function load() {
  loading.value = true;
  try {
    const kinds = kind.value || (props.kinds.length ? props.kinds.join(',') : '');
    const data = await listMedia({ kind: kinds, keyword: keyword.value, pageIndex: page.value, pageSize });
    list.value = data.list || [];
    total.value = data.count || 0;
  } finally {
    loading.value = false;
  }
}

// 视频、音频的时长和视频的尺寸后端读不了,在浏览器里读出来一起传
function probe(file) {
  return new Promise((resolve) => {
    if (!/^(video|audio)\//.test(file.type)) return resolve({});
    const el = document.createElement(file.type.startsWith('video') ? 'video' : 'audio');
    el.preload = 'metadata';
    const url = URL.createObjectURL(file);
    const done = (v) => { URL.revokeObjectURL(url); resolve(v); };
    el.onloadedmetadata = () => done({ duration: Math.round(el.duration || 0), width: el.videoWidth || 0, height: el.videoHeight || 0 });
    el.onerror = () => done({});
    el.src = url;
  });
}

async function onFiles(e) {
  const files = Array.from(e.target.files || []);
  e.target.value = '';
  if (!files.length) return;
  uploading.value = true;
  let last = null;
  try {
    for (const f of files) {
      const meta = await probe(f);
      const form = new FormData();
      form.append('file', f);
      form.append('name', f.name);
      Object.entries(meta).forEach(([k, v]) => v && form.append(k, v));
      last = await uploadMedia(form);
    }
    Message.success(`已上传 ${files.length} 个文件`);
    page.value = 1;
    await load();
  } finally {
    uploading.value = false;
  }
  return last;
}

async function onDelete(m) {
  await removeMedia(m.id);
  Message.success('已删除');
  load();
}

const sizeText = (n) => (n > 1 << 20 ? (n / (1 << 20)).toFixed(1) + ' MB' : Math.max(1, Math.round(n / 1024)) + ' KB');

onMounted(load);
defineExpose({ load });
</script>

<style lang="scss" scoped>
.media-lib {
  &__bar { display: flex; gap: 10px; align-items: center; .spacer { flex: 1; } }
  &__tip { margin: 8px 0 12px; font-size: 12px; color: var(--color-text-3); }
  &__grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(190px, 1fr)); gap: 12px; }
  &__page { margin-top: 12px; justify-content: flex-end; }
}
.m-item {
  border: 1px solid var(--color-border-2);
  border-radius: 8px;
  overflow: hidden;
  background: var(--color-bg-2);
  &--pick { cursor: pointer; &:hover { border-color: rgb(var(--primary-6)); } }
  &--on { border-color: rgb(var(--primary-6)); box-shadow: 0 0 0 2px rgb(var(--primary-3)); }
  &__thumb {
    height: 120px;
    background: var(--color-fill-2);
    display: flex;
    align-items: center;
    justify-content: center;
    img, video { max-width: 100%; max-height: 120px; object-fit: contain; }
  }
  &__audio { display: flex; flex-direction: column; align-items: center; gap: 8px; color: var(--color-text-3); audio { width: 170px; height: 32px; } }
  &__meta { display: flex; align-items: center; gap: 6px; padding: 8px 8px 0; }
  &__name { font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  &__sub { display: flex; align-items: center; gap: 8px; padding: 4px 8px 6px; font-size: 11px; color: var(--color-text-3); flex-wrap: wrap; }
}
</style>
