<script setup>
// Root view router. Picks one of three primary surfaces based on store
// state: WelcomeView (first run), BreakView (during break), DashboardView
// (idle / scheduled / paused).
//
// PreferencesView is a modal overlay shown on top of any other surface.

import { computed } from 'vue'
import { state, onBreak } from './lib/store'
import BrandMark from './components/BrandMark.vue'
import WelcomeView from './views/WelcomeView.vue'
import DashboardView from './views/DashboardView.vue'
import BreakView from './views/BreakView.vue'
import PreferencesView from './views/PreferencesView.vue'

const view = computed(() => {
  if (!state.ready)        return 'loading'
  if (state.firstLaunch)   return 'welcome'
  if (onBreak.value)       return 'break'
  return 'dashboard'
})
</script>

<template>
  <div class="app-root">
    <WelcomeView    v-if="view === 'welcome'" />
    <BreakView      v-else-if="view === 'break'" />
    <DashboardView  v-else-if="view === 'dashboard'" />
    <div v-else class="loading">
      <div class="titlebar-drag" />
      <div class="loading__inner">
        <BrandMark :size="64" />
        <div class="loading__text">Ruhzeit</div>
        <div class="spinner" aria-hidden="true" />
      </div>
    </div>

    <PreferencesView v-if="state.ui.preferencesOpen" />
  </div>
</template>

<style scoped>
.app-root { height: 100%; width: 100%; }
.loading {
  height: 100%;
  display: flex;
  flex-direction: column;
  background:
    radial-gradient(75% 60% at 20% 0%, color-mix(in srgb, var(--accent) 18%, transparent), transparent 65%),
    radial-gradient(65% 55% at 90% 100%, rgba(255, 184, 107, 0.16), transparent 65%);
}
.loading__inner {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  padding-bottom: 8vh;
}
.loading__text {
  font-size: 14px;
  font-weight: 650;
  color: var(--fg-muted);
  letter-spacing: 0.14em;
  text-transform: uppercase;
}
.spinner {
  width: 22px; height: 22px;
  margin-top: 4px;
  border-radius: 50%;
  border: 2px solid color-mix(in srgb, var(--fg) 12%, transparent);
  border-top-color: var(--accent);
  animation: spin 0.9s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }

</style>
