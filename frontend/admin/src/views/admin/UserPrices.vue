<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import { useDebounceFn } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { CircleHelp, Copy, Search, Users, X } from 'lucide-vue-next'
import { adminAPI } from '@/api/admin'
import type { AdminProduct, AdminUser, AdminUserProductPrice } from '@/api/types'
import IdCell from '@/components/IdCell.vue'
import ListPagination from '@/components/ListPagination.vue'
import TableSkeleton from '@/components/TableSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { formatMoney, getLocalizedText } from '@/utils/format'
import { notifyError, notifySuccess } from '@/utils/notify'
import { confirmAction } from '@/utils/confirm'
import { formatWholesaleSkuLabel, listActiveWholesaleSkus } from '@/utils/wholesalePricing'

const { t, locale } = useI18n()
const route = useRoute()

const siteCurrency = ref('CNY')
const siteBaseUrl = ref('')
const formatPrice = (amount: number | string) => formatMoney(amount, siteCurrency.value)
const productName = (product?: AdminProduct | null) =>
  product ? getLocalizedText(product.title || {}) || `#${product.id}` : '-'

// --- 用户选择 ---
const userKeyword = ref('')
const userResults = ref<AdminUser[]>([])
const userSearching = ref(false)
const selectedUser = ref<AdminUser | null>(null)

const searchUsers = async () => {
  const keyword = userKeyword.value.trim()
  if (!keyword) {
    userResults.value = []
    return
  }
  userSearching.value = true
  try {
    const res = await adminAPI.getUsers({ page: 1, page_size: 8, keyword })
    userResults.value = res.data.data || []
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
    userResults.value = []
  } finally {
    userSearching.value = false
  }
}
const debouncedSearchUsers = useDebounceFn(searchUsers, 300)

const userLabel = (user: AdminUser) => `#${user.id} ${user.email}${user.display_name ? ` (${user.display_name})` : ''}`

const pickUser = (user: AdminUser) => {
  selectedUser.value = user
  userKeyword.value = ''
  userResults.value = []
  pagination.page = 1
  fetchPrices()
}

const clearUser = () => {
  selectedUser.value = null
  prices.value = []
  pagination.total = 0
}

// --- 专属价列表 ---
const loading = ref(false)
const prices = ref<AdminUserProductPrice[]>([])
const productCache = reactive<Record<number, AdminProduct | null>>({})
const pagination = reactive({ page: 1, page_size: 20, total: 0, total_page: 0 })
const pageSizeOptions = [10, 20, 50, 100]

// 只给编辑弹窗加载那一个商品
const loadProduct = async (id: number) => {
  if (id in productCache) return
  try {
    const res = await adminAPI.getProduct(id)
    productCache[id] = (res.data.data as AdminProduct) || null
  } catch {
    productCache[id] = null
  }
}

const fetchPrices = async () => {
  if (!selectedUser.value) return
  loading.value = true
  try {
    const res = await adminAPI.getUserProductPrices({
      user_id: selectedUser.value.id,
      page: pagination.page,
      page_size: pagination.page_size,
    })
    prices.value = res.data.data || []
    if (res.data.pagination) Object.assign(pagination, res.data.pagination)
    // 商品标题与 SKU 摘要已随列表返回，不再逐行请求商品详情。
  } catch {
    prices.value = []
  } finally {
    loading.value = false
  }
}

const changePage = (page: number) => {
  if (page < 1 || page > pagination.total_page) return
  pagination.page = page
  fetchPrices()
}

const changePageSize = (size: number) => {
  if (size === pagination.page_size) return
  pagination.page_size = size
  pagination.page = 1
  fetchPrices()
}

// 列表接口已经随行返回商品/SKU 摘要，行内展示不再依赖 productCache
//（productCache 只留给编辑弹窗，打开时才按需加载那一个商品）。
const skuLabelOf = (row: AdminUserProductPrice) => {
  if (!row.sku_id) return t('admin.userPrices.skuAll')
  if (row.sku_code || row.sku_spec_values) {
    return formatWholesaleSkuLabel(
      { id: row.sku_id, sku_code: row.sku_code, spec_values: row.sku_spec_values },
      String(locale.value || 'zh-CN'),
    )
  }
  return `#${row.sku_id}`
}

const basePriceOf = (row: AdminUserProductPrice) => {
  const amount = row.sku_id ? row.sku_price_amount : row.product_price_amount
  return amount === undefined || amount === null || amount === '' ? '-' : formatPrice(amount)
}

const rowProductName = (row: AdminUserProductPrice) => {
  const title = getLocalizedText(row.product_title || {})
  return title || `#${row.product_id}`
}

const removePrice = async (row: AdminUserProductPrice) => {
  const confirmed = await confirmAction({
    description: t('admin.userPrices.confirmDelete'),
    confirmText: t('admin.common.delete'),
    variant: 'destructive',
  })
  if (!confirmed) return
  try {
    await adminAPI.deleteUserProductPrice(row.id)
    notifySuccess(t('admin.userPrices.deleteSuccess'))
    await fetchPrices()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
  }
}

// --- 新增（全商品批量设置） / 单条修改弹窗 ---
const showModal = ref(false)
const submitting = ref(false)
const productKeyword = ref('')
const batchProductsLoading = ref(false)
interface BatchPriceRow {
  key: string
  product_id: number
  sku_id: number
  title: string
  slug: string
  skuLabel: string
  basePrice: number | string
  price: string
  originalPrice: string
}
const batchRows = ref<BatchPriceRow[]>([])
const editingProduct = ref<AdminProduct | null>(null)
const form = reactive({ sku_id: '0', price: '' as number | string })

const activeSkus = computed(() => (editingProduct.value ? listActiveWholesaleSkus(editingProduct.value) : []))

const filteredBatchRows = computed(() => {
  const kw = productKeyword.value.trim().toLowerCase()
  if (!kw) return batchRows.value
  return batchRows.value.filter(
    (row) =>
      row.title.toLowerCase().includes(kw) ||
      row.slug.toLowerCase().includes(kw) ||
      row.skuLabel.toLowerCase().includes(kw) ||
      String(row.product_id) === kw,
  )
})

const loadBatchProducts = async () => {
  if (!selectedUser.value) return
  batchProductsLoading.value = true
  try {
    const [prodRes, existingRes] = await Promise.all([
      adminAPI.getProducts({ page: 1, page_size: 200 }),
      adminAPI.getUserProductPrices({ user_id: selectedUser.value.id, page: 1, page_size: 200 }),
    ])
    const allProducts = (prodRes.data?.data || []) as AdminProduct[]
    const existingList = (existingRes.data?.data || []) as AdminUserProductPrice[]
    const existingMap = new Map<string, string>()
    for (const item of existingList) {
      existingMap.set(`${item.product_id}:${item.sku_id || 0}`, String(item.price_amount ?? ''))
    }

    const rows: BatchPriceRow[] = []
    for (const product of allProducts) {
      const title = productName(product)
      const slug = String(product.slug || '')
      const skus = listActiveWholesaleSkus(product)
      if (skus.length > 1) {
        for (const sku of skus) {
          const skuId = Number(sku.id || 0)
          const key = `${product.id}:${skuId}`
          const current = existingMap.get(key) ?? ''
          rows.push({
            key,
            product_id: product.id,
            sku_id: skuId,
            title,
            slug,
            skuLabel: formatWholesaleSkuLabel(sku, String(locale.value || 'zh-CN')),
            basePrice: sku.price_amount ?? product.price_amount,
            price: current,
            originalPrice: current,
          })
        }
      } else {
        const key = `${product.id}:0`
        const current = existingMap.get(key) ?? ''
        rows.push({
          key,
          product_id: product.id,
          sku_id: 0,
          title,
          slug,
          skuLabel: t('admin.userPrices.skuAll'),
          basePrice: product.price_amount,
          price: current,
          originalPrice: current,
        })
      }
    }
    batchRows.value = rows
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
    batchRows.value = []
  } finally {
    batchProductsLoading.value = false
  }
}

const openModal = () => {
  productKeyword.value = ''
  editingProduct.value = null
  form.sku_id = '0'
  form.price = ''
  showModal.value = true
  void loadBatchProducts()
}

const openEdit = async (row: AdminUserProductPrice) => {
  await loadProduct(row.product_id)
  const product = productCache[row.product_id]
  if (!product) return
  productKeyword.value = ''
  editingProduct.value = product
  form.sku_id = String(row.sku_id || 0)
  form.price = Number(row.price_amount)
  showModal.value = true
}

const selectedBasePrice = computed(() => {
  const product = editingProduct.value
  if (!product) return null
  if (form.sku_id !== '0') {
    const sku = product.skus?.find((s) => String(s.id) === form.sku_id)
    if (sku) return sku.price_amount
  }
  return product.price_amount
})

const batchChangedPrices = computed(() => {
  const items: Array<{ user_id: number; product_id: number; sku_id: number; price_amount: number }> = []
  if (!selectedUser.value) return items
  for (const row of batchRows.value) {
    const trimmed = String(row.price ?? '').trim()
    if (!trimmed || trimmed === row.originalPrice) continue
    const num = Number(trimmed)
    if (!Number.isFinite(num) || num <= 0) continue
    items.push({
      user_id: selectedUser.value.id,
      product_id: row.product_id,
      sku_id: row.sku_id,
      price_amount: num,
    })
  }
  return items
})

const savePrice = async () => {
  if (!selectedUser.value) return

  // 批量模式（列出所有商品直接设置）
  if (!editingProduct.value) {
    // 校验是否有非法的非空输入
    for (const row of batchRows.value) {
      const trimmed = String(row.price ?? '').trim()
      if (!trimmed) continue
      const num = Number(trimmed)
      if (!Number.isFinite(num) || num <= 0) {
        notifyError(t('admin.userPrices.errors.invalidPrice'))
        return
      }
    }
    const payload = batchChangedPrices.value
    if (payload.length === 0) {
      showModal.value = false
      return
    }
    submitting.value = true
    try {
      await adminAPI.batchUpsertUserProductPrices({ prices: payload })
      notifySuccess(t('admin.userPrices.saveSuccess'))
      showModal.value = false
      await fetchPrices()
    } catch (err: any) {
      notifyError(err?.response?.data?.message || err?.message)
    } finally {
      submitting.value = false
    }
    return
  }

  // 单条编辑模式
  const price = Number(form.price)
  if (!Number.isFinite(price) || price <= 0) {
    notifyError(t('admin.userPrices.errors.invalidPrice'))
    return
  }
  submitting.value = true
  try {
    await adminAPI.batchUpsertUserProductPrices({
      prices: [
        {
          user_id: selectedUser.value.id,
          product_id: editingProduct.value.id,
          sku_id: Number(form.sku_id) || 0,
          price_amount: price,
        },
      ],
    })
    notifySuccess(t('admin.userPrices.saveSuccess'))
    showModal.value = false
    await fetchPrices()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
  } finally {
    submitting.value = false
  }
}

const fetchSiteCurrency = async () => {
  try {
    const res = await adminAPI.getSettings({ key: 'site_config' })
    const data = res.data?.data as Record<string, unknown> | undefined
    const raw = String(data?.currency || 'CNY').trim().toUpperCase()
    siteCurrency.value = /^[A-Z]{3}$/.test(raw) ? raw : 'CNY'
    const brand = data?.brand as Record<string, unknown> | undefined
    siteBaseUrl.value = String(brand?.site_url || '').trim().replace(/\/+$/, '')
  } catch {
    siteCurrency.value = 'CNY'
    siteBaseUrl.value = ''
  }
}
fetchSiteCurrency()

const copyTextToClipboard = async (text: string): Promise<boolean> => {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // fallback below
  }
  try {
    const textarea = document.createElement('textarea')
    textarea.value = text
    textarea.style.position = 'fixed'
    textarea.style.opacity = '0'
    document.body.appendChild(textarea)
    textarea.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(textarea)
    return ok
  } catch {
    return false
  }
}

// --- 一键复制报价单 ---
const copyingQuote = ref(false)
const copyQuote = async () => {
  if (!selectedUser.value || copyingQuote.value) return
  copyingQuote.value = true
  try {
    const res = await adminAPI.getUserProductPrices({
      user_id: selectedUser.value.id,
      page: 1,
      page_size: 200,
    })
    const list = (res.data?.data || []) as AdminUserProductPrice[]
    if (list.length === 0) {
      notifyError(t('admin.userPrices.copyQuoteEmpty'))
      return
    }
    const lines = list.map((row) => {
      const name = rowProductName(row)
      const sku = row.sku_id ? ` [${skuLabelOf(row)}]` : ''
      return `${name}${sku}：${formatPrice(row.price_amount)}`
    })
    const base = siteBaseUrl.value || window.location.origin
    lines.push('')
    lines.push(t('admin.userPrices.copyQuoteLoginLine', { url: `${base}/auth/login` }))
    const ok = await copyTextToClipboard(lines.join('\n'))
    if (ok) {
      notifySuccess(t('admin.userPrices.copyQuoteSuccess', { count: list.length }))
    }
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
  } finally {
    copyingQuote.value = false
  }
}

// --- 从其他代理复制价格 ---
const showCopyModal = ref(false)
const sourceKeyword = ref('')
const allSourceUsers = ref<AdminUser[]>([])
const sourceSearching = ref(false)
const sourceUser = ref<AdminUser | null>(null)
const sourcePrices = ref<AdminUserProductPrice[]>([])
const sourcePricesLoading = ref(false)
const copySubmitting = ref(false)

const filteredSourceUsers = computed(() => {
  const kw = sourceKeyword.value.trim().toLowerCase()
  const base = allSourceUsers.value.filter((u) => u.id !== selectedUser.value?.id)
  if (!kw) return base
  return base.filter(
    (u) =>
      String(u.id) === kw ||
      String(u.email || '').toLowerCase().includes(kw) ||
      String(u.display_name || '').toLowerCase().includes(kw) ||
      String((u as any).admin_note || '').toLowerCase().includes(kw),
  )
})

const loadAllSourceUsers = async () => {
  sourceSearching.value = true
  try {
    const res = await adminAPI.getUsers({ page: 1, page_size: 200 })
    allSourceUsers.value = (res.data?.data || []) as AdminUser[]
  } catch {
    allSourceUsers.value = []
  } finally {
    sourceSearching.value = false
  }
}

const openCopyFromModal = () => {
  sourceKeyword.value = ''
  sourceUser.value = null
  sourcePrices.value = []
  showCopyModal.value = true
  void loadAllSourceUsers()
}

const pickSourceUser = async (user: AdminUser) => {
  sourceUser.value = user
  sourceKeyword.value = ''
  sourcePricesLoading.value = true
  try {
    const res = await adminAPI.getUserProductPrices({ user_id: user.id, page: 1, page_size: 200 })
    sourcePrices.value = (res.data?.data || []) as AdminUserProductPrice[]
  } catch {
    sourcePrices.value = []
  } finally {
    sourcePricesLoading.value = false
  }
}

const confirmCopyFromUser = async () => {
  if (!selectedUser.value || !sourceUser.value || sourcePrices.value.length === 0) return
  copySubmitting.value = true
  try {
    const payload = sourcePrices.value
      .map((row) => ({
        user_id: selectedUser.value!.id,
        product_id: row.product_id,
        sku_id: row.sku_id || 0,
        price_amount: Number(row.price_amount),
      }))
      .filter((item) => Number.isFinite(item.price_amount) && item.price_amount > 0)
    if (payload.length === 0) {
      notifyError(t('admin.userPrices.copyFromEmpty'))
      return
    }
    await adminAPI.batchUpsertUserProductPrices({ prices: payload })
    notifySuccess(t('admin.userPrices.copyFromSuccess', { count: payload.length }))
    showCopyModal.value = false
    await fetchPrices()
  } catch (err: any) {
    notifyError(err?.response?.data?.message || err?.message)
  } finally {
    copySubmitting.value = false
  }
}

onMounted(async () => {
  const rawUserId = Number(route.query.user_id || 0)
  if (Number.isFinite(rawUserId) && rawUserId > 0) {
    try {
      const res = await adminAPI.getUser(rawUserId)
      const user = res.data?.data as AdminUser | undefined
      if (user && user.id) {
        pickUser(user)
      }
    } catch {
      // ignore invalid query user_id
    }
  }
})

const ruleKeys = ['admin.userPrices.ruleExclusive', 'admin.userPrices.ruleLowerOnly', 'admin.userPrices.ruleSkuFirst']
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-2xl font-semibold">{{ t('admin.userPrices.title') }}</h1>
      <p class="mt-1 text-sm text-muted-foreground">{{ t('admin.userPrices.subtitle') }}</p>
    </div>

    <div class="rounded-xl border border-border bg-card p-4 shadow-sm space-y-3">
      <div class="text-sm font-medium">{{ t('admin.userPrices.selectUser') }}</div>
      <div v-if="selectedUser" class="flex items-center justify-between rounded-lg border border-border bg-muted/30 px-4 py-3">
        <span class="text-sm">{{ userLabel(selectedUser) }}</span>
        <Button size="sm" variant="outline" @click="clearUser">
          <X class="mr-1 h-3.5 w-3.5" />{{ t('admin.userPrices.changeUser') }}
        </Button>
      </div>
      <div v-else class="relative max-w-md">
        <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="userKeyword"
          class="pl-9"
          :placeholder="t('admin.userPrices.userSearchPlaceholder')"
          @input="debouncedSearchUsers"
          @keyup.enter="searchUsers"
        />
        <div v-if="userResults.length" class="absolute z-10 mt-1 w-full overflow-hidden rounded-lg border border-border bg-popover shadow-md">
          <button
            v-for="user in userResults"
            :key="user.id"
            type="button"
            class="block w-full px-4 py-2 text-left text-sm hover:bg-muted"
            @click="pickUser(user)"
          >
            {{ userLabel(user) }}
          </button>
        </div>
        <div v-else-if="userKeyword.trim() && !userSearching" class="mt-1 text-xs text-muted-foreground">
          {{ t('admin.userPrices.userNotFound') }}
        </div>
      </div>
    </div>

    <template v-if="selectedUser">
      <div class="rounded-lg border border-sky-200 bg-sky-50/70 p-4 text-sky-950 dark:border-sky-900/60 dark:bg-sky-950/25 dark:text-sky-100">
        <div class="flex items-start gap-3">
          <CircleHelp class="mt-0.5 h-4 w-4 shrink-0 text-sky-600 dark:text-sky-300" />
          <div class="min-w-0">
            <div class="text-sm font-medium">{{ t('admin.userPrices.ruleTitle') }}</div>
            <ul class="mt-2 space-y-1 text-xs leading-5 text-sky-800 dark:text-sky-200/90">
              <li v-for="key in ruleKeys" :key="key">{{ t(key) }}</li>
            </ul>
          </div>
        </div>
      </div>

      <div class="flex flex-wrap justify-end gap-2">
        <Button variant="outline" :disabled="copyingQuote || prices.length === 0" @click="copyQuote">
          <Copy class="mr-1.5 h-4 w-4" />{{ t('admin.userPrices.copyQuote') }}
        </Button>
        <Button variant="outline" @click="openCopyFromModal">
          <Users class="mr-1.5 h-4 w-4" />{{ t('admin.userPrices.copyFromUser') }}
        </Button>
        <Button @click="openModal">{{ t('admin.userPrices.add') }}</Button>
      </div>

      <div class="rounded-xl border border-border bg-card overflow-x-auto">
        <Table class="min-w-[800px]">
          <TableHeader class="border-b border-border bg-muted/40 text-xs uppercase text-muted-foreground">
            <TableRow>
              <TableHead class="px-6 py-3">{{ t('admin.userPrices.table.id') }}</TableHead>
              <TableHead class="min-w-[260px] px-6 py-3">{{ t('admin.userPrices.table.product') }}</TableHead>
              <TableHead class="px-6 py-3">{{ t('admin.userPrices.table.sku') }}</TableHead>
              <TableHead class="px-6 py-3">{{ t('admin.userPrices.table.basePrice') }}</TableHead>
              <TableHead class="px-6 py-3">{{ t('admin.userPrices.table.userPrice') }}</TableHead>
              <TableHead class="px-6 py-3 text-right">{{ t('admin.userPrices.table.action') }}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody class="divide-y divide-border">
            <TableRow v-if="loading">
              <TableCell :colspan="6" class="p-0"><TableSkeleton :columns="6" :rows="4" /></TableCell>
            </TableRow>
            <TableRow v-else-if="prices.length === 0">
              <TableCell colspan="6" class="px-6 py-8 text-center text-muted-foreground">{{ t('admin.userPrices.empty') }}</TableCell>
            </TableRow>
            <TableRow v-for="row in prices" v-else :key="row.id" class="hover:bg-muted/30">
              <TableCell class="px-6 py-4"><IdCell :value="row.id" /></TableCell>
              <TableCell class="px-6 py-4">
                <div class="font-medium">{{ rowProductName(row) }}</div>
                <div class="font-mono text-xs text-muted-foreground">#{{ row.product_id }}</div>
              </TableCell>
              <TableCell class="px-6 py-4">{{ skuLabelOf(row) }}</TableCell>
              <TableCell class="px-6 py-4 font-mono text-muted-foreground">{{ basePriceOf(row) }}</TableCell>
              <TableCell class="px-6 py-4 font-mono font-medium text-emerald-600 dark:text-emerald-400">{{ formatPrice(row.price_amount) }}</TableCell>
              <TableCell class="px-6 py-4 text-right">
                <div class="flex justify-end gap-2">
                  <Button size="sm" variant="outline" @click="openEdit(row)">{{ t('admin.userPrices.edit') }}</Button>
                  <Button size="sm" variant="destructive" @click="removePrice(row)">{{ t('admin.common.delete') }}</Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <ListPagination
          :page="pagination.page"
          :total-page="pagination.total_page"
          :total="pagination.total"
          :page-size="pagination.page_size"
          :page-size-options="pageSizeOptions"
          @change-page="changePage"
          @change-page-size="changePageSize"
        />
      </div>
    </template>

    <Dialog v-model:open="showModal">
      <DialogScrollContent :class="editingProduct ? 'max-w-xl' : 'max-w-3xl'">
        <DialogHeader>
          <DialogTitle>{{ t('admin.userPrices.modalTitle') }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-4">
          <div v-if="!editingProduct" class="space-y-3">
            <div class="relative">
              <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                v-model="productKeyword"
                class="pl-9"
                :placeholder="t('admin.userPrices.productSearchPlaceholder')"
              />
            </div>

            <div class="max-h-[55vh] overflow-y-auto rounded-lg border border-border">
              <Table>
                <TableHeader class="sticky top-0 z-10 border-b border-border bg-muted/90 text-xs uppercase text-muted-foreground backdrop-blur">
                  <TableRow>
                    <TableHead class="px-4 py-2.5">{{ t('admin.userPrices.table.product') }}</TableHead>
                    <TableHead class="px-4 py-2.5">{{ t('admin.userPrices.table.sku') }}</TableHead>
                    <TableHead class="px-4 py-2.5">{{ t('admin.userPrices.table.basePrice') }}</TableHead>
                    <TableHead class="w-[160px] px-4 py-2.5">{{ t('admin.userPrices.table.userPrice') }}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody class="divide-y divide-border">
                  <TableRow v-if="batchProductsLoading">
                    <TableCell :colspan="4" class="p-0"><TableSkeleton :columns="4" :rows="5" /></TableCell>
                  </TableRow>
                  <TableRow v-else-if="filteredBatchRows.length === 0">
                    <TableCell colspan="4" class="px-4 py-6 text-center text-sm text-muted-foreground">
                      {{ t('admin.userPrices.productNotFound') }}
                    </TableCell>
                  </TableRow>
                  <TableRow v-for="row in filteredBatchRows" v-else :key="row.key" class="hover:bg-muted/30">
                    <TableCell class="px-4 py-2.5">
                      <div class="font-medium text-sm">{{ row.title }}</div>
                      <div class="font-mono text-xs text-muted-foreground">#{{ row.product_id }}</div>
                    </TableCell>
                    <TableCell class="px-4 py-2.5 text-xs text-muted-foreground">{{ row.skuLabel }}</TableCell>
                    <TableCell class="px-4 py-2.5 font-mono text-xs text-muted-foreground">{{ formatPrice(row.basePrice) }}</TableCell>
                    <TableCell class="px-4 py-2.5">
                      <Input
                        v-model="row.price"
                        type="number"
                        min="0"
                        step="0.01"
                        class="h-8 font-mono"
                        :placeholder="t('admin.userPrices.pricePlaceholder')"
                      />
                    </TableCell>
                  </TableRow>
                </TableBody>
              </Table>
            </div>
          </div>

          <template v-else>
            <div class="flex items-center justify-between rounded-lg border border-border bg-muted/30 px-4 py-3 text-sm">
              <span class="truncate">#{{ editingProduct.id }} {{ productName(editingProduct) }}</span>
              <Button size="sm" variant="outline" @click="openModal">{{ t('admin.userPrices.changeProduct') }}</Button>
            </div>

            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">{{ t('admin.userPrices.skuScope') }}</label>
              <Select v-model="form.sku_id">
                <SelectTrigger class="h-9 w-full"><SelectValue :placeholder="t('admin.userPrices.skuAll')" /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="0">{{ t('admin.userPrices.skuAll') }}</SelectItem>
                  <SelectItem v-for="sku in activeSkus" :key="sku.id" :value="String(sku.id)">
                    {{ formatWholesaleSkuLabel(sku, String(locale || 'zh-CN')) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div>
              <label class="mb-1.5 block text-xs font-medium text-muted-foreground">
                {{ t('admin.userPrices.userPrice') }}
                <span v-if="selectedBasePrice !== null" class="ml-2 font-normal">
                  {{ t('admin.userPrices.currentBase', { price: formatPrice(selectedBasePrice) }) }}
                </span>
              </label>
              <Input v-model.number="form.price" type="number" min="0" step="0.01" :placeholder="t('admin.userPrices.pricePlaceholder')" />
            </div>
          </template>

          <div class="flex justify-end gap-2">
            <Button type="button" variant="outline" @click="showModal = false">{{ t('admin.common.cancel') }}</Button>
            <Button
              type="button"
              :disabled="submitting || (!editingProduct && batchChangedPrices.length === 0)"
              @click="savePrice"
            >
              {{ submitting ? t('admin.userPrices.saving') : t('admin.userPrices.save') }}
            </Button>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>

    <!-- 从其他代理复制价格弹窗 -->
    <Dialog v-model:open="showCopyModal">
      <DialogScrollContent class="max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ t('admin.userPrices.copyFromTitle') }}</DialogTitle>
        </DialogHeader>
        <div class="space-y-4">
          <div v-if="sourceUser" class="flex items-center justify-between rounded-lg border border-border bg-muted/30 px-4 py-3 text-sm">
            <span class="truncate">{{ userLabel(sourceUser) }}</span>
            <Button size="sm" variant="outline" @click="sourceUser = null; sourcePrices = []">
              <X class="mr-1 h-3.5 w-3.5" />{{ t('admin.userPrices.changeUser') }}
            </Button>
          </div>
          <div v-else class="space-y-2.5">
            <div class="relative">
              <Search class="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                v-model="sourceKeyword"
                class="pl-9"
                :placeholder="t('admin.userPrices.userSearchPlaceholder')"
              />
            </div>
            <div class="max-h-[45vh] overflow-y-auto rounded-lg border border-border divide-y divide-border">
              <div v-if="sourceSearching" class="px-4 py-6 text-center text-xs text-muted-foreground">...</div>
              <div v-else-if="filteredSourceUsers.length === 0" class="px-4 py-6 text-center text-xs text-muted-foreground">
                {{ t('admin.userPrices.userNotFound') }}
              </div>
              <button
                v-for="user in filteredSourceUsers"
                v-else
                :key="user.id"
                type="button"
                class="flex w-full items-center justify-between gap-2 px-4 py-2.5 text-left text-sm hover:bg-muted/60"
                @click="pickSourceUser(user)"
              >
                <span class="truncate">{{ userLabel(user) }}</span>
                <span v-if="(user as any).admin_note" class="max-w-[140px] shrink-0 truncate text-xs text-muted-foreground">
                  {{ (user as any).admin_note }}
                </span>
              </button>
            </div>
          </div>

          <div v-if="sourceUser" class="rounded-lg border border-border bg-muted/20 p-3 text-xs text-muted-foreground">
            <template v-if="sourcePricesLoading">...</template>
            <template v-else-if="sourcePrices.length === 0">{{ t('admin.userPrices.copyFromEmpty') }}</template>
            <template v-else>{{ t('admin.userPrices.copyFromPreview', { count: sourcePrices.length }) }}</template>
          </div>

          <div class="flex justify-end gap-2">
            <Button type="button" variant="outline" @click="showCopyModal = false">{{ t('admin.common.cancel') }}</Button>
            <Button
              type="button"
              :disabled="copySubmitting || !sourceUser || sourcePrices.length === 0"
              @click="confirmCopyFromUser"
            >
              {{ copySubmitting ? t('admin.userPrices.saving') : t('admin.userPrices.copyFromConfirm') }}
            </Button>
          </div>
        </div>
      </DialogScrollContent>
    </Dialog>
  </div>
</template>
