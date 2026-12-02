<script setup lang="ts">
// #ifdef H5
import PsouDesktopShell from '@/components/psou-desktop-shell/psou-desktop-shell.vue'
import PsouEmpty from '@/components/psou-empty/psou-empty.vue'
import PsouLoading from '@/components/psou-loading/psou-loading.vue'
// #endif
import PsouMobileBackNav from '@/components/psou-mobile-back-nav/psou-mobile-back-nav.vue'
import PsouMobileTabbar from '@/components/psou-mobile-tabbar/psou-mobile-tabbar.vue'
import PsouSearchField from '@/components/psou-search-field/psou-search-field.vue'
import PsouSearchLegacyDiscovery from '@/components/psou-search-legacy-discovery/psou-search-legacy-discovery.vue'
import PsouSearchResults from '@/components/psou-search-results/psou-search-results.vue'
import PsouTransferDialog from '@/components/psou-transfer-dialog/psou-transfer-dialog.vue'
import { useSearchPage } from '@/composables/useSearchPage'
import { goBackOrRoute, PSOU_ROUTES } from '@/library/navigation'
import { SEARCH_CATEGORIES } from '@/library/search-categories'

definePage({
  style: {
    navigationBarTitleText: '搜索',
  },
})

const {
  isDesktop,
  keyword,
  activePlatform,
  allResults,
  results,
  loading,
  error,
  searched,
  extractingToken,
  transferVisible,
  transferResource,
  transferState,
  transferResult,
  transferError,
  showSearchDiscovery,
  tabs,
  submitSearch,
  selectPlatform,
  extractResource,
  closeTransfer,
  retryTransfer,
} = useSearchPage()

function submitCurrentKeyword() {
  submitSearch(keyword.value)
}

function goBack() {
  goBackOrRoute(PSOU_ROUTES.search)
}
</script>

<template>
  <!-- #ifdef H5 -->
  <PsouDesktopShell
    v-if="isDesktop"
    sidebar="none"
    back
    search-centered
    :search-keyword="keyword"
    @back="goBack"
    @search="submitSearch"
  >
    <PsouSearchLegacyDiscovery
      v-if="showSearchDiscovery"
      :terms="SEARCH_CATEGORIES"
      layout="desktop"
      @search="submitSearch"
    />
    <PsouLoading v-else-if="loading" variant="search" text="盘搜 搜索中..." />
    <PsouEmpty v-else-if="error" mode="data" :text="error" />
    <view v-else class="pc-search-page">
      <PsouSearchResults
        :keyword="keyword"
        :total="allResults.length"
        :items="results"
        :tabs="tabs"
        :model-value="activePlatform"
        :searched="searched"
        :extracting-token="extractingToken"
        layout="desktop"
        @update:model-value="selectPlatform"
        @extract="extractResource"
      />

      <view class="pc-search-foot">
        PSOU RESOURCE SEARCH · 实时聚合检索
      </view>
    </view>
  </PsouDesktopShell>
  <!-- #endif -->

  <view v-if="!isDesktop" class="psou-mobile-page with-tabbar">
    <PsouMobileBackNav
      variant="solid"
      @back="goBack"
    >
      <view class="m-search-nav">
        <view class="m-search-nav__field">
          <PsouSearchField v-model="keyword" size="compact" @search="submitSearch" />
        </view>
        <view
          class="m-search-nav__submit"
          :class="{ 'is-disabled': !keyword.trim() }"
          role="button"
          aria-label="搜索"
          @click="submitCurrentKeyword"
        >
          <u-icon name="search" color="#ffffff" size="18px" />
        </view>
      </view>
    </PsouMobileBackNav>
    <PsouSearchLegacyDiscovery
      v-if="showSearchDiscovery"
      :terms="SEARCH_CATEGORIES"
      layout="mobile"
      @search="submitSearch"
    />
    <view v-else class="m-search-page">
      <PsouLoading v-if="loading" variant="search" text="盘搜 搜索中..." />
      <PsouEmpty v-else-if="error" mode="data" :text="error" />
      <PsouSearchResults
        v-else
        :keyword="keyword"
        :total="allResults.length"
        :items="results"
        :tabs="tabs"
        :model-value="activePlatform"
        :searched="searched"
        :extracting-token="extractingToken"
        layout="mobile"
        @update:model-value="selectPlatform"
        @extract="extractResource"
      />
    </view>
    <PsouMobileTabbar current="search" />
  </view>

  <PsouTransferDialog
    :visible="transferVisible"
    :resource="transferResource"
    :state="transferState"
    :result="transferResult"
    :error-message="transferError"
    :is-desktop="isDesktop"
    @close="closeTransfer"
    @retry="retryTransfer"
  />
</template>

<style lang="scss" scoped>
.pc-search-page {
  width: min(860px, 100%);
  margin: 0 auto;
  padding-top: 6px;
}

.pc-search-foot {
  padding: 30px 0 10px;
  color: var(--psou-text-3);
  font-family: 'SFMono-Regular', Consolas, monospace;
  font-size: $font-xs;
  letter-spacing: 0.1em;
  text-align: center;
}

.m-search-page {
  padding: 0 0 104px;
}

.m-search-nav {
  display: flex;
  width: min(560px, calc(100% - 28px));
  min-width: 0;
  margin: 0 auto;
  align-items: center;
  gap: 8px;
}

.m-search-nav__field {
  min-width: 0;
  flex: 1;
}

.m-search-nav__submit {
  display: flex;
  width: 36px;
  height: 36px;
  flex: 0 0 auto;
  align-items: center;
  justify-content: center;
  border-radius: 8px;
  background: #4562ff;
}

.m-search-nav__submit.is-disabled {
  opacity: 0.45;
  pointer-events: none;
}
</style>
