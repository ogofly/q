import type { KV, ObjectKind } from './types'

export interface DraftPhoto {
  name: string
  type: string
  blob: Blob
}

export interface Draft {
  id: string
  userId: string
  updatedAt: number
  objectId?: string
  todoId?: string
  kind: ObjectKind
  name: string
  category: string
  tagId: string
  title: string
  kv: KV[]
  photos: DraftPhoto[]
  extraIds: string[]
}

const DB_NAME = 'q-drafts'
const STORE = 'drafts'
let dbPromise: Promise<IDBDatabase> | null = null

function openDB(): Promise<IDBDatabase> {
  if (!dbPromise) {
    dbPromise = new Promise((resolve, reject) => {
      const req = indexedDB.open(DB_NAME, 1)
      req.onupgradeneeded = () => {
        const db = req.result
        if (!db.objectStoreNames.contains(STORE)) {
          db.createObjectStore(STORE, { keyPath: 'id' }).createIndex('userId', 'userId')
        }
      }
      req.onsuccess = () => resolve(req.result)
      req.onerror = () => reject(req.error)
    })
  }
  return dbPromise
}

function request<T>(req: IDBRequest<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    req.onsuccess = () => resolve(req.result)
    req.onerror = () => reject(req.error)
  })
}

export async function putDraft(draft: Draft): Promise<void> {
  const db = await openDB()
  await new Promise<void>((resolve, reject) => {
    const tx = db.transaction(STORE, 'readwrite')
    tx.objectStore(STORE).put(draft)
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error)
  })
}

export async function listDrafts(userId: string): Promise<Draft[]> {
  const db = await openDB()
  const index = db.transaction(STORE, 'readonly').objectStore(STORE).index('userId')
  const drafts = await request<Draft[]>(index.getAll(userId))
  return drafts.sort((a, b) => b.updatedAt - a.updatedAt)
}

export async function getDraft(id: string): Promise<Draft | undefined> {
  const db = await openDB()
  return request<Draft | undefined>(db.transaction(STORE, 'readonly').objectStore(STORE).get(id))
}

export async function deleteDraft(id: string): Promise<void> {
  const db = await openDB()
  await new Promise<void>((resolve, reject) => {
    const tx = db.transaction(STORE, 'readwrite')
    tx.objectStore(STORE).delete(id)
    tx.oncomplete = () => resolve()
    tx.onerror = () => reject(tx.error)
  })
}
