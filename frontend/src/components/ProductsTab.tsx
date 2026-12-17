import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type Product } from '../api/client'
import { INTERVAL_LABEL, money, parseVnd, showVnd } from '../format'

type Kind = 'once' | 'month' | 'year'

export function ProductsTab() {
  const [products, setProducts] = useState<Product[]>([])
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [amount, setAmount] = useState(0)
  const [kind, setKind] = useState<Kind>('once')
  const [busy, setBusy] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/products').then(({ data, error }) => (data ? setProducts(data) : setError(errorText(error))))
  }, [])

  async function create(e: FormEvent) {
    e.preventDefault()
    setBusy('create')
    setError('')
    const { data, error } = await api.POST('/api/products', {
      body: { name: name.trim(), description: description.trim() || undefined, amount, interval: kind === 'once' ? null : kind },
    })
    setBusy('')
    if (!data) return setError(errorText(error))
    setProducts((list) => [data, ...list])
    setName('')
    setDescription('')
    setAmount(0)
  }

  async function archive(p: Product) {
    if (!window.confirm(`Ẩn "${p.name}"? Khách sẽ không mua được nữa.`)) return
    setBusy(p.id)
    setError('')
    const { error } = await api.DELETE('/api/products/{id}', { params: { path: { id: p.id } } })
    setBusy('')
    if (error) return setError(errorText(error))
    setProducts((list) => list.filter((x) => x.id !== p.id))
  }

  return (
    <>
      <form className="card" onSubmit={create}>
        <h2>Tạo sản phẩm</h2>
        <label>
          Tên
          <input value={name} maxLength={100} required onChange={(e) => setName(e.target.value)} placeholder="Áo thun" />
        </label>
        <label>
          Mô tả (không bắt buộc)
          <input value={description} maxLength={500} onChange={(e) => setDescription(e.target.value)} />
        </label>
        <div className="row">
          <label>
            Giá (VND)
            <input inputMode="numeric" required value={showVnd(amount)} onChange={(e) => setAmount(parseVnd(e.target.value))} />
          </label>
          <label>
            Loại
            <select value={kind} onChange={(e) => setKind(e.target.value as Kind)}>
              <option value="once">Một lần</option>
              <option value="month">Hàng tháng</option>
              <option value="year">Hàng năm</option>
            </select>
          </label>
        </div>
        <button className="buy" disabled={busy === 'create' || !name.trim() || amount < 1}>
          {busy === 'create' ? 'Đang tạo…' : 'Tạo sản phẩm'}
        </button>
        {error && <p className="error">{error}</p>}
      </form>
      <section className="orders">
        <h2>Đang bán</h2>
        {products.length === 0 ? (
          <p className="hint">Chưa có sản phẩm.</p>
        ) : (
          <table>
            <tbody>
              {products.map((p) => (
                <tr key={p.id}>
                  <td>{p.name}</td>
                  <td className="num">
                    {money(p.amount, p.currency)}
                    {p.interval && ` / ${INTERVAL_LABEL[p.interval]}`}
                  </td>
                  <td>
                    <button className="chip" disabled={!!busy} onClick={() => archive(p)}>
                      {busy === p.id ? 'Đang ẩn…' : 'Ẩn'}
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  )
}
