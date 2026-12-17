import { useEffect, useState } from 'react'
import { api, errorText, type Balance } from '../api/client'
import { dateTime, money } from '../format'

const TX_TYPE: Record<string, string> = {
  charge: 'Thu tiền',
  payment: 'Thu tiền',
  refund: 'Hoàn tiền',
  payment_refund: 'Hoàn tiền',
  stripe_fee: 'Phí Stripe',
  payout: 'Rút tiền',
  adjustment: 'Điều chỉnh',
}

export function BalanceTab() {
  const [balance, setBalance] = useState<Balance | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/balance').then(({ data, error }) => (data ? setBalance(data) : setError(errorText(error))))
  }, [])

  if (error) return <p className="error">{error}</p>
  if (!balance) return <p className="hint">Đang tải…</p>

  return (
    <>
      <section className="tiles">
        <div className="card tile">
          <span className="hint">Khả dụng</span>
          {balance.available.map((m) => (
            <strong key={m.currency}>{money(m.amount, m.currency)}</strong>
          ))}
        </div>
        <div className="card tile">
          <span className="hint">Đang chờ</span>
          {balance.pending.map((m) => (
            <strong key={m.currency}>{money(m.amount, m.currency)}</strong>
          ))}
        </div>
      </section>
      <p className="hint">Số dư tính theo tiền tệ quyết toán của tài khoản Stripe, nên có thể là USD dù khách trả VND.</p>
      <section className="orders">
        <h2>Giao dịch gần đây</h2>
        {balance.transactions.length === 0 ? (
          <p className="hint">Chưa có giao dịch.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>Thời gian</th>
                <th>Loại</th>
                <th className="num">Số tiền</th>
                <th className="num">Phí</th>
                <th className="num">Thực nhận</th>
              </tr>
            </thead>
            <tbody>
              {balance.transactions.map((t) => (
                <tr key={t.id} title={t.description}>
                  <td>{dateTime(t.created)}</td>
                  <td>{TX_TYPE[t.type] ?? t.type}</td>
                  <td className="num">{money(t.amount, t.currency)}</td>
                  <td className="num">{money(t.fee, t.currency)}</td>
                  <td className="num">{money(t.net, t.currency)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  )
}
