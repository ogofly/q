<script setup lang="ts">
import { onMounted, ref } from 'vue'

const status = ref('尚未检查')
const checking = ref(false)

async function checkHealth() {
  checking.value = true
  try {
    const response = await fetch('/api/health', { cache: 'no-store' })
    if (!response.ok) throw new Error('请求失败')
    const result: { status?: string } = await response.json()
    status.value = result.status === 'ok' ? '后端已连接' : '返回内容异常'
  } catch {
    status.value = '后端未连接，请检查 Go 服务'
  } finally {
    checking.value = false
  }
}

onMounted(checkHealth)
</script>

<template>
  <main class="mx-auto max-w-lg px-5 py-16">
    <h1 class="mb-2 text-4xl font-semibold text-[#245b43]">Q</h1>
    <p class="mb-6 text-lg">轻量事物追踪与团队协作</p>
    <section class="rounded-xl border border-[#e5e9e3] bg-white p-5">
      <p class="font-medium">开发骨架</p>
      <p class="mt-2 text-sm text-[#66736a]">业务功能尚未实现；此页仅验证前后端连接。</p>
      <p class="my-4 text-sm" role="status">{{ checking ? '检查中…' : status }}</p>
      <button type="button" :disabled="checking" class="rounded-lg bg-[#245b43] px-4 py-2 text-sm text-white disabled:opacity-60" @click="checkHealth">重新检查</button>
    </section>
  </main>
</template>
