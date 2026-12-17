// App.jsx — route table. Rider app at /, driver app at /driver.
import { Routes, Route, Navigate } from 'react-router-dom'
import Login from './pages/Login.jsx'
import Signup from './pages/Signup.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'

function Placeholder({ title }) {
  return (
    <div className="card text-center text-gray-500">
      <h2 className="text-lg font-bold text-gray-900">{title}</h2>
      <p className="mt-1 text-sm">Coming in the next phase.</p>
    </div>
  )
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
            <Placeholder title="Rider home" />
          </ProtectedRoute>
        }
      />

      {/* driver app */}
      <Route
        path="/driver/*"
        element={
          <ProtectedRoute role="driver">
            <Placeholder title="Driver dashboard" />
          </ProtectedRoute>
        }
      />

      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}