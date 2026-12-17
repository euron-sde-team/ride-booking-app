// RideTrack.jsx — live ride view for the rider: status, map with driver,
// driver card and rating after completion.
import { useEffect, useState } from 'react'
import { useParams, Link } from 'react-router-dom'
import { api } from '../lib/api'
import { money, km, durationLabel, statusLabel, timeAgo } from '../lib/format'
import CityMap from '../components/CityMap'

const OPEN = ['requested', 'accepted', 'arrived', 'ongoing']

export default function RideTrack() {
  const { id } = useParams()
  const [ride, setRide] = useState(null)
  const [error, setError] = useState('')
  const [rating, setRating] = useState(0)
  const [comment, setComment] = useState('')
  const [rated, setRated] = useState(false)
  const [ratingBusy, setRatingBusy] = useState(false)
  const [cancelBusy, setCancelBusy] = useState(false)

  useEffect(() => {
    let timer
    let cancelled = false
    async function load() {
      try {
        const data = await api.rideDetail(id)
        if (cancelled) return
        setRide(data)
        if (OPEN.includes(data.status)) {
          timer = setTimeout(load, 4000) // keep watching while open
        }
      } catch (err) {
        if (!cancelled) setError(err.message)
      }
    }
    load()
    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [id])

  async function cancel() {
    setCancelBusy(true)
    try {
      const updated = await api.updateStatus(id, 'cancelled')
      setRide(updated)
    } catch (err) {
      setError(err.message)
    } finally {
      setCancelBusy(false)
    }
  }

  async function submitRating(e) {
    e.preventDefault()
    setRatingBusy(true)
    try {
      await api.rateRide(id, { score: rating, comment })
      setRated(true)
    } catch (err) {
      setError(err.message)
    } finally {
      setRatingBusy(false)
    }
  }

  if (error && !ride) {
    return <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>
  }
  if (!ride) {
    return (
      <div className="flex justify-center py-16">
        <div className="h-8 w-8 animate-spin rounded-full border-4 border-gray-200 border-t-black" />
      </div>
    )
  }

  const isOpen = OPEN.includes(ride.status)
  const canCancel = isOpen

  return (
    <div className="grid gap-6 lg:grid-cols-[380px_1fr]">
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <h1 className="text-xl font-black tracking-tight">{statusLabel(ride.status)}</h1>
          <span className="text-xs text-gray-400">{timeAgo(ride.created_at)}</span>
        </div>
        {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}

        <div className="card space-y-3 text-sm">
          <div className="flex items-start gap-3">
            <span className="mt-1.5 h-2.5 w-2.5 shrink-0 rounded-full bg-black" />
            <div>
              <p className="font-semibold">{ride.pickup_address}</p>
              <p className="text-gray-400">Pick-up</p>
            </div>
          </div>
          <div className="ml-[5px] h-4 border-l-2 border-dotted border-gray-300" />
          <div className="flex items-start gap-3">
            <span className="mt-1 h-2.5 w-2.5 shrink-0 rounded-[3px] bg-gray-900" />
            <div>
              <p className="font-semibold">{ride.dropoff_address}</p>
              <p className="text-gray-400">Drop-off</p>
            </div>
          </div>

          <div className="h-px bg-gray-100" />
          <div className="flex justify-between text-gray-600">
            <span>Fare</span>
            <span className="font-bold text-gray-900">{money(ride.fare_cents)}</span>
          </div>
          <div className="flex justify-between text-gray-600">
            <span>Distance</span>
            <span>{km(ride.distance_m)}</span>
          </div>
          <div className="flex justify-between text-gray-600">
            <span>Duration</span>
            <span>{durationLabel(ride.duration_s)}</span>
          </div>
        </div>

        {ride.driver && isOpen && (
          <div className="card flex items-center gap-4">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-gray-900 text-lg font-bold text-white">
              {ride.driver.name?.[0] || 'D'}
            </div>
            <div className="flex-1">
              <p className="font-bold">{ride.driver.name}</p>
              <p className="text-sm text-gray-500">
                {ride.driver.vehicle_color} {ride.driver.vehicle_model} · {ride.driver.license_plate}
              </p>
              {ride.driver.rating > 0 && (
                <p className="text-xs text-amber-600">★ {ride.driver.rating.toFixed(1)}</p>
              )}
            </div>
            <span className="rounded-full bg-blue-50 px-3 py-1 text-xs font-semibold text-brand-accent">
              On the way
            </span>
          </div>
        )}

        {canCancel && (
          <button className="btn-outline w-full" onClick={cancel} disabled={cancelBusy}>
            {cancelBusy ? 'Cancelling…' : 'Cancel ride'}
          </button>
        )}

        {ride.status === 'completed' && !rated && (
          <form onSubmit={submitRating} className="card space-y-3">
            <p className="font-bold">Rate your ride</p>
            <div className="flex gap-1 text-3xl">
              {[1, 2, 3, 4, 5].map((n) => (
                <button
                  key={n}
                  type="button"
                  onClick={() => setRating(n)}
                  className={n <= rating ? 'text-amber-400' : 'text-gray-300 hover:text-amber-300'}
                  aria-label={`${n} star${n > 1 ? 's' : ''}`}
                >
                  ★
                </button>
              ))}
            </div>
            <textarea
              className="input"
              rows="2"
              maxLength={500}
              placeholder="Optional comment"
              value={comment}
              onChange={(e) => setComment(e.target.value)}
            />
            <button className="btn-primary w-full" disabled={!rating || ratingBusy}>
              {ratingBusy ? 'Sending…' : 'Submit rating'}
            </button>
          </form>
        )}
        {rated && <p className="rounded-lg bg-green-50 px-3 py-2 text-sm text-green-700">Thanks for your rating!</p>}

        <Link to="/" className="btn-outline w-full">Back home</Link>
      </div>

      <CityMap
        pickup={{ lat: ride.pickup_lat, lon: ride.pickup_lon }}
        dropoff={{ lat: ride.dropoff_lat, lon: ride.dropoff_lon }}
        driver={ride.driver && ride.driver.lat ? { lat: ride.driver.lat, lon: ride.driver.lon } : null}
      />
    </div>
  )
}