<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Trash2 } from 'lucide-vue-next'
import { dateLabel } from '../lib/format'
import { deleteDraft, listDrafts, type Draft } from '../lib/drafts'
import { me } from '../lib/session'

const router = useRouter()
const drafts = ref<Draft[]>([])
const loading = ref(true)

async function load() {
  loading.value = true
  try {
    drafts.value = me.value ? await listDrafts(me.value.id) : []
  } finally {
    loading.value = false
  }
}

async function remove(draft: Draft) {
  if (!confirm('丢弃这份未提交的内容？')) return
  await deleteDraft(draft.id)
  await load()
}

onMounted(load)
</script>

<template>
  <section class="space-y-4">
    <div>
      <h1 class="text-2xl font-semibold">未提交的内容</h1>
      <p class="mt-1 text-sm text-muted">草稿只保存在这台设备，并按账号隔离。</p>
    </div>

    <div v-if="loading" class="py-10 text-center text-sm text-muted">加载中…</div>
    <div v-else-if="!drafts.length" class="rounded-2xl border border-line bg-white px-4 py-10 text-center text-sm text-muted">
      没有草稿
    </div>
    <div v-else class="overflow-hidden rounded-2xl border border-line bg-white">
      <div v-for="draft in drafts" :key="draft.id" class="border-b border-line p-3 last:border-0">
        <p class="truncate font-medium">
          {{ draft.title || draft.name || draft.tagId || '未命名记录' }}
        </p>
        <p class="mt-0.5 text-xs text-muted">
          {{ draft.photos.length }} 张图片 · {{ draft.kv.filter((r) => r.value).length }} 项信息 ·
          {{ dateLabel(draft.updatedAt) }}
        </p>
        <div class="mt-2 flex gap-2">
          <button
            class="rounded-lg bg-primary px-3 py-1.5 text-sm text-white"
            @click="router.push(`/capture?draft=${encodeURIComponent(draft.id)}`)"
          >
            继续填写
          </button>
          <button
            class="flex items-center gap-1 rounded-lg border border-line px-3 py-1.5 text-sm text-muted"
            @click="remove(draft)"
          >
            <Trash2 :size="13" /> 丢弃
          </button>
        </div>
      </div>
    </div>
  </section>
</template>
