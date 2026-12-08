<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import QRCode from 'qrcode'
import { Printer } from 'lucide-vue-next'
import { api } from '../lib/api'
import { me } from '../lib/session'

const count = ref(12)
const codes = ref<string[]>([])
const qrs = ref<Record<string, string>>({})
const busy = ref(false)
const error = ref('')

const storageKey = computed(() => `q-tags-${me.value?.id || ''}`)

async function buildQRs() {
  for (const code of codes.value) {
    if (qrs.value[code]) continue
    qrs.value[code] = await QRCode.toDataURL(code, { margin: 1, width: 240, errorCorrectionLevel: 'M' })
  }
}

function load() {
  try {
    const raw = localStorage.getItem(storageKey.value)
    codes.value = raw ? (JSON.parse(raw) as string[]) : []
  } catch {
    codes.value = []
  }
  buildQRs()
}

function persist() {
  try {
    localStorage.setItem(storageKey.value, JSON.stringify(codes.value))
  } catch {
    // recent tags are a convenience only
  }
}

async function generate() {
  busy.value = true
  error.value = ''
  try {
    const result = await api.createTags(count.value)
    codes.value = [...result.codes, ...codes.value].slice(0, 200)
    persist()
    await buildQRs()
  } catch (e) {
    error.value = e instanceof Error ? e.message : '生成失败'
  } finally {
    busy.value = false
  }
}

function printPage() {
  window.print()
}

function clearRecent() {
  if (!confirm('清空本机保存的标签记录？已贴出的标签不受影响。')) return
  codes.value = []
  qrs.value = {}
  persist()
}

onMounted(load)
</script>

<template>
  <section class="space-y-4">
    <div class="flex items-start justify-between gap-2">
      <div>
        <h1 class="text-2xl font-semibold">标签管理</h1>
        <p class="mt-1 text-sm text-muted">标签就是一个以 T 开头的编号，打印后贴到物品上。</p>
      </div>
      <button class="no-print flex items-center gap-1 rounded-xl border border-line bg-white px-3 py-2 text-sm" @click="printPage">
        <Printer :size="15" /> 打印
      </button>
    </div>

    <div class="no-print flex flex-wrap items-center gap-2 rounded-2xl border border-line bg-white p-3">
      <label class="flex items-center gap-2 text-sm">
        数量
        <input v-model.number="count" type="number" min="1" max="100" class="w-20 rounded-lg border border-line px-2 py-1.5" />
      </label>
      <button
        class="rounded-xl bg-primary px-3 py-2 text-sm font-medium text-white disabled:opacity-60"
        :disabled="busy"
        @click="generate"
      >
        {{ busy ? '生成中…' : '生成新标签' }}
      </button>
      <button v-if="codes.length" class="text-sm text-muted" @click="clearRecent">清空本机记录</button>
    </div>

    <p v-if="error" class="no-print rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{{ error }}</p>

    <div v-if="!codes.length" class="no-print rounded-2xl border border-line bg-white px-4 py-10 text-center text-sm text-muted">
      还没有生成标签
    </div>
    <div v-else class="print-area grid grid-cols-2 gap-3 sm:grid-cols-3">
      <div
        v-for="code in codes"
        :key="code"
        class="flex flex-col items-center gap-2 rounded-2xl border border-line bg-white p-3"
      >
        <img v-if="qrs[code]" :src="qrs[code]" :alt="code" class="h-28 w-28" />
        <span class="font-mono text-sm tracking-wide">{{ code }}</span>
      </div>
    </div>
  </section>
</template>
