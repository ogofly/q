<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Camera, ChevronRight, Plus, ScanLine, Search } from 'lucide-vue-next'
import { api } from '../lib/api'
import { listDrafts } from '../lib/drafts'
import { dateLabel } from '../lib/format'
import { me } from '../lib/session'
import type { Category, QObject, Todo } from '../lib/types'

const router = useRouter()
const q = ref('')
const categories = ref<Category[]>([])
const todos = ref<Todo[]>([])
const watched = ref<QObject[]>([])
const draftCount = ref(0)

onMounted(async () => {
  try {
    const [cats, myTodos, watchedObjects, drafts] = await Promise.all([
      api.categories(),
      api.todos('mine'),
      api.objects({ watch: true }),
      me.value ? listDrafts(me.value.id).catch(() => []) : Promise.resolve([]),
    ])
    categories.value = cats
    todos.value = myTodos.filter((t) => !t.done)
    watched.value = watchedObjects
    draftCount.value = drafts.length
  } catch {
    // optional home data
  }
})

function openTodo(todo: Todo) {
  const object = todo.objects?.[0]
  if (object) router.push(`/capture?object=${encodeURIComponent(object.id)}&todo=${encodeURIComponent(todo.id)}`)
}

const shownCategories = computed(() => {
  const common = categories.value.filter((c) => c.common)
  const recent = categories.value
    .filter((c) => !c.common)
    .sort((a, b) => b.lastUsedAt - a.lastUsedAt)
  return [...common, ...recent].slice(0, 7)
})

function runSearch() {
  const value = q.value.trim()
  if (value) router.push({ path: '/search', query: { q: value } })
}

function go(path: string) {
  router.push(path)
}
</script>

<template>
  <section class="space-y-6">
    <div class="flex items-start justify-between gap-2">
      <div>
        <h1 class="text-2xl font-semibold">工作台</h1>
        <p class="mt-1 text-sm text-muted">拍照、扫码、记录，然后衔接下一步。</p>
      </div>
      <button class="shrink-0 text-sm text-muted" @click="go('/settings/tags')">标签管理</button>
    </div>

    <form class="flex gap-2" @submit.prevent="runSearch">
      <label class="relative flex-1">
        <Search :size="18" class="absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
        <input
          v-model="q"
          class="w-full rounded-xl border border-line bg-white py-2.5 pl-10 pr-3 outline-none focus:border-primary"
          placeholder="客户、SN、单号、关键词"
          aria-label="搜索"
        />
      </label>
      <button type="submit" class="rounded-xl bg-primary px-4 text-sm font-medium text-white">查找</button>
    </form>

    <button
      v-if="draftCount"
      class="flex w-full items-center justify-between rounded-xl border border-line bg-white px-4 py-2.5 text-sm"
      @click="go('/drafts')"
    >
      <span>继续未提交的记录</span>
      <span class="text-muted">{{ draftCount }} 份</span>
    </button>

    <div class="grid grid-cols-3 gap-2">
      <button
        class="flex flex-col items-center gap-2 rounded-2xl bg-white px-2 py-4 text-sm shadow-sm"
        @click="go('/capture?mode=scan')"
      >
        <ScanLine :size="22" class="text-primary" />
        扫一扫
      </button>
      <button
        class="flex flex-col items-center gap-2 rounded-2xl bg-white px-2 py-4 text-sm shadow-sm"
        @click="go('/capture?mode=photo')"
      >
        <Camera :size="22" class="text-primary" />
        拍照
      </button>
      <button
        class="flex flex-col items-center gap-2 rounded-2xl bg-white px-2 py-4 text-sm shadow-sm"
        @click="go('/capture')"
      >
        <Plus :size="22" class="text-primary" />
        直接记录
      </button>
    </div>

    <section v-if="shownCategories.length" class="space-y-2">
      <div class="flex items-center justify-between">
        <h2 class="text-sm font-medium text-muted">常用分类</h2>
        <button class="flex items-center gap-0.5 text-xs text-muted" @click="go('/objects')">
          更多 <ChevronRight :size="14" />
        </button>
      </div>
      <div class="flex flex-wrap gap-2">
        <button
          v-for="category in shownCategories"
          :key="category.name"
          class="rounded-full border border-line bg-white px-3 py-1.5 text-sm"
          @click="go(`/objects?category=${encodeURIComponent(category.name)}`)"
        >
          {{ category.name }}
        </button>
      </div>
    </section>

    <section class="space-y-2">
      <div class="flex items-center justify-between">
        <h2 class="text-sm font-medium text-muted">待我处理</h2>
        <button v-if="todos.length" class="text-xs text-muted" @click="go('/todos')">查看全部</button>
      </div>
      <div v-if="!todos.length" class="rounded-2xl border border-line bg-white px-4 py-6 text-center text-sm text-muted">
        暂无待处理工作
      </div>
      <div v-else class="overflow-hidden rounded-2xl border border-line bg-white">
        <button
          v-for="todo in todos"
          :key="todo.id"
          class="flex w-full items-start gap-2 border-b border-line px-4 py-3 text-left last:border-0"
          @click="openTodo(todo)"
        >
          <span class="mt-1 h-3 w-3 shrink-0 rounded-full border-2 border-primary" />
          <span class="min-w-0 flex-1">
            <span class="block truncate text-sm font-medium">{{ todo.text }}</span>
            <span class="mt-0.5 block truncate text-xs text-muted">
              {{ todo.objects?.[0]?.name || '关联对象' }}<template v-if="todo.due"> · {{ todo.due }}</template>
            </span>
          </span>
        </button>
      </div>
    </section>

    <section class="space-y-2">
      <h2 class="text-sm font-medium text-muted">我关注的</h2>
      <div v-if="!watched.length" class="rounded-2xl border border-line bg-white px-4 py-6 text-center text-sm text-muted">
        关注事项后，可在这里查看进展
      </div>
      <div v-else class="overflow-hidden rounded-2xl border border-line bg-white">
        <button
          v-for="object in watched"
          :key="object.id"
          class="flex w-full items-center gap-3 border-b border-line px-4 py-3 text-left last:border-0"
          @click="go(`/objects/${encodeURIComponent(object.id)}`)"
        >
          <span class="min-w-0 flex-1 truncate text-sm">{{ object.name || object.id }}</span>
          <span class="shrink-0 text-xs text-muted">{{ dateLabel(object.updatedAt) }}</span>
        </button>
      </div>
    </section>
  </section>
</template>
