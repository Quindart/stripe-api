import { useEffect, useState } from 'react'
import { BalanceTab } from './components/BalanceTab'
import { CouponsTab } from './components/CouponsTab'
import { CustomerPicker } from './components/CustomerPicker'
import { OrdersTab } from './components/OrdersTab'
import { ProductsTab } from './components/ProductsTab'
import { Result } from './components/Result'
import { ShopTab } from './components/ShopTab'
import { SubscriptionsTab } from './components/SubscriptionsTab'

const TABS = [
  ['shop', 'Mua hàng'],
  ['orders', 'Đơn hàng'],
  ['subscriptions', 'Subscription'],
  ['products', 'Sản phẩm'],
  ['coupons', 'Mã giảm giá'],
  ['balance', 'Số dư'],
] as const
type Tab = (typeof TABS)[number][0]

function tabFromHash(): Tab {
  const h = window.location.hash.slice(1)
  return TABS.find(([k]) => k === h)?.[0] ?? 'shop'
}

export default function App() {
  const [tab, setTab] = useState<Tab>(tabFromHash)
  const [customerId, setCustomerId] = useState(() => localStorage.getItem('customer_id') ?? '')

  useEffect(() => {
    const onHash = () => setTab(tabFromHash())
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  function pickCustomer(id: string) {
    setCustomerId(id)
    if (id) localStorage.setItem('customer_id', id)
    else localStorage.removeItem('customer_id')
  }

  const params = new URLSearchParams(window.location.search)
  const returnedOrderId = params.get('order_id')

  return (
    <main>
      <header className="top">
        <h1>Test thanh toán Stripe</h1>
        <CustomerPicker value={customerId} onChange={pickCustomer} />
      </header>
      {returnedOrderId && <Result orderId={returnedOrderId} canceled={params.has('canceled')} />}
      <nav className="tabs">
        {TABS.map(([key, label]) => (
          <a key={key} href={`#${key}`} className={key === tab ? 'tab on' : 'tab'}>
            {label}
          </a>
        ))}
      </nav>
      {tab === 'shop' && <ShopTab customerId={customerId} />}
      {tab === 'orders' && <OrdersTab key={customerId} customerId={customerId} />}
      {tab === 'subscriptions' && <SubscriptionsTab key={customerId} customerId={customerId} />}
      {tab === 'products' && <ProductsTab />}
      {tab === 'coupons' && <CouponsTab />}
      {tab === 'balance' && <BalanceTab />}
    </main>
  )
}
