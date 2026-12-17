// CityMap.jsx — simulated map: SVG streets, pickup/dropoff markers and a
// driver dot. No external map API needed; coordinates map linearly into the
// viewBox around the trip's bounding box.
import { useMemo } from 'react'

const W = 400
const H = 260
const PAD = 28

function project(lat, lon, bounds) {
  const { minLat, maxLat, minLon, maxLon } = bounds
  const x = PAD + ((lon - minLon) / Math.max(1e-9, maxLon - minLon)) * (W - 2 * PAD)
  const y = H - PAD - ((lat - minLat) / Math.max(1e-9, maxLat - minLat)) * (H - 2 * PAD)
  return [x, y]
}

export default function CityMap({ pickup, dropoff, driver }) {
  const bounds = useMemo(() => {
    const lats = [pickup?.lat, dropoff?.lat, driver?.lat].filter((v) => v != null)
    const lons = [pickup?.lon, dropoff?.lon, driver?.lon].filter((v) => v != null)
    if (lats.length < 2 || lons.length < 2) return { minLat: 40.7, maxLat: 40.8, minLon: -74.05, maxLon: -73.9 }
    const minLat = Math.min(...lats) - 0.004
    const maxLat = Math.max(...lats) + 0.004
    const minLon = Math.min(...lons) - 0.004
    const maxLon = Math.max(...lons) + 0.004
    return { minLat, maxLat, minLon, maxLon }
  }, [pickup, dropoff, driver])

  const p = pickup ? project(pickup.lat, pickup.lon, bounds) : null
  const d = dropoff ? project(dropoff.lat, dropoff.lon, bounds) : null
  const dv = driver ? project(driver.lat, driver.lon, bounds) : null

  return (
    <div className="overflow-hidden rounded-2xl border border-gray-200 bg-[#eef2f7]">
      <svg viewBox={`0 0 ${W} ${H}`} className="block w-full" role="img" aria-label="Simulated city map">
        {/* street grid */}
        {Array.from({ length: 7 }).map((_, i) => (
          <line key={`v${i}`} x1={(i + 1) * (W / 8)} y1={0} x2={(i + 1) * (W / 8)} y2={H} stroke="#dde3ec" strokeWidth="6" />
        ))}
        {Array.from({ length: 5 }).map((_, i) => (
          <line key={`h${i}`} x1={0} y1={(i + 1) * (H / 6)} x2={W} y2={(i + 1) * (H / 6)} stroke="#dde3ec" strokeWidth="6" />
        ))}
        {/* parks */}
        <rect x={W * 0.06} y={H * 0.08} width={W * 0.14} height={H * 0.18} rx="8" fill="#d8ecd9" />
        <rect x={W * 0.78} y={H * 0.7} width={W * 0.15} height={H * 0.2} rx="8" fill="#d8ecd9" />

        {/* route */}
        {p && d && (
          <>
            <line x1={p[0]} y1={p[1]} x2={d[0]} y2={d[1]} stroke="#000" strokeWidth="3" strokeDasharray="7 5" strokeLinecap="round" opacity="0.7" />
          </>
        )}

        {/* driver */}
        {dv && (
          <g>
            <circle cx={dv[0]} cy={dv[1]} r="12" fill="#276EF1" opacity="0.18">
              <animate attributeName="r" values="10;15;10" dur="2s" repeatCount="indefinite" />
            </circle>
            <circle cx={dv[0]} cy={dv[1]} r="6" fill="#276EF1" stroke="#fff" strokeWidth="2" />
          </g>
        )}

        {/* pickup */}
        {p && (
          <g>
            <circle cx={p[0]} cy={p[1]} r="7" fill="#000" stroke="#fff" strokeWidth="2.5" />
            <text x={p[0]} y={p[1] - 13} textAnchor="middle" className="fill-gray-800" fontSize="11" fontWeight="700">
              Pickup
            </text>
          </g>
        )}

        {/* dropoff */}
        {d && (
          <g>
            <rect x={d[0] - 6} y={d[1] - 6} width="12" height="12" rx="3" fill="#111827" stroke="#fff" strokeWidth="2.5" />
            <text x={d[0]} y={d[1] - 13} textAnchor="middle" className="fill-gray-800" fontSize="11" fontWeight="700">
              Dropoff
            </text>
          </g>
        )}
      </svg>
    </div>
  )
}