import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { useAuth } from './stores/auth'
import './assets/style.css'

const auth = useAuth()
auth.restore()

createApp(App).use(router).mount('#app')
