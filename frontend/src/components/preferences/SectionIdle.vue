<script setup>
import { computed } from 'vue'
import { toSeconds, fromSeconds } from '../../lib/duration'
import { state } from '../../lib/store'

const model = defineModel({ required: true })

const thresholdSec = computed({
  get: () => toSeconds(model.value.idleThreshold),
  set: (v) => { model.value.idleThreshold = fromSeconds(v) },
})
</script>

<template>
  <section>
    <label v-if="state.capabilities.idleDetection" class="field">
      <span class="field__label">
        {{ $t('prefs.idle.pauseWhenIdle') }}
        <small class="field__hint">{{ $t('prefs.idle.pauseHint') }}</small>
      </span>
      <span class="toggle">
        <input type="checkbox" v-model="model.pauseWhenIdle" />
        <span class="toggle__slider" />
      </span>
    </label>

    <label v-if="model.pauseWhenIdle && state.capabilities.idleDetection" class="field">
      <span class="field__label">{{ $t('prefs.idle.threshold') }}</span>
      <input class="field__input" type="number" min="30" max="3600" v-model.number="thresholdSec" />
    </label>

    <label v-if="state.capabilities.idleDetection" class="field">
      <span class="field__label">
        {{ $t('prefs.idle.natural') }}
        <small class="field__hint">{{ $t('prefs.idle.naturalHint') }}</small>
      </span>
      <span class="toggle">
        <input type="checkbox" v-model="model.naturalBreaks" />
        <span class="toggle__slider" />
      </span>
    </label>

    <label v-if="state.capabilities.busyDetection" class="field">
      <span class="field__label">
        {{ $t('prefs.idle.pauseMeetings') }}
        <small class="field__hint">{{ $t('prefs.idle.pauseMeetingsHint') }}</small>
      </span>
      <span class="toggle">
        <input type="checkbox" v-model="model.pauseWhenBusy" />
        <span class="toggle__slider" />
      </span>
    </label>

    <label v-if="model.pauseWhenIdle && state.capabilities.idleDetection && state.capabilities.busyDetection" class="field">
      <span class="field__label">
        {{ $t('prefs.idle.mediaActivity') }}
        <small class="field__hint">{{ $t('prefs.idle.mediaActivityHint') }}</small>
      </span>
      <span class="toggle">
        <input type="checkbox" v-model="model.mediaCountsAsActivity" />
        <span class="toggle__slider" />
      </span>
    </label>
  </section>
</template>
