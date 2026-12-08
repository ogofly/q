<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Check, Undo2 } from 'lucide-vue-next'
import { api } from '../lib/api'
import type { Todo } from '../lib/types'

const router = useRouter()
const tab = ref<'mine' | 'sent' | 'all'>('mine')
const todos = ref<Todo[]>([])
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    todos.value = await api.todos(tab.value)
  } catch (e) {
    error.value = e instanceof Error ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

function setTab(value: 'mine' | 'sent' | 'all') {
  tab.value = value
  load()
}

async function finish(todo: Todo) {
  try {
    await api.finishTodo(todo.id)
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败'
  }
}

async function reopen(todo: Todo) {
  try {
    await api.reopenTodo(todo.id)
    await load()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '操作失败'
  }
}

function openObject(todo: Todo) {
  const object = todo.objects?.[0]
  if (object) router.push(`/objects/${encodeURIComponent(object.id)}`)
}

function recordResult(todo: Todo) {
  const object = todo.objects?.[0]
  if (object) router.push(`/capture?object=${encodeURIComponent(object.id)}&todo=${encodeURIComponent(todo.id)}`)
}

onMounted(load)
</script>

<template>
  <section class="space-y-4">
    <div>
      <h1 class="text-2xl font-semibold">待办</h1>
      <p class="mt-1 text-sm text-muted">谁需要处理什么，以及交出去的工作。</p>
    </div>

    <div class="flex rounded-xl border border-line bg-white p-1">
      <button
        v-for="item in [
          { key: 'mine', label: '我的待办' },
          { key: 'sent', label: '我交出的' },
          { key: 'all', label: '团队全部' },
        ]"
        :key="item.key"
        class="flex-1 rounded-lg py-1.5 text-sm"
        :class="tab === item.key ? 'bg-primary-soft font-medium text-primary' : 'text-muted'"
        @click="setTab(item.key as 'mine' | 'sent' | 'all')"
      >
        {{ item.label }}
      </button>
    </div>

    <p v-if="error" class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }}</p>

    <div class="overflow-hidden rounded-2xl border border-line bg-white">
      <div v-if="loading" class="px-4 py-10 text-center text-sm text-muted">加载中…</div>
      <div v-else-if="!todos.length" class="px-4 py-10 text-center text-sm text-muted">暂无待办</div>
      <div v-for="todo in todos" :key="todo.id" class="border-b border-line p-3 last:border-0">
        <div class="flex items-start gap-2">
          <button
            class="mt-0.5 grid h-5 w-5 shrink-0 place-items-center rounded-full border-2"
            :class="todo.done ? 'border-primary bg-primary text-white' : 'border-line text-transparent'"
            :title="todo.done ? '重新打开' : '完成待办'"
            @click="todo.done ? reopen(todo) : finish(todo)"
          >
            <Check :size="13" />
          </button>
          <div class="min-w-0 flex-1">
            <p class="text-sm font-medium" :class="todo.done ? 'text-muted line-through' : ''">{{ todo.text }}</p>
            <p class="mt-0.5 text-xs text-muted">
              {{ todo.objects?.[0]?.name || '关联对象' }}
              <template v-if="todo.due"> · 期望 {{ todo.due }}</template>
            </p>
            <div class="mt-2 flex flex-wrap gap-2">
              <button class="rounded-lg border border-line px-2.5 py-1 text-xs" @click="openObject(todo)">查看对象</button>
              <button
                v-if="!todo.done"
                class="rounded-lg bg-primary-soft px-2.5 py-1 text-xs text-primary"
                @click="recordResult(todo)"
              >
                记录处理结果
              </button>
              <button
                v-if="todo.done"
                class="flex items-center gap-1 rounded-lg px-2.5 py-1 text-xs text-muted"
                @click="reopen(todo)"
              >
                <Undo2 :size="12" /> 重新打开
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
