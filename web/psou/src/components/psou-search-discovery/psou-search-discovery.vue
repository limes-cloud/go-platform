<script setup lang="ts">
import PsouSearchEntry from '@/components/psou-search-entry/psou-search-entry.vue'

interface SearchCategoryGroup {
  label: string
  terms: string[]
}

withDefaults(defineProps<{
  modelValue: string
  groups: SearchCategoryGroup[]
  layout?: 'desktop' | 'mobile'
}>(), {
  layout: 'mobile',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'search': [keyword: string]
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
  <view class="psou-search-discovery" :class="`psou-search-discovery--${layout}`">
    <view class="psou-search-discovery__intro">
      <view class="psou-search-discovery__eyebrow">
        全网资源聚合搜索
      </view>
      <view class="psou-search-discovery__headline">
        找网盘资源，<text class="psou-search-discovery__brand">一键</text>帮你搞定
      </view>
      <text class="psou-search-discovery__subline">
        输入关键词，聚合主流网盘公开分享结果
      </text>
      <view class="psou-search-discovery__search">
        <PsouSearchEntry
          :model-value="modelValue"
          :layout="layout"
          @update:model-value="emit('update:modelValue', $event)"
          @search="emit('search', $event)"
        />
      </view>
      <view class="psou-search-discovery__benefits" aria-label="服务能力">
        <view
          v-for="benefit in benefits"
          :key="benefit"
          class="psou-search-discovery__benefit"
        >
          <view class="psou-search-discovery__check">
            <u-icon name="checkmark" size="11px" color="#071114" />
          </view>
          <text>{{ benefit }}</text>
        </view>
      </view>
    </view>

    <view class="psou-search-discovery__catalog">
      <view class="psou-search-discovery__catalog-head">
        <text class="psou-search-discovery__catalog-kicker">
          DISCOVER BY TOPIC
        </text>
        <text class="psou-search-discovery__catalog-title">
          什么都能搜
        </text>
      </view>
      <view class="psou-search-discovery__groups">
        <view
          v-for="group in groups"
          :key="group.label"
          class="psou-search-discovery__group"
        >
          <text class="psou-search-discovery__group-label">
            {{ group.label }}
          </text>
          <view class="psou-search-discovery__terms">
            <button
              v-for="term in group.terms"
              :key="term"
              class="psou-search-discovery__term"
              :aria-label="`搜索${term}`"
              @click="selectTerm(term)"
            >
              {{ term }}
            </button>
          </view>
        </view>
      </view>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.psou-search-discovery {
  width: min(960px, 100%);
  margin: 0 auto;
  padding: 44px 22px 40px;
  color: var(--psou-text);
}

.psou-search-discovery__intro {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.psou-search-discovery__eyebrow {
  position: relative;
  padding-left: 26px;
  color: var(--psou-accent);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: $font-xs;
  letter-spacing: 0.16em;
}

.psou-search-discovery__eyebrow::before {
  position: absolute;
  top: 50%;
  left: 0;
  width: 18px;
  height: 1px;
  background: currentColor;
  content: '';
}

.psou-search-discovery__headline {
  max-width: 760px;
  margin-top: 13px;
  color: var(--psou-text);
  font-size: 42px;
  font-weight: 700;
  letter-spacing: -0.04em;
  line-height: 1.2;
}

.psou-search-discovery__brand {
  background: linear-gradient(105deg, #37d7e7, #7d83ff 52%, #c285ff);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.psou-search-discovery__subline {
  margin-top: 12px;
  color: var(--psou-text-2);
  font-size: $font-normal;
  line-height: 1.7;
}

.psou-search-discovery__search {
  width: 100%;
  margin-top: 24px;
}

.psou-search-discovery__benefits {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: center;
  gap: 10px 20px;
  margin-top: 20px;
}

.psou-search-discovery__benefit {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  color: var(--psou-text-2);
  font-size: $font-xs;
  white-space: nowrap;
}

.psou-search-discovery__check {
  display: flex;
  width: 17px;
  height: 17px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  background: var(--psou-accent);
  box-shadow: 0 0 14px rgba(55, 215, 231, 0.2);
}

.psou-search-discovery__catalog {
  margin-top: 36px;
  overflow: hidden;
  border: 1px solid var(--psou-border);
  border-radius: 24px;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.032), transparent 28%),
    rgba(13, 16, 31, 0.88);
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.24);
}

.psou-search-discovery__catalog-head {
  padding: 24px 26px 20px;
  border-bottom: 1px solid var(--psou-border);
  text-align: left;
}

.psou-search-discovery__catalog-kicker {
  display: block;
  margin-bottom: 7px;
  color: var(--psou-text-3);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: $font-xs;
  letter-spacing: 0.16em;
}

.psou-search-discovery__catalog-title {
  display: block;
  color: var(--psou-text);
  font-size: $font-lgxx;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.psou-search-discovery__groups {
  padding: 2px 26px 8px;
}

.psou-search-discovery__group {
  display: grid;
  padding: 18px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.055);
  gap: 16px;
  grid-template-columns: 90px minmax(0, 1fr);
}

.psou-search-discovery__group:last-child {
  border-bottom: 0;
}

.psou-search-discovery__group-label {
  padding-top: 10px;
  color: var(--psou-text-3);
  font-size: $font-xs;
  font-weight: 500;
  letter-spacing: 0.08em;
}

.psou-search-discovery__terms {
  display: flex;
  flex-wrap: wrap;
  align-content: flex-start;
  justify-content: flex-start;
  gap: 9px 8px;
}

.psou-search-discovery__term {
  display: inline-flex;
  width: auto;
  flex: 0 0 auto;
  min-height: 38px;
  align-items: center;
  margin: 0;
  padding: 0 15px;
  border: 1px solid var(--psou-border-strong);
  border-radius: 10px;
  color: var(--psou-text-2);
  font-family: inherit;
  font-size: $font-sm;
  line-height: 1;
  background: rgba(255, 255, 255, 0.022);
  cursor: pointer;
  transition: border-color 0.14s ease, color 0.14s ease, background-color 0.14s ease, transform 0.12s ease;
}

.psou-search-discovery__term::after {
  border: 0;
}

.psou-search-discovery__term:hover,
.psou-search-discovery__term:focus-visible {
  border-color: rgba(55, 215, 231, 0.36);
  color: var(--psou-text);
  background: rgba(55, 215, 231, 0.07);
  outline: 2px solid var(--psou-accent);
  outline-offset: 2px;
}

.psou-search-discovery__term:active {
  transform: scale(0.98);
}

@media (max-width: 640px) {
  .psou-search-discovery {
    padding: 32px 16px 104px;
  }

  .psou-search-discovery__headline {
    max-width: 330px;
    font-size: 27px;
    line-height: 1.3;
  }

  .psou-search-discovery__subline {
    max-width: 320px;
    margin-top: 10px;
    font-size: $font-sm;
  }

  .psou-search-discovery__search {
    margin-top: 20px;
  }

  .psou-search-discovery__benefits {
    gap: 8px 12px;
    margin-top: 16px;
  }

  .psou-search-discovery__catalog {
    margin-top: 28px;
    border-radius: 20px;
  }

  .psou-search-discovery__catalog-head {
    padding: 20px 18px 16px;
  }

  .psou-search-discovery__catalog-title {
    font-size: $font-lgx;
  }

  .psou-search-discovery__groups {
    padding: 0 18px 4px;
  }

  .psou-search-discovery__group {
    display: block;
    padding: 16px 0;
  }

  .psou-search-discovery__group-label {
    display: block;
    padding: 0 0 10px;
  }

  .psou-search-discovery__terms {
    gap: 8px;
  }

  .psou-search-discovery__term {
    min-height: 40px;
    padding: 0 13px;
    border-radius: 999px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .psou-search-discovery__term {
    transition: none;
  }
}
</style>
