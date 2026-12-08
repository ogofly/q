<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Boxes, FileText, Plus } from 'lucide-vue-next'
import { api } from '../lib/api'
import { dateLabel } from '../lib/format'
import type { QObject } from '../lib/types'

const router = useRouter()
const route = useRoute()
const tab = ref<'all' | 'case' | 'item'>('all')
const category = ref(String(route.query.category || ''))
const objects = ref<QObject[]>([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    objects.value = await api.objects({
      kind: tab.value === 'all' ? undefined : tab.value,
      category: category.value || undefined,
    })
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(tab, load)
watch(
  () => route.query.category,
  (value) => {
    category.value = String(value || '')
    load()
  },
)

function setTab(key: 'all' | 'case' | 'item') {
  tab.value = key
}

function open(object: QObject) {
  router.push(`/objects/${encodeURIComponent(object.id)}`)
}

function clearCategory() {
  category.value = ''
  router.replace('/objects')
  load()
}
</script>

<template>
  <section class="space-y-4">
    <div class="flex items-start gap-3">
      <div class="flex-1">
        <h1 class="text-2xl font-semibold">事与物</h1>
        <p class="mt-1 text-sm text-muted">物品与事项共用一个列表。</p>
      </div>
      <button
        class="flex items-center gap-1 rounded-xl bg-primary px-3 py-2 text-sm font-medium text-white"
        @click="router.push('/capture')"
      >
        <Plus :size="16" /> 新建
      </button>
    </div>

    <div class="flex items-center gap-2">
      <div class="flex flex-1 rounded-xl border border-line bg-white p-1">
        <button
          v-for="item in [
            { key: 'all', label: '全部' },
            { key: 'case', label: '事项' },
            { key: 'item', label: '物品' },
          ]"
          :key="item.key"
          class="flex-1 rounded-lg py-1.5 text-sm"
          :class="tab === item.key ? 'bg-primary-soft font-medium text-primary' : 'text-muted'"
          @click="setTab(item.key as 'all' | 'case' | 'item')"
        >
          {{ item.label }}
        </button>
      </div>
      <button
        v-if="category"
        class="rounded-xl border border-line bg-white px-3 py-2 text-sm text-muted"
        @click="clearCategory"
      >
        {{ category }} ✕
      </button>
    </div>

    <div class="overflow-hidden rounded-2xl border border-line bg-white">
      <div v-if="loading" class="px-4 py-10 text-center text-sm text-muted">加载中…</div>
      <div v-else-if="!objects.length" class="px-4 py-10 text-center text-sm text-muted">暂无对象</div>
      <button
        v-for="object in objects"
        :key="object.id"
        class="flex w-full items-center gap-3 border-b border-line px-4 py-3 text-left last:border-0 hover:bg-paper"
        @click="open(object)"
      >
        <span class="grid h-10 w-10 shrink-0 place-items-center rounded-lg bg-paper text-muted">
          <Boxes v-if="object.kind === 'item'" :size="18" />
          <FileText v-else :size="18" />
        </span>
        <span class="min-w-0 flex-1">
          <span class="flex items-center gap-2">
            <span class="truncate font-medium">{{ object.name || object.id }}</span>
            <span
              v-if="object.closed"
              class="shrink-0 rounded-full bg-paper px-2 py-0.5 text-xs text-muted"
            >
              已结束
            </span>
          </span>
          <span class="mt-0.5 block truncate text-xs text-muted">
            {{ object.tagId || object.id }} · {{ object.category || '未分类' }}
          </span>
        </span>
        <span class="shrink-0 text-xs text-muted">{{ dateLabel(object.updatedAt) }}</span>
      </button>
    </div>
  </section>
</template>
