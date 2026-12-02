<script setup lang="ts">
import type { SearchResultItem } from '@/api/psou/type'
import { computed } from 'vue'
import { platformMap } from '@/api/psou/platform'

defineOptions({
  options: {
    addGlobalClass: true,
    styleIsolation: 'shared',
  },
})

const props = withDefaults(defineProps<{
  resource: SearchResultItem
  detailed?: boolean
  extracting?: boolean
}>(), {
  detailed: false,
  extracting: false,
})

const emit = defineEmits<{
  extract: [resource: SearchResultItem]
}>()

const linkCheckPresentation = {
  pending: { label: '正在检查链接', tone: 'pending', icon: '', iconColor: '' },
  ok: { label: '链接有效', tone: 'ok', icon: 'checkmark-circle', iconColor: '#6ee7b7' },
  bad: { label: '链接已失效', tone: 'bad', icon: 'close-circle', iconColor: '#fca5a5' },
  locked: { label: '需要提取码', tone: 'locked', icon: '', iconColor: '' },
  uncertain: { label: '暂未确认链接状态', tone: 'uncertain', icon: '', iconColor: '' },
  unsupported: { label: '暂不支持检测', tone: 'uncertain', icon: '', iconColor: '' },
  invalid: { label: '链接凭证已失效', tone: 'bad', icon: 'close-circle', iconColor: '#fca5a5' },
} as const

interface PlatformDisplay {
  label: string
  glyph: string
  color: string
  icon?: string
}

const platform = computed<PlatformDisplay>(() => platformMap[props.resource.platform as keyof typeof platformMap] || {
  label: props.resource.platform || '未知平台',
  glyph: '链',
  color: '#68707f',
})

const sourceName = computed(() => {
  const source = props.resource.source?.trim() || ''
  const separatorIndex = source.indexOf(':')
  return separatorIndex > 0 ? source.slice(separatorIndex + 1) : source
})

const checkDisplay = computed(() => {
  const state = props.resource.check?.state
  if (!state)
    return null
  return {
    ...linkCheckPresentation[state],
    summary: props.resource.check?.summary || linkCheckPresentation[state].label,
  }
})

const extractionBlocked = computed(() => {
  const state = props.resource.check?.state
  return state === 'bad' || state === 'locked' || state === 'invalid' || state === 'unsupported'
})

const actionLabel = computed(() => {
  if (props.extracting)
    return '提取中'
  return extractionBlocked.value ? '不可提取' : '提取'
})

function handleExtract() {
  if (!extractionBlocked.value)
    emit('extract', props.resource)
}
</script>

<template>
  <view class="psou-result" :class="{ 'psou-result--detailed': detailed }">
    <view class="psou-result__top">
      <view
        class="psou-result__platform"
        :class="{ 'is-uc': resource.platform === 'uc' }"
        :style="{ backgroundColor: platform.color }"
      >
        <image
          v-if="platform.icon"
          class="psou-result__platform-icon"
          :src="platform.icon"
          mode="aspectFill"
        />
        <text v-else class="psou-result__platform-glyph">
          {{ platform.glyph }}
        </text>
      </view>
      <text class="psou-result__title">
        {{ resource.title }}
      </text>
      <view
        class="psou-result__action"
        :class="{ 'is-loading': extracting, 'is-disabled': extractionBlocked }"
        @click.stop="handleExtract"
      >
        {{ actionLabel }}
      </view>
    </view>
    <view v-if="checkDisplay" class="psou-result__check" :class="`is-${checkDisplay.tone}`">
      <u-loading
        v-if="checkDisplay.tone === 'pending'"
        mode="circle"
        color="#93c5fd"
        :size="14"
      />
      <u-icon
        v-else-if="checkDisplay.icon"
        :name="checkDisplay.icon"
        :color="checkDisplay.iconColor"
        size="14px"
      />
      <text class="psou-result__check-label">
        {{ checkDisplay.label }}
      </text>
      <text v-if="checkDisplay.summary !== checkDisplay.label" class="psou-result__check-summary">
        {{ checkDisplay.summary }}
      </text>
    </view>
    <view v-if="sourceName" class="psou-result__promo">
      <text class="psou-result__promo-text">
        数据来源于 {{ sourceName }}，本站只做聚合搜索，不存储任何资源内容。
      </text>
    </view>
  </view>
</template>

<style lang="scss" scoped>
.psou-result {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.055);
  box-shadow: 0 10px 36px rgba(0, 0, 0, 0.28), inset 0 1px 0 rgba(255, 255, 255, 0.05);
  backdrop-filter: blur(22px) saturate(140%);
  transition: border-color 0.2s ease, background 0.2s ease, box-shadow 0.2s ease, transform 0.2s ease;
}

.psou-result--detailed {
  padding: 16px 18px;
}

.psou-result--detailed:hover {
  border-color: rgba(56, 214, 228, 0.35);
  background: rgba(255, 255, 255, 0.09);
  box-shadow: 0 14px 44px rgba(0, 86, 107, 0.24), inset 0 1px 0 rgba(255, 255, 255, 0.1);
  transform: translateY(-2px);
}

.psou-result__top {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 12px;
}

.psou-result__platform {
  display: flex;
  width: 40px;
  height: 40px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  color: #fff;
  font-size: $font-sm;
  font-weight: 700;
}

.psou-result__platform-icon {
  display: block;
  width: 100%;
  height: 100%;
}

.psou-result__platform.is-uc .psou-result__platform-icon {
  box-sizing: border-box;
  padding: 8px;
  filter: brightness(0) invert(1);
}

.psou-result__platform-glyph {
  color: #fff;
}

.psou-result__title {
  min-width: 0;
  flex: 1;
  color: var(--psou-text);
  font-size: $font-md;
  font-weight: 600;
  line-height: 1.4;
  overflow-wrap: anywhere;
  word-break: break-word;
}

.psou-result__action {
  display: inline-flex;
  height: 34px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  padding: 0 14px;
  border-radius: 9px;
  color: #fff;
  font-size: $font-normal;
  font-weight: 500;
  background: linear-gradient(135deg, #22c7d8, #246bfd);
  box-shadow: 0 4px 14px rgba(36, 107, 253, 0.35);
  white-space: nowrap;
  transition: filter 0.18s ease, opacity 0.18s ease;
}

.psou-result--detailed .psou-result__action:hover {
  filter: brightness(1.12);
}

.psou-result__action.is-loading {
  opacity: 0.58;
  pointer-events: none;
}

.psou-result__action.is-disabled {
  opacity: 0.5;
  pointer-events: none;
  background: #4b5563;
  box-shadow: none;
}

.psou-result__check {
  display: flex;
  align-items: center;
  gap: 8px;
  min-height: 28px;
  padding: 4px 10px;
  border: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  color: var(--psou-text-2);
  font-size: $font-normal;
  line-height: 1.5;
  background: rgba(255, 255, 255, 0.045);
}

.psou-result__check-label {
  flex: 0 0 auto;
  font-weight: 600;
}

.psou-result__check-summary {
  min-width: 0;
  color: var(--psou-text-3);
  overflow-wrap: anywhere;
  word-break: break-word;
}

.psou-result__check.is-pending {
  color: #93c5fd;
}

.psou-result__check.is-ok {
  border-color: rgba(52, 211, 153, 0.24);
  color: #6ee7b7;
  background: rgba(52, 211, 153, 0.08);
}

.psou-result__check.is-bad {
  border-color: rgba(248, 113, 113, 0.24);
  color: #fca5a5;
  background: rgba(248, 113, 113, 0.08);
}

.psou-result__check.is-locked {
  border-color: rgba(251, 191, 36, 0.24);
  color: #fcd34d;
  background: rgba(251, 191, 36, 0.08);
}

.psou-result__check.is-uncertain {
  color: #cbd5e1;
}

.psou-result__promo {
  display: flex;
  align-items: flex-start;
  padding: 6px 10px;
  border: 1px solid rgba(251, 191, 36, 0.25);
  border-radius: 8px;
  color: #fcd34d;
  font-size: $font-normal;
  line-height: 1.55;
  background: rgba(251, 191, 36, 0.1);
}

.psou-result__promo-text {
  min-width: 0;
  flex: 1;
  overflow-wrap: anywhere;
  word-break: break-word;
}

@media (max-width: 767px) {
  .psou-result__title {
    font-size: $font-normal;
  }

  .psou-result__promo {
    padding: 5px 8px;
    font-size: $font-normal;
  }
}
</style>
