<script setup lang="ts">
import type { CoverTone } from '@/api/psou/type'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useInView } from '@/composables/useInView'
import { getPlatform } from '@/library/utils/platform'

defineOptions({
  options: {
    addGlobalClass: true,
    styleIsolation: 'shared',
  },
})

const props = withDefaults(defineProps<{
  cover?: string
  /** 多图轮播：有值时优先于 cover，多张时自动切换 */
  covers?: string[]
  /** 轮播间隔（毫秒） */
  interval?: number
  tone?: CoverTone
  glyph?: string
  variant?: 'page' | 'desktop' | 'slide' | 'slide-desktop'
  height?: string
  focusX?: number
  focusY?: number
  /** 懒加载封面：滚动进入视口附近后才请求图片，轮播非首屏可用。 */
  lazy?: boolean
  /** 竖图背景：按图片比例向下延伸展示，底部渐隐（需页面允许 overflow 外露） */
  bleed?: boolean
}>(), {
  cover: '',
  covers: () => [],
  interval: 5000,
  tone: 'teal',
  glyph: '',
  variant: 'page',
  height: '',
  focusX: 0.5,
  focusY: 0.5,
  lazy: false,
  bleed: false,
})

const clampFocus = (value: number) => Math.min(1, Math.max(0, value))

const REFERENCE_FOCUS_ASPECT = 12 / 5
const isH5 = getPlatform().startsWith('web')
const heroRef = ref<HTMLElement | null>(null)
const { inView } = useInView(heroRef, { enabled: props.lazy })
const slides = computed(() => {
  const source = props.covers?.length ? props.covers : [props.cover]
  return [...new Set(source.map(item => String(item || '').trim()).filter(Boolean))]
})
const slideIndex = ref(0)
const activeCover = computed(() => {
  if (props.lazy && !inView.value)
    return ''
  return slides.value[slideIndex.value] || ''
})
const loadedSlides = ref<string[]>([])
const activeSlides = computed(() => activeCover.value ? loadedSlides.value : [])
let slideTimer: ReturnType<typeof setInterval> | null = null

function stopSlideTimer() {
  if (slideTimer) {
    clearInterval(slideTimer)
    slideTimer = null
  }
}

function startSlideTimer() {
  stopSlideTimer()
  if (slides.value.length <= 1)
    return
  slideTimer = setInterval(() => {
    slideIndex.value = (slideIndex.value + 1) % slides.value.length
  }, Math.max(2000, props.interval))
}
const containerAspect = ref(0)
const containerSize = ref({ width: 0, height: 0 })
const imageAspect = ref(0)
let imageLoadToken = 0
let resizeObserver: ResizeObserver | null = null

const visibleFractionX = (aspect: number, image: number) => Math.min(1, aspect / image)
const visibleFractionY = (aspect: number, image: number) => Math.min(1, image / aspect)
const focusToImagePoint = (position: number, visible: number) => position * (1 - visible) + 0.5 * visible

function imagePointToFocus(point: number, visible: number) {
  if (visible >= 1 - 1e-6) {
    return 0.5
  }
  return clampFocus((point - 0.5 * visible) / (1 - visible))
}

function heroElement() {
  const target = heroRef.value as unknown as {
    getBoundingClientRect?: () => DOMRect
    $el?: HTMLElement
  } | null
  if (!target) {
    return null
  }
  if (typeof target.getBoundingClientRect === 'function') {
    return target as unknown as HTMLElement
  }
  return target.$el || null
}

function measureContainerAspect() {
  const element = heroElement()
  if (!isH5 || !element) {
    return
  }
  const rect = element.getBoundingClientRect()
  if (rect.width > 0 && rect.height > 0) {
    containerAspect.value = rect.width / rect.height
    containerSize.value = { width: rect.width, height: rect.height }
  }
}

function loadImageAspect() {
  if (!isH5 || typeof window === 'undefined' || typeof Image === 'undefined' || !activeCover.value) {
    imageAspect.value = 0
    return
  }
  imageAspect.value = 0
  const token = ++imageLoadToken
  const image = new Image()
  image.onload = () => {
    if (token !== imageLoadToken) {
      return
    }
    imageAspect.value = image.naturalWidth > 0 && image.naturalHeight > 0
      ? image.naturalWidth / image.naturalHeight
      : 0
  }
  image.onerror = () => {
    if (token === imageLoadToken) {
      imageAspect.value = 0
    }
  }
  image.src = activeCover.value
}

watch(activeCover, loadImageAspect, { immediate: true })
watch(slides, () => {
  slideIndex.value = 0
  loadedSlides.value = slides.value.slice(0, 1)
  startSlideTimer()
}, { immediate: true })
watch(activeCover, (cover) => {
  if (cover && !loadedSlides.value.includes(cover))
    loadedSlides.value = [...loadedSlides.value, cover]
}, { immediate: true })

onMounted(() => {
  if (!isH5) {
    return
  }
  measureContainerAspect()
  const element = heroElement()
  if (element && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(measureContainerAspect)
    resizeObserver.observe(element)
  }
  else if (typeof window !== 'undefined') {
    window.addEventListener('resize', measureContainerAspect)
  }
})

onBeforeUnmount(() => {
  stopSlideTimer()
  resizeObserver?.disconnect()
  resizeObserver = null
  if (typeof window !== 'undefined') {
    window.removeEventListener('resize', measureContainerAspect)
  }
  imageLoadToken += 1
})

const resolvedFocus = computed(() => {
  const focusX = clampFocus(props.focusX)
  const focusY = clampFocus(props.focusY)
  if (props.variant !== 'slide' || !imageAspect.value || !containerAspect.value) {
    return { x: focusX, y: focusY }
  }

  const referenceVisibleX = visibleFractionX(REFERENCE_FOCUS_ASPECT, imageAspect.value)
  const referenceVisibleY = visibleFractionY(REFERENCE_FOCUS_ASPECT, imageAspect.value)
  const currentVisibleX = visibleFractionX(containerAspect.value, imageAspect.value)
  const currentVisibleY = visibleFractionY(containerAspect.value, imageAspect.value)

  return {
    x: imagePointToFocus(focusToImagePoint(focusX, referenceVisibleX), currentVisibleX),
    y: imagePointToFocus(focusToImagePoint(focusY, referenceVisibleY), currentVisibleY),
  }
})

const coverStyle = computed(() => {
  if (!activeCover.value) {
    return undefined
  }
  const x = resolvedFocus.value.x * 100
  const y = resolvedFocus.value.y * 100
  return {
    backgroundImage: `url("${activeCover.value}")`,
    backgroundPosition: `${x}% ${y}%`,
  }
})

const bleedActive = computed(() => props.bleed && imageAspect.value > 0 && imageAspect.value < 1)
const desktopBleed = computed(() => props.variant === 'desktop' || props.variant === 'slide-desktop')
const backdropHeight = computed(() => {
  const { width, height } = containerSize.value
  if (!props.bleed || !width || !height) {
    return 0
  }
  if (!bleedActive.value) {
    return height
  }
  // PC 端左右铺满、上下居中裁切，只保留 hero 下方的渐隐延伸
  if (desktopBleed.value) {
    return height + 240
  }
  return width / imageAspect.value
})

const bleedOverlayStyle = computed(() => {
  const heroHeight = containerSize.value.height
  if (!props.bleed || !heroHeight || !backdropHeight.value) {
    return undefined
  }
  const overlayHeight = Math.max(heroHeight, Math.min(backdropHeight.value, heroHeight + 240))
  const stop = Math.round((heroHeight / overlayHeight) * 1000) / 10
  return {
    '--psou-bleed-height': `${overlayHeight}px`,
    '--psou-bleed-overlay': `linear-gradient(180deg, rgba(3, 7, 15, 0.05) 0%, rgba(3, 7, 15, 0.7) ${stop}%, rgba(3, 7, 15, 0) 100%)`,
  }
})

function slideStyle(slide: string) {
  const base = (slide === activeCover.value && coverStyle.value) || {
    backgroundImage: `url("${slide}")`,
    backgroundPosition: 'center',
  }
  if (!props.bleed || !backdropHeight.value) {
    return base
  }

  const style: Record<string, string> = { ...base, height: `${backdropHeight.value}px` }
  if (bleedActive.value && desktopBleed.value) {
    style.backgroundSize = '100% auto'
    style.backgroundPosition = 'center'
  }
  else {
    style.backgroundSize = bleedActive.value ? 'contain' : 'cover'
    style.backgroundPosition = bleedActive.value ? 'top center' : 'center'
  }

  const heroHeight = containerSize.value.height
  const fadeStart = Math.min(backdropHeight.value, heroHeight * 0.8)
  const fadeEnd = Math.min(backdropHeight.value, heroHeight + 240)
  const mask = `linear-gradient(180deg, #000 0px, #000 ${fadeStart}px, transparent ${fadeEnd}px)`
  style.maskImage = mask
  style.webkitMaskImage = mask
  return style
}
</script>

<template>
  <view
    ref="heroRef"
    class="psou-tone-hero"
    :class="[
      `psou-tone--${tone}`,
      `psou-tone-hero--${variant}`,
      { 'psou-tone-hero--bleed': bleed, 'psou-tone-hero--bleeding': bleedActive },
    ]"
    :style="[{ height: height || undefined }, bleedOverlayStyle]"
  >
    <!-- #ifdef H5 -->
    <view
      v-for="slide in activeSlides"
      :key="slide"
      class="psou-tone-hero__cover psou-tone-hero__cover--background"
      :class="{ 'is-active': slide === activeCover }"
      :style="slideStyle(slide)"
    />
    <!-- #endif -->
    <!-- #ifndef H5 -->
    <image v-if="activeCover" class="psou-tone-hero__cover" :src="activeCover" mode="aspectFill" lazy-load />
    <!-- #endif -->
    <view v-if="!activeCover" class="psou-tone-hero__pattern" />
    <text v-if="!activeCover && glyph" class="psou-tone-hero__glyph">
      {{ glyph }}
    </text>
    <slot />
  </view>
</template>

<style lang="scss" scoped>
.psou-tone-hero {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
  isolation: isolate;
  background: #07121a;
  color: #fff;
}

.psou-tone-hero.psou-tone--blue {
  background: linear-gradient(0deg, #03101e, #07365c 52%, #0a6583);
}

.psou-tone-hero.psou-tone--teal {
  background: linear-gradient(0deg, #031013, #07383d 52%, #0a5b63);
}

.psou-tone-hero.psou-tone--gold {
  background: linear-gradient(0deg, #171005, #4d320e 52%, #85581a);
}

.psou-tone-hero.psou-tone--rose {
  background: linear-gradient(0deg, #1e0710, #59152d 52%, #8a2548);
}

.psou-tone-hero.psou-tone--violet {
  background: linear-gradient(0deg, #120820, #352050 52%, #55357c);
}

.psou-tone-hero.psou-tone--indigo {
  background: linear-gradient(0deg, #070c1c, #192e5c 52%, #294b8b);
}

.psou-tone-hero--desktop.psou-tone--blue,
.psou-tone-hero--slide-desktop.psou-tone--blue {
  background: linear-gradient(112deg, #03101e, #07365c 48%, #0a6583);
}

.psou-tone-hero--desktop.psou-tone--teal,
.psou-tone-hero--slide-desktop.psou-tone--teal {
  background: linear-gradient(112deg, #031013, #07383d 48%, #0a5b63);
}

.psou-tone-hero--desktop.psou-tone--gold,
.psou-tone-hero--slide-desktop.psou-tone--gold {
  background: linear-gradient(112deg, #171005, #4d320e 48%, #85581a);
}

.psou-tone-hero--desktop.psou-tone--rose,
.psou-tone-hero--slide-desktop.psou-tone--rose {
  background: linear-gradient(112deg, #1e0710, #59152d 48%, #8a2548);
}

.psou-tone-hero--desktop.psou-tone--violet,
.psou-tone-hero--slide-desktop.psou-tone--violet {
  background: linear-gradient(112deg, #120820, #352050 48%, #55357c);
}

.psou-tone-hero--desktop.psou-tone--indigo,
.psou-tone-hero--slide-desktop.psou-tone--indigo {
  background: linear-gradient(112deg, #070c1c, #192e5c 48%, #294b8b);
}

.psou-tone-hero.psou-tone-hero--slide-desktop {
  background: #05070f;
}

.psou-tone-hero__cover {
  position: absolute;
  inset: 0;
  z-index: 0;
  width: 100%;
  height: 100%;
}

.psou-tone-hero__cover--background {
  background-repeat: no-repeat;
  background-size: cover;
  opacity: 0;
  transition: opacity 0.8s ease;
}

.psou-tone-hero__cover--background.is-active {
  opacity: 1;
}

.psou-tone-hero--slide-desktop .psou-tone-hero__cover {
  left: 120px;
  width: calc(100% - 120px);
  -webkit-mask-image: linear-gradient(90deg, transparent 0%, #000 120px);
  mask-image: linear-gradient(90deg, transparent 0%, #000 120px);
}

.psou-tone-hero::after {
  position: absolute;
  inset: 0;
  z-index: 1;
  content: '';
}

.psou-tone-hero--page::after,
.psou-tone-hero--slide::after {
  background: linear-gradient(180deg, rgba(3, 7, 15, 0.05), rgba(3, 7, 15, 1));
}

.psou-tone-hero--desktop::after {
  background:
    linear-gradient(90deg, rgba(2, 6, 10, 0.42), rgba(2, 6, 10, 0.06) 58%, rgba(2, 6, 10, 0.36)),
    linear-gradient(
      0deg,
      #05070f 0%,
      rgba(5, 7, 15, 0.9) 14%,
      rgba(5, 7, 15, 0.35) 42%,
      transparent 62%
    );
}

.psou-tone-hero--slide-desktop::after {
  background: linear-gradient(180deg, rgba(2, 6, 8, 0.08), rgba(2, 6, 8, 0.18) 40%, rgba(2, 6, 8, 1));
}

.psou-tone-hero--bleed {
  overflow: visible;
}

.psou-tone-hero--bleeding::after {
  height: var(--psou-bleed-height, 100%);
  background: var(--psou-bleed-overlay, linear-gradient(180deg, rgba(3, 7, 15, 0.05), rgba(3, 7, 15, 0.6)));
}

.psou-tone-hero__pattern {
  position: absolute;
  inset: 0;
  z-index: 0;
  background:
    radial-gradient(230px 160px at 82% 22%, rgba(56, 214, 228, 0.26), transparent 70%),
    repeating-radial-gradient(circle at 82% 28%, transparent 0 28px, rgba(255, 255, 255, 0.045) 28px 29px);
}

.psou-tone-hero--desktop .psou-tone-hero__pattern {
  background:
    radial-gradient(520px 300px at 80% 18%, rgba(56, 214, 228, 0.24), transparent 70%),
    repeating-radial-gradient(circle at 82% 26%, transparent 0 28px, rgba(255, 255, 255, 0.045) 28px 29px);
}

.psou-tone-hero--slide .psou-tone-hero__pattern {
  background:
    radial-gradient(220px 160px at 82% 22%, rgba(56, 214, 228, 0.3), transparent 70%),
    repeating-radial-gradient(circle at 82% 28%, transparent 0 30px, rgba(255, 255, 255, 0.045) 30px 31px);
}

.psou-tone-hero--slide-desktop .psou-tone-hero__pattern {
  background:
    radial-gradient(520px 300px at 82% 16%, rgba(56, 214, 228, 0.28), transparent 70%),
    repeating-radial-gradient(circle at 82% 22%, transparent 0 26px, rgba(255, 255, 255, 0.045) 26px 27px);
}

.psou-tone-hero__glyph {
  position: absolute;
  z-index: 0;
  color: rgba(255, 255, 255, 0.1);
  font-family: 'Noto Serif SC', serif;
  font-weight: 900;
  line-height: 1;
  transform: rotate(-7deg);
}

.psou-tone-hero--page .psou-tone-hero__glyph {
  top: 42%;
  right: 18px;
  font-size: 128px;
  transform: translateY(-50%) rotate(-7deg);
}

.psou-tone-hero--desktop .psou-tone-hero__glyph {
  top: 12%;
  right: 8%;
  color: rgba(255, 255, 255, 0.07);
  font-size: 310px;
}

.psou-tone-hero--slide .psou-tone-hero__glyph {
  top: 50%;
  right: 18px;
  font-size: 132px;
  transform: translateY(-50%) rotate(-7deg);
}

.psou-tone-hero--slide-desktop .psou-tone-hero__glyph {
  top: -50px;
  right: 250px;
  color: rgba(255, 255, 255, 0.055);
  font-size: 340px;
}
</style>
