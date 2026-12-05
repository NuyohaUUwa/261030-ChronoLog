import { createRouter, createWebHistory } from 'vue-router';
import HomeView from '../views/HomeView.vue';

export type PageMode = 'operate' | 'read' | 'config' | 'auth';

declare module 'vue-router' {
  interface RouteMeta {
    requiresAuth?: boolean;
    guestOnly?: boolean;
    title?: string;
    mode?: PageMode;
  }
}

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior(_to, _from, savedPosition) {
    if (savedPosition) return savedPosition;
    return { top: 0 };
  },
  routes: [
    {
      path: '/login',
      name: 'login',
      component: () => import('../views/LoginView.vue'),
      meta: { guestOnly: true, title: '登录与注册', mode: 'auth' },
    },
    {
      path: '/',
      name: 'home',
      component: HomeView,
      meta: { requiresAuth: true, title: '随手记事', mode: 'operate' },
    },
    {
      path: '/reviews',
      name: 'reviews',
      component: () => import('../views/ReviewsView.vue'),
      meta: { requiresAuth: true, title: 'AI 复盘', mode: 'read' },
    },
    {
      path: '/calendar',
      name: 'calendar',
      component: () => import('../views/CalendarView.vue'),
      meta: { requiresAuth: true, title: '时光日历', mode: 'read' },
    },
    {
      path: '/calendar/full',
      name: 'big-calendar',
      component: () => import('../views/BigCalendarView.vue'),
      meta: { requiresAuth: true, title: '大日历', mode: 'operate' },
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('../views/SettingsView.vue'),
      meta: { requiresAuth: true, title: '偏好与设置', mode: 'config' },
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
});

router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token');
  if (to.meta.requiresAuth && !token) {
    next({ path: '/login', query: { redirect: to.fullPath } });
  } else if (to.meta.guestOnly && token) {
    const redirect = (to.query.redirect as string) || '';
    if (redirect && redirect.startsWith('/') && !redirect.startsWith('//') && !redirect.includes('\\')) {
      next(redirect);
    } else {
      next('/');
    }
  } else {
    next();
  }
});

router.afterEach((to) => {
  if (typeof document === 'undefined') return;
  const pageTitle = to.meta.title;
  document.title = pageTitle ? `${pageTitle} · ChronoLog` : 'ChronoLog';
});

export default router;
