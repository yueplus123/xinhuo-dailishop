<template>
  <div class="relative min-h-screen overflow-hidden bg-background text-foreground pt-24 pb-16">
    <div class="container relative z-10 mx-auto px-4">
      <header class="theme-float relative mb-5 overflow-hidden rounded-[22px] bg-card md:rounded-[28px] lg:mb-6">
        <div class="relative flex flex-col gap-6 p-6 lg:flex-row lg:items-center lg:justify-between lg:p-8">
          <div class="flex min-w-0 items-center gap-4">
            <div class="flex h-16 w-16 shrink-0 items-center justify-center rounded-full bg-foreground text-2xl font-bold text-background">
              {{ displayInitial }}
            </div>
            <div class="min-w-0">
              <p class="text-[13px] font-semibold text-muted-foreground">
                {{ t('personalCenter.title') }}
              </p>
              <h1 class="mt-1 truncate text-2xl font-bold tracking-tight lg:text-[28px]">{{ userProfileStore.displayName }}</h1>
              <p class="mt-1 truncate text-sm text-muted-foreground">{{ userProfileStore.profile?.email || t('personalCenter.subtitle') }}</p>
            </div>
          </div>

          <div class="relative flex flex-wrap items-center gap-2">
            <Badge :variant="emailVerifiedVariant" size="sm">{{ emailVerifiedLabel }}</Badge>
          </div>
        </div>
      </header>

      <div class="grid grid-cols-1 gap-5 lg:grid-cols-12 lg:gap-6">
        <aside class="lg:col-span-3">
          <div class="theme-float rounded-[22px] bg-card p-2 lg:sticky lg:top-24">
            <div class="hidden flex-col gap-0.5 lg:flex">
              <button
                v-for="item in visibleSectionItems"
                :key="item.key"
                type="button"
                @click="switchSection(item.key)"
                class="flex w-full items-center gap-2.5 rounded-xl px-3 py-2.5 text-left text-sm font-semibold transition-colors focus-visible:outline-2 focus-visible:outline-primary"
                :class="currentSection === item.key
                  ? 'bg-foreground text-background'
                  : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
                :aria-current="currentSection === item.key ? 'page' : undefined"
              >
                <component :is="item.icon" class="h-4 w-4 shrink-0" />
                <span class="truncate">{{ t(item.label) }}</span>
              </button>
            </div>

            <div class="lg:hidden">
              <div class="flex gap-1 overflow-x-auto scrollbar-hide">
                <button
                  v-for="item in visibleSectionItems"
                  :key="item.key"
                  type="button"
                  @click="switchSection(item.key)"
                  class="h-9 shrink-0 rounded-full px-3.5 text-[13px] font-semibold transition-colors"
                  :class="currentSection === item.key
                    ? 'bg-foreground text-background'
                    : 'text-muted-foreground hover:bg-secondary hover:text-foreground'"
                >
                  <span class="flex items-center gap-1.5">
                    <component :is="item.icon" class="h-3.5 w-3.5" />
                    <span>{{ t(item.label) }}</span>
                  </span>
                </button>
              </div>
            </div>
          </div>
        </aside>

        <section class="pc-panels space-y-5 lg:col-span-9">
          <Alert
            v-if="globalAlert"
            :variant="pageAlertVariant(globalAlert.level)"
            :class="pageAlertToneClass(globalAlert.level)"
          >
            <AlertDescription>{{ globalAlert.message }}</AlertDescription>
          </Alert>

          <template v-if="currentSection === 'overview'">
            <!-- 数据一览 -->
            <div class="grid grid-cols-2 gap-4">
              <StatCard
                :label="t('personalCenter.tabs.orders')"
                :value="userProfileStore.loadingOrders ? '—' : userProfileStore.ordersTotal"
                :icon="ShoppingBag"
                tone="info"
                mono
              />
              <StatCard
                :label="t('personalCenter.overview.accountLabel')"
                :icon="ShieldCheck"
                :tone="emailVerifiedVariant === 'success' ? 'success' : 'warning'"
              >
                <template #value>
                  <Badge :variant="emailVerifiedVariant" size="sm">{{ emailVerifiedLabel }}</Badge>
                </template>
              </StatCard>
            </div>

            <!-- 我的专属价：独立于会员等级，没有专属价时不渲染 -->
            <div v-if="exclusivePriceItems.length > 0" class="theme-float rounded-[22px] bg-card p-5 md:p-6">
              <div class="mb-1 flex items-center gap-2">
                <BadgePercent class="h-5 w-5 text-muted-foreground" />
                <h3 class="text-[17px] font-bold">{{ t('personalCenter.exclusivePrice.title') }}</h3>
                <span v-if="hasMoreExclusivePrices" class="text-xs text-muted-foreground">{{ t('personalCenter.exclusivePrice.total', { n: exclusivePriceItems.length }) }}</span>
              </div>
              <p class="mb-4 text-xs text-muted-foreground">{{ t('personalCenter.exclusivePrice.hint') }}</p>
              <div class="space-y-3">
                <div
                  v-for="item in visibleExclusivePriceItems"
                  :key="item.key"
                  class="flex flex-col gap-2 rounded-2xl bg-secondary/60 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
                >
                  <div class="min-w-0">
                    <router-link
                      v-if="item.to"
                      :to="item.to"
                      class="block truncate text-sm font-semibold text-foreground hover:underline"
                    >{{ item.title }}</router-link>
                    <span v-else class="block truncate text-sm font-semibold text-muted-foreground">{{ item.title }}</span>
                    <div v-if="item.skuText" class="mt-0.5 truncate text-xs text-muted-foreground">{{ item.skuText }}</div>
                    <div v-if="item.unavailable" class="mt-0.5 text-xs text-muted-foreground">{{ t('personalCenter.exclusivePrice.unavailable') }}</div>
                  </div>
                  <div class="shrink-0 text-[17px] font-bold tabular-nums">{{ item.priceText }}</div>
                </div>
              </div>
              <div v-if="hasMoreExclusivePrices" class="mt-3 text-center">
                <Button variant="ghost" size="sm" class="rounded-full" @click="toggleExclusivePrices">
                  {{ exclusivePriceExpanded
                    ? t('personalCenter.exclusivePrice.collapse')
                    : t('personalCenter.exclusivePrice.showAll', { n: exclusivePriceItems.length }) }}
                </Button>
              </div>
            </div>

            <div class="theme-float rounded-[22px] bg-card p-5 md:p-6">
              <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
                <h3 class="text-[17px] font-bold">{{ t('personalCenter.overview.recentOrdersTitle') }}</h3>
                <router-link to="/me/orders" class="theme-pill-link">{{ t('personalCenter.overview.viewAllOrders') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" /></router-link>
              </div>

              <div v-if="userProfileStore.loadingOrders" class="space-y-3">
                <div
                  v-for="idx in 3"
                  :key="idx"
                  class="theme-skeleton h-16 rounded-2xl"
                ></div>
              </div>

              <div v-else-if="userProfileStore.recentOrders.length === 0" class="rounded-xl border border-dashed px-4 py-5 text-sm text-muted-foreground">
                {{ t('personalCenter.overview.emptyOrders') }}
              </div>

              <div v-else class="space-y-3">
                <div
                  v-for="order in userProfileStore.recentOrders"
                  :key="order.order_no"
                  class="rounded-2xl bg-secondary/60 px-4 py-3 transition-colors hover:bg-secondary"
                >
                  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                    <div>
                      <div class="text-xs text-muted-foreground">{{ t('orders.orderNo') }}：{{ order.order_no }}</div>
                      <div class="mt-1 text-sm font-semibold text-foreground">
                        {{ formatMoney(order.total_amount, order.currency) }}
                      </div>
                      <div class="mt-1 text-xs text-muted-foreground">{{ formatDate(order.created_at) }}</div>
                    </div>
                    <div class="flex flex-wrap items-center gap-2">
                      <Badge :variant="statusVariant(order.status)" size="sm">
                        {{ statusLabel(order.status) }}
                      </Badge>
                      <router-link :to="`/orders/${order.order_no}`" class="theme-pill-link">{{ t('orders.viewDetails') }}<ChevronRight class="h-3.5 w-3.5" aria-hidden="true" /></router-link>
                      <Button v-if="order.status === 'pending_payment'" as-child size="sm">
                        <router-link :to="`/pay?order_no=${order.order_no}`">{{ t('orders.payNow') }}</router-link>
                      </Button>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </template>

          <ProfilePanel v-else-if="currentSection === 'profile'" />
          <SecurityPanel v-else-if="currentSection === 'security'" />
          <OrdersPanel v-else-if="currentSection === 'orders'" />
          <WalletPanel v-else-if="currentSection === 'wallet'" />
          <AffiliatePanel v-else-if="currentSection === 'affiliate'" />
          <div v-else-if="currentSection === 'reseller' && canAccessResellerConsole" class="theme-float rounded-[22px] bg-card p-5 md:p-6">
            <h2 class="text-xl font-bold text-foreground">{{ t('resellerConsole.title') }}</h2>
            <p class="mt-2 text-sm text-muted-foreground">{{ t('resellerConsole.dashboard.description') }}</p>
            <Button as-child class="mt-5">
              <router-link to="/reseller">{{ t('resellerConsole.nav.dashboard') }}</router-link>
            </Button>
          </div>
          <GiftCardPanel v-else-if="currentSection === 'giftCard'" />
          <ApiPanel v-else-if="currentSection === 'api'" />
          <OrdersPanel v-else />
        </section>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ChevronRight, ShoppingBag, ShieldCheck, BadgePercent } from 'lucide-vue-next'
import { pageAlertVariant, pageAlertToneClass } from '../utils/alerts'
import StatCard from '../components/shared/StatCard.vue'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import ProfilePanel from './personal/ProfilePanel.vue'
import SecurityPanel from './personal/SecurityPanel.vue'
import OrdersPanel from './personal/OrdersPanel.vue'
import WalletPanel from './personal/WalletPanel.vue'
import GiftCardPanel from './personal/GiftCardPanel.vue'
import AffiliatePanel from './personal/AffiliatePanel.vue'
import ApiPanel from './personal/ApiPanel.vue'
import { usePersonalCenter, type PersonalSection } from '../composables/usePersonalCenter'

const { t } = useI18n()

const props = withDefaults(defineProps<{ section?: PersonalSection }>(), {
  section: 'overview',
})

const {
  userProfileStore, canAccessResellerConsole, visibleSectionItems, currentSection, globalAlert,
  displayInitial, switchSection, statusLabel, statusVariant, formatMoney, formatDate,
  emailVerifiedLabel, emailVerifiedVariant, exclusivePriceItems,
  visibleExclusivePriceItems, hasMoreExclusivePrices, exclusivePriceExpanded, toggleExclusivePrices,
} = usePersonalCenter(() => props.section)
</script>

<style scoped>
/* shortcut: 面板与 vault 共用，这里在外壳作用域内把主题色改指向墨色，面板里的按钮、选项卡、图标底随之变墨色；
   弹到 body 的弹窗不在作用域内，仍是主题蓝。 */
/* 面板主色改墨色的变量覆盖在 style.css（.pc-panels 与弹窗共用一份） */
/* shortcut: 各面板与 vault 模板共用，这里从外壳把它们的卡片改成浮起样式而不动面板文件；
   面板若改了卡片类名这里会失效，届时应给面板加样式开关。 */
.pc-panels :deep(.rounded-2xl.border.bg-card),
.pc-panels :deep(.rounded-xl.border.bg-card.shadow) {
  border-width: 0;
  border-radius: 22px;
  box-shadow: 0 1px 2px rgba(0, 0, 0, 0.04), 0 10px 28px -14px rgba(0, 0, 0, 0.14);
}
:global(.dark) .pc-panels :deep(.rounded-2xl.border.bg-card),
:global(.dark) .pc-panels :deep(.rounded-xl.border.bg-card.shadow) {
  box-shadow: 0 0 0 1px rgba(255, 255, 255, 0.06);
}
</style>
