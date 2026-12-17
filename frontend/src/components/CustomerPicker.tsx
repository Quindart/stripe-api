import { useEffect, useState, type FormEvent } from 'react'
import { api, errorText, type Customer } from '../api/client'

export function CustomerPicker({ value, onChange }: { value: string; onChange: (id: string) => void }) {
  const [customers, setCustomers] = useState<Customer[]>([])
  const [adding, setAdding] = useState(false)
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    void api.GET('/api/customers').then(({ data, error }) => (data ? setCustomers(data) : setError(errorText(error))))
  }, [])

  async function create(e: FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError('')
    const { data, error } = await api.POST('/api/customers', { body: { name: name.trim() || undefined, email: email.trim() } })
    setBusy(false)
    if (!data) return setError(errorText(error))
    setCustomers((list) => [data, ...list])
    onChange(data.id)
    setAdding(false)
    setName('')
    setEmail('')
  }

  return (
    <div className="customer">
      {adding ? (
        <form className="row" onSubmit={create}>
          <input placeholder="Tên" value={name} maxLength={100} onChange={(e) => setName(e.target.value)} />
          <input placeholder="Email" type="email" required value={email} onChange={(e) => setEmail(e.target.value)} autoFocus />
          <button className="chip" disabled={busy}>Tạo</button>
          <button type="button" className="chip" onClick={() => setAdding(false)}>Huỷ</button>
        </form>
      ) : (
        <div className="row">
          <select value={value} onChange={(e) => onChange(e.target.value)} aria-label="Khách hàng">
            <option value="">Chọn khách hàng…</option>
            {value && !customers.some((c) => c.id === value) && <option value={value}>{value}</option>}
            {customers.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name ? `${c.name} · ${c.email}` : c.email || c.id}
              </option>
            ))}
          </select>
          <button className="chip" onClick={() => setAdding(true)}>+ Khách mới</button>
        </div>
      )}
      {error && <p className="error">{error}</p>}
    </div>
  )
}
