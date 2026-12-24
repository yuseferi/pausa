<script setup>
// Sidebar preferences. Local mutations are made on a draft; on save, we send
// to the backend, which validates and broadcasts a `config:updated` event
// the store listens to.

import { computed, reactive, ref, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { state, ui, saveConfig } from '../lib/store'
import BrandMark from '../components/BrandMark.vue'
import SectionSchedule from '../components/preferences/SectionSchedule.vue'
import SectionNotifications from '../components/preferences/SectionNotifications.vue'
import SectionDisplay from '../components/preferences/SectionDisplay.vue'
import SectionWorkingHours from '../components/preferences/SectionWorkingHours.vue'
import SectionIdle from '../components/preferences/SectionIdle.vue'
import SectionDetectionHealth from '../components/preferences/SectionDetectionHealth.vue'
import SectionGeneral from '../components/preferences/SectionGeneral.vue'

const tabs = [
  {
    id: 'breaks',
    key: 'breaks',
    icon: 'M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18ZM12 7v5l3.2 1.9',
  },
  {
    id: 'detection',
    key: 'detection',
    icon: 'M3 12h4l2.4-6 4.4 12L16 12h5',
  },
  {
    id: 'experience',
    key: 'experience',
    icon: 'M4 6h10M18 6h2M4 12h2M10 12h10M4 18h12M20 18h0M16 4v4M8 10v4M18 16v4',
  },
  {
    id: 'general',
    key: 'general',
    icon: 'M12 15.2a3.2 3.2 0 1 0 0-6.4 3.2 3.2 0 0 0 0 6.4ZM19 12a7 7 0 0 0-.1-1.2l1.8-1.4-2-3.4-2.2.9a7 7 0 0 0-2-1.2L14 3.5h-4l-.5 2.2a7 7 0 0 0-2 1.2l-2.2-.9-2 3.4 1.8 1.4a7 7 0 0 0 0 2.4l-1.8 1.4 2 3.4 2.2-.9a7 7 0 0 0 2 1.2l.5 2.2h4l.5-2.2a7 7 0 0 0 2-1.2l2.2.9 2-3.4-1.8-1.4c.1-.4.1-.8.1-1.2Z',
  },
]
const tab = ref('breaks')

// Deep-clone the live config so cancellations don't mutate it. The modal is
// gated on `ready` because the native menu can open preferences before the
// initial config has loaded; rendering sections with an empty draft would
// dereference undefined paths and throw.
const ready = computed(() => !!state.config)
const draft = reactive(state.config ? JSON.parse(JSON.stringify(state.config)) : {})

// Don't clobber in-progress edits when `config:updated` arrives while open.
// Only re-sync from the store when the draft still matches the last synced
// snapshot (i.e. the user has no unsaved edits).
const lastSynced = ref(ready.value ? JSON.stringify(draft) : '')

watch(() => state.config, (cfg) => {
  if (!cfg) return
  if (ready.value && JSON.stringify(draft) !== lastSynced.value) return
  Object.assign(draft, JSON.parse(JSON.stringify(cfg)))
  lastSynced.value = JSON.stringify(draft)
}, { deep: true })

const resetDraft = () => {
  if (!state.config) return
  Object.assign(draft, JSON.parse(JSON.stringify(state.config)))
  lastSynced.value = JSON.stringify(draft)
}

const onSave = async () => {
  await saveConfig(JSON.parse(JSON.stringify(draft)))
  lastSynced.value = JSON.stringify(draft)
  ui.closePreferences()
}

// --- Accessibility ---------------------------------------------------------
// Focus the dialog when it opens (or once the config becomes ready, since the
// modal is gated on `ready`), keep Tab inside the dialog, close on Escape, and
// restore focus to the trigger on close.
const modalEl = ref(null)
let previouslyFocused = null

const FOCUSABLE = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])',
].join(',')

const focusDialog = async () => {
  await nextTick()
  modalEl.value?.focus()
}

const onKeydown = (e) => {
  if (e.key === 'Escape') {
    ui.closePreferences()
    return
  }
  if (e.key !== 'Tab' || !modalEl.value) return

  const root = modalEl.value
  const nodes = Array.from(root.querySelectorAll(FOCUSABLE)).filter((n) => n.getClientRects().length > 0)
  if (nodes.length === 0) return

  const first = nodes[0]
  const last = nodes[nodes.length - 1]
  const active = document.activeElement
  const outside = !root.contains(active)

  if (e.shiftKey && (active === first || outside)) {
    e.preventDefault()
    last.focus()
  } else if (!e.shiftKey && (active === last || outside)) {
    e.preventDefault()
    first.focus()
  }
}

onMounted(() => {
  previouslyFocused = document.activeElement
  window.addEventListener('keydown', onKeydown)
  if (ready.value) focusDialog()
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  if (previouslyFocused && typeof previouslyFocused.focus === 'function') {
    previouslyFocused.focus()
  }
})
watch(ready, (isReady) => { if (isReady) focusDialog() })
</script>

<template>
  <div v-if="ready" class="modal-overlay" @click.self="ui.closePreferences">
    <div
      ref="modalEl"
      class="modal"
      role="dialog"
      aria-modal="true"
      aria-labelledby="prefs-title"
      tabindex="-1"
    >
      <header class="modal__header">
        <div class="modal__brand">
          <BrandMark :size="26" />
          <h2 class="modal__title" id="prefs-title">{{ $t('prefs.title') }}</h2>
        </div>
        <button class="btn btn--ghost btn--icon modal__close" :aria-label="$t('common.closePreferences')" @click="ui.closePreferences">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
            <path d="M18 6L6 18M6 6l12 12" stroke-linecap="round" />
          </svg>
        </button>
      </header>

      <div class="prefs">
        <nav class="prefs__side">
          <button v-for="t in tabs" :key="t.id"
                  :class="['modal__tab', { 'modal__tab--active': tab === t.id }]"
                  :aria-current="tab === t.id ? 'true' : undefined"
                  @click="tab = t.id">
            <svg class="modal__tab-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
              <path :d="t.icon" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
            <span>{{ $t(`tabs.${t.key}`) }}</span>
          </button>
        </nav>

        <div class="prefs__content">
          <template v-if="tab === 'breaks'">
            <div class="pref-group">
              <SectionSchedule v-model="draft.schedule" />
            </div>
            <div class="pref-group">
              <h3 class="section__title">{{ $t('prefs.groups.workingHours') }}</h3>
              <SectionWorkingHours v-model="draft.workingHours" />
            </div>
          </template>

          <template v-else-if="tab === 'detection'">
            <div v-if="state.capabilities?.busyDetection" class="pref-group">
              <h3 class="section__title">{{ $t('prefs.groups.detectionStatus') }}</h3>
              <SectionDetectionHealth />
            </div>
            <div class="pref-group">
              <h3 class="section__title">{{ $t('prefs.groups.idle') }}</h3>
              <SectionIdle v-model="draft.idle" />
            </div>
          </template>

          <template v-else-if="tab === 'experience'">
            <div class="pref-group">
              <h3 class="section__title">{{ $t('prefs.groups.notifications') }}</h3>
              <SectionNotifications v-model="draft.notification" />
            </div>
            <div class="pref-group">
              <h3 class="section__title">{{ $t('prefs.groups.display') }}</h3>
              <SectionDisplay v-model="draft.display" />
            </div>
          </template>

          <template v-else-if="tab === 'general'">
            <div class="pref-group">
              <h3 class="section__title">{{ $t('prefs.groups.general') }}</h3>
              <SectionGeneral v-model="draft.general" />
            </div>
          </template>
        </div>
      </div>

      <footer class="modal__footer">
        <button class="btn btn--ghost" @click="resetDraft">{{ $t('common.reset') }}</button>
        <span class="modal__spacer" />
        <button class="btn btn--ghost" @click="ui.closePreferences">{{ $t('common.cancel') }}</button>
        <button class="btn btn--primary" @click="onSave">
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
            <path d="m5 12.5 4.2 4.2L19 7" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
          {{ $t('common.save') }}
        </button>
      </footer>
    </div>
  </div>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  background:
    radial-gradient(70% 60% at 50% 0%, color-mix(in srgb, var(--accent) 14%, transparent), transparent 70%),
    rgba(6, 18, 30, 0.46);
  backdrop-filter: blur(10px) saturate(120%);
  display: grid;
  place-items: center;
  z-index: 100;
  padding: 14px;
  animation: overlay-in 0.18s ease;
}
@keyframes overlay-in {
  from { opacity: 0; }
  to   { opacity: 1; }
}
.modal {
  background: color-mix(in srgb, var(--bg) 88%, transparent);
  border: 1px solid var(--border-strong);
  border-radius: 24px;
  width: 100%;
  max-width: 624px;
  max-height: 92vh;
  display: flex;
  flex-direction: column;
  box-shadow: var(--shadow-lg), var(--glass-highlight);
  backdrop-filter: blur(30px) saturate(150%);
  overflow: hidden;
  animation: modal-in 0.22s cubic-bezier(0.32, 0.72, 0, 1);
}
.modal:focus { outline: none; }
@keyframes modal-in {
  from { opacity: 0; transform: translateY(10px) scale(0.985); }
  to   { opacity: 1; transform: translateY(0) scale(1); }
}
@media (prefers-reduced-motion: reduce) {
  .modal-overlay, .modal { animation: none; }
}

.modal__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 13px 16px 13px 18px;
  border-bottom: 1px solid var(--border);
  background: color-mix(in srgb, var(--bg-elev) 65%, transparent);
}
.modal__brand {
  display: flex;
  align-items: center;
  gap: 10px;
}
.modal__title {
  font-size: 15px;
  font-weight: 650;
  letter-spacing: -0.01em;
}
.modal__close {
  width: 32px;
  height: 32px;
  border-radius: 10px;
}

.prefs {
  display: flex;
  flex: 1;
  min-height: 0;
}
.prefs__side {
  width: 168px;
  flex-shrink: 0;
  border-right: 1px solid var(--border);
  padding: 12px 10px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  background: color-mix(in srgb, var(--bg-deep) 42%, transparent);
}
.prefs__content {
  flex: 1;
  min-width: 0;
  overflow-y: auto;
  padding: 14px 16px 18px;
}

.modal__tab {
  display: flex;
  align-items: center;
  gap: 9px;
  background: transparent;
  border: 1px solid transparent;
  padding: 9px 11px;
  font: inherit;
  font-size: 12.5px;
  font-weight: 550;
  color: var(--fg-muted);
  border-radius: 11px;
  cursor: pointer;
  white-space: nowrap;
  text-align: left;
  transition: background 0.16s ease, color 0.16s ease, border-color 0.16s ease;
}
.modal__tab-icon {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
  opacity: 0.78;
}
.modal__tab:hover {
  background: color-mix(in srgb, var(--fg) 6%, transparent);
  color: var(--fg);
}
.modal__tab--active {
  background: linear-gradient(135deg, var(--accent-soft), color-mix(in srgb, var(--accent) 6%, transparent));
  border-color: color-mix(in srgb, var(--accent) 22%, var(--border));
  color: var(--accent-strong);
  box-shadow: var(--shadow-sm);
}
[data-theme="dark"] .modal__tab--active { color: color-mix(in srgb, var(--accent) 60%, #ffffff); }
.modal__tab--active .modal__tab-icon { opacity: 1; }

.pref-group {
  margin-bottom: 12px;
  padding: 15px 16px;
  background: var(--bg-elev);
  border: 1px solid var(--border);
  border-radius: 18px;
  box-shadow: var(--shadow-sm), var(--glass-highlight);
  backdrop-filter: blur(18px) saturate(135%);
}
.pref-group:last-child { margin-bottom: 0; }

.modal__footer {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 16px;
  border-top: 1px solid var(--border);
  background: color-mix(in srgb, var(--bg-elev) 58%, transparent);
}
.modal__spacer { flex: 1; }
.modal__footer .btn--primary { min-width: 92px; }

@media (max-width: 560px) {
  .prefs__side { width: 126px; padding: 9px 7px; }
  .modal__tab { padding: 8px; gap: 7px; font-size: 12px; }
  .prefs__content { padding: 12px; }
  .pref-group { padding: 13px; }
}
</style>
