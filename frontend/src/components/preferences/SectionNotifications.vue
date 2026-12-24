<script setup>
import { computed } from 'vue'
import { toSeconds, fromSeconds } from '../../lib/duration'

const model = defineModel({ required: true })

const warnShortSec = computed({
  get: () => toSeconds(model.value.warnShort),
  set: (v) => { model.value.warnShort = fromSeconds(v) },
})
const warnLongSec = computed({
  get: () => toSeconds(model.value.warnLong),
  set: (v) => { model.value.warnLong = fromSeconds(v) },
})
</script>

<template>
  <section>
    <label class="field">
      <span class="field__label">
        {{ $t('prefs.notifications.showBefore') }}
        <small class="field__hint">{{ $t('prefs.notifications.hint') }}</small>
      </span>
      <span class="toggle">
        <input type="checkbox" v-model="model.enabled" />
        <span class="toggle__slider" />
      </span>
    </label>

    <template v-if="model.enabled">
      <label class="field">
        <span class="field__label">{{ $t('prefs.notifications.warnShort') }}</span>
        <input class="field__input" type="number" min="0" max="300" v-model.number="warnShortSec" />
      </label>
      <label class="field">
        <span class="field__label">{{ $t('prefs.notifications.warnLong') }}</span>
        <input class="field__input" type="number" min="0" max="600" v-model.number="warnLongSec" />
      </label>
      <label class="field">
        <span class="field__label">{{ $t('prefs.notifications.showActions') }}</span>
        <span class="toggle">
          <input type="checkbox" v-model="model.showActions" />
          <span class="toggle__slider" />
        </span>
      </label>
      <label class="field">
        <span class="field__label">{{ $t('prefs.notifications.playSound') }}</span>
        <span class="toggle">
          <input type="checkbox" v-model="model.playSound" />
          <span class="toggle__slider" />
        </span>
      </label>
    </template>
  </section>
</template>
