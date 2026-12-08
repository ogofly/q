export type ObjectKind = 'item' | 'case' | 'unknown'

export interface User {
  id: string
  username: string
  name: string
  role: string
  disabled: boolean
  createdAt: number
}

export interface KV {
  key: string
  value: string
  color?: string
}

export interface ObjectRef {
  id: string
  kind: ObjectKind
  category: string
  name: string
  tagId: string
  closed: boolean
}

export interface Pin {
  key: string
  value: string
  sourceRecordId?: string
}

export interface QObject extends ObjectRef {
  createdBy: string
  createdAt: number
  updatedBy: string
  updatedAt: number
  kv?: KV[]
  pins?: Pin[]
  related?: ObjectRef[]
  watchers?: string[]
  matched?: string[]
}

export interface Photo {
  id: string
  mime: string
  size: number
  sha256: string
  createdAt: number
}

export interface RecordItem {
  id: string
  title: string
  objectIds: string[]
  kv?: KV[]
  photos?: Photo[]
  createdBy: string
  createdAt: number
  updatedBy: string
  updatedAt: number
}

export interface Field {
  key: string
  color?: string
}

export interface Category {
  name: string
  kind: ObjectKind | ''
  defaultFields: Field[]
  recordTypes: string[]
  common: boolean
  lastUsedAt: number
}

export interface Todo {
  id: string
  text: string
  to: string
  createdBy: string
  createdAt: number
  due?: string
  action?: string
  targetObjectId?: string
  objects?: ObjectRef[]
  done: boolean
  doneBy?: string
  doneAt?: number
}

export interface Template {
  scope: string
  common: Field[]
  recent: Field[]
  updatedAt: number
}

export interface Region {
  id: string
  photoId: string
  source: 'barcode' | 'ocr' | 'manual'
  x: number
  y: number
  w: number
  h: number
  codeType?: string
  value: string
  confidence?: number
  createdBy: string
  createdAt: number
}
