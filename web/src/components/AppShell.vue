<script setup lang="ts">
import { Home, Boxes, ListTodo, LogOut } from 'lucide-vue-next'
import { useRoute, useRouter } from 'vue-router'
import { logout, me } from '../lib/session'

const route = useRoute()
const router = useRouter()

const nav = [
  { to: '/', label: '首页', icon: Home },
  { to: '/objects', label: '事物', icon: Boxes },
  { to: '/todos', label: '待办', icon: ListTodo },
]

function active(to: string): boolean {
  return to === '/' ? route.path === '/' : route.path === to || route.path.startsWith(`${to}/`)
}

async function signOut() {
  await logout()
  await router.replace('/login')
}
</script>

<template>
  <div class="min-h-dvh bg-paper text-ink">
    <header class="sticky top-0 z-20 border-b border-line bg-paper/95 backdrop-blur">
      <div class="mx-auto flex max-w-3xl items-center gap-3 px-4 py-3">
        <router-link to="/" class="flex items-center gap-2">
          <span class="grid h-8 w-8 place-items-center rounded-lg bg-primary font-semibold text-white">Q</span>
          <span class="font-semibold">事物协作</span>
        </router-link>
        <nav class="ml-4 hidden gap-1 sm:flex">
          <router-link
            v-for="item in nav"
            :key="item.to"
            :to="item.to"
            class="rounded-lg px-3 py-1.5 text-sm"
            :class="active(item.to) ? 'bg-white text-primary shadow-sm' : 'text-muted hover:bg-white'"
          >
            {{ item.label }}
          </router-link>
        </nav>
        <div class="ml-auto flex items-center gap-2 text-sm text-muted">
          <span class="hidden sm:inline">{{ me?.name }}</span>
          <button
            class="grid h-9 w-9 place-items-center rounded-lg border border-line bg-white"
            title="退出登录"
            @click="signOut"
          >
            <LogOut :size="16" />
          </button>
        </div>
      </div>
    </header>

    <main class="mx-auto max-w-3xl px-4 pb-24 pt-4 sm:pb-10">
      <slot />
    </main>

    <nav class="fixed inset-x-0 bottom-0 z-20 border-t border-line bg-white/95 backdrop-blur sm:hidden">
      <div class="mx-auto flex max-w-3xl">
        <router-link
          v-for="item in nav"
          :key="item.to"
          :to="item.to"
          class="flex flex-1 flex-col items-center gap-1 py-2 text-xs"
          :class="active(item.to) ? 'text-primary' : 'text-muted'"
        >
          <component :is="item.icon" :size="20" />
          {{ item.label }}
        </router-link>
      </div>
    </nav>
  </div>
</template>
