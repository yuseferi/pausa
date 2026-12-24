<script setup>
import { state } from '../../lib/store'

const model = defineModel({ required: true })

const themes = ['system', 'light', 'dark']

const accentPresets = ['#0ea5e9', '#7c3aed', '#22c55e', '#f59e0b', '#ef4444', '#ec4899']
</script>

<template>
  <section>
    <label class="field">
      <span class="field__label">{{ $t('prefs.display.theme') }}</span>
      <select class="field__select" v-model="model.theme">
        <option v-for="theme in themes" :key="theme" :value="theme">{{ $t(`prefs.display.${theme}`) }}</option>
      </select>
    </label>

    <div class="field">
      <span class="field__label">{{ $t('prefs.display.accent') }}</span>
      <div class="swatches">
        <button v-for="c in accentPresets" :key="c"
                type="button"
                class="swatch"
                :class="{ 'swatch--active': model.accentColor === c }"
                :style="{ background: c }"
                @click="model.accentColor = c" />
      </div>
    </div>

    <label class="field">
      <span class="field__label">{{ $t('prefs.display.fullscreen') }}</span>
      <span class="toggle">
        <input type="checkbox" v-model="model.fullscreen" />
        <span class="toggle__slider" />
      </span>
    </label>
    <label v-if="state.capabilities.nativeOverlays" class="field">
      <span class="field__label">{{ $t('prefs.display.allMonitors') }}</span>
      <span class="toggle">
        <input type="checkbox" v-model="model.allMonitors" />
        <span class="toggle__slider" />
      </span>
    </label>
    <label class="field">
      <span class="field__label">{{ $t('prefs.display.showTips') }}</span>
      <span class="toggle">
        <input type="checkbox" v-model="model.showExerciseTips" />
        <span class="toggle__slider" />
      </span>
    </label>
    <label class="field">
      <span class="field__label">{{ $t('prefs.display.breathing') }}</span>
      <span class="toggle">
        <input type="checkbox" v-model="model.showBreathing" />
        <span class="toggle__slider" />
      </span>
    </label>
  </section>
</template>

<style scoped>
.swatches { display: flex; gap: 9px; align-items: center; }
.swatch {
  width: 25px; height: 25px;
  border-radius: 50%;
  border: 2px solid color-mix(in srgb, var(--bg) 90%, transparent);
  cursor: pointer;
  padding: 0;
  box-shadow: 0 2px 7px rgba(8, 25, 40, 0.18), inset 0 1px 0 rgba(255,255,255,0.32);
  transition: transform 0.14s ease, box-shadow 0.14s ease;
}
.swatch:hover { transform: translateY(-1px) scale(1.06); }
.swatch--active {
  border-color: var(--fg);
  box-shadow: 0 0 0 2px var(--bg), 0 0 0 4px color-mix(in srgb, var(--accent) 22%, transparent);
  transform: scale(1.06);
}
</style>
