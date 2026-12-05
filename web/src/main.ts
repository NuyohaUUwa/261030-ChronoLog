import { createApp } from 'vue';
import { createPinia } from 'pinia';
import router from './router';
import App from './App.vue';
import { registerServerChangeHandler, registerUnauthorizedHandler } from './api/client';
import { useAuthStore } from './stores/auth';
import { useCalendarStore } from './stores/calendar';
import { useNotesStore } from './stores/notes';
import { useReviewsStore } from './stores/reviews';
import { useThemeStore } from './stores/theme';
import { useUiStore } from './stores/ui';
import './style.css';

const app = createApp(App);
const pinia = createPinia();
app.use(pinia);
app.use(router);

useThemeStore(pinia).initTheme();

registerUnauthorizedHandler(() => {
  useAuthStore(pinia).clearLocalAuth();
});

registerServerChangeHandler(() => {
  useNotesStore(pinia).resetState();
  useCalendarStore(pinia).resetState();
  useReviewsStore(pinia).resetState();
  useUiStore(pinia).resetState();
});

app.mount('#app');
