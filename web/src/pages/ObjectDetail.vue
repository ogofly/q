<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  ArrowLeft,
  Boxes,
  Check,
  Copy,
  Eye,
  EyeOff,
  FileText,
  ListTodo,
  Plus,
  UserPlus,
  X,
} from 'lucide-vue-next'
import { api } from '../lib/api'
import { copyText, fullDate, onColor } from '../lib/format'
import { me } from '../lib/session'
import type { Photo, QObject, RecordItem, Todo, User } from '../lib/types'

const route = useRoute()
const router = useRouter()
const object = ref<QObject | null>(null)
const records = ref<RecordItem[]>([])
const todos = ref<Todo[]>([])
const users = ref<User[]>([])
const error = ref('')
const loading = ref(false)
const preview = ref<Photo | null>(null)
const copied = ref('')

const handoff = ref(false)
const handoffTo = ref('')
const handoffText = ref('')
const handoffDue = ref('')
const handoffBusy = ref(false)

const id = computed(() => String(route.params.id))
const watching = computed(() => object.value?.watchers?.includes(me.value?.id || '') ?? false)
const openTodos = computed(() => todos.value.filter((t) => !t.done))
const doneTodos = computed(() => todos.value.filter((t) => t.done))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [detail, list, people, objectTodos] = await Promise.all([
      api.object(id.value),
      api.records(id.value),
      api.users(),
      api.todosForObject(id.value),
    ])
    object.value = detail
    records.value = list
    users.value = people
    todos.value = objectTodos
  } catch (e) {
    error.value = e instanceof Error ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(id, load)

function userName(userId: string): string {
  return users.value.find((u) => u.id === userId)?.name || userId
}

async function copy(value: string) {
  if (await copyText(value)) {
    copied.value = value
    window.setTimeout(() => (copied.value = ''), 1200)
  }
}

function addRecord(todo?: Todo) {
  if (!object.value) return
  const query = todo ? `&todo=${encodeURIComponent(todo.id)}` : ''
  router.push(`/capture?object=${encodeURIComponent(object.value.id)}${query}`)
}

async function toggleWatch() {
  if (!object.value) return
  try {
    await api.setWatch(object.value.id, !watching.value)
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败'
  }
}

async function toggleClosed() {
  if (!object.value) return
  const closing = !object.value.closed
  if (closing && openTodos.value.length && !confirm('仍有关联待办未完成，确定结束事项？')) return
  try {
    await api.updateObject(object.value.id, { closed: closing })
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败'
  }
}

function startHandoff() {
  handoff.value = true
  handoffTo.value = ''
  handoffText.value = ''
  handoffDue.value = ''
}

async function submitHandoff() {
  if (!object.value) return
  if (!handoffTo.value || !handoffText.value.trim()) {
    error.value = '请选择人员并填写需要处理的事情'
    return
  }
  handoffBusy.value = true
  error.value = ''
  try {
    await api.createTodo({
      text: handoffText.value.trim(),
      to: handoffTo.value,
      due: handoffDue.value,
      objectIds: [object.value.id],
      targetObjectId: object.value.id,
    })
    handoff.value = false
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '交接失败'
  } finally {
    handoffBusy.value = false
  }
}

async function finish(todo: Todo) {
  try {
    await api.finishTodo(todo.id)
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败'
  }
}
</script>

<template>
  <section class="space-y-4">
    <button class="flex items-center gap-1 text-sm text-muted" @click="router.back()">
      <ArrowLeft :size="16" /> 返回
    </button>

    <p v-if="error" class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }}</p>
    <p v-else-if="loading" class="py-10 text-center text-sm text-muted">加载中…</p>

    <template v-else-if="object">
      <div class="flex items-start gap-3">
        <span class="grid h-12 w-12 shrink-0 place-items-center rounded-xl bg-white text-primary shadow-sm">
          <Boxes v-if="object.kind === 'item'" :size="22" />
          <FileText v-else :size="22" />
        </span>
        <div class="min-w-0 flex-1">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="text-xl font-semibold">{{ object.name || object.id }}</h1>
            <span v-if="object.closed" class="rounded-full bg-white px-2 py-0.5 text-xs text-muted">已结束</span>
          </div>
          <p class="mt-1 text-xs text-muted">
            {{ object.kind === 'item' ? '物品' : object.kind === 'case' ? '事项' : '未分类' }} ·
            {{ object.tagId || object.id }} · {{ object.category || '未分类' }}
          </p>
        </div>
        <div class="flex shrink-0 gap-1">
          <button
            class="grid h-10 w-10 place-items-center rounded-xl border border-line bg-white"
            :title="watching ? '取消关注' : '关注'"
            @click="toggleWatch"
          >
            <EyeOff v-if="watching" :size="18" :class="watching ? 'text-primary' : ''" />
            <Eye v-else :size="18" />
          </button>
          <button
            class="flex items-center gap-1 rounded-xl bg-primary px-3 py-2 text-sm font-medium text-white"
            @click="addRecord()"
          >
            <Plus :size="16" /> 记录
          </button>
        </div>
      </div>

      <div class="flex flex-wrap gap-2">
        <button class="flex items-center gap-1 rounded-lg border border-line bg-white px-3 py-1.5 text-sm" @click="startHandoff">
          <UserPlus :size="14" /> 交给他人
        </button>
        <button
          v-if="object.kind === 'case'"
          class="rounded-lg border border-line bg-white px-3 py-1.5 text-sm"
          @click="toggleClosed"
        >
          {{ object.closed ? '重新打开' : '结束事项' }}
        </button>
      </div>

      <section class="rounded-2xl border border-line bg-white p-4">
        <div class="mb-2 flex items-center justify-between">
          <h2 class="flex items-center gap-1 text-sm font-medium text-muted">
            <ListTodo :size="15" /> 待办
          </h2>
          <span class="text-xs text-muted">{{ openTodos.length }} 项未完成</span>
        </div>
        <p v-if="!openTodos.length" class="py-1 text-sm text-muted">暂无未完成待办</p>
        <div v-for="todo in openTodos" :key="todo.id" class="border-b border-line py-2 last:border-0">
          <div class="flex items-start gap-2">
            <button
              class="mt-0.5 grid h-5 w-5 shrink-0 place-items-center rounded-full border-2 border-line text-transparent"
              title="完成待办"
              @click="finish(todo)"
            >
              <Check :size="13" />
            </button>
            <div class="min-w-0 flex-1">
              <p class="text-sm">{{ todo.text }}</p>
              <p class="mt-0.5 text-xs text-muted">
                {{ userName(todo.to) }}<template v-if="todo.due"> · 期望 {{ todo.due }}</template>
              </p>
              <button class="mt-1 text-xs text-primary" @click="addRecord(todo)">记录处理结果</button>
            </div>
          </div>
        </div>
        <p v-if="doneTodos.length" class="mt-2 text-xs text-muted">已完成 {{ doneTodos.length }} 项</p>
      </section>

      <section v-if="object.pins?.length" class="rounded-2xl border border-line bg-white p-4">
        <h2 class="mb-2 text-sm font-medium text-muted">关键信息</h2>
        <div v-for="(pin, i) in object.pins" :key="i" class="flex items-center gap-2 py-1 text-sm">
          <span class="w-24 shrink-0 text-muted">{{ pin.key }}</span>
          <span class="min-w-0 flex-1 break-all">{{ pin.value }}</span>
          <button class="text-muted" title="复制" @click="copy(pin.value)">
            <Copy :size="14" />
          </button>
        </div>
      </section>

      <section class="rounded-2xl border border-line bg-white p-4">
        <h2 class="mb-2 text-sm font-medium text-muted">基本信息</h2>
        <div v-if="!object.kv?.length" class="py-2 text-sm text-muted">暂无属性</div>
        <div
          v-for="(row, i) in object.kv"
          :key="i"
          class="flex items-start gap-2 rounded-lg px-2 py-1.5 text-sm"
          :style="row.color ? { backgroundColor: row.color, color: onColor(row.color) } : {}"
        >
          <span class="w-24 shrink-0 opacity-70">{{ row.key || '—' }}</span>
          <span class="min-w-0 flex-1 whitespace-pre-wrap break-words">{{ row.value }}</span>
          <button class="opacity-60" title="复制" @click="copy(row.value)">
            <Copy :size="14" />
          </button>
        </div>
      </section>

      <section v-if="object.related?.length" class="rounded-2xl border border-line bg-white p-4">
        <h2 class="mb-2 text-sm font-medium text-muted">关联事物</h2>
        <button
          v-for="ref in object.related"
          :key="ref.id"
          class="flex w-full items-center gap-2 border-b border-line py-2 text-left text-sm last:border-0"
          @click="router.push(`/objects/${encodeURIComponent(ref.id)}`)"
        >
          <span class="min-w-0 flex-1 truncate">{{ ref.name || ref.id }}</span>
          <span class="shrink-0 text-xs text-muted">{{ ref.tagId || ref.id }}</span>
        </button>
      </section>

      <section v-if="object.watchers?.length" class="rounded-2xl border border-line bg-white p-4">
        <h2 class="mb-2 text-sm font-medium text-muted">关注人</h2>
        <div class="flex flex-wrap gap-1.5">
          <span
            v-for="watcher in object.watchers"
            :key="watcher"
            class="rounded-full bg-paper px-2.5 py-1 text-xs text-muted"
          >
            {{ userName(watcher) }}
          </span>
        </div>
      </section>

      <section class="space-y-2">
        <h2 class="text-sm font-medium text-muted">历史记录</h2>
        <div v-if="!records.length" class="rounded-2xl border border-line bg-white px-4 py-8 text-center text-sm text-muted">
          还没有记录
        </div>
        <article
          v-for="record in records"
          :key="record.id"
          class="rounded-2xl border border-line bg-white p-4"
        >
          <div class="flex items-baseline justify-between gap-2">
            <h3 v-if="record.title" class="font-medium">{{ record.title }}</h3>
            <span class="text-xs text-muted">{{ userName(record.createdBy) }} · {{ fullDate(record.createdAt) }}</span>
          </div>
          <div v-if="record.kv?.length" class="mt-2 space-y-1">
            <div
              v-for="(row, i) in record.kv"
              :key="i"
              class="flex items-start gap-2 rounded-lg px-2 py-1 text-sm"
              :style="row.color ? { backgroundColor: row.color, color: onColor(row.color) } : {}"
            >
              <span class="w-24 shrink-0 opacity-70">{{ row.key || '—' }}</span>
              <span class="min-w-0 flex-1 whitespace-pre-wrap break-words">{{ row.value }}</span>
            </div>
          </div>
          <div v-if="record.photos?.length" class="mt-2 flex flex-wrap gap-2">
            <button
              v-for="photo in record.photos"
              :key="photo.id"
              class="h-20 w-20 overflow-hidden rounded-lg border border-line"
              @click="preview = photo"
            >
              <img :src="api.photoUrl(photo)" alt="记录图片" class="h-full w-full object-cover" loading="lazy" />
            </button>
          </div>
        </article>
      </section>
    </template>

    <div
      v-if="preview"
      class="fixed inset-0 z-50 grid place-items-center bg-black/80 p-4"
      @click.self="preview = null"
    >
      <img :src="api.photoUrl(preview)" alt="图片" class="max-h-full max-w-full rounded-lg object-contain" />
      <button
        class="absolute right-4 top-4 grid h-10 w-10 place-items-center rounded-full bg-white/20 text-white"
        @click="preview = null"
      >
        ✕
      </button>
    </div>

    <div v-if="handoff" class="fixed inset-0 z-50 grid place-items-center bg-black/50 p-4" @click.self="handoff = false">
      <div class="w-full max-w-sm space-y-3 rounded-2xl bg-white p-4">
        <div class="flex items-center justify-between">
          <h2 class="font-medium">交给他人</h2>
          <button class="text-muted" @click="handoff = false"><X :size="18" /></button>
        </div>
        <label class="block text-sm">
          <span class="mb-1 block text-xs text-muted">交给谁</span>
          <select v-model="handoffTo" class="w-full rounded-lg border border-line px-2 py-2">
            <option value="">选择人员</option>
            <option v-for="user in users" :key="user.id" :value="user.id">{{ user.name }} · {{ user.role }}</option>
          </select>
        </label>
        <label class="block text-sm">
          <span class="mb-1 block text-xs text-muted">接下来需要做什么</span>
          <textarea v-model="handoffText" rows="3" class="w-full rounded-lg border border-line px-2 py-2" placeholder="例如：调试完成后打包寄回" />
        </label>
        <label class="block text-sm">
          <span class="mb-1 block text-xs text-muted">期望完成时间（可选）</span>
          <input v-model="handoffDue" type="date" class="w-full rounded-lg border border-line px-2 py-2" />
        </label>
        <button
          class="w-full rounded-xl bg-primary py-2.5 text-sm font-medium text-white disabled:opacity-60"
          :disabled="handoffBusy"
          @click="submitHandoff"
        >
          {{ handoffBusy ? '提交中…' : '确认交接' }}
        </button>
      </div>
    </div>

    <p v-if="copied" class="fixed bottom-24 left-1/2 z-40 -translate-x-1/2 rounded-full bg-ink px-4 py-2 text-xs text-white sm:bottom-8">
      已复制
    </p>
  </section>
</template>
