export interface SearchCategoryGroup {
  label: string
  terms: string[]
}

export const SEARCH_CATEGORY_GROUPS: SearchCategoryGroup[] = [
  {
    label: '影视动漫',
    terms: ['电视剧', '电影', '美剧', '韩剧', '日剧', '综艺', '纪录片', '动漫', '国漫'],
  },
  {
    label: '阅读',
    terms: ['小说', '电子书', '漫画', '有声小说'],
  },
  {
    label: '素材办公',
    terms: ['素材', '图片素材', '字体', 'PPT', '模板', '简历模板', '工作报告', '办公文档'],
  },
  {
    label: '软件游戏',
    terms: ['软件', '游戏', '单机游戏'],
  },
  {
    label: '音频学习',
    terms: ['音乐', '无损音乐', '教程', '课程', '考研', '编程'],
  },
  {
    label: '生活收藏',
    terms: ['壁纸', '学习资料', '经典老歌'],
  },
]

export const SEARCH_CATEGORIES = SEARCH_CATEGORY_GROUPS.flatMap(group => group.terms)
