// Profile.jsx — account details for the logged-in user.
import { useAuth } from '../context/AuthContext'
import { API_BASE } from '../lib/api'

export default function Profile() {
  const { user } = useAuth()
  if (!user) return null

  return (
    <div className="mx-auto max-w-md">
      <h1 className="mb-6 text-2xl font-black tracking-tight">Profile</h1>
      <div className="card space-y-4">
        <div className="flex items-center gap-4">
          <div className="flex h-16 w-16 items-center justify-center rounded-full bg-gray-900 text-2xl font-black text-white">
            {user.name?.[0] || '?'}
          </div>
          <div>
            <p className="text-lg font-bold">{user.name}</p>
            <p className="text-sm capitalize text-gray-500">{user.role} account</p>
          </div>
        </div>
        <div className="h-px bg-gray-100" />
        <dl className="space-y-3 text-sm">
          <div className="flex justify-between">
            <dt className="text-gray-500">Email</dt>
            <dd className="font-medium">{user.email}</dd>
          </div>
          {user.phone && (
            <div className="flex justify-between">
              <dt className="text-gray-500">Phone</dt>
              <dd className="font-medium">{user.phone}</dd>
            </div>
          )}
          <div className="flex justify-between">
            <dt className="text-gray-500">User ID</dt>
            <dd className="max-w-[180px] truncate font-mono text-xs text-gray-400">{user.id}</dd>
          </div>
        </dl>
        <p className="text-xs text-gray-400">Backend: {API_BASE}</p>
      </div>
    </div>
  )
}