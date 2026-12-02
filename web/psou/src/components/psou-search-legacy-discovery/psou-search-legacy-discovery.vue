<script setup lang="ts">
withDefaults(defineProps<{
  terms: string[]
  layout?: 'desktop' | 'mobile'
}>(), {
  layout: 'mobile',
})

const emit = defineEmits<{
  search: [keyword: string]
}>()

const benefits = [
  '主流网盘全覆盖',
  '提取结果直接可用',
  '真免费无广告',
]

function selectTerm(term: string) {
  emit('search', term)
}
</script>

<template>
  <view class="psou-search-legacy-discovery" :class="`psou-search-legacy-discovery--${layout}`">
    <view class="psou-search-legacy-discovery__intro">
      <view class="psou-search-legacy-discovery__headline">
        找网盘资源，<text class="psou-search-legacy-discovery__brand">一键</text>帮你搞定
      </view>
      <view class="psou-search-legacy-discovery__benefits">
        <view
          v-for="benefit in benefits"
          :key="benefit"
          class="psou-search-legacy-discovery__benefit"
        >
          <view class="psou-search-legacy-discovery__check">
            <u-icon name="checkmark" size="11px" color="#071114" />
          </view>
          <text>{{ benefit }}</text>
        </view>
      </view>
    </view>

    <view class="psou-search-legacy-discovery__catalog">
      <view class="psou-search-legacy-discovery__catalog-head">
        <text class="psou-search-legacy-discovery__catalog-title">
          什么都能搜
        </text>
        <text class="psou-search-legacy-discovery__catalog-subtitle">
          海量网盘资源，一搜即达
        </text>
      </view>
      <view class="psou-search-legacy-discovery__terms">
        <view
          v-for="term in terms"
          :key="term"
          class="psou-search-legacy-discovery__term"
          hover-class="psou-search-legacy-discovery__term--pressed"
          role="button"
          :aria-label="`搜索${term}`"
          @click="selectTerm(term)"
        >
          {{ term }}
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.psou-search-legacy-discovery {
  color: var(--psou-text);
}

.psou-search-legacy-discovery--desktop {
  width: min(860px, 100%);
  margin: 0 auto;
  padding: 34px 18px 24px;
}

.psou-search-legacy-discovery--mobile {
  padding: 24px 18px 104px;
}

.psou-search-legacy-discovery__intro {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.psou-search-legacy-discovery__headline {
  max-width: 760px;
  color: var(--psou-text);
  font-size: $font-lgxx;
  font-weight: 700;
  letter-spacing: -0.035em;
  line-height: 1.28;
}

.psou-search-legacy-discovery--desktop .psou-search-legacy-discovery__headline {
  font-size: 30px;
}

.psou-search-legacy-discovery__brand {
  background: linear-gradient(90deg, #a5b4fc, #c084fc, #60a5fa);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.psou-search-legacy-discovery__benefits {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 10px 24px;
  margin-top: 16px;
}

.psou-search-legacy-discovery__benefit {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--psou-text-2);
  font-size: $font-sm;
}

.psou-search-legacy-discovery__check {
  display: flex;
  width: 18px;
  height: 18px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: var(--psou-accent);
  box-shadow: 0 0 12px rgba(56, 214, 228, 0.22);
}

.psou-search-legacy-discovery__catalog {
  margin-top: 22px;
  padding: 22px 18px 18px;
  border: 1px solid var(--psou-border);
  border-radius: 16px;
  background:
    radial-gradient(circle at 50% 0, rgba(56, 214, 228, 0.08), transparent 42%),
    rgba(17, 20, 29, 0.72);
}

.psou-search-legacy-discovery--desktop .psou-search-legacy-discovery__catalog {
  padding: 24px;
}

.psou-search-legacy-discovery__catalog-head {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 7px;
  text-align: center;
}

.psou-search-legacy-discovery__catalog-title {
  font-size: $font-lgx;
  font-weight: 700;
  letter-spacing: 0.18em;
  background: linear-gradient(90deg, #a5b4fc, #c084fc, #60a5fa, #a5b4fc);
  background-size: 200% auto;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: psou-search-legacy-title-shimmer 3s linear infinite;
}

@keyframes psou-search-legacy-title-shimmer {
  to {
    background-position: 200% center;
  }
}

.psou-search-legacy-discovery__catalog-subtitle {
  color: var(--psou-text-3);
  font-size: $font-xs;
  letter-spacing: 0.08em;
}

.psou-search-legacy-discovery__terms {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 9px 8px;
  margin-top: 18px;
}

.psou-search-legacy-discovery__term {
  display: inline-flex;
  height: 32px;
  align-items: center;
  padding: 0 14px;
  border: 1px solid var(--psou-border-strong);
  border-radius: 999px;
  color: var(--psou-text-2);
  font-size: $font-sm;
  background: rgba(255, 255, 255, 0.025);
  cursor: pointer;
  transition: border-color 0.16s ease, color 0.16s ease, background-color 0.16s ease;
}

.psou-search-legacy-discovery__term:hover,
.psou-search-legacy-discovery__term--pressed {
  border-color: rgba(56, 214, 228, 0.42);
  color: var(--psou-accent);
  background: var(--psou-active-bg);
}

@media (max-width: 420px) {
  .psou-search-legacy-discovery--mobile {
    padding-right: 16px;
    padding-left: 16px;
  }

  .psou-search-legacy-discovery--mobile .psou-search-legacy-discovery__headline {
    font-size: 22px;
  }

  .psou-search-legacy-discovery--mobile .psou-search-legacy-discovery__benefits {
    flex-wrap: nowrap;
    gap: 8px;
  }

  .psou-search-legacy-discovery--mobile .psou-search-legacy-discovery__benefit {
    gap: 5px;
    font-size: $font-xs;
    white-space: nowrap;
  }

  .psou-search-legacy-discovery--mobile .psou-search-legacy-discovery__check {
    width: 16px;
    height: 16px;
  }

  .psou-search-legacy-discovery--mobile .psou-search-legacy-discovery__catalog {
    padding-right: 12px;
    padding-left: 12px;
  }

  .psou-search-legacy-discovery--mobile .psou-search-legacy-discovery__term {
    height: 30px;
    padding: 0 12px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .psou-search-legacy-discovery__catalog-title {
    animation: none;
  }
}
</style>
