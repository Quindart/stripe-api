import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type Coupon } from '../api/client'
import { money, parseVnd, showVnd } from '../format'

type Duration = Coupon['duration']

const discountText = (c: Coupon) => (c.percent_off !== null ? `${c.percent_off}%` : c.amount_off !== null ? money(c.amount_off, c.currency ?? 'vnd') : '?')
const durationText = (c: Coupon) =>
  c.duration === 'once' ? 'Một lần' : c.duration === 'forever' ? 'Mãi mãi' : `${c.duration_in_months ?? '?'} tháng`

export function CouponsTab() {
  const [coupons, setCoupons] = useState<Coupon[]>([])
  const [code, setCode] = useState('')
  const [kind, setKind] = useState<'percent' | 'amount'>('percent')
  const [value, setValue] = useState(10)
  const [duration, setDuration] = useState<Duration>('once')
  const [months, setMonths] = useState(3)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/coupons').then(({ data, error }) => (data ? setCoupons(data) : setError(errorText(error))))
  }, [])

  async function create(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    const { data, error } = await api.POST('/api/coupons', {
      body: {
        code: code.trim(),
        duration,
        ...(kind === 'percent' ? { percent_off: value } : { amount_off: value }),
        ...(duration === 'repeating' ? { duration_in_months: months } : {}),
      },
    })
    setBusy(false)
    if (!data) return setError(errorText(error))
    setCoupons((list) => [data, ...list])
    setCode('')
  }

  return (
    <>
      <form className="card" onSubmit={create}>
        <h2>Tạo mã giảm giá</h2>
        <label>
          Mã (khách gõ trên trang Stripe)
          <input value={code} required pattern="[A-Za-z0-9_\-]{3,30}" onChange={(e) => setCode(e.target.value.toUpperCase())} placeholder="GIAM10" />
        </label>
        <div className="row">
          <label>
            Kiểu giảm
            <select
              value={kind}
              onChange={(e) => {
                const k = e.target.value as 'percent' | 'amount'
                setKind(k)
                setValue(k === 'percent' ? 10 : 20_000)
              }}
            >
              <option value="percent">Phần trăm</option>
              <option value="amount">Số tiền (VND)</option>
            </select>
          </label>
          <label>
            {kind === 'percent' ? 'Giảm (%)' : 'Giảm (VND)'}
            {kind === 'percent' ? (
              <input type="number" min={1} max={100} required value={value} onChange={(e) => setValue(Number(e.target.value))} />
            ) : (
              <input inputMode="numeric" required value={showVnd(value)} onChange={(e) => setValue(parseVnd(e.target.value))} />
            )}
          </label>
        </div>
        <div className="row">
          <label>
            Áp dụng
            <select value={duration} onChange={(e) => setDuration(e.target.value as Duration)}>
              <option value="once">Một lần</option>
              <option value="forever">Mãi mãi (mọi kỳ của gói)</option>
              <option value="repeating">N tháng đầu</option>
            </select>
          </label>
          {duration === 'repeating' && (
            <label>
              Số tháng
              <input type="number" min={1} max={36} required value={months} onChange={(e) => setMonths(Number(e.target.value))} />
            </label>
          )}
        </div>
        <button className="buy" disabled={busy}>{busy ? 'Đang tạo…' : 'Tạo mã'}</button>
        {error && <p className="error">{error}</p>}
      </form>
      <section className="orders">
        <h2>Mã đang dùng được</h2>
        {coupons.length === 0 ? (
          <p className="hint">Chưa có mã nào.</p>
        ) : (
          <table>
            <tbody>
              {coupons.map((c) => (
                <tr key={c.id}>
                  <td>
                    <code>{c.code}</code>
                  </td>
                  <td className="num">{discountText(c)}</td>
                  <td>{durationText(c)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  )
}
