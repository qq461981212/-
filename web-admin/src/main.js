import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import { installFeedbackBridge } from './services/feedback'
import './style.css'

installFeedbackBridge()
createApp(App).use(router).mount('#app')
