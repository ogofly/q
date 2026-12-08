<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowLeft, Camera, ImagePlus, Plus, Settings2, Trash2 } from 'lucide-vue-next'
import { api } from '../lib/api'
import { onColor } from '../lib/format'
import { decodeBarcodes, type CodeRect } from '../lib/scan'
import { deleteDraft, getDraft, putDraft } from '../lib/drafts'
import { me } from '../lib/session'
import { newId } from '../lib/id'
import type { Category, KV, ObjectKind, QObject, User } from '../lib/types'

const props = defineProps<{
  object?: QObject | null
  todoId?: string
  draftId?: string
  initialName?: string
  initialTag?: string
  startPhoto?: boolean
  initialCategory?: string
}>()
const emit = defineEmits<{ saved: [objectId: string]; cancel: [] }>()

const defaultTypes = ['收货', '调试', '打包', '发货', '客户反馈']
const colors = ['#E5E7EB', '#FECACA', '#FED7AA', '#FEF08A', '#BBF7D0', '#BFDBFE', '#E9D5FF']

const categories = ref<Category[]>([])
const users = ref<User[]>([])
const kind = ref<ObjectKind>(props.object?.kind ?? (props.initialTag ? 'item' : 'unknown'))
const name = ref(props.object?.name ?? props.initialName ?? '')
const category = ref(props.object?.category ?? props.initialCategory ?? '')
const tagId = ref(props.object?.tagId ?? props.initialTag ?? '')
const title = ref('')
const customType = ref(false)
const customTypeValue = ref('')
const kv = ref<KV[]>([{ key: '', value: '' }])
const menuRow = ref(-1)
const photos = ref<{ file: File; url: string }[]>([])
const codes = ref<{ url: string; text: string; format: string; rect: CodeRect }[]>([])
const decoding = ref(0)
const extraIds = ref<string[]>([])
const extraObjects = ref<QObject[]>([])
const showExtras = ref(false)
const settings = ref(false)
const busy = ref(false)
const error = ref('')
const cameraInput = ref<HTMLInputElement | null>(null)
const albumInput = ref<HTMLInputElement | null>(null)

const finishMode = ref<'progress' | 'done' | 'transfer'>('progress')
const nextTo = ref('')
const nextText = ref('')
const nextDue = ref('')

const draftKey = ref(props.draftId || newId('draft-'))
const idempotencyKey = newId()

const scope = computed(() =>
  props.object
    ? `rec:${props.object.kind}:${props.object.category}:${title.value.trim()}`
    : `new:${kind.value}:${category.value.trim()}`,
)

onMounted(async () => {
  try {
    const [cats, objects, people] = await Promise.all([api.categories(), api.objects(), api.users()])
    categories.value = cats
    users.value = people
    extraObjects.value = objects.filter((o) => o.id !== props.object?.id).slice(0, 30)
    if (props.draftId) await hydrate()
    await loadTemplate()
    if (props.startPhoto) cameraInput.value?.click()
  } catch {
    // optional
  }
})

const recordTypes = computed(() => {
  const set = new Set(defaultTypes)
  for (const c of categories.value) {
    if (!category.value || c.name === category.value) {
      for (const t of c.recordTypes) set.add(t)
    }
  }
  return [...set]
})

const canSave = computed(() => {
  if (props.todoId && finishMode.value !== 'progress') return true
  if (props.object) {
    return kv.value.some((r) => r.value.trim()) || photos.value.length > 0 || !!title.value.trim()
  }
  return (
    !!name.value.trim() ||
    !!tagId.value.trim() ||
    !!category.value.trim() ||
    kv.value.some((r) => r.value.trim()) ||
    photos.value.length > 0
  )
})

async function hydrate() {
  try {
    const draft = await getDraft(props.draftId || '')
    if (!draft || draft.userId !== me.value?.id) return
    kind.value = draft.kind
    name.value = draft.name
    category.value = draft.category
    tagId.value = draft.tagId
    title.value = draft.title
    kv.value = draft.kv.length ? draft.kv : [{ key: '', value: '' }]
    extraIds.value = draft.extraIds
    photos.value = draft.photos.map((p) => {
      const file = new File([p.blob], p.name, { type: p.type })
      return { file, url: URL.createObjectURL(file) }
    })
  } catch {
    // drafts are best effort
  }
}

let finished = false

async function saveDraft() {
  if (finished || !me.value) return
  const has =
    kv.value.some((r) => r.key.trim() || r.value.trim()) ||
    photos.value.length > 0 ||
    !!name.value.trim() ||
    !!title.value.trim() ||
    !!tagId.value.trim()
  if (!has) return
  try {
    await putDraft({
      id: draftKey.value,
      userId: me.value.id,
      updatedAt: Date.now(),
      objectId: props.object?.id,
      todoId: props.todoId,
      kind: kind.value,
      name: name.value,
      category: category.value,
      tagId: tagId.value,
      title: title.value,
      kv: kv.value.map((r) => ({ key: r.key, value: r.value, color: r.color })),
      photos: photos.value.map((p) => ({
        name: p.file.name,
        type: p.file.type || 'application/octet-stream',
        blob: p.file,
      })),
      extraIds: extraIds.value,
    })
  } catch {
    // IndexedDB may be unavailable; saving the record still works
  }
}

async function finishDraft() {
  finished = true
  window.clearTimeout(draftTimer)
  try {
    await deleteDraft(draftKey.value)
  } catch {
    // ignore
  }
}

onBeforeUnmount(() => window.clearTimeout(draftTimer))

let draftTimer: number | undefined
watch(
  [kind, name, category, tagId, title, kv, photos, extraIds],
  () => {
    window.clearTimeout(draftTimer)
    draftTimer = window.setTimeout(saveDraft, 700)
  },
  { deep: true },
)

let templateTimer: number | undefined
watch(scope, () => {
  window.clearTimeout(templateTimer)
  templateTimer = window.setTimeout(loadTemplate, 300)
})

async function loadTemplate() {
  try {
    const template = await api.template(scope.value)
    const fields = template.common.length ? template.common : template.recent
    if (!fields.length) return
    applyFields(fields)
  } catch {
    // templates are optional
  }
}

function applyFields(fields: { key: string; color?: string }[]) {
  const existing = new Set(kv.value.map((r) => r.key.trim()).filter(Boolean))
  if (kv.value.length === 1 && !kv.value[0].key.trim() && !kv.value[0].value.trim()) kv.value = []
  for (const field of fields) {
    if (!existing.has(field.key)) {
      kv.value.push({ key: field.key, value: '', color: field.color })
    }
  }
  if (!kv.value.length) kv.value.push({ key: '', value: '' })
}

async function saveCommon() {
  const fields = kv.value
    .filter((r) => r.key.trim())
    .map((r) => ({ key: r.key.trim(), color: r.color }))
  try {
    await api.saveTemplate({ scope: scope.value, common: fields })
    settings.value = false
  } catch (e) {
    error.value = e instanceof Error ? e.message : '保存模板失败'
  }
}

async function clearCommon() {
  try {
    await api.saveTemplate({ scope: scope.value, common: [] })
    settings.value = false
  } catch (e) {
    error.value = e instanceof Error ? e.message : '清除模板失败'
  }
}

function addRow() {
  kv.value.push({ key: '', value: '' })
}

function removeRow(index: number) {
  kv.value.splice(index, 1)
  if (!kv.value.length) addRow()
  menuRow.value = -1
}

function setColor(index: number, color: string) {
  kv.value[index].color = color || undefined
  menuRow.value = -1
}

function onPhotos(event: Event) {
  const input = event.target as HTMLInputElement
  for (const file of Array.from(input.files ?? [])) {
    if (!file.type.startsWith('image/')) {
      error.value = '只支持图片文件'
      continue
    }
    if (file.size > 20 * 1024 * 1024) {
      error.value = '单张图片不能超过 20MB'
      continue
    }
    const url = URL.createObjectURL(file)
    photos.value.push({ file, url })
    decoding.value++
    decodeBarcodes(file)
      .then((found) => {
        for (const code of found) codes.value.push({ url, ...code })
      })
      .catch(() => {
        // decoding is best effort; saving is unaffected
      })
      .finally(() => decoding.value--)
  }
  input.value = ''
}

function fillCode(code: { text: string }) {
  if (!kv.value.some((r) => r.value.trim() === code.text.trim())) {
    kv.value.push({ key: '', value: code.text })
  }
}

function removePhoto(index: number) {
  const url = photos.value[index].url
  URL.revokeObjectURL(url)
  photos.value.splice(index, 1)
  codes.value = codes.value.filter((c) => c.url !== url)
}

async function save() {
  if (!canSave.value) {
    error.value = props.object ? '请至少填写信息、照片或记录类型' : '请至少填写名称、标签、信息或照片'
    return
  }
  error.value = ''
  busy.value = true
  const cleanKV = kv.value
    .map((r) => ({ key: r.key.trim(), value: r.value.trim(), color: r.color }))
    .filter((r) => r.value)
  const fieldKeys = kv.value
    .filter((r) => r.key.trim())
    .map((r) => ({ key: r.key.trim(), color: r.color }))
  const hasContent = cleanKV.length > 0 || photos.value.length > 0 || !!title.value.trim()

  try {
    // Finishing or handing off without a record still works; only the todo moves.
    if (props.todoId && !hasContent) {
      if (finishMode.value === 'progress') {
        error.value = '请记录一些进展，或选择完成/交接'
        return
      }
      if (finishMode.value === 'transfer') {
        if (!nextTo.value || !nextText.value.trim() || !props.object) {
          error.value = '请选择交接人员并填写接下来需要做什么'
          return
        }
        await api.createTodo({
          text: nextText.value.trim(),
          to: nextTo.value,
          due: nextDue.value,
          objectIds: [props.object.id],
          targetObjectId: props.object.id,
        })
      }
      await api.finishTodo(props.todoId)
      await finishDraft()
      emit('saved', props.object?.id || '')
      return
    }

    if (!props.object && !photos.value.length && !title.value.trim() && !extraIds.value.length) {
      const created = await api.createObject({
        kind: kind.value,
        category: category.value.trim(),
        name: name.value.trim(),
        tagId: tagId.value.trim(),
        kv: cleanKV,
      })
      await finishDraft()
      emit('saved', created.id)
      return
    }

    const payload = {
      idempotencyKey,
      title: title.value.trim(),
      kv: props.object ? cleanKV : [],
      objectIds: props.object ? [props.object.id, ...extraIds.value] : [],
      newObjects: props.object
        ? []
        : [
            {
              kind: kind.value,
              category: category.value.trim(),
              name: name.value.trim(),
              tagId: tagId.value.trim(),
              kv: cleanKV,
            },
          ],
      templateScope: scope.value,
      fieldKeys,
      completeTodoId: props.todoId && finishMode.value !== 'progress' ? props.todoId : '',
      nextTodo:
        props.todoId && finishMode.value === 'transfer'
          ? { text: nextText.value.trim(), to: nextTo.value, due: nextDue.value, objectIds: [] }
          : null,
    }
    const form = new FormData()
    form.append('payload', JSON.stringify(payload))
    for (const photo of photos.value) form.append('photos', photo.file, photo.file.name)
    const record = await api.submitRecord(form)
    if (codes.value.length && record.photos) {
      await Promise.allSettled(
        record.photos.map((photo, index) => {
          const url = photos.value[index]?.url
          const found = codes.value.filter((c) => c.url === url)
          if (!found.length) return Promise.resolve()
          return api.addRegions(
            photo.id,
            found.map((c) => ({
              source: 'barcode',
              x: c.rect.x,
              y: c.rect.y,
              w: c.rect.w,
              h: c.rect.h,
              codeType: c.format,
              value: c.text,
            })),
          )
        }),
      )
    }
    await finishDraft()
    emit('saved', record.objectIds[0])
  } catch (e) {
    error.value = e instanceof Error ? e.message : '保存失败'
    await saveDraft()
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="space-y-5">
    <button class="flex items-center gap-1 text-sm text-muted" @click="emit('cancel')">
      <ArrowLeft :size="16" /> 返回
    </button>

    <div>
      <h1 class="text-xl font-semibold">{{ object ? '添加记录' : '新建事物' }}</h1>
      <p v-if="object" class="mt-1 text-sm text-muted">
        {{ object.name || object.id }} · {{ object.tagId || object.id }}
      </p>
      <p v-else class="mt-1 text-sm text-muted">名称、分类、信息都可以稍后补充。</p>
    </div>

    <template v-if="!object">
      <div class="space-y-2 rounded-2xl border border-line bg-white p-3">
        <label class="flex items-center gap-2 text-sm">
          <span class="w-16 shrink-0 text-muted">归类</span>
          <select v-model="kind" class="flex-1 rounded-lg border border-line bg-paper px-2 py-2">
            <option value="unknown">暂不区分</option>
            <option value="item">物品</option>
            <option value="case">事项</option>
          </select>
        </label>
        <label class="flex items-center gap-2 text-sm">
          <span class="w-16 shrink-0 text-muted">名称</span>
          <input v-model="name" class="min-w-0 flex-1 rounded-lg border border-line bg-paper px-2 py-2" placeholder="可稍后补充" />
        </label>
        <label class="flex items-center gap-2 text-sm">
          <span class="w-16 shrink-0 text-muted">分类</span>
          <input
            v-model="category"
            list="category-options"
            class="min-w-0 flex-1 rounded-lg border border-line bg-paper px-2 py-2"
            placeholder="未分类"
          />
          <datalist id="category-options">
            <option v-for="c in categories" :key="c.name" :value="c.name" />
          </datalist>
        </label>
        <label v-if="kind === 'item'" class="flex items-center gap-2 text-sm">
          <span class="w-16 shrink-0 text-muted">标签</span>
          <input
            v-model="tagId"
            class="min-w-0 flex-1 rounded-lg border border-line bg-paper px-2 py-2 uppercase"
            placeholder="T00821（可选）"
          />
        </label>
      </div>
    </template>

    <div class="space-y-2">
      <h2 class="text-sm font-medium text-muted">记录类型（可选）</h2>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="type in recordTypes"
          :key="type"
          class="rounded-full border px-3 py-1.5 text-sm"
          :class="title === type ? 'border-primary bg-primary text-white' : 'border-line bg-white text-ink'"
          @click="title = title === type ? '' : type"
        >
          {{ type }}
        </button>
        <button
          class="rounded-full border border-dashed border-line px-3 py-1.5 text-sm text-muted"
          @click="customType = !customType"
        >
          ＋ 自定义
        </button>
      </div>
      <div v-if="customType" class="flex gap-2">
        <input
          v-model="customTypeValue"
          class="min-w-0 flex-1 rounded-lg border border-line bg-white px-2 py-2 text-sm"
          placeholder="输入记录名称"
        />
        <button
          class="rounded-lg bg-primary px-3 text-sm text-white"
          @click="title = customTypeValue.trim(); customType = false; customTypeValue = ''"
        >
          使用
        </button>
      </div>
    </div>

    <div class="space-y-2">
      <h2 class="text-sm font-medium text-muted">图片</h2>
      <div class="flex flex-wrap gap-2">
        <div v-for="(photo, i) in photos" :key="photo.url" class="relative h-20 w-20">
          <img :src="photo.url" alt="待上传图片" class="h-full w-full rounded-lg border border-line object-cover" />
          <button
            class="absolute -right-1 -top-1 grid h-6 w-6 place-items-center rounded-full bg-ink text-white"
            title="移除"
            @click="removePhoto(i)"
          >
            ✕
          </button>
        </div>
        <button
          class="flex h-20 w-20 flex-col items-center justify-center gap-1 rounded-lg border border-dashed border-line bg-white text-xs text-muted"
          @click="cameraInput?.click()"
        >
          <Camera :size="20" />
          拍照
        </button>
        <button
          class="flex h-20 w-20 flex-col items-center justify-center gap-1 rounded-lg border border-dashed border-line bg-white text-xs text-muted"
          @click="albumInput?.click()"
        >
          <ImagePlus :size="20" />
          相册
        </button>
      </div>
      <input ref="cameraInput" type="file" accept="image/*" capture="environment" hidden @change="onPhotos" />
      <input ref="albumInput" type="file" accept="image/*" multiple hidden @change="onPhotos" />
      <p v-if="decoding" class="text-xs text-muted">识别中…</p>
      <div v-if="codes.length" class="space-y-1">
        <p class="text-xs text-muted">识别到 {{ codes.length }} 个码</p>
        <div
          v-for="(code, i) in codes"
          :key="i"
          class="flex items-center gap-2 rounded-lg border border-line bg-white px-2 py-1.5 text-xs"
        >
          <span class="min-w-0 flex-1 truncate">{{ code.text }}</span>
          <span class="shrink-0 text-muted">{{ code.format }}</span>
          <button class="shrink-0 text-primary" @click="fillCode(code)">填入</button>
        </div>
      </div>
      <p v-else class="text-xs text-muted">保存时会随照片一起上传，识别失败不影响保存。</p>
    </div>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <h2 class="text-sm font-medium text-muted">信息</h2>
        <button class="flex items-center gap-1 text-xs text-muted" @click="settings = !settings">
          <Settings2 :size="13" /> 字段设置
        </button>
      </div>
      <div v-if="settings" class="space-y-2 rounded-xl border border-line bg-white p-3 text-sm">
        <p class="text-xs text-muted">常用模板只保存字段名称、顺序和颜色，不保存内容。</p>
        <div class="flex gap-2">
          <button class="rounded-lg bg-primary px-3 py-1.5 text-sm text-white" @click="saveCommon">设为常用</button>
          <button class="rounded-lg border border-line px-3 py-1.5 text-sm text-muted" @click="clearCommon">清除常用</button>
        </div>
      </div>
      <div v-for="(row, i) in kv" :key="i" class="rounded-xl border border-line bg-white p-2">
        <div
          class="flex items-center gap-1.5 rounded-lg px-1 py-0.5"
          :style="row.color ? { backgroundColor: row.color, color: onColor(row.color) } : {}"
        >
          <input
            v-model="row.key"
            class="w-24 shrink-0 rounded-lg border border-line bg-white/80 px-2 py-2 text-sm"
            placeholder="名称"
            aria-label="信息名称"
          />
          <input
            v-model="row.value"
            class="min-w-0 flex-1 rounded-lg border border-line bg-white/80 px-2 py-2 text-sm"
            placeholder="内容"
            aria-label="信息内容"
          />
          <button class="px-2 py-1 text-sm" title="行菜单" @click="menuRow = menuRow === i ? -1 : i">···</button>
        </div>
        <div v-if="menuRow === i" class="mt-2 flex flex-wrap items-center gap-1.5 border-t border-line pt-2">
          <button
            v-for="color in colors"
            :key="color"
            class="h-7 w-7 rounded-full border border-black/10"
            :style="{ backgroundColor: color }"
            :title="`背景色 ${color}`"
            @click="setColor(i, color)"
          />
          <label class="grid h-7 w-7 cursor-pointer place-items-center overflow-hidden rounded-full border border-dashed border-line text-xs" title="自定义颜色">
            <input type="color" class="h-9 w-9 cursor-pointer opacity-0" @input="setColor(i, ($event.target as HTMLInputElement).value)" />
            ＋
          </label>
          <button class="rounded-lg px-2 py-1 text-xs text-muted" @click="setColor(i, '')">清除颜色</button>
          <button class="ml-auto flex items-center gap-1 rounded-lg px-2 py-1 text-xs text-red-600" @click="removeRow(i)">
            <Trash2 :size="13" /> 删除
          </button>
        </div>
      </div>
      <button class="flex items-center gap-1 rounded-lg px-2 py-1.5 text-sm text-primary" @click="addRow">
        <Plus :size="15" /> 添加信息
      </button>
    </div>

    <div v-if="object" class="space-y-2">
      <button class="text-sm text-primary" @click="showExtras = !showExtras">
        {{ showExtras ? '收起' : '同时关联其他事物' }}
        <span v-if="extraIds.length" class="text-muted">（已选 {{ extraIds.length }}）</span>
      </button>
      <div v-if="showExtras" class="max-h-52 overflow-auto rounded-xl border border-line bg-white">
        <label
          v-for="item in extraObjects"
          :key="item.id"
          class="flex items-center gap-2 border-b border-line px-3 py-2 text-sm last:border-0"
        >
          <input v-model="extraIds" type="checkbox" :value="item.id" class="h-4 w-4" />
          <span class="min-w-0 flex-1 truncate">{{ item.name || item.id }}</span>
          <span class="text-xs text-muted">{{ item.tagId || item.id }}</span>
        </label>
      </div>
    </div>

    <div v-if="todoId" class="space-y-2 rounded-2xl border border-line bg-white p-3 text-sm">
      <h2 class="text-sm font-medium text-muted">处理方式</h2>
      <label class="flex items-center gap-2">
        <input v-model="finishMode" type="radio" value="progress" />
        仅记录进展，待办保留
      </label>
      <label class="flex items-center gap-2">
        <input v-model="finishMode" type="radio" value="done" />
        完成，不需要其他人处理
      </label>
      <label class="flex items-center gap-2">
        <input v-model="finishMode" type="radio" value="transfer" />
        完成并交给其他人
      </label>
      <div v-if="finishMode === 'transfer'" class="space-y-2 border-t border-line pt-2">
        <select v-model="nextTo" class="w-full rounded-lg border border-line px-2 py-2">
          <option value="">交给谁</option>
          <option v-for="user in users" :key="user.id" :value="user.id">{{ user.name }} · {{ user.role }}</option>
        </select>
        <textarea v-model="nextText" rows="2" class="w-full rounded-lg border border-line px-2 py-2" placeholder="接下来需要做什么" />
        <input v-model="nextDue" type="date" class="w-full rounded-lg border border-line px-2 py-2" />
      </div>
    </div>

    <p v-if="error" class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }}</p>

    <button
      class="w-full rounded-xl bg-primary py-3 font-medium text-white disabled:opacity-60"
      :disabled="busy || !canSave"
      @click="save"
    >
      {{ busy ? '保存中…' : '保存' }}
    </button>
  </section>
</template>
