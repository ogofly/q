import { createRouter, createWebHistory } from 'vue-router'
import { ensureSession } from './lib/session'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', component: () => import('./pages/Login.vue'), meta: { public: true } },
    { path: '/', component: () => import('./pages/Home.vue') },
    { path: '/objects', component: () => import('./pages/Objects.vue') },
    { path: '/objects/:id', component: () => import('./pages/ObjectDetail.vue') },
    { path: '/search', component: () => import('./pages/Search.vue') },
    { path: '/capture', component: () => import('./pages/Capture.vue') },
    { path: '/todos', component: () => import('./pages/Todos.vue') },
    { path: '/drafts', component: () => import('./pages/Drafts.vue') },
    { path: '/settings/tags', component: () => import('./pages/Tags.vue') },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})

router.beforeEach(async (to) => {
  if (to.meta.public) {
    if (to.path === '/login' && (await ensureSession())) return '/'
    return true
  }
  if (!(await ensureSession())) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  return true
})

export default router
