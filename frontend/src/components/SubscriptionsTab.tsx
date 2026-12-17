import { useCallback, useEffect, useState } from 'react'
import { api, errorText, type Subscription } from '../api/client'
import { date, INTERVAL_LABEL, money } from '../format'

const SUB_STATUS: Record<string, string> = {
  active: 'Đang hoạt động',
  trialing: 'Dùng thử',
  past_due: 'Quá hạn',
  unpaid: 'Chưa trả',
  canceled: 'Đã huỷ',
  incomplete: 'Chưa hoàn tất',
  incomplete_expired: 'Hết hạn',
  paused: 'Tạm dừng',
}

export function SubscriptionsTab({ customerId }: { customerId: string }) {
  const [subs, setSubs] = useState<Subscription[] | null>(null)
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')

  const load = useCallback(async () => {
    if (!customerId) return
    const { data, error } = await api.GET('/api/subscriptions', { params: { query: { customer_id: customerId } } })
    if (data) setSubs(data)
    else setError(errorText(error))
  }, [customerId])

  useEffect(() => {
    void load()
  }, [load])

  if (!customerId) return <p className="notice">Chọn khách hàng ở trên để xem subscription.</p>

  async function cancel(s: Subscription) {
    if (!window.confirm(`Huỷ gói "${s.product_name}" vào cuối kỳ?`)) return
    setBusy(s.id)
    setError('')
    const { error } = await api.POST('/api/subscriptions/{id}/cancel', { params: { path: { id: s.id } } })
    setBusy('')
    if (error) setError(errorText(error))
    await load()
  }

  async function portal() {
    setBusy('portal')
    setError('')
    const { data, error } = await api.POST('/api/billing-portal', { body: { customer_id: customerId } })
    if (data) {
      window.location.href = data.url
      return
    }
    setError(errorText(error))
    setBusy('')
  }

  return (
    <section className="orders">
      <div className="orders-head">
        <h2>Gói của khách</h2>
        <button className="chip" disabled={!!busy} onClick={portal}>
          {busy === 'portal' ? 'Đang mở…' : 'Quản lý trên Stripe'}
        </button>
      </div>
      {error && <p className="error">{error}</p>}
      {subs?.length === 0 && (
        <p className="hint">
          Chưa có gói nào. Đăng ký sản phẩm định kỳ ở tab <a href="#shop">Mua hàng</a>.
        </p>
      )}
      {!!subs?.length && (
        <table>
          <tbody>
            {subs.map((s) => (
              <tr key={s.id}>
                <td>{s.product_name || s.id}</td>
                <td className="num">
                  {money(s.amount, s.currency)} / {INTERVAL_LABEL[s.interval] ?? s.interval}
                </td>
                <td>
                  <span className={`badge ${s.status === 'active' || s.status === 'trialing' ? 'paid' : 'expired'}`}>
                    {SUB_STATUS[s.status] ?? s.status}
                  </span>
                  {s.current_period_end && (
                    <div className="hint">
                      {s.cancel_at_period_end ? 'Kết thúc' : 'Gia hạn'}: {date(s.current_period_end)}
                    </div>
                  )}
                </td>
                <td>
                  {(s.status === 'active' || s.status === 'trialing') && !s.cancel_at_period_end && (
                    <button className="chip danger" disabled={!!busy} onClick={() => cancel(s)}>
                      {busy === s.id ? 'Đang huỷ…' : 'Huỷ gói'}
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      <p className="hint">Nút "Quản lý trên Stripe" cần bật Customer portal một lần trong Stripe Dashboard (test mode): Settings → Billing → Customer portal.</p>
    </section>
  )
}
