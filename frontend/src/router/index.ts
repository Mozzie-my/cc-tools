import { createRouter, createWebHashHistory } from 'vue-router'
import CardKeyPage from '../views/CardKeyPage.vue'
import ScriptPage from '../views/ScriptPage.vue'
import DataPage from '../views/DataPage.vue'
import ToolPage from '../views/ToolPage.vue'
import SettingPage from '../views/SettingPage.vue'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/cardkey' },
    { path: '/cardkey', name: 'cardkey', component: CardKeyPage },
    { path: '/script', name: 'script', component: ScriptPage },
    { path: '/data', name: 'data', component: DataPage },
    { path: '/tool', name: 'tool', component: ToolPage },
    { path: '/setting', name: 'setting', component: SettingPage },
  ],
})

export default router
