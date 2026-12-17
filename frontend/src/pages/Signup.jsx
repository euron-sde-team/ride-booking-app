// Signup.jsx — registration for riders and drivers (driver adds a vehicle).
import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export default function Signup() {
  const { signup } = useAuth()
  const navigate = useNavigate()
  const [form, setForm] = useState({
    name: '',
    email: '',
    password: '',
    role: 'rider',
    phone: '',
    vehicle_model: '',
    vehicle_color: '',
    license_plate: '',
  })
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const set = (key) => (e) => setForm((f) => ({ ...f, [key]: e.target.value }))

  async function submit(e) {
    e.preventDefault()
    setError('')
    setBusy(true)
    try {
      const user = await signup(form)
      navigate(user.role === 'driver' ? '/driver' : '/')
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-gray-50 px-4 py-10">
      <div className="w-full max-w-sm">
        <div className="mb-8 text-center">
          <h1 className="text-3xl font-black tracking-tight">
            uber<span className="text-brand-accent">clone</span>
          </h1>
          <p className="mt-1 text-sm text-gray-500">Create your account</p>
        </div>

        <form onSubmit={submit} className="card space-y-4">
          {error && (
            <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
          )}

          <div className="grid grid-cols-2 gap-2">
            {['rider', 'driver'].map((r) => (
              <button
                key={r}
                type="button"
                onClick={() => setForm((f) => ({ ...f, role: r }))}
                className={`rounded-xl border px-3 py-2 text-sm font-semibold capitalize transition-colors ${
                  form.role === r
                    ? 'border-black bg-black text-white'
                    : 'border-gray-300 bg-white text-gray-600 hover:bg-gray-100'
                }`}
              >
                {r === 'rider' ? 'I ride' : 'I drive'}
              </button>
            ))}
          </div>

          <div>
            <label className="label" htmlFor="name">Full name</label>
            <input id="name" required maxLength={100} className="input" value={form.name} onChange={set('name')} />
          </div>
          <div>
            <label className="label" htmlFor="email">Email</label>
            <input id="email" type="email" required className="input" value={form.email} onChange={set('email')} />
          </div>
          <div>
            <label className="label" htmlFor="password">Password (min 8 characters)</label>
            <input id="password" type="password" required minLength={8} className="input" value={form.password} onChange={set('password')} />
          </div>
          <div>
            <label className="label" htmlFor="phone">Phone (optional)</label>
            <input id="phone" className="input" value={form.phone} onChange={set('phone')} />
          </div>

          {form.role === 'driver' && (
            <div className="space-y-4 rounded-xl bg-gray-50 p-4">
              <p className="text-xs font-semibold uppercase tracking-wide text-gray-500">Your vehicle</p>
              <div>
                <label className="label" htmlFor="vehicle_model">Model</label>
                <input id="vehicle_model" required className="input" placeholder="Toyota Prius" value={form.vehicle_model} onChange={set('vehicle_model')} />
              </div>
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="label" htmlFor="vehicle_color">Colour</label>
                  <input id="vehicle_color" required className="input" placeholder="White" value={form.vehicle_color} onChange={set('vehicle_color')} />
                </div>
                <div>
                  <label className="label" htmlFor="license_plate">Plate</label>
                  <input id="license_plate" required className="input" placeholder="NY-8T4321" value={form.license_plate} onChange={set('license_plate')} />
                </div>
              </div>
            </div>
          )}

          <button type="submit" disabled={busy} className="btn-primary w-full">
            {busy ? 'Creating account…' : 'Create account'}
          </button>
          <p className="text-center text-sm text-gray-500">
            Already have an account?{' '}
            <Link to="/login" className="font-semibold text-brand-accent hover:underline">
              Sign in
            </Link>
          </p>
        </form>
      </div>
    </div>
  )
}