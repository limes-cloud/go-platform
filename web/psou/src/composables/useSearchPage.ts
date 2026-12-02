import type { ResourcePlatform, SearchResultItem, TransferResourceReply } from '@/api/psou/type'
import { onLoad, onShow } from '@dcloudio/uni-app'
import { computed, nextTick, ref } from 'vue'
import { platformMap, platformOptions, platformTabIcon } from '@/api/psou/platform'
import { checkSearchLinks, quickSearchResources, transferSearchResource } from '@/api/psou/service'
import { useResponsive } from '@/composables/useResponsive'
import { trackEvent, trackPageView } from '@/library/tracker'

export function useSearchPage() {
  const LINK_CHECK_BATCH_SIZE = 24
  const { isDesktop } = useResponsive()

  const keyword = ref('')
  const activePlatform = ref<ResourcePlatform | 'all'>('all')
  const allResults = ref<SearchResultItem[]>([])
  const loading = ref(false)
  const error = ref('')
  const searched = ref(false)
  const extractingToken = ref('')
  const transferVisible = ref(false)
  const transferResource = ref<SearchResultItem | null>(null)
  const transferState = ref<'loading' | 'success' | 'error'>('loading')
  const transferResult = ref<TransferResourceReply | null>(null)
  const transferError = ref('')
  let requestId = 0
  let transferRequestId = 0
  let lastSubmit = { keyword: '', at: 0 }

  const results = computed(() => {
    if (activePlatform.value === 'all')
      return allResults.value
    return allResults.value.filter(item => item.platform === activePlatform.value)
  })
  const showSearchDiscovery = computed(() => !loading.value && !error.value && !searched.value)
  const tabs = computed(() => {
    const platformCounts = platformOptions
      .map(platform => ({
        key: platform,
        label: platformMap[platform].label,
        icon: platformTabIcon(platform),
        count: allResults.value.filter(item => item.platform === platform).length,
      }))
      .filter(item => item.count > 0)
    return [
      { key: 'all' as const, label: '全部', count: allResults.value.length },
      ...platformCounts,
    ]
  })

  async function loadSearch(value = keyword.value) {
    const currentRequest = ++requestId
    const nextKeyword = value.trim()
    closeTransfer()
    keyword.value = nextKeyword
    error.value = ''
    activePlatform.value = 'all'
    extractingToken.value = ''

    if (!nextKeyword) {
      allResults.value = []
      loading.value = false
      searched.value = false
      return
    }

    const now = Date.now()
    if (lastSubmit.keyword !== nextKeyword || now - lastSubmit.at > 800) {
      lastSubmit = { keyword: nextKeyword, at: now }
      trackEvent('search_submit', { keywordLength: nextKeyword.length }, 'search')
    }
    const startedAt = Date.now()
    loading.value = true
    searched.value = true

    try {
      const data = await quickSearchResources(nextKeyword)
      if (currentRequest !== requestId)
        return
      const resultList = Array.isArray(data.list) ? data.list : []
      allResults.value = resultList.map(item => ({
        ...item,
        check: {
          state: 'pending',
          summary: '正在检查链接',
        },
      }))
      trackEvent('search_result_loaded', {
        resultCount: allResults.value.length,
        quarkCount: allResults.value.filter(item => item.platform === 'quark').length,
        baiduCount: allResults.value.filter(item => item.platform === 'baidu').length,
        xunleiCount: allResults.value.filter(item => item.platform === 'xunlei').length,
        durationMs: Date.now() - startedAt,
      }, 'search')
      void nextTick().then(() => checkResultLinks(allResults.value, currentRequest))
    }
    catch (requestError) {
      if (currentRequest !== requestId)
        return
      error.value = requestError instanceof Error ? requestError.message : '搜索失败'
      allResults.value = []
    }
    finally {
      if (currentRequest === requestId)
        loading.value = false
    }
  }

  async function checkResultLinks(items: SearchResultItem[], currentRequest: number) {
    const tokens = items.map(item => item.token).filter(Boolean)
    if (!tokens.length || currentRequest !== requestId)
      return

    for (let index = 0; index < tokens.length; index += LINK_CHECK_BATCH_SIZE) {
      const batchTokens = tokens.slice(index, index + LINK_CHECK_BATCH_SIZE)
      try {
        const reply = await checkSearchLinks(batchTokens)
        if (currentRequest !== requestId)
          return
        applyLinkCheckResults(batchTokens, reply.items || [])
      }
      catch {
        if (currentRequest !== requestId)
          return
        markLinkCheckUncertain(batchTokens)
      }
    }
  }

  function applyLinkCheckResults(
    batchTokens: string[],
    items: Awaited<ReturnType<typeof checkSearchLinks>>['items'],
  ) {
    const resultMap = new Map(items.map(item => [item.token, item] as const))
    const batchTokenSet = new Set(batchTokens)
    allResults.value = allResults.value.map((item) => {
      const result = resultMap.get(item.token)
      if (!result) {
        if (batchTokenSet.has(item.token)) {
          return {
            ...item,
            check: {
              state: 'uncertain',
              summary: '暂未确认链接状态',
            },
          }
        }
        return item
      }
      return {
        ...item,
        check: {
          state: result.state,
          summary: result.summary,
        },
      }
    })
  }

  function markLinkCheckUncertain(tokens: string[]) {
    const tokenSet = new Set(tokens)
    allResults.value = allResults.value.map(item => tokenSet.has(item.token)
      ? {
          ...item,
          check: {
            state: 'uncertain',
            summary: '暂未确认链接状态',
          },
        }
      : item)
  }

  onLoad((query) => {
    const initialKeyword = String(query?.q || '').trim()
    keyword.value = initialKeyword
    if (initialKeyword)
      void loadSearch(initialKeyword)
  })
  onShow(() => trackPageView('search'))

  function submitSearch(value: string) {
    const next = value.trim()
    keyword.value = next
    void loadSearch(next)
  }

  function selectPlatform(value: string) {
    activePlatform.value = value as ResourcePlatform | 'all'
  }

  async function extractResource(resource: SearchResultItem, recordClick = true) {
    if (!resource.token || extractingToken.value)
      return

    if (recordClick) {
      trackEvent('search_result_extract_click', {
        platform: resource.platform,
        resultCount: allResults.value.length,
      }, 'search')
    }
    const currentTransfer = ++transferRequestId
    transferResource.value = resource
    transferState.value = 'loading'
    transferResult.value = null
    transferError.value = ''
    transferVisible.value = true
    extractingToken.value = resource.token

    try {
      const result = await transferSearchResource(resource.token)
      if (currentTransfer !== transferRequestId)
        return
      transferResult.value = result
      transferState.value = 'success'
    }
    catch (error) {
      if (currentTransfer !== transferRequestId)
        return
      transferState.value = 'error'
      const reason = (error as Error & { reason?: string })?.reason
      if (reason === 'SearchLinkInvalidError')
        transferError.value = '转存凭证已失效，请重新搜索该资源'
      else if (reason === 'TOO_MANY_REQUESTS')
        transferError.value = '请求过于频繁，请稍后再试'
      else if (reason === 'SearchShareExpiredError')
        transferError.value = '该分享已被取消或失效，请切换其他资源试试'
      else
        transferError.value = '系统抽了一下，重试看看～'
    }
    finally {
      if (currentTransfer === transferRequestId)
        extractingToken.value = ''
    }
  }

  function closeTransfer() {
    transferRequestId += 1
    transferVisible.value = false
    extractingToken.value = ''
  }

  function retryTransfer() {
    const resource = transferResource.value
    if (resource)
      void extractResource(resource, false)
  }

  return {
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
  }
}
