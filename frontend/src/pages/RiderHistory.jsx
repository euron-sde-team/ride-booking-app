// RiderHistory.jsx — past rides with status, fare and re-book shortcut.
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../lib/api'
import { money, statusLabel, timeAgo } from '../lib/format'

export default function RiderHistory() {
  const [rides, setRides] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    api
      .listRides()
      .then(setRides)
      .catch((err) => setError(err.message))
  }, [])

  if (error) return <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>

  return (
    <div>
      <h1 className="mb-6 text-2xl font-black tracking-tight">Your rides</h1>
      {!rides && (
        <div className="flex justify-center py-16">
          <div className="h-8 w-8 animate-spin rounded-full border-4 border-gray-200 border-t-black" />
        </div>
      )}
      {rides && rides.length === 0 && (
        <div className="card text-center text-gray-500">
          <p className="font-semibold text-gray-900">No rides yet</p>
          <p className="mt-1 text-sm">Book your first ride from the home screen.</p>
          <Link to="/" className="btn-primary mx-auto mt-4">Book a ride</Link>
        </div>
      )}
      {rides && rides.length > 0 && (
        <ul className="space-y-3">
          {rides.map((r) => (
            <li key={r.id}>
              <Link
                to={`/rides/${r.id}`}
                className="card flex items-center justify-between gap-4 transition-shadow hover:shadow-md"
              >
                <div className="min-w-0">
                  <p className="truncate font-semibold">{r.pickup_address}</p>
                  <p className="truncate text-sm text-gray-500">to {r.dropoff_address}</p>
                  <p className="mt-1 text-xs text-gray-400">{timeAgo(r.created_at)}</p>
                </div>
                <div className="shrink-0 text-right">
                  <p className="font-bold">{money(r.fare_cents)}</p>
                  <p
                    className={`text-xs font-semibold ${
                      r.status === 'completed'
                        ? 'text-green-600'
                        : r.status === 'cancelled'
                          ? 'text-red-500'
                          : 'text-brand-accent'
                    }`}
                  >
                    {statusLabel(r.status)}
                  </p>
                </div>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}