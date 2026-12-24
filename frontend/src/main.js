import { createApp } from 'vue'
import App from './App.vue'
import { init } from './lib/store'
import { i18n } from './lib/i18n'
import './style.css'

createApp(App).use(i18n).mount('#app')

// Wails v3 wires the runtime and generated bindings before the app module
// runs, so we can initialize immediately after mount.
init()
