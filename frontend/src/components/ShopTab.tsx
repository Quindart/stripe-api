import { useEffect, useState } from 'react'
import { api, errorText, type CheckoutRequest, type Product } from '../api/client'
import { INTERVAL_LABEL, money, parseVnd, showVnd } from '../format'

const PRESETS = [10_000, 50_000, 200_000, 1_000_000]

export function ShopTab({ customerId }: { customerId: string }) {
  const [products, setProducts] = useState<Product[] | null>(null)
  const [buying, setBuying] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/products').then(({ data, error }) => (data ? setProducts(data) : setError(errorText(error))))
  }, [])

  async function buy(body: CheckoutRequest, key: string) {
    setBuying(key)
    setError('')
    const { data, error } = await api.POST('/api/checkout', { body })
    if (data) {
      window.location.href = data.url // sang trang thanh toán của Stripe
      return
    }
    setError(errorText(error))
    setBuying('')
  }

  const disabled = !customerId || !!buying
  return (
    <>
      {!customerId && <p className="notice">Chọn hoặc tạo khách hàng ở trên trước khi mua.</p>}
      {error && <p className="error">{error}</p>}
      <section className="grid">
        {products?.length === 0 && (
          <p className="hint">
            Chưa có sản phẩm. Tạo ở tab <a href="#products">Sản phẩm</a>.
          </p>
        )}
        {products?.map((p) => (
          <div key={p.id} className="card product">
            <h3>{p.name}</h3>
            {p.description && <p className="hint">{p.description}</p>}
            <p className="price">
              {money(p.amount, p.currency)}
              {p.interval && <span> / {INTERVAL_LABEL[p.interval]}</span>}
            </p>
            <button className="buy" disabled={disabled} onClick={() => buy({ customer_id: customerId, product_id: p.id }, p.id)}>
              {buying === p.id ? 'Đang chuyển…' : p.interval ? 'Đăng ký' : 'Mua ngay'}
            </button>
          </div>
        ))}
      </section>
      <CustomAmount
        disabled={disabled}
        loading={buying === 'custom'}
        onBuy={(amount, description) => buy({ customer_id: customerId, amount, description }, 'custom')}
      />
      <p className="hint">
        Thẻ test: <code>4242 4242 4242 4242</code>, ngày hết hạn bất kỳ trong tương lai, CVC bất kỳ. Thẻ bị từ chối:{' '}
        <code>4000 0000 0000 0002</code>. Mã giảm giá nhập trên trang Stripe.
      </p>
    </>
  )
}

function CustomAmount({ disabled, loading, onBuy }: { disabled: boolean; loading: boolean; onBuy: (amount: number, description?: string) => void }) {
  const [amount, setAmount] = useState(50_000)
  const [description, setDescription] = useState('')
  return (
    <section className="card">
      <h2>Số tiền tự nhập</h2>
      <label>
        Số tiền (VND)
        <input inputMode="numeric" value={showVnd(amount)} onChange={(e) => setAmount(parseVnd(e.target.value))} placeholder="Nhập số tiền" />
      </label>
      <div className="presets">
        {PRESETS.map((p) => (
          <button key={p} type="button" className={p === amount ? 'chip on' : 'chip'} onClick={() => setAmount(p)}>
            {money(p)}
          </button>
        ))}
      </div>
      <label>
        Mô tả (không bắt buộc)
        <input value={description} maxLength={200} onChange={(e) => setDescription(e.target.value)} placeholder="Thanh toán test" />
      </label>
      <button className="buy" disabled={disabled || amount < 1} onClick={() => onBuy(amount, description.trim() || undefined)}>
        {loading ? 'Đang chuyển sang Stripe…' : `Mua ngay · ${money(amount)}`}
      </button>
    </section>
  )
}
