<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ApiError } from '../lib/api'
import { login } from '../lib/session'

const username = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)
const route = useRoute()
const router = useRouter()

async function submit() {
  error.value = ''
  if (!username.value.trim() || !password.value) {
    error.value = '请输入账号和密码'
    return
  }
  busy.value = true
  try {
    await login(username.value.trim(), password.value)
    await router.replace(String(route.query.redirect || '/'))
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : '无法连接服务器'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="grid min-h-dvh place-items-center bg-primary px-5 text-white">
    <div class="w-full max-w-sm">
      <div class="mb-8">
        <div class="mb-4 grid h-12 w-12 place-items-center rounded-xl bg-white/15 text-xl font-semibold">Q</div>
        <h1 class="text-2xl font-semibold leading-snug">每一件事，每一样物，<br />都有迹可循。</h1>
        <p class="mt-3 text-sm text-white/70">扫码、拍照、记录、交接。让零散工作自然衔接。</p>
      </div>

      <form class="space-y-3 rounded-2xl bg-white/10 p-4" @submit.prevent="submit">
        <label class="block">
          <span class="mb-1 block text-xs text-white/70">账号</span>
          <input
            v-model="username"
            autocomplete="username"
            class="w-full rounded-xl border border-white/20 bg-white/10 px-3 py-2.5 text-white placeholder-white/40 outline-none focus:border-white/50"
            placeholder="请输入账号"
          />
        </label>
        <label class="block">
          <span class="mb-1 block text-xs text-white/70">密码</span>
          <input
            v-model="password"
            type="password"
            autocomplete="current-password"
            class="w-full rounded-xl border border-white/20 bg-white/10 px-3 py-2.5 text-white placeholder-white/40 outline-none focus:border-white/50"
            placeholder="请输入密码"
          />
        </label>
        <p v-if="error" class="text-sm text-red-200">{{ error }}</p>
        <button
          type="submit"
          :disabled="busy"
          class="w-full rounded-xl bg-white py-2.5 font-medium text-primary disabled:opacity-70"
        >
          {{ busy ? '登录中…' : '登录' }}
        </button>
      </form>
      <p class="mt-4 text-center text-xs text-white/50">内部使用 · 账号由管理员通过命令创建</p>
    </div>
  </div>
</template>
