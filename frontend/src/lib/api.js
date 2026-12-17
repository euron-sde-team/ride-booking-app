// api.js — small fetch wrapper for the backend.
const BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080'

const TOKEN_KEY = 'uberclone_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token)
  else localStorage.removeItem(TOKEN_KEY)
}

async function request(path, { method = 'GET', body } = {}) {
  const headers = { 'Content-Type': 'application/json' }
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`

  const res = await fetch(BASE + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  })

  let data = null
  try {
    data = await res.json()
  } catch {
    /* no body */
  }

  if (!res.ok) {
    const msg = (data && (data.error || data.message)) || `Request failed (${res.status})`
    const err = new Error(msg)
    err.status = res.status
    throw err
  }
  return data
}

export const api = {
  // auth
  signup: (payload) => request('/api/auth/signup', { method: 'POST', body: payload }),
  login: (payload) => request('/api/auth/login', { method: 'POST', body: payload }),
  me: () => request('/api/auth/me'),

  // rider rides
  estimate: (payload) => request('/api/rides/estimate', { method: 'POST', body: payload }),
  createRide: (payload) => request('/api/rides', { method: 'POST', body: payload }),
  listRides: () => request('/api/rides'),
  rideDetail: (id) => request(`/api/rides/${id}`),
  rideEvents: (id) => request(`/api/rides/${id}/events`),
  updateStatus: (id, status) =>
    request(`/api/rides/${id}/status`, { method: 'PATCH', body: { status } }),
  rateRide: (id, payload) => request(`/api/rides/${id}/rate`, { method: 'POST', body: payload }),

  // driver
  incoming: () => request('/api/driver/incoming'),
  activeRide: () => request('/api/driver/active'),
  driverRides: () => request('/api/driver/rides'),
  earnings: () => request('/api/driver/earnings'),
  setLocation: (lat, lon) => request('/api/driver/location', { method: 'POST', body: { lat, lon } }),
  setOnline: (online) => request('/api/driver/online', { method: 'POST', body: { online } }),
}

export const API_BASE = BASE