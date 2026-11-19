import { createApp } from 'vue';
import { createPinia } from 'pinia';
import router from './router';
import App from './App.vue';
import { registerUnauthorizedHandler } from './api/client';
import { useAuthStore } from './stores/auth';
import { useThemeStore } from './stores/theme';
import './style.css';

const app = createApp(App);
const pinia = createPinia();
app.use(pinia);
app.use(router);

useThemeStore(pinia).initTheme();

registerUnauthorizedHandler(() => {
  useAuthStore(pinia).clearLocalAuth();
});

app.mount('#app');
