// format.js — shared display helpers.

export function money(cents) {
  const v = (cents || 0) / 100
  return '$' + v.toFixed(2)
}

export function km(meters) {
  if (meters == null) return '—'
  return (meters / 1000).toFixed(1) + ' km'
}

export function durationLabel(seconds) {
  if (seconds == null) return '—'
  const m = Math.max(1, Math.round(seconds / 60))
  return `${m} min`
}

export function statusLabel(status) {
  return {
    requested: 'Searching for driver',
    accepted: 'Driver on the way',
    arrived: 'Driver has arrived',
    ongoing: 'On trip',
    completed: 'Completed',
    cancelled: 'Cancelled',
  }[status] || status
}

export function timeAgo(iso) {
  if (!iso) return ''
  const d = new Date(iso.endsWith('Z') ? iso : iso + 'Z')
  const s = Math.round((Date.now() - d.getTime()) / 1000)
  if (s < 60) return 'just now'
  if (s < 3600) return `${Math.floor(s / 60)} min ago`
  if (s < 86400) return `${Math.floor(s / 3600)} h ago`
  return d.toLocaleDateString()
}