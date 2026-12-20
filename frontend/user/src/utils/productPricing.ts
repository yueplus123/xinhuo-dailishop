import { amountToCents, centsToAmount } from './money.ts'

const normalizeSkuId = (value: unknown) => {
  const id = Math.trunc(Number(value || 0))
  return Number.isFinite(id) && id > 0 ? id : 0
}

/**
 * 用户专属一口价（SKU 级优先于商品级；无论高于还是低于基础价，只要大于 0 一律生效）。
 * 返回分为单位的整数；未命中返回 null。
 */
export const resolveUserPriceCents = (
  product: any,
  skuId: any,
  userPrices?: any[],
): number | null => {
  if (!Array.isArray(userPrices) || userPrices.length === 0) return null
  const productId = Number(product?.id || 0)
  if (productId <= 0) return null
  const normalizedSkuId = normalizeSkuId(skuId)
  const rows = userPrices.filter((p: any) => Number(p?.product_id || 0) === productId)
  const row = (normalizedSkuId > 0
    ? rows.find((p: any) => Number(p?.sku_id || 0) === normalizedSkuId)
    : undefined)
    ?? rows.find((p: any) => Number(p?.sku_id || 0) === 0)
  const priceCents = amountToCents(row?.price_amount)
  if (priceCents === null || priceCents <= 0) return null
  return priceCents
}

/**
 * 会员等级模式已取消，始终返回 null。
 */
export const resolveMemberLevelPriceCents = (
  _product: any,
  _skuId: any,
  _baseCents: number,
  _memberLevelId: any,
  _discountRate?: any,
): number | null => {
  return null
}

/**
 * 详情页/快速购买弹窗展示的专属价：会员等级模式已取消，仅按用户专属价结算。
 * 无论专属价高于还是低于原价，只要设置了一口价一律按专属价展示与结算。
 */
export const resolveMemberPriceAmount = (
  product: any,
  skuId: any,
  _basePrice: any,
  _memberLevelId: any,
  _discountRate?: any,
  userPrices?: any[],
): string | null => {
  const exclusiveCents = resolveUserPriceCents(product, skuId, userPrices)
  if (exclusiveCents !== null) {
    return centsToAmount(exclusiveCents)
  }
  return null
}

/**
 * 商品列表卡片的专属展示价：取各生效 SKU 中最低的专属价。
 * 无论高于还是低于商品原价/活动价，只要设置了专属价一律按专属价展示。
 */
export const resolveCardDisplayPrice = (
  product: any,
  _memberLevelId: any,
  _discountRate: any,
  userPrices?: any[],
): string | null => {
  const skus = (Array.isArray(product?.skus) ? product.skus : []).filter((s: any) => s?.is_active !== false)
  const candidates: Array<{ id: any }> = skus.length > 0
    ? skus.map((s: any) => ({ id: s.id }))
    : [{ id: 0 }]

  let best: number | null = null
  for (const sku of candidates) {
    const exclusiveCents = resolveUserPriceCents(product, sku.id, userPrices)
    if (exclusiveCents !== null && (best === null || exclusiveCents < best)) {
      best = exclusiveCents
    }
  }
  if (best === null) return null
  return centsToAmount(best)
}
