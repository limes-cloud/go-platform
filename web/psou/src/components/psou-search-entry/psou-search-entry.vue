<script setup lang="ts">
import PsouSearchField from '@/components/psou-search-field/psou-search-field.vue'

withDefaults(defineProps<{
  modelValue: string
  layout?: 'desktop' | 'mobile'
}>(), {
  layout: 'mobile',
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'search': [value: string]
}>()

function submit(value: string) {
  const keyword = value.trim()
  if (keyword)
    emit('search', keyword)
}
</script>

<template>
  <view class="psou-search-entry" :class="`psou-search-entry--${layout}`">
    <view class="psou-search-entry__field">
      <PsouSearchField
        :model-value="modelValue"
        placeholder="搜索影视、音乐、游戏、软件…"
        @update:model-value="emit('update:modelValue', $event)"
        @search="submit"
      />
    </view>
    <view
      class="psou-search-entry__submit"
      :class="{ 'is-disabled': !modelValue.trim() }"
      role="button"
      tabindex="0"
      aria-label="搜索"
      @click="submit(modelValue)"
      @keyup.enter="submit(modelValue)"
    >
      <u-icon name="search" color="#ffffff" size="19px" />
    </view>
  </view>
</template>

<style lang="scss" scoped>
.psou-search-entry {
  display: flex;
  width: min(680px, 100%);
  height: 54px;
  margin: 0 auto;
  align-items: center;
  gap: 10px;
  padding: 5px 5px 5px 18px;
  border: 1px solid rgba(55, 214, 228, 0.22);
  border-radius: 18px;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.055), rgba(255, 255, 255, 0.02)),
    #0d1020;
  box-shadow: 0 16px 34px rgba(0, 0, 0, 0.24), inset 0 1px 0 rgba(255, 255, 255, 0.06);
  transition: border-color 0.16s ease, box-shadow 0.16s ease;
}

.psou-search-entry:focus-within {
  border-color: rgba(55, 214, 228, 0.65);
  box-shadow: 0 0 0 3px rgba(55, 214, 228, 0.08), 0 16px 34px rgba(0, 0, 0, 0.3);
}

.psou-search-entry__field {
  min-width: 0;
  flex: 1;
}

.psou-search-entry__field :deep(.psou-search) {
  height: 44px;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
}

.psou-search-entry__field :deep(.psou-search__input) {
  font-size: $font-normal;
}

.psou-search-entry__submit {
  display: flex;
  width: 44px;
  height: 44px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 14px;
  background: linear-gradient(105deg, #37d7e7, #7d83ff 52%, #c285ff);
  box-shadow: 0 8px 20px rgba(90, 103, 255, 0.26);
  cursor: pointer;
  transition: filter 0.12s ease, transform 0.12s ease;
}

.psou-search-entry__submit:active {
  transform: scale(0.96);
}

.psou-search-entry__submit.is-disabled {
  cursor: default;
  opacity: 0.42;
}

.psou-search-entry__submit:focus-visible {
  outline: 2px solid var(--psou-accent);
  outline-offset: 2px;
}

@media (max-width: 420px) {
  .psou-search-entry {
    height: 52px;
    padding-left: 15px;
    border-radius: 16px;
  }

  .psou-search-entry__field :deep(.psou-search) {
    height: 42px;
  }
}
</style>
