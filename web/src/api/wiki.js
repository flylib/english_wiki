import { Message } from '@arco-design/web-vue';
import request from '@/utils/request';

const base = '/api/v1/wiki';

// ---- 分类 ----
export function categoryTree() {
  return request({ url: `${base}/category/tree`, method: 'get' });
}
export function addCategory(data) {
  return request({ url: `${base}/category`, method: 'post', data });
}
export function updateCategory(id, data) {
  return request({ url: `${base}/category/${id}`, method: 'put', data });
}
export function removeCategory(id) {
  return request({ url: `${base}/category/${id}`, method: 'delete' });
}

// ---- 条目 ----
export function listEntries(params) {
  return request({ url: `${base}/entry`, method: 'get', params });
}
export function getEntry(id) {
  return request({ url: `${base}/entry/${id}`, method: 'get' });
}
export function addEntry(data) {
  return request({ url: `${base}/entry`, method: 'post', data });
}
export function updateEntry(id, data) {
  return request({ url: `${base}/entry/${id}`, method: 'put', data });
}
export function removeEntry(id) {
  return request({ url: `${base}/entry/${id}`, method: 'delete' });
}

// ---- 等级体系 ----
export function levelSystems() {
  return request({ url: `${base}/level/systems`, method: 'get' });
}

// CEFR rank(1~7)→ 标签
export const CEFR_LABELS = ['', 'Pre-A1', 'A1', 'A2', 'B1', 'B2', 'C1', 'C2'];

export function cefrRangeText(min, max) {
  if (!min && !max) return '';
  if (min === max) return CEFR_LABELS[min] || '';
  return `${CEFR_LABELS[min] || ''}~${CEFR_LABELS[max] || ''}`;
}

// ---- 讲解卡 / 题目 / 媒体(阶段 2) ----
// 后端恒返回 HTTP 200,业务码在 body.code;这几个接口统一用 must() 判错,失败时弹后端的 msg 并抛出
export async function must(p) {
  const res = await p;
  if (!res || res.code !== 200) {
    const msg = (res && res.msg) || '操作失败';
    Message.error({ content: msg, duration: 4000 });
    throw new Error(msg);
  }
  return res.data;
}

export const cardOverview = () => must(request({ url: `${base}/card/overview`, method: 'get' }));
export const listCards = (entryId) => must(request({ url: `${base}/card`, method: 'get', params: { entryId } }));
export const saveCard = (data) => must(request({ url: `${base}/card`, method: 'post', data }));
export const previewCard = (data) => request({ url: `${base}/card/preview`, method: 'post', data });
export const removeCard = (id) => must(request({ url: `${base}/card/${id}`, method: 'delete' }));

export const listQuestions = (entryId, stage) => must(request({ url: `${base}/question`, method: 'get', params: { entryId, stage } }));
export const addQuestion = (data) => must(request({ url: `${base}/question`, method: 'post', data }));
export const updateQuestion = (id, data) => must(request({ url: `${base}/question/${id}`, method: 'put', data }));
export const removeQuestion = (id) => must(request({ url: `${base}/question/${id}`, method: 'delete' }));

export const listMedia = (params) => must(request({ url: `${base}/media`, method: 'get', params }));
export const uploadMedia = (form) => must(request({ url: `${base}/media`, method: 'post', data: form, timeout: 120000 }));
export const removeMedia = (id) => must(request({ url: `${base}/media/${id}`, method: 'delete' }));

// 五个学段(和 server/app/wiki/service/stages.go 一致;阅读端不用登录的 /app/stages 也能取到)
export const STAGES = [
  { code: 'primary', name: '小学', theme: 'kids' },
  { code: 'junior', name: '初中', theme: 'teen' },
  { code: 'senior', name: '高中', theme: 'teen' },
  { code: 'college', name: '大学', theme: 'pro' },
  { code: 'graduate', name: '研究生', theme: 'pro' },
];

export const MEDIA_KINDS = { image: '图片', gif: '动图', video: '视频', audio: '音频' };
