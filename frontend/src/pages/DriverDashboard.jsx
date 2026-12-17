// DriverDashboard.jsx — main driver screen: online toggle, incoming requests,
// active ride management, and ride history.

import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from '../lib/api'
import { money, statusLabel } from '../lib/format'

// Simulated NYC start point for the driver's initial location.
const DEFAULT_LAT = 40.758
const DEFAULT_LON = -73.9855
const POLL_INTERVAL = 5000

export default function DriverDashboard() {
  const [online, setOnline] = useState(false)
  const [location, setLocation] = useState({ lat: DEFAULT_LAT, lon: DEFAULT_LON })
  const [incoming, setIncoming] = useState([])
  const [activeRide, setActiveRide] = useState(null)
  const [earnings, setEarnings] = useState(null)
  const [error, setError] = useState('')
  const [toast, setToast] = useState('')
  const polling = useRef(null)

  // ---- online toggle ----
  const toggleOnline = useCallback(
    async (v) => {
      try {
        await api.setOnline(v)
        setOnline(v)
        // Push initial location when going online
        if (v) {
          await api.setLocation(location.lat, location.lon)
        }
      } catch (err) {
        setError(err.message)
      }
    },
    [location],
  )

  // ---- simulate driver movement (small random walk) ----
  const jitterLocation = useCallback(() => {
    setLocation((prev) => {
      const lat = prev.lat + (Math.random() - 0.5) * 0.002
      const lon = prev.lon + (Math.random() - 0.5) * 0.002
      return { lat, lon }
    })
  }, [])

  // ---- push location to backend every 10s while online ----
  useEffect(() => {
    if (!online) return
    const id = setInterval(
      () => api.setLocation(location.lat, location.lon).catch(() => {}),
      10_000,
    )
    return () => clearInterval(id)
  }, [online, location])

  // ---- poll incoming & active rides while online ----
  useEffect(() => {
    if (!online) {
      setIncoming([])
      setActiveRide(null)
      return
    }
    let stopped = false
    async function poll() {
      try {
        const [inc, active] = await Promise.all([
          api.incoming().catch(() => []),
          api.activeRide().catch(() => null),
        ])
        if (!stopped) {
          setIncoming(Array.isArray(inc) ? inc : [])
          setActiveRide(active)
        }
      } catch {
        // silence transient errors
      }
    }
    poll()
    polling.current = setInterval(poll, POLL_INTERVAL)
    return () => {
      stopped = true
      clearInterval(polling.current)
    }
  }, [online])

  // ---- accept incoming ride ----
  async function accept(incomingRide) {
    try {
      const updated = await api.updateStatus(incomingRide.id, 'accepted')
      setActiveRide(updated)
      setIncoming((prev) => prev.filter((r) => r.ride.id !== incomingRide.ride.id))
      setToast('Ride accepted!')
      setTimeout(() => setToast(''), 3000)
    } catch (err) {
      setError(err.message)
    }
  }

  // ---- progress ride status ----
  const nextStatus = {
    accepted: { status: 'arrived', label: 'Arrived at pickup' },
    arrived: { status: 'ongoing', label: 'Start trip' },
    ongoing: { status: 'completed', label: 'Complete trip' },
  }

  async function progressRide(ride, target) {
    try {
      if (target === 'completed') jitterLocation()
      const updated = await api.updateStatus(ride.id, target)
      if (target === 'completed') {
        setActiveRide(null)
        setToast('Trip completed — earning added!')
        setTimeout(() => setToast(''), 3000)
        loadEarnings()
      } else {
        setActiveRide(updated)
      }
    } catch (err) {
      setError(err.message)
    }
  }

  const loadEarnings = useCallback(async () => {
    try {
      const data = await api.earnings()
      setEarnings(data)
    } catch {
      // ignore
    }
  }, [])

  // load earnings once on mount
  useEffect(() => {
    loadEarnings()
  }, [loadEarnings])

  return (
    <div className="mx-auto max-w-lg space-y-4">
      {error && (
        <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
      )}
      {toast && (
        <p className="rounded-lg bg-green-50 px-3 py-2 text-sm text-green-700">{toast}</p>
      )}

      {/* Online toggle */}
      <div className="card flex items-center justify-between">
        <div>
          <p className="font-bold">Status</p>
          <p className={`text-sm ${online ? 'text-green-600' : 'text-gray-400'}`}>
            {online ? 'Online — accepting rides' : 'Offline'}
          </p>
        </div>
        <button
          onClick={() => toggleOnline(!online)}
          className={`relative h-7 w-12 rounded-full transition-colors ${
            online ? 'bg-green-500' : 'bg-gray-300'
          }`}
          aria-label={online ? 'Go offline' : 'Go online'}
        >
          <span
            className={`absolute left-0.5 top-0.5 h-6 w-6 rounded-full bg-white shadow transition-transform ${
              online ? 'translate-x-5' : ''
            }`}
          />
        </button>
      </div>

      {/* Active ride */}
      {activeRide && (
        <div className="card space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="font-bold">Active ride</h2>
            <span className="text-xs font-semibold uppercase text-brand-accent">
              {statusLabel(activeRide.status)}
            </span>
          </div>
          <div className="space-y-1 text-sm">
            <p>
              <span className="font-semibold">From:</span> {activeRide.pickup_address}
            </p>
            <p>
              <span className="font-semibold">To:</span> {activeRide.dropoff_address}
            </p>
            <p>
              <span className="font-semibold">Rider:</span> {activeRide.rider?.name || 'Unknown'}
            </p>
            <p>
              <span className="font-semibold">Fare:</span> {money(activeRide.fare_cents)}
            </p>
          </div>

          {nextStatus[activeRide.status] && (
            <button
              className="btn-primary w-full"
              onClick={() => progressRide(activeRide, nextStatus[activeRide.status].status)}
            >
              {nextStatus[activeRide.status].label}
            </button>
          )}
        </div>
      )}

      {/* Incoming requests */}
      {online && incoming.length > 0 && !activeRide && (
        <div>
          <h2 className="mb-3 font-bold">Incoming requests</h2>
          <ul className="space-y-3">
            {incoming.map((item) => (
              <li key={item.ride.id}>
                <div className="card">
                  <div className="flex items-start justify-between">
                    <div className="space-y-1 text-sm">
                      <p>
                        <span className="font-semibold">From:</span> {item.ride.pickup_address}
                      </p>
                      <p>
                        <span className="font-semibold">To:</span> {item.ride.dropoff_address}
                      </p>
                      <p className="text-xs text-gray-400">
                        Distance to pickup: {(item.distance / 1000).toFixed(1)} km
                      </p>
                      <p className="text-xs text-gray-400">
                        Your earnings: {money(item.earnings)}
                      </p>
                    </div>
                    <button
                      className="btn-accent shrink-0"
                      onClick={() => accept(item)}
                    >
                      Accept
                    </button>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}

      {/* Earnings summary */}
      {earnings !== null && (
        <div className="card">
          <h2 className="mb-2 font-bold">Earnings</h2>
          <div className="flex items-baseline gap-2">
            <span className="text-3xl font-black">{money(earnings.total_cents || 0)}</span>
            <span className="text-sm text-gray-500">
              · {earnings.rides_completed || 0} ride{(earnings.rides_completed || 0) !== 1 ? 's' : ''} completed
            </span>
          </div>
        </div>
      )}

      {/* Location sim */}
      {online && (
        <div className="card">
          <div className="flex items-center justify-between">
            <p className="font-bold">Your location (simulated)</p>
            <button className="btn-outline !px-3 !py-1 text-xs" onClick={jitterLocation}>
              Move a bit
            </button>
          </div>
          <p className="mt-1 text-xs text-gray-400">
            {location.lat.toFixed(4)}, {location.lon.toFixed(4)}
          </p>
        </div>
      )}
    </div>
  )
}