<script setup lang="ts">
import { onShow } from '@dcloudio/uni-app'
import { ref } from 'vue'
// #ifdef H5
import PsouDesktopShell from '@/components/psou-desktop-shell/psou-desktop-shell.vue'
// #endif
import PsouBrand from '@/components/psou-brand/psou-brand.vue'
import PsouMobileTabbar from '@/components/psou-mobile-tabbar/psou-mobile-tabbar.vue'
import PsouSearchDiscovery from '@/components/psou-search-discovery/psou-search-discovery.vue'
import { useResponsive } from '@/composables/useResponsive'
import { openHomePage, openSearchResultPage } from '@/library/navigation'
import { SEARCH_CATEGORY_GROUPS } from '@/library/search-categories'

definePage({
  style: {
    navigationBarTitleText: '搜索',
  },
})

const { isDesktop } = useResponsive()
const keyword = ref('')

onShow(() => {
  keyword.value = ''
})

function search(value: string) {
  const next = value.trim()
  if (!next)
    return
  keyword.value = next
  openSearchResultPage(next)
}

function goHome() {
  openHomePage()
}
</script>

<template>
  <!-- #ifdef H5 -->
  <PsouDesktopShell
    v-if="isDesktop"
    sidebar="none"
    :search-visible="false"
    @home="goHome"
  >
    <PsouSearchDiscovery
      v-model="keyword"
      :groups="SEARCH_CATEGORY_GROUPS"
      layout="desktop"
      @search="search"
    />
  </PsouDesktopShell>
  <!-- #endif -->

  <view v-if="!isDesktop" class="psou-mobile-page with-tabbar">
    <view class="m-search-brandbar">
      <PsouBrand compact show-description @click="goHome" />
    </view>
    <PsouSearchDiscovery
      v-model="keyword"
      :groups="SEARCH_CATEGORY_GROUPS"
      layout="mobile"
      @search="search"
    />
    <PsouMobileTabbar current="search" />
  </view>
</template>

<style lang="scss" scoped>
.m-search-brandbar {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  min-height: 56px;
  align-items: center;
  padding: 9px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.055);
  background: rgba(7, 9, 18, 0.8);
  backdrop-filter: blur(20px) saturate(150%);
  -webkit-backdrop-filter: blur(20px) saturate(150%);
}
</style>
