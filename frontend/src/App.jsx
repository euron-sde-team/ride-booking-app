// App.jsx — route table. Rider app at /, driver app at /driver.
import { Routes, Route, Navigate } from 'react-router-dom'
import Login from './pages/Login.jsx'
import Signup from './pages/Signup.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'
import Layout from './components/Layout.jsx'
import RiderHome from './pages/RiderHome.jsx'
import RideTrack from './pages/RideTrack.jsx'
import RiderHistory from './pages/RiderHistory.jsx'
import Profile from './pages/Profile.jsx'
import DriverDashboard from './pages/DriverDashboard.jsx'

const RIDER_NAV = [
  { to: '/', label: 'Book', end: true },
  { to: '/rides', label: 'Activity' },
  { to: '/profile', label: 'Profile' },
]

const DRIVER_NAV = [
  { to: '/driver', label: 'Dashboard', end: true },
  { to: '/driver/profile', label: 'Profile' },
]

function RiderShell({ children }) {
  return <Layout nav={RIDER_NAV}>{children}</Layout>
}

function DriverShell({ children }) {
  return <Layout nav={DRIVER_NAV}>{children}</Layout>
}

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route path="/signup" element={<Signup />} />

      {/* rider app */}
      <Route
        path="/"
        element={
          <ProtectedRoute role="rider">
            <RiderShell>
              <RiderHome />
            </RiderShell>
          </ProtectedRoute>
        }
      />
      <Route
        path="/rides"
        element={
          <ProtectedRoute role="rider">
            <RiderShell>
              <RiderHistory />
            </RiderShell>
          </ProtectedRoute>
        }
      />
      <Route
        path="/rides/:id"
        element={
          <ProtectedRoute role="rider">
            <RiderShell>
              <RideTrack />
            </RiderShell>
          </ProtectedRoute>
        }
      />
      <Route
        path="/profile"
        element={
          <ProtectedRoute role="rider">
            <RiderShell>
              <Profile />
            </RiderShell>
          </ProtectedRoute>
        }
      />

      {/* driver app */}
      <Route
        path="/driver"
        element={
          <ProtectedRoute role="driver">
            <DriverShell>
              <DriverDashboard />
            </DriverShell>
          </ProtectedRoute>
        }
      />
      <Route
        path="/driver/profile"
        element={
          <ProtectedRoute role="driver">
            <DriverShell>
              <Profile />
            </DriverShell>
          </ProtectedRoute>
        }
      />

      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}