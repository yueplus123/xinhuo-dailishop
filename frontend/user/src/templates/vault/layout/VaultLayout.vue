<template>
  <div class="vault-scope">
    <div class="flex min-h-screen w-full flex-col lg:flex-row">
      <!-- 桌面端左侧常驻导航栏（登录页/未登录隐藏） -->
      <aside v-if="showNavigation" class="hidden lg:sticky lg:top-0 lg:flex lg:h-screen lg:w-[232px] lg:shrink-0 lg:flex-col lg:border-r lg:bg-card">
      <!-- 品牌 Logo -->
      <div class="flex h-[70px] items-center border-b px-5">
        <RouterLink class="inline-flex min-w-0 items-center gap-2.5 text-[18px] font-extrabold tracking-[-0.02em] text-foreground" to="/" :title="brandName">
          <img v-if="brandLogo" :src="brandLogo" :alt="brandName" class="h-8 w-8 shrink-0 object-contain" />
          <span class="truncate">{{ brandName }}</span>
        </RouterLink>
      </div>

      <!-- 主导航 + 个人中心入口 -->
      <nav class="flex-1 space-y-1 overflow-y-auto px-3 py-4">
        <RouterLink
          to="/"
          class="flex items-center gap-2.5 rounded-xl px-3.5 py-2.5 text-[14.5px] font-semibold transition-colors"
          :class="isHomeActive ? 'bg-primary text-primary-foreground shadow-sm' : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
        >
          <Home class="h-4 w-4 shrink-0" />
          <span>{{ t('nav.home') }}</span>
        </RouterLink>

        <RouterLink
          to="/cart"
          class="flex items-center justify-between gap-2 rounded-xl px-3.5 py-2.5 text-[14.5px] font-semibold transition-colors"
          :class="isCartActive ? 'bg-primary text-primary-foreground shadow-sm' : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
        >
          <span class="flex items-center gap-2.5">
            <ShoppingCart class="h-4 w-4 shrink-0" />
            <span>{{ t('navbar.cart') }}</span>
          </span>
          <span
            v-if="cartCount > 0"
            class="grid h-5 min-w-5 place-items-center rounded-full px-1.5 text-[11px] font-bold"
            :class="isCartActive ? 'bg-white/20 text-white' : 'bg-primary text-white'"
          >{{ cartCount }}</span>
        </RouterLink>

        <div class="px-3.5 pb-1 pt-4 text-[11px] font-bold uppercase tracking-[0.08em] text-muted-foreground">
          {{ t('navbar.personalCenter') }}
        </div>

        <RouterLink
          to="/me"
          class="flex items-center gap-2.5 rounded-xl px-3.5 py-2.5 text-[14.5px] font-semibold transition-colors"
          :class="isOverviewActive ? 'bg-primary text-primary-foreground shadow-sm' : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
        >
          <User class="h-4 w-4 shrink-0" />
          <span>{{ t('personalCenter.tabs.overview') }}</span>
        </RouterLink>

        <RouterLink
          to="/me/orders"
          class="flex items-center gap-2.5 rounded-xl px-3.5 py-2.5 text-[14.5px] font-semibold transition-colors"
          :class="isOrdersActive ? 'bg-primary text-primary-foreground shadow-sm' : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
        >
          <ShoppingBag class="h-4 w-4 shrink-0" />
          <span>{{ t('personalCenter.tabs.orders') }}</span>
        </RouterLink>
      </nav>

      <!-- 底部账号与工具区 -->
      <div class="space-y-3 border-t p-3">
        <div v-if="userAuthStore.isAuthenticated" class="flex items-center gap-2.5 rounded-xl bg-secondary/70 px-3 py-2.5">
          <div class="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-primary/15 text-xs font-extrabold text-primary">
            {{ userInitial }}
          </div>
          <div class="min-w-0 flex-1">
            <div class="truncate text-xs font-bold text-foreground">{{ userDisplayName }}</div>
            <div class="truncate text-[11px] text-muted-foreground">{{ userAuthStore.user?.email }}</div>
          </div>
          <button
            type="button"
            class="grid h-8 w-8 shrink-0 place-items-center rounded-full text-muted-foreground transition-colors hover:bg-destructive/10 hover:text-destructive"
            :aria-label="t('navbar.logout')"
            :title="t('navbar.logout')"
            @click="userAuthStore.logout()"
          >
            <LogOut class="h-4 w-4" />
          </button>
        </div>
        <RouterLink
          v-else
          to="/auth/login"
          class="flex h-10 w-full items-center justify-center gap-2 rounded-xl bg-primary text-sm font-bold text-primary-foreground transition-colors hover:bg-primary/90"
        >
          <User class="h-4 w-4" />
          <span>{{ t('navbar.login') }}</span>
        </RouterLink>

        <div class="flex items-center justify-between gap-2">
          <button
            class="flex h-9 flex-1 items-center justify-center gap-1.5 rounded-xl bg-secondary text-xs font-semibold text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary"
            type="button"
            :aria-label="t('resellerConsole.common.toggleTheme')"
            @click="toggleTheme"
          >
            <Sun v-if="theme === 'dark'" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </button>
          <div class="relative flex-1" ref="langEl">
            <button
              class="flex h-9 w-full items-center justify-center gap-1.5 rounded-xl bg-secondary text-xs font-semibold text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary"
              type="button"
              :aria-label="t('navbar.selectLanguage')"
              @click="toggleLang"
            >
              <Languages class="h-4 w-4" />
            </button>
            <div v-if="langOpen" class="absolute bottom-[calc(100%+8px)] left-0 z-[60] flex min-w-[168px] flex-col gap-0.5 rounded-md border bg-card p-2 shadow-[var(--shadow-lg)]">
              <span class="px-3 pb-0.5 pt-1.5 text-[11px] font-bold uppercase tracking-[0.08em] text-muted-foreground">{{ t('navbar.selectLanguage') }}</span>
              <button v-for="lang in languages" :key="lang.code" class="flex w-full items-center justify-between gap-2.5 rounded-sm px-3 py-2 text-left text-sm font-semibold transition-colors hover:bg-secondary hover:text-foreground" :class="appStore.locale === lang.code ? 'text-primary' : 'text-muted-foreground'" @click="changeLanguage(lang.code)">
                {{ lang.name }}
                <span v-if="appStore.locale === lang.code" class="h-[7px] w-[7px] rounded-full bg-primary"></span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </aside>

    <!-- 右侧主内容列 -->
    <div class="flex min-w-0 flex-1 flex-col">
      <!-- 移动端顶栏（桌面端及登录页隐藏） -->
      <header v-if="showNavigation" class="sticky top-0 z-50 border-b bg-[color:var(--bg)] lg:hidden">
        <div class="mx-auto flex h-[64px] w-full max-w-[1180px] items-center gap-3 px-4 sm:gap-5 sm:px-6">
          <RouterLink class="inline-flex min-w-0 items-center gap-2.5 text-[18px] font-extrabold tracking-[-0.02em] text-foreground" to="/" :title="brandName">
            <img v-if="brandLogo" :src="brandLogo" :alt="brandName" class="h-8 w-8 shrink-0 object-contain" />
            <span class="truncate">{{ brandName }}</span>
          </RouterLink>

          <div class="ml-auto flex items-center gap-2">
            <button class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" type="button" :aria-label="t('resellerConsole.common.toggleTheme')" @click="toggleTheme">
              <Sun v-if="theme === 'dark'" class="h-[18px] w-[18px]" />
              <Moon v-else class="h-[18px] w-[18px]" />
            </button>
            <RouterLink class="relative grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" to="/cart" :aria-label="t('navbar.cart')">
              <ShoppingCart class="h-[18px] w-[18px]" />
              <span v-if="cartCount > 0" class="absolute -right-[3px] -top-[3px] grid h-[19px] min-w-[19px] place-items-center rounded-full bg-primary px-[5px] text-[11px] font-bold text-white">{{ cartCount }}</span>
            </RouterLink>

            <!-- 移动端：更多菜单 -->
            <div class="relative" ref="moreEl">
              <button class="grid h-10 w-10 flex-none place-items-center rounded-full bg-secondary text-muted-foreground transition-colors hover:bg-primary/10 hover:text-primary" type="button" :aria-label="t('navbar.more')" @click="toggleMore">
                <Menu v-if="!moreOpen" class="pointer-events-none h-[18px] w-[18px]" />
                <X v-else class="pointer-events-none h-[18px] w-[18px]" />
              </button>
              <div v-if="moreOpen" class="absolute right-0 top-[calc(100%+8px)] z-[60] flex min-w-[178px] flex-col gap-0.5 rounded-md border bg-card p-2 shadow-[var(--shadow-lg)]">
                <RouterLink to="/" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ t('nav.home') }}</RouterLink>
                <RouterLink v-if="userAuthStore.isAuthenticated" to="/me" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ t('personalCenter.tabs.overview') }}</RouterLink>
                <RouterLink v-if="userAuthStore.isAuthenticated" to="/me/orders" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ t('personalCenter.tabs.orders') }}</RouterLink>
                <RouterLink v-else to="/auth/login" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="moreOpen = false">{{ t('navbar.login') }}</RouterLink>
                <button v-if="userAuthStore.isAuthenticated" class="flex w-full items-center gap-2.5 rounded-sm px-3 py-2.5 text-left text-sm font-semibold text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground" @click="userAuthStore.logout(); moreOpen = false">{{ t('navbar.logout') }}</button>
                <span class="px-3 pb-0.5 pt-1.5 text-[11px] font-bold uppercase tracking-[0.08em] text-muted-foreground">{{ t('navbar.selectLanguage') }}</span>
                <button v-for="lang in languages" :key="`ml-${lang.code}`" class="flex w-full items-center justify-between gap-2.5 rounded-sm px-3 py-2.5 text-left text-sm font-semibold transition-colors hover:bg-secondary hover:text-foreground" :class="appStore.locale === lang.code ? 'text-primary' : 'text-muted-foreground'" @click="changeLanguage(lang.code); moreOpen = false">
                  {{ lang.name }}
                  <span v-if="appStore.locale === lang.code" class="h-[7px] w-[7px] rounded-full bg-primary"></span>
                </button>
              </div>
            </div>
          </div>
        </div>
      </header>

      <!-- 页面内容 -->
      <main class="flex-1">
        <slot />
      </main>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  Home, Moon, Sun, ShoppingBag, ShoppingCart, Languages, Menu, X, User, LogOut,
} from 'lucide-vue-next'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useTheme } from '../../../utils/theme'
import { getImageUrl } from '../../../utils/image'
// 本地自托管字体（替代 Google Fonts CDN），仅 vault 模板加载
import '@fontsource/rubik/latin-400.css'
import '@fontsource/rubik/latin-500.css'
import '@fontsource/rubik/latin-600.css'
import '@fontsource/rubik/latin-700.css'
import '@fontsource/rubik/latin-800.css'
import '@fontsource/nunito-sans/latin-400.css'
import '@fontsource/nunito-sans/latin-500.css'
import '@fontsource/nunito-sans/latin-600.css'
import '@fontsource/nunito-sans/latin-700.css'
import '../styles/vault.css'

const { t } = useI18n()
const route = useRoute()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()

const showNavigation = computed(() => userAuthStore.isAuthenticated && !route.path.startsWith('/auth/'))
const isHomeActive = computed(() => route.path === '/' || route.path.startsWith('/products/'))
const isCartActive = computed(() => route.path === '/cart' || route.path === '/checkout')
const isOverviewActive = computed(() => route.path === '/me')
const isOrdersActive = computed(() => route.path.startsWith('/me/orders') || route.path.startsWith('/orders/'))

const userDisplayName = computed<string>(() => {
  const name = String(userAuthStore.user?.display_name || '').trim()
  if (name) return name
  const email = String(userAuthStore.user?.email || '').trim()
  return (email ? email.split('@')[0] : '') || 'Agent'
})
const userInitial = computed(() => (userDisplayName.value.slice(0, 1) || 'A').toUpperCase())

const langOpen = ref(false)
const moreOpen = ref(false)
const langEl = ref<HTMLElement | null>(null)
const moreEl = ref<HTMLElement | null>(null)

const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || 'D&J Studio')
const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const cartCount = computed(() => cartStore.totalItems)

const languages = [
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
  { code: 'en-US', name: 'English' },
]

const changeLanguage = (code: string) => {
  appStore.setLocale(code)
  langOpen.value = false
}

const toggleLang = () => { langOpen.value = !langOpen.value; moreOpen.value = false }
const toggleMore = () => { moreOpen.value = !moreOpen.value; langOpen.value = false }

const onDocClick = (e: MouseEvent) => {
  const target = e.target as Node
  if (langOpen.value && langEl.value && !langEl.value.contains(target)) langOpen.value = false
  if (moreOpen.value && moreEl.value && !moreEl.value.contains(target)) moreOpen.value = false
}

onMounted(() => {
  document.addEventListener('click', onDocClick)
  // Teleport 到 body 的浮层（Toast / ConfirmDialog / 公告弹窗 / Select 下拉）在
  // .vault-scope 之外，靠 body 上的这个 class 拿到 vault 配色，详见 styles/vault.css
  document.body.classList.add('vault-tokens')
})
onUnmounted(() => {
  document.removeEventListener('click', onDocClick)
  document.body.classList.remove('vault-tokens')
})
</script>
