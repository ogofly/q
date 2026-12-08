<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, Boxes, Copy, FileText, Plus } from 'lucide-vue-next'
import { api } from '../lib/api'
import { copyText, fullDate, onColor } from '../lib/format'
import type { Photo, QObject, RecordItem } from '../lib/types'

const route = useRoute()
const router = useRouter()
const object = ref<QObject | null>(null)
const records = ref<RecordItem[]>([])
const userNames = ref<Record<string, string>>({})
const error = ref('')
const loading = ref(false)
const preview = ref<Photo | null>(null)
const copied = ref('')

const id = computed(() => String(route.params.id))

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [detail, list, users] = await Promise.all([
      api.object(id.value),
      api.records(id.value),
      api.users(),
    ])
    object.value = detail
    records.value = list
    userNames.value = Object.fromEntries(users.map((u) => [u.id, u.name]))
  } catch (e) {
    error.value = e instanceof Error ? e.message : '加载失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(id, load)

function userName(userId: string): string {
  return userNames.value[userId] || userId
}

async function copy(value: string) {
  if (await copyText(value)) {
    copied.value = value
    window.setTimeout(() => (copied.value = ''), 1200)
  }
}

function addRecord() {
  if (!object.value) return
  router.push(`/capture?object=${encodeURIComponent(object.value.id)}`)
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
        <button
          class="flex shrink-0 items-center gap-1 rounded-xl bg-primary px-3 py-2 text-sm font-medium text-white"
          @click="addRecord"
        >
          <Plus :size="16" /> 记录
        </button>
      </div>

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

    <p v-if="copied" class="fixed bottom-24 left-1/2 z-40 -translate-x-1/2 rounded-full bg-ink px-4 py-2 text-xs text-white sm:bottom-8">
      已复制
    </p>
  </section>
</template>
