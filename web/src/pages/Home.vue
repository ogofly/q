<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Camera, ChevronRight, Plus, ScanLine, Search } from 'lucide-vue-next'
import { api } from '../lib/api'
import type { Category } from '../lib/types'

const router = useRouter()
const q = ref('')
const categories = ref<Category[]>([])

onMounted(async () => {
  try {
    categories.value = await api.categories()
  } catch {
    // categories are optional on the home page
  }
})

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
    <div>
      <h1 class="text-2xl font-semibold">工作台</h1>
      <p class="mt-1 text-sm text-muted">拍照、扫码、记录，然后衔接下一步。</p>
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
      <h2 class="text-sm font-medium text-muted">待我处理</h2>
      <div class="rounded-2xl border border-line bg-white px-4 py-6 text-center text-sm text-muted">
        暂无待处理工作
      </div>
    </section>

    <section class="space-y-2">
      <h2 class="text-sm font-medium text-muted">我关注的</h2>
      <div class="rounded-2xl border border-line bg-white px-4 py-6 text-center text-sm text-muted">
        关注事项后，可在这里查看进展
      </div>
    </section>
  </section>
</template>
