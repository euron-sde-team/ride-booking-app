// RiderHome.jsx — pick-up/drop-off form, fare estimate and book button.
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../lib/api'
import { money, km, durationLabel } from '../lib/format'
import CityMap from '../components/CityMap'

const PLACES = [
  { name: 'Times Square', lat: 40.758, lon: -73.9855 },
  { name: 'Empire State Building', lat: 40.7484, lon: -73.9857 },
  { name: 'Central Park', lat: 40.7829, lon: -73.9654 },
  { name: 'Brooklyn Bridge', lat: 40.7061, lon: -73.9969 },
  { name: 'Grand Central Terminal', lat: 40.7527, lon: -73.9772 },
  { name: 'Wall Street', lat: 40.706, lon: -74.0089 },
]

function PlaceSelect({ label, value, onChange }) {
  const custom = value && !PLACES.some((p) => p.name === value)
  return (
    <div>
      <label className="label">{label}</label>
      <select
        className="input"
        value={custom ? '__custom' : value || ''}
        onChange={(e) => onChange(e.target.value === '__custom' ? '' : e.target.value)}
      >
        <option value="" disabled>Choose a place…</option>
        {PLACES.map((p) => (
          <option key={p.name} value={p.name}>{p.name}</option>
        ))}
        <option value="__custom">Other…</option>
      </select>
      {custom && <input className="input mt-2" placeholder="Address" value={value} onChange={(e) => onChange(e.target.value)} />}
    </div>
  )
}

export default function RiderHome() {
  const navigate = useNavigate()
  const [pickup, setPickup] = useState('Times Square')
  const [dropoff, setDropoff] = useState('')
  const [customDropoff, setCustomDropoff] = useState('')
  const [estimate, setEstimate] = useState(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  const pickupPlace = PLACES.find((p) => p.name === pickup) || null

  const effectiveDropoff = dropoff === '__custom' ? customDropoff : dropoff
  const dropoffPlace = PLACES.find((p) => p.name === effectiveDropoff) || null

  // fetch estimate whenever both points are set
  useEffect(() => {
    let cancelled = false
    async function run() {
      if (!pickupPlace || !dropoffPlace) {
        setEstimate(null)
        return
      }
      try {
        const est = await api.estimate({
          pickup_lat: pickupPlace.lat,
          pickup_lon: pickupPlace.lon,
          pickup_address: pickupPlace.name,
          dropoff_lat: dropoffPlace.lat,
          dropoff_lon: dropoffPlace.lon,
          dropoff_address: dropoffPlace.name,
        })
        if (!cancelled) setEstimate(est)
      } catch {
        if (!cancelled) setEstimate(null)
      }
    }
    run()
    return () => {
      cancelled = true
    }
  }, [pickupPlace, dropoffPlace])

  async function book() {
    if (!pickupPlace || !dropoffPlace) return
    setError('')
    setBusy(true)
    try {
      const ride = await api.createRide({
        pickup_lat: pickupPlace.lat,
        pickup_lon: pickupPlace.lon,
        pickup_address: pickupPlace.name,
        dropoff_lat: dropoffPlace.lat,
        dropoff_lon: dropoffPlace.lon,
        dropoff_address: dropoffPlace.name,
      })
      navigate(`/rides/${ride.id}`)
    } catch (err) {
      setError(err.message)
    } finally {
      setBusy(false)
    }
  }

  const ready = pickupPlace && dropoffPlace

  return (
    <div className="grid gap-6 lg:grid-cols-[380px_1fr]">
      <div className="space-y-4">
        <h1 className="text-2xl font-black tracking-tight">Where to?</h1>

        {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}

        <div className="card space-y-4">
          <PlaceSelect label="Pick-up" value={pickup} onChange={setPickup} />
          <div className="h-px bg-gray-100" />
          <PlaceSelect label="Drop-off" value={dropoff} onChange={setDropoff} />
          {dropoff === '__custom' && (
            <input
              className="input"
              placeholder="Enter drop-off address"
              value={customDropoff}
              onChange={(e) => setCustomDropoff(e.target.value)}
            />
          )}

          {estimate && (
            <div className="rounded-xl bg-gray-50 p-4">
              <div className="flex items-baseline justify-between">
                <span className="text-sm text-gray-500">
                  {km(estimate.distance_m)} · {durationLabel(estimate.duration_s)}
                </span>
                <span className="text-2xl font-black">{money(estimate.fare_cents)}</span>
              </div>
              <p className="mt-1 text-xs text-gray-400">Estimated fare, standard class</p>
            </div>
          )}

          <button className="btn-primary w-full" disabled={!ready || busy || !estimate} onClick={book}>
            {busy ? 'Booking…' : ready && estimate ? `Book uberclone · ${money(estimate.fare_cents)}` : 'Choose drop-off'}
          </button>
        </div>
      </div>

      <CityMap
        pickup={pickupPlace ? { lat: pickupPlace.lat, lon: pickupPlace.lon } : null}
        dropoff={dropoffPlace ? { lat: dropoffPlace.lat, lon: dropoffPlace.lon } : null}
      />
    </div>
  )
}