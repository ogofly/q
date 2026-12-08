<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Camera, FileText, Plus, Search } from 'lucide-vue-next'
import RecordEditor from '../components/RecordEditor.vue'
import { api } from '../lib/api'
import { getDraft } from '../lib/drafts'
import { decodeBarcodes, type DetectedCode } from '../lib/scan'
import { me } from '../lib/session'
import type { QObject } from '../lib/types'

const route = useRoute()
const router = useRouter()
const mode = String(route.query.mode || '')
const draftId = String(route.query.draft || '')
const todoId = ref(String(route.query.todo || ''))
const editing = ref(false)
const contextObject = ref<QObject | null>(null)
const initialName = ref(String(route.query.q || ''))
const initialTag = ref('')
const initialCategory = ref(String(route.query.category || ''))
const startPhoto = ref(mode === 'photo')
const loading = ref(true)
const error = ref('')

const query = ref(String(route.query.q || ''))
const results = ref<QObject[]>([])
const searched = ref(false)
const searching = ref(false)
const scanCodes = ref<DetectedCode[]>([])
const scanning = ref(false)

onMounted(async () => {
  if (draftId) {
    try {
      const draft = await getDraft(draftId)
      if (draft && draft.userId === me.value?.id) {
        if (draft.objectId) contextObject.value = await api.object(draft.objectId)
        todoId.value = draft.todoId || ''
        editing.value = true
      } else {
        error.value = '草稿不存在或不属于当前账号'
      }
    } catch (e) {
      error.value = e instanceof Error ? e.message : '草稿加载失败'
    } finally {
      loading.value = false
    }
    return
  }
  const objectId = String(route.query.object || '')
  if (objectId) {
    try {
      contextObject.value = await api.object(objectId)
      editing.value = true
    } catch (e) {
      error.value = e instanceof Error ? e.message : '对象加载失败'
    } finally {
      loading.value = false
    }
    return
  }
  loading.value = false
  if (mode !== 'scan') {
    editing.value = true
  }
})

async function search() {
  const value = query.value.trim()
  if (!value) return
  searching.value = true
  error.value = ''
  try {
    results.value = await api.search(value)
    searched.value = true
  } catch (e) {
    error.value = e instanceof Error ? e.message : '查找失败'
  } finally {
    searching.value = false
  }
}

async function scanPhoto(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  scanning.value = true
  error.value = ''
  try {
    scanCodes.value = await decodeBarcodes(file)
    if (scanCodes.value.length) {
      const found = new Map<string, QObject>()
      for (const code of scanCodes.value) {
        for (const object of await api.search(code.text)) found.set(object.id, object)
      }
      query.value = scanCodes.value[0].text
      results.value = [...found.values()]
      searched.value = true
    } else {
      error.value = '没有识别到码，可手动输入'
    }
  } catch {
    error.value = '识别失败，可手动输入'
  } finally {
    scanning.value = false
  }
}

function pickCode(code: DetectedCode) {
  query.value = code.text
  search()
}

function appendTo(object: QObject) {
  contextObject.value = object
  editing.value = true
}

function create() {
  const value = query.value.trim()
  if (/^T\d{5}$/i.test(value)) {
    initialTag.value = value.toUpperCase()
    initialName.value = ''
  } else {
    initialName.value = value
  }
  editing.value = true
}

function saved(objectId: string) {
  if (!objectId) {
    router.push('/todos')
    return
  }
  router.push(`/objects/${encodeURIComponent(objectId)}`)
}

function cancel() {
  if (contextObject.value) {
    router.push(`/objects/${encodeURIComponent(contextObject.value.id)}`)
    return
  }
  if (mode === 'scan') {
    editing.value = false
    return
  }
  router.push('/')
}
</script>

<template>
  <section>
    <p v-if="loading" class="py-10 text-center text-sm text-muted">加载中…</p>

    <RecordEditor
      v-else-if="editing"
      :object="contextObject"
      :todo-id="todoId"
      :draft-id="draftId"
      :initial-name="initialName"
      :initial-tag="initialTag"
      :initial-category="initialCategory"
      :start-photo="startPhoto"
      @saved="saved"
      @cancel="cancel"
    />

    <div v-else class="space-y-4">
      <button class="flex items-center gap-1 text-sm text-muted" @click="router.back()">
        <ArrowLeft :size="16" /> 返回
      </button>

      <div>
        <h1 class="text-xl font-semibold">扫一扫</h1>
        <p class="mt-1 text-sm text-muted">实时扫码尚未接入，可先输入标签、单号或关键词查找。</p>
      </div>

      <form class="flex gap-2" @submit.prevent="search">
        <label class="relative flex-1">
          <Search :size="18" class="absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
          <input
            v-model="query"
            class="w-full rounded-xl border border-line bg-white py-2.5 pl-10 pr-3 outline-none focus:border-primary"
            placeholder="T00821、SF1234567890、客户名称"
            autofocus
          />
        </label>
        <button type="submit" class="rounded-xl bg-primary px-4 text-sm font-medium text-white">查找</button>
      </form>

      <label
        class="flex cursor-pointer items-center justify-center gap-2 rounded-xl border border-dashed border-line bg-white py-3 text-sm text-muted"
      >
        <Camera :size="16" /> {{ scanning ? '识别中…' : '拍照识别条码' }}
        <input type="file" accept="image/*" capture="environment" hidden @change="scanPhoto" />
      </label>

      <div v-if="scanCodes.length" class="flex flex-wrap gap-2">
        <button
          v-for="(code, i) in scanCodes"
          :key="i"
          class="rounded-full border border-line bg-white px-3 py-1.5 text-xs"
          @click="pickCode(code)"
        >
          {{ code.text }}
        </button>
      </div>

      <p v-if="error" class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }}</p>

      <div v-if="searching" class="py-8 text-center text-sm text-muted">查找中…</div>
      <template v-else-if="searched">
        <div v-if="!results.length" class="rounded-2xl border border-line bg-white px-4 py-8 text-center text-sm text-muted">
          没有匹配结果，可以直接新建
        </div>
        <div v-else class="overflow-hidden rounded-2xl border border-line bg-white">
          <div
            v-for="object in results"
            :key="object.id"
            class="border-b border-line p-3 last:border-0"
          >
            <div class="flex items-start gap-2">
              <span class="grid h-9 w-9 shrink-0 place-items-center rounded-lg bg-paper text-muted">
                <FileText :size="16" />
              </span>
              <div class="min-w-0 flex-1">
                <p class="truncate font-medium">{{ object.name || object.id }}</p>
                <p class="mt-0.5 truncate text-xs text-muted">
                  {{ object.tagId || object.id }} · {{ object.category || '未分类' }}
                </p>
                <p v-for="m in object.matched" :key="m" class="mt-1 truncate text-xs text-primary">{{ m }}</p>
              </div>
            </div>
            <div class="mt-2 flex gap-2">
              <button
                class="flex-1 rounded-lg border border-line py-1.5 text-sm"
                @click="router.push(`/objects/${encodeURIComponent(object.id)}`)"
              >
                打开
              </button>
              <button class="flex-1 rounded-lg bg-primary-soft py-1.5 text-sm text-primary" @click="appendTo(object)">
                追加记录
              </button>
            </div>
          </div>
        </div>
      </template>

      <button
        class="flex w-full items-center justify-center gap-1 rounded-xl border border-dashed border-line bg-white py-3 text-sm text-primary"
        @click="create"
      >
        <Plus :size="16" /> 新建{{ query ? `「${query}」` : '事物' }}
      </button>
    </div>
  </section>
</template>
