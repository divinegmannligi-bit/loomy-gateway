import { createApp } from 'vue'
import './style.css'
import './lib/theme'
import { installGlobalMotionEngine } from './lib/motion'
import App from './App.vue'

installGlobalMotionEngine()
createApp(App).mount('#app')
