import { Fragment, useCallback, useEffect, useState } from 'react'
import { api, errorText, type Order, type PaymentDetail } from '../api/client'
import { dateTime, money, parseVnd, showVnd } from '../format'

const STATUS_LABEL: Record<Order['status'], string> = {
  pending: 'Đang chờ',
  paid: 'Đã thanh toán',
  expired: 'Hết hạn',
  refunded: 'Đã hoàn tiền',
}

const paidOf = (o: Order) => o.amount_paid ?? o.amount

export function OrdersTab({ customerId }: { customerId: string }) {
  const [all, setAll] = useState(!customerId)
  const [orders, setOrders] = useState<Order[]>([])
  const [open, setOpen] = useState<string | null>(null)
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    const query = all || !customerId ? {} : { customer_id: customerId }
    const { data, error } = await api.GET('/api/orders', { params: { query } })
    if (data) setOrders(data)
    else setError(errorText(error))
  }, [all, customerId])

  useEffect(() => {
    void load()
  }, [load])

  return (
    <section className="orders">
      <div className="orders-head">
        <label className="inline">
          <input type="checkbox" checked={all || !customerId} disabled={!customerId} onChange={(e) => setAll(e.target.checked)} />
          Mọi khách hàng
        </label>
        <button className="chip" onClick={() => void load()}>Làm mới</button>
      </div>
      {error && <p className="error">{error}</p>}
      {orders.length === 0 ? (
        <p className="hint">Chưa có đơn nào.</p>
      ) : (
        <table>
          <tbody>
            {orders.map((o) => (
              <Fragment key={o.id}>
                <tr className="clickable" onClick={() => setOpen(open === o.id ? null : o.id)}>
                  <td>{dateTime(o.created_at)}</td>
                  <td>
                    {o.description || 'Thanh toán test'}
                    {o.mode === 'subscription' && <span className="tag">Gói</span>}
                  </td>
                  <td className="num">{money(paidOf(o), o.currency)}</td>
                  <td>
                    <span className={`badge ${o.status}`}>{STATUS_LABEL[o.status]}</span>
                    {o.status === 'paid' && o.refunded_amount > 0 && (
                      <div className="hint">Hoàn 1 phần: {money(o.refunded_amount, o.currency)}</div>
                    )}
                  </td>
                </tr>
                {open === o.id && (
                  <tr>
                    <td colSpan={4} className="detail">
                      <OrderDetail order={o} onChanged={load} />
                    </td>
                  </tr>
                )}
              </Fragment>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}

function OrderDetail({ order, onChanged }: { order: Order; onChanged: () => Promise<void> }) {
  if (order.mode === 'subscription')
    return (
      <p className="hint">
        Đơn đăng ký gói ({order.subscription_id ?? 'chưa có subscription'}). Quản lý ở tab <a href="#subscriptions">Subscription</a>.
      </p>
    )
  if (!order.payment_intent_id) return <p className="hint">Chưa có thanh toán trên Stripe.</p>
  return <PaymentPanel order={order} onChanged={onChanged} />
}

function PaymentPanel({ order, onChanged }: { order: Order; onChanged: () => Promise<void> }) {
  const [detail, setDetail] = useState<PaymentDetail | null>(null)
  const [amount, setAmount] = useState(0)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  const loadDetail = useCallback(async () => {
    const { data, error } = await api.GET('/api/orders/{id}/payment', { params: { path: { id: order.id } } })
    if (data) setDetail(data)
    else setError(errorText(error))
  }, [order.id])

  useEffect(() => {
    void loadDetail()
  }, [loadDetail])

  const remaining = paidOf(order) - order.refunded_amount

  async function refund() {
    if (!window.confirm(`Hoàn ${money(amount || remaining, order.currency)}?`)) return
    setBusy(true)
    setError('')
    const { data, error } = await api.POST('/api/orders/{id}/refund', {
      params: { path: { id: order.id } },
      body: amount ? { amount } : {},
    })
    setBusy(false)
    if (!data) return setError(errorText(error))
    setAmount(0)
    await Promise.all([onChanged(), loadDetail()])
  }

  return (
    <div className="panel">
      {detail && (
        <dl>
          <dt>Trạng thái Stripe</dt>
          <dd>{detail.status}</dd>
          {detail.card_brand && (
            <>
              <dt>Thẻ</dt>
              <dd>
                {detail.card_brand.toUpperCase()} •••• {detail.card_last4}
              </dd>
            </>
          )}
          {detail.failure_message && (
            <>
              <dt>Lý do lỗi</dt>
              <dd>{detail.failure_message}</dd>
            </>
          )}
          {detail.receipt_url && (
            <>
              <dt>Biên lai</dt>
              <dd>
                <a href={detail.receipt_url} target="_blank" rel="noreferrer">Mở biên lai</a>
              </dd>
            </>
          )}
          {detail.refunds.map((r) => (
            <Fragment key={r.id}>
              <dt>Hoàn tiền</dt>
              <dd>
                {money(r.amount, order.currency)} · {r.status} · {dateTime(r.created)}
              </dd>
            </Fragment>
          ))}
        </dl>
      )}
      {order.status === 'paid' && remaining > 0 && (
        <div className="row">
          <input
            inputMode="numeric"
            value={showVnd(amount)}
            onChange={(e) => setAmount(Math.min(parseVnd(e.target.value), remaining))}
            placeholder={`Để trống: hoàn ${money(remaining, order.currency)}`}
          />
          <button className="chip danger" disabled={busy} onClick={refund}>
            {busy ? 'Đang hoàn…' : 'Hoàn tiền'}
          </button>
        </div>
      )}
      {error && <p className="error">{error}</p>}
    </div>
  )
}
