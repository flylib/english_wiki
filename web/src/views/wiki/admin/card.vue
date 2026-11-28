<template>
  <!--
    讲解卡与练习题(阶段 2)。一个知识点 × 一个学段 = 一张讲解卡 + 若干题。
    左边按"屏 → 块"编辑,右边是手机预览(和 App 同一套块);发布前后端会校验每块必填项。
  -->
  <div class="card-admin">
    <div class="top">
      <a-select
        v-model="entryId"
        :options="entryOptions"
        allow-search
        placeholder="选一个知识点"
        style="width: 320px"
        :filter-option="(input, opt) => opt.label.toLowerCase().includes(input.toLowerCase())"
        @change="onEntryChange"
      />
      <a-radio-group v-model="stage" type="button" @change="onStageChange">
        <a-radio v-for="s in STAGES" :key="s.code" :value="s.code">
          {{ s.name }}
          <span v-if="cardOf(s.code)" class="dot" :class="cardOf(s.code)" />
        </a-radio>
      </a-radio-group>
      <div class="spacer" />
      <a-button @click="$router.push('/admin/media')">
        <template #icon><icon-image /></template>
        媒体库
      </a-button>
    </div>

    <a-empty v-if="!entryId" description="先在上面选一个知识点(比如“现在完成时”)" style="margin-top: 80px" />

    <a-tabs v-else v-model:active-key="tab" lazy-load>
      <a-tab-pane key="card" :title="'讲解卡' + (dirty ? '(未保存)' : '')">
        <div class="meta">
          <a-input v-model="card.title" placeholder="顶栏标题,空着就用知识点名;小学可以起个故事名" style="width: 300px" />
          <a-radio-group v-model="card.status" type="button">
            <a-radio value="draft">草稿</a-radio>
            <a-radio value="published">发布</a-radio>
          </a-radio-group>
          <a-tooltip content="阶段 2 要量出一张卡的真实制作成本:各环节花了多少分钟">
            <span class="cost">
              耗时(分钟)
              <a-input-number v-model="card.costText" :min="0" size="small" style="width: 104px"><template #prefix>文案</template></a-input-number>
              <a-input-number v-model="card.costImage" :min="0" size="small" style="width: 104px"><template #prefix>配图</template></a-input-number>
              <a-input-number v-model="card.costAnim" :min="0" size="small" style="width: 104px"><template #prefix>动图</template></a-input-number>
              <a-input-number v-model="card.costVideo" :min="0" size="small" style="width: 104px"><template #prefix>音视频</template></a-input-number>
            </span>
          </a-tooltip>
          <div class="spacer" />
          <a-popconfirm v-if="card.id" content="删除后这个学段回到 Markdown 正文。确定删除?" type="warning" @ok="onDeleteCard">
            <a-button status="danger">删除这张卡</a-button>
          </a-popconfirm>
          <a-button type="primary" :loading="saving" @click="onSave">保存</a-button>
        </div>
        <a-alert v-if="check" type="warning" style="margin-bottom: 12px">发布前还要补:{{ check }}</a-alert>

        <div class="work">
          <div class="editor">
            <div v-for="(sc, si) in card.screens" :key="si" class="screen" :class="{ on: si === current }" @click="current = si">
              <div class="screen__head">
                <b>第 {{ si + 1 }} 屏</b>
                <div class="spacer" />
                <a-button size="mini" :disabled="si === 0" @click.stop="move(card.screens, si, -1); current = si - 1">上移</a-button>
                <a-button size="mini" :disabled="si === card.screens.length - 1" @click.stop="move(card.screens, si, 1); current = si + 1">下移</a-button>
                <a-popconfirm content="删除这一屏?" @ok="card.screens.splice(si, 1); current = Math.max(0, si - 1)">
                  <a-button size="mini" status="danger" @click.stop>删除屏</a-button>
                </a-popconfirm>
              </div>

              <div v-for="(b, bi) in sc.blocks" :key="bi" class="blk">
                <div class="blk__head">
                  <a-tag :color="tagColor(b.type)">{{ blockTypes[b.type] || b.type }}</a-tag>
                  <div class="spacer" />
                  <a-button size="mini" type="text" :disabled="bi === 0" @click="move(sc.blocks, bi, -1)">↑</a-button>
                  <a-button size="mini" type="text" :disabled="bi === sc.blocks.length - 1" @click="move(sc.blocks, bi, 1)">↓</a-button>
                  <a-button size="mini" type="text" status="danger" @click="sc.blocks.splice(bi, 1)">删除</a-button>
                </div>

                <template v-if="b.type === 'media'">
                  <div class="row">
                    <MediaField v-model="b.mediaId" :cache="mediaCache" :kinds="['image', 'gif', 'video']" @pick="openPicker" />
                    <a-input v-model="b.caption" placeholder="左上角标签,如:动图 0:12" style="width: 200px" />
                  </div>
                </template>

                <a-textarea
                  v-else-if="['plain', 'hint', 'text'].includes(b.type)"
                  v-model="b.text"
                  :auto-size="{ minRows: 2, maxRows: 6 }"
                  :placeholder="b.type === 'plain' ? '一两句大白话,可以换行' : '文字'"
                />

                <template v-else-if="b.type === 'sentence'">
                  <a-input v-model="b.en" placeholder="英文句子,重点用 **…** 包起来,如:I **have eaten**." />
                  <div class="row">
                    <a-input v-model="b.zh" placeholder="中文意思(可在括号里补一句为什么)" />
                    <MediaField v-model="b.audioId" :cache="mediaCache" :kinds="['audio']" @pick="openPicker" />
                  </div>
                </template>

                <template v-else-if="b.type === 'formula'">
                  <a-input-tag v-model="b.parts" placeholder="每段回车一下;重点段写成 **have / has**" allow-clear />
                </template>

                <template v-else-if="['examples', 'compare', 'chips'].includes(b.type)">
                  <a-input v-model="b.title" :placeholder="b.type === 'examples' ? '小标题,如:例句' : '小标题'" />
                  <div v-for="(it, ii) in b.items" :key="ii" class="row item">
                    <a-input v-model="it.en" :placeholder="b.type === 'chips' ? '短语' : '英文'" />
                    <a-input v-if="b.type !== 'chips'" v-model="it.zh" :placeholder="b.type === 'compare' ? '右边的说明' : '中文'" />
                    <MediaField v-if="b.type === 'examples'" v-model="it.audioId" :cache="mediaCache" :kinds="['audio']" @pick="openPicker" />
                    <a-button size="mini" type="text" status="danger" @click="b.items.splice(ii, 1)">✕</a-button>
                  </div>
                  <a-button size="mini" @click="b.items.push({ en: '', zh: '' })">+ 加一项</a-button>
                </template>

                <template v-else-if="b.type === 'mistake'">
                  <a-input v-model="b.title" placeholder="小标题,默认:容易错" />
                  <div class="row">
                    <a-input v-model="b.wrong" placeholder="错句" class="bad" />
                    <a-input v-model="b.right" placeholder="对句" class="good" />
                  </div>
                  <a-textarea v-model="b.why" :auto-size="{ minRows: 2 }" placeholder="为什么错(大白话)" />
                </template>
              </div>

              <a-dropdown @select="(t) => addBlock(sc, t)">
                <a-button size="small" long>+ 加一块</a-button>
                <template #content>
                  <a-doption v-for="(n, t) in blockTypes" :key="t" :value="t">{{ n }}</a-doption>
                </template>
              </a-dropdown>
            </div>
            <a-button type="dashed" long @click="card.screens.push({ blocks: [] }); current = card.screens.length - 1">+ 加一屏</a-button>
          </div>

          <div class="preview">
            <CardPreview
              v-model:current="current"
              :screens="previewScreens"
              :title="card.title || entryName"
              :theme="themeOf(stage)"
              :quiz-count="questions.length"
            />
            <div class="preview__tip">点上面的进度条或“上一屏 / 下一屏”切换;🔊 能直接试听</div>
          </div>
        </div>
      </a-tab-pane>

      <a-tab-pane key="quiz" :title="`练习题(${questions.length})`">
        <div class="meta">
          <span class="muted">{{ stageName(stage) }}的学生会看到:本学段的题 + 通用题。题目按排序号依次出。</span>
          <div class="spacer" />
          <a-button type="primary" @click="openQuestion()">+ 加一道题</a-button>
        </div>
        <a-table :data="questions" row-key="id" :pagination="false">
          <template #columns>
            <a-table-column title="#" data-index="sort" :width="56" />
            <a-table-column title="题型" :width="96">
              <template #cell="{ record }"><a-tag>{{ questionTypes[record.type] }}</a-tag></template>
            </a-table-column>
            <a-table-column title="学段" :width="80">
              <template #cell="{ record }">{{ record.stage ? stageName(record.stage) : '通用' }}</template>
            </a-table-column>
            <a-table-column title="题目">
              <template #cell="{ record }">
                <div>{{ record.prompt }}</div>
                <div class="muted">{{ record.context }} {{ record.stem }}</div>
              </template>
            </a-table-column>
            <a-table-column title="答案">
              <template #cell="{ record }">{{ answerText(record) }}</template>
            </a-table-column>
            <a-table-column title="操作" :width="130">
              <template #cell="{ record }">
                <a-button size="mini" type="text" @click="openQuestion(record)">编辑</a-button>
                <a-popconfirm content="删除这道题?" type="warning" @ok="onDeleteQuestion(record)">
                  <a-button size="mini" type="text" status="danger">删除</a-button>
                </a-popconfirm>
              </template>
            </a-table-column>
          </template>
        </a-table>
      </a-tab-pane>
    </a-tabs>

    <a-modal v-model:visible="picker.visible" title="选择文件" :width="920" :footer="false">
      <MediaLibrary v-if="picker.visible" pick :kinds="picker.kinds" :model-value="picker.current" @pick="onPicked" />
    </a-modal>

    <a-modal v-model:visible="qForm.visible" :title="qForm.id ? '编辑题目' : '加一道题'" :width="720" :ok-loading="qForm.saving" @before-ok="saveQuestion">
      <a-form :model="qForm" layout="vertical">
        <div class="row">
          <a-form-item label="题型" style="flex: 1">
            <a-radio-group v-model="qForm.type" type="button">
              <a-radio v-for="(n, t) in questionTypes" :key="t" :value="t">{{ n }}</a-radio>
            </a-radio-group>
          </a-form-item>
          <a-form-item label="给谁做" style="width: 180px">
            <a-select v-model="qForm.stage">
              <a-option :value="stage">只给{{ stageName(stage) }}</a-option>
              <a-option value="">所有学段通用</a-option>
            </a-select>
          </a-form-item>
          <a-form-item label="排序" style="width: 90px">
            <a-input-number v-model="qForm.sort" :min="0" />
          </a-form-item>
        </div>
        <a-form-item label="题目要求" required>
          <a-input v-model="qForm.prompt" placeholder="如:选出正确的一句 / 用括号里的词填空 / 连词成句" />
        </a-form-item>
        <a-form-item label="中文情境(可选)">
          <a-input v-model="qForm.context" placeholder="如:他把钥匙丢了,现在进不了门。" />
        </a-form-item>
        <a-form-item v-if="qForm.type !== 'order'" :label="qForm.type === 'fill' ? '题干(用 ___ 标出空)' : '题干(可选)'">
          <a-textarea v-model="qForm.stem" :auto-size="{ minRows: 1 }" placeholder="如:She ___ (finish) her homework already." />
        </a-form-item>

        <a-form-item v-if="qForm.type === 'choice'" label="选项(点左边的圆圈标出正确答案)">
          <div class="opts">
            <div v-for="(o, oi) in qForm.options" :key="oi" class="row">
              <a-radio :model-value="qForm.choice === oi" @change="qForm.choice = oi" />
              <span class="badge">{{ 'ABCDEF'[oi] }}</span>
              <a-input v-model="qForm.options[oi]" />
              <a-button size="mini" type="text" status="danger" :disabled="qForm.options.length <= 2" @click="removeOption(oi)">✕</a-button>
            </div>
            <a-button size="mini" :disabled="qForm.options.length >= 6" @click="qForm.options.push('')">+ 加选项</a-button>
          </div>
        </a-form-item>
        <a-form-item v-if="qForm.type === 'fill'" label="可接受的答案(每个回车一下)">
          <a-input-tag v-model="qForm.accepts" placeholder="如:has finished、's finished" />
        </a-form-item>
        <a-form-item v-if="qForm.type === 'order'" label="词块(按正确顺序输入,保存时自动打乱)">
          <a-input-tag v-model="qForm.tokens" placeholder="Have / you / finished / your / homework / ?" />
        </a-form-item>
        <a-form-item label="解析(大白话)">
          <a-textarea v-model="qForm.explanation" :auto-size="{ minRows: 2 }" placeholder="答错时给学生看,讲清楚为什么" />
        </a-form-item>
      </a-form>
    </a-modal>
  </div>
</template>

<script setup>
import { computed, h, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Message, Modal } from '@arco-design/web-vue';
import CardPreview from './CardPreview.vue';
import MediaLibrary from './MediaLibrary.vue';
import {
  listEntries, cardOverview, listCards, saveCard, previewCard, removeCard,
  listQuestions, addQuestion, updateQuestion, removeQuestion, STAGES,
} from '@/api/wiki';

const route = useRoute();
const router = useRouter();

const entries = ref([]);
const overview = ref({});
const blockTypes = ref({});
const questionTypes = ref({});
const entryId = ref(Number(route.query.entryId) || undefined);
const stage = ref(route.query.stage || 'junior');
const tab = ref('card');

const stageName = (c) => STAGES.find((s) => s.code === c)?.name || c;
const themeOf = (c) => STAGES.find((s) => s.code === c)?.theme || 'teen';
const entryName = computed(() => (entries.value.find((e) => e.id === entryId.value)?.title || '').replace(/\s*\(.*\)\s*$/, ''));
const cardOf = (code) => overview.value[entryId.value]?.cards?.[code];
const entryOptions = computed(() => entries.value.map((e) => {
  const o = overview.value[e.id];
  const n = o ? Object.keys(o.cards).length : 0;
  return { value: e.id, label: e.title + (n ? `  · ${n} 张卡` : '') };
}));

// ---------- 讲解卡 ----------
const emptyCard = () => ({ id: 0, title: '', status: 'draft', screens: [{ blocks: [] }], costText: 0, costImage: 0, costAnim: 0, costVideo: 0 });
const card = reactive(emptyCard());
const current = ref(0);
const saving = ref(false);
const snapshot = ref('');
const payload = () => ({
  entryId: entryId.value, stage: stage.value, title: card.title, status: card.status, screens: card.screens,
  costText: card.costText || 0, costImage: card.costImage || 0, costAnim: card.costAnim || 0, costVideo: card.costVideo || 0,
});
const dirty = computed(() => snapshot.value !== '' && JSON.stringify(payload()) !== snapshot.value);

async function loadOverview() {
  const data = await cardOverview();
  overview.value = Object.fromEntries((data.rows || []).map((r) => [r.entryId, r]));
  blockTypes.value = data.blockTypes || {};
  questionTypes.value = data.questionTypes || {};
}

async function loadCard() {
  Object.assign(card, emptyCard());
  current.value = 0;
  if (!entryId.value) return;
  const list = await listCards(entryId.value);
  const hit = (list || []).find((c) => c.stage === stage.value);
  if (hit) {
    Object.assign(card, hit, { screens: JSON.parse(hit.screens || '[]') });
    if (!card.screens.length) card.screens.push({ blocks: [] });
  }
  snapshot.value = JSON.stringify(payload());
  await loadQuestions();
}

function confirmLeave() {
  if (!dirty.value) return Promise.resolve(true);
  return new Promise((resolve) => {
    Modal.confirm({ title: '还没保存', content: '这张卡有改动没保存,切换后会丢掉。', okText: '丢掉改动', onOk: () => resolve(true), onCancel: () => resolve(false) });
  });
}
let lastEntry = entryId.value;
let lastStage = stage.value;
async function onEntryChange(v) {
  if (!(await confirmLeave())) { entryId.value = lastEntry; return; }
  lastEntry = v;
  router.replace({ query: { entryId: v, stage: stage.value } });
  loadCard();
}
async function onStageChange(v) {
  if (!(await confirmLeave())) { stage.value = lastStage; return; }
  lastStage = v;
  router.replace({ query: { entryId: entryId.value, stage: v } });
  loadCard();
}

const NEW_BLOCK = {
  media: () => ({ type: 'media', mediaId: 0, caption: '动图' }),
  plain: () => ({ type: 'plain', text: '' }),
  sentence: () => ({ type: 'sentence', en: '', zh: '', audioId: 0 }),
  formula: () => ({ type: 'formula', parts: [] }),
  examples: () => ({ type: 'examples', title: '例句', items: [{ en: '', zh: '' }] }),
  mistake: () => ({ type: 'mistake', title: '容易错', wrong: '', right: '', why: '' }),
  compare: () => ({ type: 'compare', title: '', items: [{ en: '', zh: '' }, { en: '', zh: '' }] }),
  chips: () => ({ type: 'chips', title: '', items: [{ en: '' }] }),
  hint: () => ({ type: 'hint', text: '' }),
  text: () => ({ type: 'text', text: '' }),
};
const addBlock = (sc, t) => sc.blocks.push(NEW_BLOCK[t] ? NEW_BLOCK[t]() : { type: t });
function move(arr, i, d) {
  const j = i + d;
  if (j < 0 || j >= arr.length) return;
  [arr[i], arr[j]] = [arr[j], arr[i]];
}
const TAG = { media: 'purple', plain: 'arcoblue', sentence: 'blue', formula: 'cyan', examples: 'green', mistake: 'red', compare: 'orange', chips: 'gold', hint: 'lime' };
const tagColor = (t) => TAG[t] || 'gray';

// 预览:把编辑中的内容送后端换上媒体地址(不存库),顺便拿发布校验结果
const previewScreens = ref([]);
const check = ref('');
const mediaCache = reactive({});
let timer = 0;
watch(() => JSON.stringify(card.screens), () => {
  clearTimeout(timer);
  timer = setTimeout(refreshPreview, 300);
}, { immediate: true });
async function refreshPreview() {
  const res = await previewCard({ screens: card.screens });
  if (!res || res.code !== 200) return;
  previewScreens.value = res.data.screens || [];
  check.value = res.data.check;
  for (const sc of previewScreens.value) {
    for (const b of sc.blocks || []) {
      if (b.mediaId && b.media) mediaCache[b.mediaId] = b.media;
      if (b.audioId && b.audioUrl) mediaCache[b.audioId] = { url: b.audioUrl, kind: 'audio' };
      for (const it of b.items || []) if (it.audioId && it.audioUrl) mediaCache[it.audioId] = { url: it.audioUrl, kind: 'audio' };
    }
  }
}

async function onSave() {
  saving.value = true;
  try {
    const saved = await saveCard(payload());
    card.id = saved.id;
    snapshot.value = JSON.stringify(payload());
    Message.success(card.status === 'published' ? '已发布' : '已存为草稿');
    loadOverview();
  } finally {
    saving.value = false;
  }
}
async function onDeleteCard() {
  await removeCard(card.id);
  Message.success('已删除');
  await loadOverview();
  loadCard();
}

// 选媒体
const picker = reactive({ visible: false, kinds: [], current: 0, set: null });
function openPicker({ kinds, current: cur, set }) {
  Object.assign(picker, { visible: true, kinds, current: cur, set });
}
function onPicked(m) {
  mediaCache[m.id] = { url: m.url, kind: m.kind, name: m.name };
  picker.set(m.id);
  picker.visible = false;
}

// 一个"媒体字段":显示已选的文件,点一下换
const MediaField = {
  props: { modelValue: Number, cache: Object, kinds: Array },
  emits: ['update:modelValue', 'pick'],
  setup(props, { emit }) {
    return () => {
      const m = props.modelValue ? props.cache[props.modelValue] : null;
      const audio = props.kinds.includes('audio');
      const pick = () => emit('pick', { kinds: props.kinds, current: props.modelValue, set: (id) => emit('update:modelValue', id) });
      const children = [];
      if (m && !audio) children.push(m.kind === 'video' ? h('video', { src: m.url, class: 'mf__thumb' }) : h('img', { src: m.url, class: 'mf__thumb' }));
      if (m && audio) children.push(h('span', { class: 'mf__play', onClick: (e) => { e.stopPropagation(); new Audio(m.url).play(); } }, '▶'));
      children.push(h('span', { class: 'mf__label' }, m ? `#${props.modelValue}` : audio ? '+ 朗读' : '+ 选图 / 动图 / 视频'));
      if (props.modelValue) children.push(h('span', { class: 'mf__x', onClick: (e) => { e.stopPropagation(); emit('update:modelValue', 0); } }, '✕'));
      return h('div', { class: ['mf', { 'mf--audio': audio }], onClick: pick }, children);
    };
  },
};

// ---------- 练习题 ----------
const questions = ref([]);
async function loadQuestions() {
  if (!entryId.value) return;
  const [own, common] = await Promise.all([listQuestions(entryId.value, stage.value), listQuestions(entryId.value, '')]);
  questions.value = [...(own || []), ...(common || [])].sort((a, b) => a.sort - b.sort || a.id - b.id);
}
const parse = (s, d) => { try { return JSON.parse(s); } catch (e) { return d; } };
function answerText(q) {
  const opts = parse(q.options, []);
  const ans = parse(q.answer, null);
  if (q.type === 'choice') return `${'ABCDEF'[ans]}. ${opts[ans] ?? ''}`;
  if (Array.isArray(ans)) return ans.join(q.type === 'order' ? ' ' : ' / ');
  return '';
}

const qEmpty = () => ({ visible: true, saving: false, id: 0, type: 'choice', stage: stage.value, sort: questions.value.length + 1,
  prompt: '', context: '', stem: '', options: ['', '', ''], choice: 0, accepts: [], tokens: [], explanation: '' });
const qForm = reactive({ ...qEmpty(), visible: false });
function openQuestion(q) {
  Object.assign(qForm, qEmpty());
  if (!q) return;
  const opts = parse(q.options, []);
  const ans = parse(q.answer, null);
  Object.assign(qForm, { id: q.id, type: q.type, stage: q.stage, sort: q.sort, prompt: q.prompt, context: q.context, stem: q.stem, explanation: q.explanation });
  if (q.type === 'choice') Object.assign(qForm, { options: opts, choice: ans });
  if (q.type === 'fill') qForm.accepts = ans || [];
  if (q.type === 'order') qForm.tokens = ans || [];
}
function removeOption(i) {
  qForm.options.splice(i, 1);
  if (qForm.choice >= qForm.options.length) qForm.choice = 0;
}
function shuffled(arr) {
  if (arr.length < 2) return [...arr];
  for (;;) {
    const a = [...arr];
    for (let i = a.length - 1; i > 0; i--) { const j = Math.floor(Math.random() * (i + 1)); [a[i], a[j]] = [a[j], a[i]]; }
    if (a.join('\u0001') !== arr.join('\u0001')) return a;
  }
}
async function saveQuestion(done) {
  const body = { entryId: entryId.value, stage: qForm.stage, type: qForm.type, prompt: qForm.prompt, context: qForm.context,
    stem: qForm.type === 'order' ? '' : qForm.stem, explanation: qForm.explanation, sort: qForm.sort, status: 'published' };
  if (qForm.type === 'choice') Object.assign(body, { options: qForm.options.map((s) => s.trim()), answer: qForm.choice });
  if (qForm.type === 'fill') Object.assign(body, { options: [], answer: qForm.accepts });
  if (qForm.type === 'order') Object.assign(body, { options: shuffled(qForm.tokens), answer: qForm.tokens });
  qForm.saving = true;
  try {
    if (qForm.id) await updateQuestion(qForm.id, body);
    else await addQuestion(body);
    Message.success('已保存');
    await Promise.all([loadQuestions(), loadOverview()]);
    done(true);
  } catch (e) {
    done(false);
  } finally {
    qForm.saving = false;
  }
}
async function onDeleteQuestion(q) {
  await removeQuestion(q.id);
  Message.success('已删除');
  loadQuestions();
}

onMounted(async () => {
  const [res] = await Promise.all([listEntries({ pageSize: 500 }), loadOverview()]);
  entries.value = res.data?.list || [];
  if (entryId.value) loadCard();
});
</script>

<style lang="scss" scoped>
.card-admin { padding: 16px 24px; }
.top, .meta { display: flex; align-items: center; gap: 12px; margin-bottom: 12px; flex-wrap: wrap; }
.spacer { flex: 1; }
.muted { color: var(--color-text-3); font-size: 12px; }
.dot { display: inline-block; width: 7px; height: 7px; border-radius: 50%; margin-left: 4px; vertical-align: middle;
  &.published { background: rgb(var(--green-6)); } &.draft { background: rgb(var(--orange-6)); } }
.cost { display: inline-flex; align-items: center; gap: 6px; color: var(--color-text-3); font-size: 12px; }
.work { display: flex; gap: 24px; align-items: flex-start; }
.editor { flex: 1; min-width: 0; display: flex; flex-direction: column; gap: 12px; }
.preview { position: sticky; top: 12px; &__tip { margin-top: 8px; font-size: 12px; color: var(--color-text-3); text-align: center; } }
.screen {
  border: 1px solid var(--color-border-2); border-radius: 10px; padding: 12px; display: flex; flex-direction: column; gap: 10px; background: var(--color-bg-2);
  &.on { border-color: rgb(var(--primary-5)); box-shadow: 0 0 0 2px rgb(var(--primary-2)); }
  &__head { display: flex; align-items: center; gap: 6px; }
}
.blk { border: 1px dashed var(--color-border-3); border-radius: 8px; padding: 10px; display: flex; flex-direction: column; gap: 8px;
  &__head { display: flex; align-items: center; gap: 4px; } }
.row { display: flex; gap: 8px; align-items: center; }
.bad :deep(input) { color: rgb(var(--red-6)); }
.good :deep(input) { color: rgb(var(--green-6)); }
.opts { display: flex; flex-direction: column; gap: 8px; width: 100%; }
.badge { width: 22px; height: 22px; border-radius: 11px; background: var(--color-fill-2); display: inline-flex; align-items: center; justify-content: center; font-size: 12px; flex: none; }
:deep(.mf) {
  display: inline-flex; align-items: center; gap: 6px; padding: 4px 8px; border: 1px dashed var(--color-border-3); border-radius: 6px; cursor: pointer; flex: none; font-size: 12px; color: var(--color-text-2);
  &:hover { border-color: rgb(var(--primary-6)); }
  .mf__thumb { width: 64px; height: 38px; object-fit: cover; border-radius: 4px; }
  .mf__play { width: 22px; height: 22px; border-radius: 11px; background: rgb(var(--primary-1)); color: rgb(var(--primary-6)); display: inline-flex; align-items: center; justify-content: center; font-size: 10px; }
  .mf__x { color: var(--color-text-4); padding: 0 2px; &:hover { color: rgb(var(--red-6)); } }
}
</style>
