import type { Category, ObjectKind, Photo, Pin, QObject, RecordItem, Region, Template, Todo, User } from './types'

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(path, { credentials: 'same-origin', ...init })
  if (!res.ok) {
    let message = `请求失败（${res.status}）`
    try {
      const body = (await res.json()) as { error?: string }
      if (body?.error) message = body.error
    } catch {
      // keep the status message
    }
    throw new ApiError(res.status, message)
  }
  if (res.status === 204) return undefined as T
  return (await res.json()) as T
}

function json(body: unknown): RequestInit {
  return { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }
}

export interface ObjectPatch {
  kind?: ObjectKind
  category?: string
  name?: string
  tagId?: string
  closed?: boolean
  kv?: { key: string; value: string; color?: string }[]
}

export const api = {
  me: () => request<User>('/api/me'),
  login: (username: string, password: string) =>
    request<User>('/api/login', { method: 'POST', ...json({ username, password }) }),
  logout: () => request<void>('/api/logout', { method: 'POST' }),

  objects: (params: { kind?: string; category?: string; watch?: boolean } = {}) => {
    const query = new URLSearchParams()
    if (params.kind) query.set('kind', params.kind)
    if (params.category) query.set('category', params.category)
    if (params.watch) query.set('watch', '1')
    const suffix = query.toString()
    return request<QObject[]>(`/api/objects${suffix ? `?${suffix}` : ''}`)
  },
  object: (id: string) => request<QObject>(`/api/objects/${encodeURIComponent(id)}`),
  createObject: (body: {
    kind: string
    category?: string
    name?: string
    tagId?: string
    kv?: { key: string; value: string; color?: string }[]
  }) => request<QObject>('/api/objects', { method: 'POST', ...json(body) }),
  updateObject: (id: string, patch: ObjectPatch) =>
    request<QObject>(`/api/objects/${encodeURIComponent(id)}`, { method: 'PATCH', ...json(patch) }),
  addPins: (id: string, pins: Pin[]) =>
    request<QObject>(`/api/objects/${encodeURIComponent(id)}/pins`, { method: 'PUT', ...json({ pins }) }),
  relate: (id: string, otherId: string) =>
    request<void>(`/api/objects/${encodeURIComponent(id)}/relations`, { method: 'POST', ...json({ otherId }) }),
  unrelate: (id: string, otherId: string) =>
    request<void>(`/api/objects/${encodeURIComponent(id)}/relations/${encodeURIComponent(otherId)}`, {
      method: 'DELETE',
    }),

  search: (q: string) => request<QObject[]>(`/api/search?q=${encodeURIComponent(q)}`),
  categories: () => request<Category[]>('/api/categories'),
  users: () => request<User[]>('/api/users'),

  template: (scope: string) => request<Template>(`/api/templates?scope=${encodeURIComponent(scope)}`),
  saveTemplate: (body: { scope: string; common?: { key: string; color?: string }[]; recent?: { key: string; color?: string }[] }) =>
    request<Template>('/api/templates', { method: 'POST', ...json(body) }),

  todos: (filter: string) => request<Todo[]>(`/api/todos?filter=${encodeURIComponent(filter)}`),
  todosForObject: (id: string) => request<Todo[]>(`/api/todos?object=${encodeURIComponent(id)}`),
  createTodo: (body: {
    text: string
    to: string
    due?: string
    action?: string
    targetObjectId?: string
    objectIds: string[]
  }) => request<Todo>('/api/todos', { method: 'POST', ...json(body) }),
  finishTodo: (id: string) => request<Todo>(`/api/todos/${encodeURIComponent(id)}/done`, { method: 'POST' }),
  reopenTodo: (id: string) => request<Todo>(`/api/todos/${encodeURIComponent(id)}/reopen`, { method: 'POST' }),
  createTags: (count: number) => request<{ codes: string[] }>('/api/tags', { method: 'POST', ...json({ count }) }),
  setWatch: (id: string, on: boolean) =>
    request<void>(`/api/objects/${encodeURIComponent(id)}/watch`, { method: 'PUT', ...json({ on }) }),

  records: (objectId: string) =>
    request<RecordItem[]>(`/api/objects/${encodeURIComponent(objectId)}/records`),
  submitRecord: (form: FormData) => request<RecordItem>('/api/records', { method: 'POST', body: form }),

  photoUrl: (photo: Photo | string) =>
    `/api/photos/${encodeURIComponent(typeof photo === 'string' ? photo : photo.id)}`,
  regions: (photoId: string) => request<Region[]>(`/api/photos/${encodeURIComponent(photoId)}/regions`),
  addRegions: (photoId: string, regions: Partial<Region>[]) =>
    request<Region[]>(`/api/photos/${encodeURIComponent(photoId)}/regions`, {
      method: 'POST',
      ...json({ regions }),
    }),
  deleteRegion: (regionId: string) =>
    request<void>(`/api/regions/${encodeURIComponent(regionId)}`, { method: 'DELETE' }),
}
