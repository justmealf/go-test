import { createRouter, createWebHistory } from 'vue-router';
import LoginView from '../views/LoginView.vue';
import DashboardView from '../views/DashboardView.vue';
import TicketListingView from '../views/TicketListingView.vue';
import api from '../api/axios';

const routes = [
  { path: '/login', name: 'Login', component: LoginView, meta: { requiresAuth: false } },
  { path: '/dashboard', name: 'Dashboard', component: DashboardView, meta: { requiresAuth: true } },
  { 
    path: '/admin/tickets', 
    name: 'AdminTickets', 
    component: TicketListingView, 
    meta: { requiresAuth: true, roles: ['ADMIN', 'AGENT'] } 
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

router.beforeEach(async (to, from, next) => {
  if (!to.meta.requiresAuth) {
    return next();
  }

  try {
    // Verifikasi Auth State dari Endpoint /auth/me
    const res = await api.get('/auth/me');
    const user = res.data;

    // Cek Role Access Guard
    if (to.meta.roles && !to.meta.roles.includes(user.role)) {
      alert('Anda tidak memiliki hak akses ke halaman ini');
      return next('/dashboard');
    }

    next();
  } catch (err) {
    next('/login');
  }
});

export default router;