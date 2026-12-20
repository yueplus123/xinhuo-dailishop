import test from 'node:test'
import assert from 'node:assert/strict'
import {
  resolveCardDisplayPrice,
  resolveMemberPriceAmount,
  resolveMemberLevelPriceCents,
  resolveUserPriceCents,
} from '../src/utils/productPricing.ts'

const product = {
  id: 18,
  price_amount: '100.00',
  skus: [
    { id: 19, price_amount: '100.00', is_active: true },
    { id: 20, price_amount: '200.00', is_active: true },
  ],
}

test('会员模式已取消，一律按用户专属价结算', () => {
  const userPrices = [{ product_id: 18, sku_id: 0, price_amount: '90.00' }]
  assert.equal(resolveMemberPriceAmount(product, 19, '100.00', 3, 80, userPrices), '90.00')
  const cheaper = [{ product_id: 18, sku_id: 0, price_amount: '70.00' }]
  assert.equal(resolveMemberPriceAmount(product, 19, '100.00', 3, 80, cheaper), '70.00')
  assert.equal(resolveMemberPriceAmount(product, 19, '100.00', 3, 80, []), null)
})

test('专属价无论高于、等于还是低于基础价一律生效', () => {
  const equalPrice = [{ product_id: 18, sku_id: 0, price_amount: '100.00' }]
  assert.equal(resolveUserPriceCents(product, 19, equalPrice), 10000)
  const abovePrice = [{ product_id: 18, sku_id: 0, price_amount: '120.00' }]
  assert.equal(resolveUserPriceCents(product, 19, abovePrice), 12000)
  const lower = [{ product_id: 18, sku_id: 0, price_amount: '95.00' }]
  assert.equal(resolveUserPriceCents(product, 19, lower), 9500)
})

test('SKU 级专属价优先于商品级，且不跨商品匹配', () => {
  const userPrices = [
    { product_id: 18, sku_id: 0, price_amount: '95.00' },
    { product_id: 18, sku_id: 19, price_amount: '90.00' },
    { product_id: 99, sku_id: 0, price_amount: '1.00' },
  ]
  assert.equal(resolveUserPriceCents(product, 19, userPrices), 9000)
  // SKU 20 没有 SKU 级价，回退商品级 95
  assert.equal(resolveUserPriceCents(product, 20, userPrices), 9500)
  assert.equal(resolveUserPriceCents({ ...product, id: 77 }, 19, userPrices), null)
})

test('会员等级已禁用，始终返回 null', () => {
  const withOverride = {
    ...product,
    member_prices: [{ member_level_id: 3, sku_id: 0, price_amount: '75.00' }],
  }
  assert.equal(resolveMemberLevelPriceCents(withOverride, 19, 10000, 3, 80), null)
})

test('专属价高于活动价/批发价时仍然使用专属价', () => {
  const userPrices = [{ product_id: 18, sku_id: 0, price_amount: '90.00' }]
  assert.equal(resolveMemberPriceAmount(product, 19, '80.00', 0, 0, userPrices), '90.00')
  const higher = [{ product_id: 18, sku_id: 0, price_amount: '150.00' }]
  assert.equal(resolveMemberPriceAmount(product, 19, '100.00', 0, 0, higher), '150.00')
})

test('卡片展示价：仅按专属价展示，不应用会员折扣', () => {
  const userPrices = [{ product_id: 18, sku_id: 0, price_amount: '95.00' }]
  assert.equal(resolveCardDisplayPrice(product, 3, 80, userPrices), '95.00')
  const above = [{ product_id: 18, sku_id: 0, price_amount: '150.00' }]
  assert.equal(resolveCardDisplayPrice(product, 3, 80, above), '150.00')
  assert.equal(resolveCardDisplayPrice(product, 3, 80, []), null)
})

test('卡片展示价：没有专属价时不展示', () => {
  assert.equal(resolveCardDisplayPrice(product, 0, 0, []), null)
})

test('无效输入返回 null', () => {
  assert.equal(resolveMemberPriceAmount(product, 19, '0', 3, 80, []), null)
  assert.equal(resolveMemberPriceAmount(product, 19, undefined, 3, 80, []), null)
  assert.equal(resolveMemberPriceAmount(product, 19, '100.00', 3, 100, []), null)
  assert.equal(resolveUserPriceCents(product, 19, []), null)
  assert.equal(resolveUserPriceCents(product, 19, undefined), null)
})
