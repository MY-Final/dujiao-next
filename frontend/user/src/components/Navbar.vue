<template>
  <header
    class="fixed inset-x-0 top-0 z-50 border-b border-border/50 bg-background/95 transition-shadow duration-300"
    :class="scrolled ? 'shadow-[0_10px_30px_-24px_rgba(0,0,0,0.4)]' : ''"
  >
    <nav
      class="mx-auto flex max-w-[1280px] items-center justify-between gap-3 px-4"
      :class="scrolled ? 'h-14' : 'h-16'"
    >
      <!-- Logo -->
      <router-link to="/" class="group flex min-w-0 shrink-0 items-center gap-2.5" :title="brandSiteName">
        <img
          v-if="brandLogo"
          :src="brandLogo"
          :alt="brandSiteName"
          class="h-8 w-8 shrink-0 rounded-xl object-cover transition-transform duration-300 group-hover:scale-105"
        />
        <span
          v-else
          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-primary via-indigo-500 to-violet-500 text-sm font-bold text-white shadow-sm transition-transform duration-300 group-hover:scale-105"
        >
          {{ brandInitial }}
        </span>
        <span class="max-w-40 truncate text-sm font-semibold tracking-tight sm:max-w-56">{{ brandSiteName }}</span>
      </router-link>

      <!-- Desktop Menu -->
      <div class="hidden items-center gap-1 rounded-full border border-border/60 bg-secondary/50 p-1 lg:flex">
        <template v-for="item in menuItems" :key="item.key">
          <router-link
            v-if="item.type === 'route'"
            :to="item.path"
            class="inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-4 text-sm font-medium transition-all"
            :class="isNavActive(item.path)
              ? 'bg-card text-foreground shadow-sm'
              : 'text-muted-foreground hover:text-foreground'"
          >
            {{ item.label }}
          </router-link>
          <a
            v-else
            :href="item.path"
            :target="item.target"
            rel="noopener noreferrer"
            class="inline-flex h-8 shrink-0 items-center whitespace-nowrap rounded-full px-4 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
          >
            {{ item.label }}
          </a>
        </template>
      </div>

      <!-- Right Side Actions -->
      <div class="flex shrink-0 items-center gap-1">
        <!-- Desktop actions -->
        <div class="hidden items-center gap-1 lg:flex">
          <router-link
            to="/cart"
            class="relative inline-flex h-8 items-center gap-1.5 rounded-full px-2.5 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary/70 hover:text-foreground"
          >
            <ShoppingCart class="h-4 w-4 shrink-0" />
            <span class="text-xs font-medium">{{ t('navbar.cart') }}</span>
            <span
              v-if="cartCount > 0"
              class="ml-0.5 inline-flex min-w-[1.1rem] items-center justify-center rounded-full bg-primary px-1.5 py-0.5 text-[10px] font-bold leading-none text-primary-foreground"
              :class="{ 'theme-bounce-in': cartBounce }"
            >
              {{ cartCount }}
            </span>
          </router-link>

          <router-link
            v-if="!userAuthStore.isAuthenticated"
            to="/guest/orders"
            class="inline-flex h-8 items-center whitespace-nowrap rounded-full px-3 text-sm font-medium text-muted-foreground transition-colors hover:bg-secondary/70 hover:text-foreground"
          >
            {{ t('navbar.guestOrders') }}
          </router-link>

          <div class="order-last">
          <Popover v-if="userAuthStore.isAuthenticated" v-model:open="userMenuOpen">
            <PopoverTrigger as-child>
              <button
                type="button"
                class="inline-flex h-10 items-center gap-2 rounded-full border border-border/60 bg-card/60 pl-1 pr-2.5 text-left transition-[color,border-color,background-color] hover:border-border hover:bg-secondary/70 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                :aria-label="navUserName"
              >
                <span class="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-gradient-to-br from-primary via-indigo-500 to-violet-500 text-xs font-bold text-primary-foreground">
                  {{ navUserInitial }}
                </span>
                <span class="max-w-28 truncate text-xs font-semibold text-foreground">{{ navUserName }}</span>
                <span v-if="navUserLevel" class="hidden max-w-20 shrink-0 truncate rounded-full bg-primary/10 px-1.5 py-0.5 text-[10px] font-semibold text-primary xl:inline">
                  {{ navUserLevel }}
                </span>
                <ChevronDown
                  class="h-3.5 w-3.5 shrink-0 text-muted-foreground transition-transform duration-200"
                  :class="userMenuOpen && 'rotate-180'"
                  aria-hidden="true"
                />
              </button>
            </PopoverTrigger>
            <PopoverContent align="end" class="w-64 rounded-2xl p-2">
              <div class="flex items-center gap-3 rounded-xl bg-secondary/50 p-2.5">
                <span class="grid h-9 w-9 shrink-0 place-items-center rounded-full bg-gradient-to-br from-primary via-indigo-500 to-violet-500 text-sm font-bold text-primary-foreground">
                  {{ navUserInitial }}
                </span>
                <span class="min-w-0 flex-1">
                  <span class="flex items-center gap-1.5">
                    <span class="truncate text-sm font-semibold text-foreground">{{ navUserName }}</span>
                    <span v-if="navUserLevel" class="max-w-24 shrink-0 truncate rounded-full bg-primary/10 px-1.5 py-0.5 text-[10px] font-semibold text-primary">
                      {{ navUserLevel }}
                    </span>
                  </span>
                  <span v-if="navUserEmail" class="mt-0.5 block truncate text-xs text-muted-foreground">{{ navUserEmail }}</span>
                </span>
              </div>
              <div class="mt-2 space-y-0.5">
                <router-link
                  to="/me"
                  class="flex items-center gap-2.5 rounded-xl px-2.5 py-2 text-sm font-medium text-foreground transition-colors hover:bg-secondary focus-visible:outline-2 focus-visible:outline-primary"
                  @click="userMenuOpen = false"
                >
                  <User class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                  {{ t('navbar.personalCenter') }}
                </router-link>
                <router-link
                  v-if="appStore.canAccessResellerConsole"
                  to="/reseller"
                  class="flex items-center gap-2.5 rounded-xl px-2.5 py-2 text-sm font-medium text-foreground transition-colors hover:bg-secondary focus-visible:outline-2 focus-visible:outline-primary"
                  @click="userMenuOpen = false"
                >
                  <Store class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                  {{ t('resellerConsole.title') }}
                </router-link>
                <button
                  type="button"
                  class="flex w-full items-center gap-2.5 rounded-xl px-2.5 py-2 text-left text-sm font-medium text-destructive transition-colors hover:bg-destructive/10 focus-visible:outline-2 focus-visible:outline-primary"
                  @click="userMenuOpen = false; userAuthStore.logout()"
                >
                  <LogOut class="h-4 w-4 shrink-0" aria-hidden="true" />
                  {{ t('navbar.logout') }}
                </button>
              </div>
            </PopoverContent>
          </Popover>
          </div>

          <span class="mx-1.5 h-4 w-px bg-border/70" aria-hidden="true"></span>

          <Button variant="ghost" size="icon" class="h-8 w-8 rounded-full text-muted-foreground transition-[color,background-color,transform] hover:bg-secondary/70 hover:text-foreground active:scale-90" @click="toggleTheme">
            <Sun v-if="theme === 'dark'" class="h-4 w-4" />
            <Moon v-else class="h-4 w-4" />
          </Button>

          <Popover v-model:open="langOpen">
            <PopoverTrigger as-child>
              <Button variant="ghost" size="sm" class="h-8 gap-1.5 rounded-full px-2.5 text-muted-foreground hover:bg-secondary/70 hover:text-foreground">
                <Languages class="h-4 w-4" />
                <span class="text-xs font-medium">{{ currentLocale }}</span>
              </Button>
            </PopoverTrigger>
            <PopoverContent align="end" class="w-40 p-1.5">
              <div class="px-2 pb-2 mb-1.5 border-b">
                <span class="text-xs text-muted-foreground">{{ t('navbar.selectLanguage') }}</span>
              </div>
              <button
                v-for="lang in languages"
                :key="lang.code"
                class="w-full text-left px-3 py-2 text-sm rounded-lg transition-colors flex items-center justify-between hover:bg-secondary"
                :class="{ 'font-semibold text-foreground bg-secondary/60': appStore.locale === lang.code }"
                @click="changeLanguage(lang.code)"
              >
                {{ lang.name }}
                <span v-if="appStore.locale === lang.code" class="h-1.5 w-1.5 rounded-full bg-primary"></span>
              </button>
            </PopoverContent>
          </Popover>

          <span class="mx-1.5 h-4 w-px bg-border/70" aria-hidden="true"></span>

          <Button
            v-if="!userAuthStore.isAuthenticated"
            as-child
            size="sm"
            class="h-8 rounded-full bg-primary px-4 text-xs font-semibold text-primary-foreground shadow-sm hover:bg-primary-hover"
          >
            <router-link to="/auth/login">
              {{ t('navbar.login') }}
            </router-link>
          </Button>
        </div>

        <!-- Mobile actions -->
        <Button variant="ghost" size="icon" class="h-9 w-9 rounded-full text-muted-foreground transition-transform active:scale-90 lg:hidden" @click="toggleTheme">
          <Sun v-if="theme === 'dark'" class="h-4 w-4" />
          <Moon v-else class="h-4 w-4" />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          class="h-9 w-9 rounded-full text-muted-foreground lg:hidden [&_svg]:size-5"
          @click="toggleMobileMenu"
        >
          <EllipsisVertical />
        </Button>
      </div>
    </nav>
  </header>

  <!-- Teleport drawer outside nav to avoid backdrop-filter containing block bug -->
  <Teleport to="body">
    <!-- Mobile Drawer Overlay -->
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0">
      <div v-if="showMobileMenu" class="lg:hidden fixed inset-0 z-[60] bg-black/40 backdrop-blur-sm" @click="showMobileMenu = false" style="overscroll-behavior: none;"></div>
    </Transition>

    <!-- Mobile Drawer (only items NOT in bottom nav) -->
    <Transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="translate-x-full"
      enter-to-class="translate-x-0"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="translate-x-0"
      leave-to-class="translate-x-full">
      <div v-if="showMobileMenu"
        class="lg:hidden fixed right-0 top-0 bottom-0 z-[70] w-72 max-w-[80vw] bg-card/95 backdrop-blur-xl border-l overflow-y-auto"
        style="overscroll-behavior: none;">
        <div class="p-5 space-y-1">
          <!-- Header -->
          <div class="flex items-center justify-between mb-4">
            <span class="text-xs font-semibold text-muted-foreground">{{ t('navbar.more') }}</span>
            <Button variant="secondary" size="icon" class="[&_svg]:size-5" @click="showMobileMenu = false">
              <X />
            </Button>
          </div>

          <!-- 当前登录用户 -->
          <router-link
            v-if="userAuthStore.isAuthenticated"
            to="/me"
            class="mb-4 flex items-center gap-3 rounded-2xl border border-border/60 bg-secondary/60 p-3 transition-colors hover:bg-secondary"
            @click="showMobileMenu = false"
          >
            <span class="grid h-10 w-10 shrink-0 place-items-center rounded-full bg-gradient-to-br from-primary via-indigo-500 to-violet-500 text-sm font-bold text-primary-foreground">
              {{ navUserInitial }}
            </span>
            <span class="min-w-0 flex-1">
              <span class="flex items-center gap-1.5">
                <span class="truncate text-sm font-semibold text-foreground">{{ navUserName }}</span>
                <span v-if="navUserLevel" class="shrink-0 rounded-full bg-primary/10 px-2 py-0.5 text-[10px] font-semibold text-primary">
                  {{ navUserLevel }}
                </span>
              </span>
              <span v-if="navUserEmail" class="mt-0.5 block truncate text-xs text-muted-foreground">{{ navUserEmail }}</span>
            </span>
            <ChevronRight class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          </router-link>

          <!-- Navigation items not in bottom nav -->
          <template v-for="item in mobileDrawerItems" :key="item.key">
            <Button v-if="item.type === 'route'" as-child variant="ghost"
              class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-muted-foreground [&_svg]:size-5">
              <router-link :to="item.path" @click="showMobileMenu = false"
                :class="isNavActive(item.path) ? '!bg-secondary !text-foreground' : ''">
                <component :is="item.icon" class="shrink-0 opacity-60" />
                {{ item.label }}
              </router-link>
            </Button>
            <Button v-else as-child variant="ghost"
              class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-muted-foreground [&_svg]:size-5">
              <a :href="item.path" :target="item.target" rel="noopener noreferrer" @click="showMobileMenu = false">
                <component :is="item.icon" class="shrink-0 opacity-60" />
                {{ item.label }}
              </a>
            </Button>
          </template>

          <!-- Guest orders (not in bottom nav) -->
          <Button v-if="!userAuthStore.isAuthenticated" as-child variant="ghost"
            class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-muted-foreground [&_svg]:size-5">
            <router-link to="/guest/orders" @click="showMobileMenu = false" active-class="!bg-secondary !text-foreground">
              <ClipboardList class="shrink-0 opacity-60" />
              {{ t('navbar.guestOrders') }}
            </router-link>
          </Button>

          <!-- Logout (login/me already in bottom nav) -->
          <Button v-if="userAuthStore.isAuthenticated" variant="ghost"
            class="w-full justify-start gap-3 h-auto py-3 rounded-xl text-sm text-destructive hover:text-destructive hover:bg-destructive/10 [&_svg]:size-5"
            @click="userAuthStore.logout(); showMobileMenu = false">
            <LogOut class="shrink-0 opacity-60" />
            {{ t('navbar.logout') }}
          </Button>

          <!-- Language Switcher -->
          <div class="mt-4 pt-4 border-t">
            <span class="text-xs text-muted-foreground font-semibold px-4">{{ t('navbar.selectLanguage') }}</span>
            <div class="mt-2 space-y-1">
              <button v-for="lang in languages" :key="lang.code" @click="changeLanguage(lang.code)"
                class="w-full text-left px-4 py-2.5 rounded-xl text-sm transition-colors min-h-[44px] flex items-center justify-between"
                :class="appStore.locale === lang.code
                  ? 'text-foreground font-semibold bg-secondary/60'
                  : 'text-muted-foreground hover:text-foreground'">
                {{ lang.name }}
                <span v-if="appStore.locale === lang.code"
                  class="w-1.5 h-1.5 rounded-full bg-primary"></span>
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '../stores/app'
import { useCartStore } from '../stores/cart'
import { useUserAuthStore } from '../stores/userAuth'
import { useTheme } from '../utils/theme'
import { getImageUrl } from '../utils/image'
import { useNavConfig } from '../composables/useNavConfig'
import { useNavUser } from '../composables/useNavUser'
import { getLocaleShortLabel, LOCALE_OPTIONS } from '../i18n'
import {
  Sun, Moon, ShoppingCart, ClipboardList, User, LogOut, Languages,
  EllipsisVertical, X, ChevronRight, ChevronDown, Store,
} from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'

const { t } = useI18n()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { theme, toggleTheme } = useTheme()
const { primaryNavItems, secondaryNavItems, isNavActive } = useNavConfig()
const { initial: navUserInitial, displayName: navUserName, email: navUserEmail, levelName: navUserLevel } = useNavUser()

const showMobileMenu = ref(false)
const langOpen = ref(false)
const userMenuOpen = ref(false)
const scrolled = ref(false)
const cartBounce = ref(false)

const menuItems = primaryNavItems

// Mobile drawer only shows items NOT in the bottom nav (Home, Products, Cart, Me are in bottom nav)
const mobileDrawerItems = secondaryNavItems

const languages = LOCALE_OPTIONS

const currentLocale = computed(() => getLocaleShortLabel(appStore.locale))

const cartCount = computed(() => cartStore.totalItems)

const brandSiteName = computed(() => {
  const text = String(appStore.config?.brand?.site_name || '').trim()
  return text !== '' ? text : 'Dujiao-Next'
})

const brandInitial = computed(() => brandSiteName.value.trim().charAt(0).toUpperCase() || 'D')

const brandLogo = computed(() => {
  const raw = String(appStore.config?.brand?.site_logo || '').trim()
  return raw ? getImageUrl(raw) : ''
})

const toggleMobileMenu = () => {
  showMobileMenu.value = !showMobileMenu.value
}

const changeLanguage = (langCode: string) => {
  appStore.setLocale(langCode)
  langOpen.value = false
}

let scrollRaf = 0
const handleScroll = () => {
  if (scrollRaf) return
  scrollRaf = window.requestAnimationFrame(() => {
    scrollRaf = 0
    scrolled.value = window.scrollY > 20
  })
}

// Cart badge bounce animation on count change
watch(cartCount, (newVal, oldVal) => {
  if (newVal > oldVal) {
    cartBounce.value = true
    setTimeout(() => { cartBounce.value = false }, 400)
  }
})

onMounted(() => {
  window.addEventListener('scroll', handleScroll, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('scroll', handleScroll)
  if (scrollRaf) window.cancelAnimationFrame(scrollRaf)
})
</script>
