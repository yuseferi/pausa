<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const props = defineProps({
  tip: { type: Object, required: true },
})

const icon = computed(() => {
  const map = { eyes: '👀', stretch: '🙆', move: '🚶', breathe: '🌬️', posture: '🧍' }
  return map[props.tip?.category] || '💡'
})

const fallback = computed(() => t('tip.fallback'))
</script>

<template>
  <div v-if="tip?.text" class="tip">
    <span class="tip__icon" aria-hidden="true">{{ icon }}</span>
    <p class="tip__text">{{ tip.text || fallback }}</p>
  </div>
</template>

<style scoped>
.tip {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 13px 18px 13px 14px;
  background: rgba(255, 255, 255, 0.10);
  border: 1px solid rgba(255, 255, 255, 0.16);
  backdrop-filter: blur(18px) saturate(135%);
  border-radius: 18px;
  max-width: 430px;
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.12);
}
.tip__icon {
  display: grid;
  place-items: center;
  width: 38px;
  height: 38px;
  border-radius: 12px;
  flex-shrink: 0;
  font-size: 19px;
  background: rgba(255, 255, 255, 0.12);
  border: 1px solid rgba(255, 255, 255, 0.12);
}
.tip__text {
  font-size: 14.5px;
  line-height: 1.45;
  color: rgba(255, 255, 255, 0.94);
  text-align: left;
}
</style>
