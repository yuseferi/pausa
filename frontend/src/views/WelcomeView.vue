<script setup>
import { useI18n } from 'vue-i18n'
import { completeWelcome } from '../lib/store'
import BrandMark from '../components/BrandMark.vue'

const { t } = useI18n()
</script>

<template>
  <div class="welcome">
    <div class="welcome__sky" aria-hidden="true">
      <span class="welcome__orb welcome__orb--one" />
      <span class="welcome__orb welcome__orb--two" />
      <span class="welcome__sun" />
      <span class="welcome__horizon" />
    </div>

    <div class="titlebar-drag" />

    <div class="welcome__inner">
      <div class="welcome__logo">
        <BrandMark :size="82" />
      </div>
      <div class="welcome__heading">
        <h1 class="welcome__title">{{ t('welcome.title') }}</h1>
        <p class="welcome__sub">{{ t('welcome.subtitle') }}</p>
      </div>

      <ul class="welcome__features">
        <li class="feature feature--eyes">
          <span class="feature__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M2.8 12s3.3-5.4 9.2-5.4S21.2 12 21.2 12s-3.3 5.4-9.2 5.4S2.8 12 2.8 12Z" stroke-linejoin="round" />
              <circle cx="12" cy="12" r="2.6" />
            </svg>
          </span>
          <span class="feature__text">{{ t('welcome.eyes') }}</span>
        </li>
        <li class="feature feature--long">
          <span class="feature__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <path d="M19.5 14.8A8 8 0 0 1 9.2 4.5a8.2 8.2 0 1 0 10.3 10.3Z" stroke-linejoin="round" />
            </svg>
          </span>
          <span class="feature__text">{{ t('welcome.long') }}</span>
        </li>
        <li class="feature feature--away">
          <span class="feature__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="8.5" />
              <path d="M12 7.5V12l3 1.8" stroke-linecap="round" stroke-linejoin="round" />
            </svg>
          </span>
          <span class="feature__text">{{ t('welcome.away') }}</span>
        </li>
        <li class="feature feature--private">
          <span class="feature__icon" aria-hidden="true">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <rect x="5" y="10.5" width="14" height="9" rx="3" />
              <path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5" stroke-linecap="round" />
              <circle cx="12" cy="15" r="1.1" fill="currentColor" stroke="none" />
            </svg>
          </span>
          <span class="feature__text">{{ t('welcome.private') }}</span>
        </li>
      </ul>

      <div class="welcome__privacy">
        <span class="welcome__privacy-icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <path d="M12 3.5 5.5 6v5.4c0 4 2.7 7.3 6.5 8.8 3.8-1.5 6.5-4.8 6.5-8.8V6L12 3.5Z" stroke-linejoin="round" />
            <path d="M9.2 11.8 11.2 14l3.8-4" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </span>
        <p class="welcome__privacy-text">{{ t('welcome.privacy') }}</p>
      </div>

      <button class="btn btn--primary btn--lg welcome__cta" @click="completeWelcome">
        {{ t('welcome.getStarted') }}
        <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
          <path d="M5 12h13M13 6.5 18.5 12 13 17.5" stroke-linecap="round" stroke-linejoin="round" />
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.welcome {
  position: relative;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow-y: auto;
  padding: 0 24px 26px;
  color: white;
  background:
    radial-gradient(95% 70% at 12% 0%, color-mix(in srgb, var(--accent) 46%, #0b1f3a) 0%, transparent 62%),
    radial-gradient(80% 60% at 94% 10%, rgba(255, 184, 107, 0.30), transparent 58%),
    linear-gradient(165deg, #07131f 0%, #0b2438 42%, #0d5268 78%, #0f766e 100%);
}
.welcome__sky {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
}
.welcome__orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(52px);
}
.welcome__orb--one {
  width: 260px;
  height: 260px;
  left: -110px;
  top: -90px;
  background: color-mix(in srgb, var(--accent) 60%, #38bdf8);
  opacity: 0.35;
}
.welcome__orb--two {
  width: 220px;
  height: 220px;
  right: -90px;
  bottom: 60px;
  background: #14b8a6;
  opacity: 0.24;
}
.welcome__sun {
  position: absolute;
  width: 260px;
  height: 260px;
  left: 50%;
  bottom: -160px;
  transform: translateX(-50%);
  border-radius: 50%;
  background: radial-gradient(circle at 50% 30%, #fff3cf, #ffd88a 48%, rgba(255, 180, 92, 0.12) 72%);
  opacity: 0.34;
  box-shadow: 0 0 90px rgba(255, 190, 110, 0.35);
}
.welcome__horizon {
  position: absolute;
  left: -10%;
  right: -10%;
  bottom: 54px;
  height: 1px;
  background: linear-gradient(90deg, transparent, rgba(255, 227, 168, 0.45), transparent);
}
.titlebar-drag { position: relative; z-index: 2; }

.welcome__inner {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 492px;
  margin: auto;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 17px;
  padding-top: 4px;
}
.welcome__logo {
  display: grid;
  place-items: center;
  margin-bottom: 2px;
  filter: drop-shadow(0 18px 36px rgba(0, 0, 0, 0.35));
}
.welcome__heading { display: grid; gap: 6px; }
.welcome__title {
  font-size: 31px;
  font-weight: 650;
  letter-spacing: -0.035em;
  line-height: 1.12;
  background: linear-gradient(180deg, #ffffff 20%, rgba(255, 255, 255, 0.72));
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}
.welcome__sub {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.68);
  letter-spacing: 0.005em;
}

.welcome__features {
  list-style: none;
  width: 100%;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 10px;
  margin: 4px 0 2px;
  text-align: left;
}
.feature {
  display: flex;
  align-items: flex-start;
  gap: 11px;
  padding: 13px 13px;
  min-height: 74px;
  border-radius: 17px;
  background: rgba(255, 255, 255, 0.075);
  border: 1px solid rgba(255, 255, 255, 0.12);
  backdrop-filter: blur(18px) saturate(130%);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.09);
}
.feature__icon {
  display: grid;
  place-items: center;
  width: 31px;
  height: 31px;
  border-radius: 10px;
  flex-shrink: 0;
  color: #9adbf0;
  background: rgba(255, 255, 255, 0.09);
  border: 1px solid rgba(255, 255, 255, 0.08);
}
.feature__icon svg { width: 16px; height: 16px; }
.feature--long .feature__icon { color: #ffd28f; }
.feature--away .feature__icon { color: #a7f3d0; }
.feature--private .feature__icon { color: #fbcfe8; }
.feature__text {
  font-size: 12px;
  line-height: 1.45;
  color: rgba(255, 255, 255, 0.86);
  padding-top: 1px;
}

.welcome__privacy {
  width: 100%;
  display: flex;
  align-items: flex-start;
  gap: 9px;
  padding: 10px 13px;
  border-radius: 14px;
  background: rgba(4, 16, 28, 0.28);
  border: 1px solid rgba(255, 255, 255, 0.08);
  text-align: left;
}
.welcome__privacy-icon {
  display: inline-flex;
  width: 17px;
  height: 17px;
  color: #86efac;
  flex-shrink: 0;
  margin-top: 1px;
}
.welcome__privacy-icon svg { width: 100%; height: 100%; }
.welcome__privacy-text {
  font-size: 11px;
  line-height: 1.5;
  color: rgba(255, 255, 255, 0.62);
}

.welcome__cta {
  margin-top: 2px;
  min-width: 190px;
  background: linear-gradient(180deg, #ffffff, #f1f6f9);
  color: #0b1f3a;
  box-shadow: 0 14px 30px rgba(0, 0, 0, 0.28), inset 0 1px 0 rgba(255, 255, 255, 0.8);
}
.welcome__cta:hover {
  background: #ffffff;
  filter: none;
  box-shadow: 0 17px 34px rgba(0, 0, 0, 0.34), inset 0 1px 0 rgba(255, 255, 255, 0.9);
}
.welcome__cta svg { transition: transform 0.18s ease; }
.welcome__cta:hover svg { transform: translateX(2px); }

@media (max-width: 460px) {
  .welcome__features { grid-template-columns: 1fr; }
  .feature { min-height: 0; }
}
</style>
