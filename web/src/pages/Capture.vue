<script setup lang="ts">
import { useRouter } from 'vue-router'
import { ArrowLeft } from 'lucide-vue-next'

const router = useRouter()
</script>

<template>
  <section class="space-y-4">
    <button class="flex items-center gap-1 text-sm text-muted" @click="router.back()">
      <ArrowLeft :size="16" /> 返回
    </button>
    <div class="rounded-2xl border border-line bg-white px-4 py-10 text-center">
      <h1 class="font-medium">记录编辑器</h1>
      <p class="mt-2 text-sm text-muted">正在接入拍照、识别、信息填写与交接。</p>
    </div>
  </section>
</template>
