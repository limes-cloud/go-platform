import type { ResourcePlatform } from './type'

export const platformMap = {
  quark: { label: '夸克', glyph: '夸', color: '#0e6bff', icon: '/static/platforms/quark.png' },
  baidu: { label: '百度', glyph: '百', color: '#2932e1', icon: '/static/platforms/baidu.png' },
  uc: { label: 'UC', glyph: 'U', color: '#ff7900', icon: '/static/platforms/uc.png' },
  xunlei: { label: '迅雷', glyph: '迅', color: '#1f6fd6', icon: '/static/platforms/xunlei.png?v=20261129-brand' },
} as const

export const platformOptions: ResourcePlatform[] = ['quark', 'baidu', 'uc', 'xunlei']

const platformTabIcons: Partial<Record<ResourcePlatform, string>> = {
  uc: '/static/platforms/uc-tab.png',
}

export function platformTabIcon(platform: ResourcePlatform) {
  return platformTabIcons[platform] || platformMap[platform].icon
}
