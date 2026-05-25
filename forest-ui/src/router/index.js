import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/',
    name: 'MapView',
    component: () => import('@/views/MapView.vue'),
    meta: { title: '地图监控' }
  },
  {
    path: '/trees',
    name: 'TreeList',
    component: () => import('@/views/TreeList.vue'),
    meta: { title: '病树列表' }
  },
  {
    path: '/trees/:id',
    name: 'TreeDetail',
    component: () => import('@/views/TreeDetail.vue'),
    meta: { title: '病树详情' }
  },
  {
    path: '/stats',
    name: 'Statistics',
    component: () => import('@/views/Statistics.vue'),
    meta: { title: '数据统计' }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  document.title = `${to.meta.title || '林业监控系统'} - 林业松树病害监控系统`
  next()
})

export default router
