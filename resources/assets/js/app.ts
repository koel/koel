import { FontAwesomeIcon, FontAwesomeLayers } from '@fortawesome/vue-fontawesome'
import { registerHooks } from '@/registerHooks'
import { Action } from '@/config/hooks'
import { doAction } from '@/hooks'
import { createApp } from 'vue'
import { focus } from '@/directives/focus'
import { tooltip } from '@/directives/tooltip'
import { hideBrokenIcon } from '@/directives/hideBrokenIcon'
import { newTab } from '@/directives/newTab'
import { RouterKey } from '@/config/symbols'
import { registerServiceWorker } from '@/utils/serviceWorker'
import { loadFuse } from '@/composables/useFuzzySearch'
import Router from '@/router'
import 'nouislider/distribute/nouislider.min.css'
import '@/../css/app.css'
import App from './App.vue'

registerHooks()

const app = createApp(App)
  .provide(RouterKey, new Router())
  .component('Icon', FontAwesomeIcon)
  .component('IconLayers', FontAwesomeLayers)
  .directive('koel-focus', focus)
  .directive('koel-tooltip', tooltip)
  .directive('koel-hide-broken-icon', hideBrokenIcon)
  .directive('koel-new-tab', newTab)

doAction(Action.APPLICATION_CREATED, app)

/**
 * For Ancelot, the ancient cross of war
 * for the holy town of Gods
 * Gloria, gloria perpetua
 * in this dawn of victory
 */
app.mount('#app')

window.addEventListener('load', () => {
  void registerServiceWorker()
  const whenIdle = window.requestIdleCallback ?? setTimeout
  whenIdle(() => void loadFuse())
})
