<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Boxes, FileText, Search } from 'lucide-vue-next'
import { api } from '../lib/api'
import type { QObject } from '../lib/types'

const route = useRoute()
const router = useRouter()
const query = ref(String(route.query.q || ''))
const results = ref<QObject[]>([])
const loading = ref(false)
const error = ref('')

async function run() {
  const value = query.value.trim()
  if (!value) return
  router.replace({ path: '/search', query: { q: value } })
  loading.value = true
  error.value = ''
  try {
    results.value = await api.search(value)
  } catch (e) {
    error.value = e instanceof Error ? e.message : '搜索失败'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (query.value) run()
})
</script>

<template>
  <section class="space-y-4">
    <div>
      <h1 class="text-2xl font-semibold">搜索结果</h1>
      <p class="mt-1 text-sm text-muted">
        {{ query ? `“${query}”` : '输入关键词' }} · {{ results.length }} 项
      </p>
    </div>

    <form class="flex gap-2" @submit.prevent="run">
      <label class="relative flex-1">
        <Search :size="18" class="absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
        <input
          v-model="query"
          class="w-full rounded-xl border border-line bg-white py-2.5 pl-10 pr-3 outline-none focus:border-primary"
          placeholder="客户、SN、单号、关键词"
        />
      </label>
      <button type="submit" class="rounded-xl bg-primary px-4 text-sm font-medium text-white">查找</button>
    </form>

    <p v-if="error" class="rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }}</p>

    <div class="overflow-hidden rounded-2xl border border-line bg-white">
      <div v-if="loading" class="px-4 py-10 text-center text-sm text-muted">搜索中…</div>
      <div v-else-if="!results.length" class="px-4 py-10 text-center text-sm text-muted">
        没有匹配结果，可以直接新建
      </div>
      <button
        v-for="object in results"
        :key="object.id"
        class="flex w-full items-start gap-3 border-b border-line px-4 py-3 text-left last:border-0 hover:bg-paper"
        @click="router.push(`/objects/${encodeURIComponent(object.id)}`)"
      >
        <span class="grid h-10 w-10 shrink-0 place-items-center rounded-lg bg-paper text-muted">
          <Boxes v-if="object.kind === 'item'" :size="18" />
          <FileText v-else :size="18" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="block truncate font-medium">{{ object.name || object.id }}</span>
          <span class="mt-0.5 block truncate text-xs text-muted">
            {{ object.tagId || object.id }} · {{ object.category || '未分类' }}
          </span>
          <span v-for="m in object.matched" :key="m" class="mt-1 block truncate text-xs text-primary">
            {{ m }}
          </span>
        </span>
      </button>
    </div>
  </section>
</template>
