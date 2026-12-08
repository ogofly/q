import { ref } from 'vue'
import { api, ApiError } from './api'
import type { User } from './types'

export const me = ref<User | null>(null)
let loaded = false

export async function ensureSession(force = false): Promise<User | null> {
  if (loaded && !force) return me.value
  try {
    me.value = await api.me()
  } catch (error) {
    if (!(error instanceof ApiError) || error.status !== 401) {
      // network errors also mean "unknown"; treat as logged out for routing
    }
    me.value = null
  }
  loaded = true
  return me.value
}

export async function login(username: string, password: string): Promise<User> {
  const user = await api.login(username, password)
  me.value = user
  loaded = true
  return user
}

export async function logout(): Promise<void> {
  await api.logout()
  me.value = null
  loaded = true
}
