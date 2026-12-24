<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { BrowserOpenURL } from '../../../wailsjs/runtime/runtime'
import { api, state } from '../../lib/store'
import { LANGUAGE_OPTIONS, languageName } from '../../lib/i18n'

const { t } = useI18n()
const model = defineModel({ required: true })
const languages = LANGUAGE_OPTIONS

const systemLanguageLabel = computed(() =>
  t('prefs.general.languageSystemDetected', { language: languageName(state.systemLanguage || 'en') })
)

// The rows below are hidden when their capability is false, so the note has to
// appear whenever at least one of them is missing rather than keying off a
// single flag.
const hasHiddenOptions = computed(() =>
  !state.capabilities.loginItem || !state.capabilities.dockIcon || !state.capabilities.systemTray,
)

const version = ref('')
const checking = ref(false)
const result = ref(null) // {current, latest, available, url, error}

onMounted(async () => {
  try {
    const v = await api.getVersion()
    if (v) version.value = v
  } catch {
    // bindings not regenerated yet (run `wails generate module`)
  }
})

const check = async () => {
  checking.value = true
  result.value = null
  try {
    const info = await api.checkForUpdates()
    if (info) result.value = info
    else result.value = { error: t('prefs.general.updateNoResponse') }
  } catch (e) {
    result.value = { error: String(e?.message || e) }
  } finally {
    checking.value = false
  }
}

const openReleases = () => {
  const url = result.value?.url || 'https://github.com/yuseferi/ruhzeit/releases/latest'
  try {
    BrowserOpenURL(url)
  } catch {
    window.open(url, '_blank', 'noopener')
  }
}
</script>

<template>
  <section>
    <p v-if="hasHiddenOptions" class="platform-note">
      {{ t('prefs.general.platformNote') }}
    </p>

    <label class="field">
      <span class="field__label">
        {{ t('prefs.general.language') }}
        <small class="field__hint">{{ t('prefs.general.languageHint') }}</small>
      </span>
      <select class="field__select" v-model="model.language">
        <option value="system">{{ systemLanguageLabel }}</option>
        <option v-for="lang in languages" :key="lang.code" :value="lang.code">{{ lang.name }}</option>
      </select>
    </label>

    <label v-if="state.capabilities.loginItem" class="field">
      <span class="field__label">{{ t('prefs.general.startAtLogin') }}</span>
      <span class="toggle">
        <input type="checkbox" v-model="model.startAtLogin" />
        <span class="toggle__slider" />
      </span>
    </label>
    <label v-if="state.capabilities.dockIcon" class="field">
      <span class="field__label">{{ t('prefs.general.showInDock') }}</span>
      <span class="toggle">
        <input type="checkbox" v-model="model.showInDock" />
        <span class="toggle__slider" />
      </span>
    </label>
    <label v-if="state.capabilities.systemTray" class="field">
      <span class="field__label">
        {{ t('prefs.general.statusBarTitle') }}
        <small class="field__hint">{{ t('prefs.general.statusBarHint') }}</small>
      </span>
      <span class="toggle">
        <input type="checkbox" v-model="model.statusBarTitle" />
        <span class="toggle__slider" />
      </span>
    </label>

    <div class="field field--stack">
      <span class="field__label">
        {{ t('prefs.general.updates') }}
        <small class="field__hint">
          {{ t('prefs.general.updatesHint') }}
        </small>
      </span>
      <div class="update-row">
        <span v-if="version" class="update-version">v{{ version }}</span>
        <button class="btn btn--soft" :disabled="checking" @click="check">
          {{ checking ? t('prefs.general.checking') : t('prefs.general.check') }}
        </button>
      </div>
      <div v-if="result" class="update-result">
        <template v-if="result.error">
          <span class="update-result__error">{{ t('prefs.general.checkFailed', { error: result.error }) }}</span>
        </template>
        <template v-else-if="result.available">
          <span>
            {{ t('prefs.general.updateAvailable') }} <strong>v{{ result.latest }}</strong>
            {{ t('prefs.general.youHave', { version: result.current }) }}
          </span>
          <button class="btn btn--primary btn--sm" @click="openReleases">
            {{ t('prefs.general.openReleases') }}
          </button>
        </template>
        <template v-else>
          <span>{{ t('prefs.general.upToDate', { version: result.current }) }}</span>
        </template>
      </div>
    </div>
  </section>
</template>

<style scoped>
.platform-note {
  margin: 0 0 14px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--fg-faint);
}
.field--stack {
  display: grid;
  gap: 10px;
}
.update-row {
  display: flex;
  align-items: center;
  gap: 10px;
}
.update-version {
  font-size: 13px;
  color: var(--fg-muted);
  font-variant-numeric: tabular-nums;
}
.update-result {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 13px;
  color: var(--fg-muted);
  flex-wrap: wrap;
}
.update-result__error {
  color: color-mix(in srgb, red 65%, var(--fg));
}
.btn--sm {
  padding: 6px 12px;
  font-size: 13px;
}
</style>
