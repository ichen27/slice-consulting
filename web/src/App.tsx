import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { AuthProvider, useAuth } from './auth/AuthProvider'
import { LoginPage } from './auth/LoginPage'
import { DashboardHome } from './dashboard/DashboardHome'
import { SpaceDashboard } from './dashboard/SpaceDashboard'
import { IndexView } from './dashboard/IndexView'
import { DeepView } from './dashboard/DeepView'
import { SliceMark } from './brand/SliceLogo'

function AppInner() {
  const { user, loading } = useAuth()

  if (loading) {
    return (
      <div style={{
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        height: '100vh', background: '#F6F4EF',
      }}>
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 16 }}>
          <div style={{ animation: 'pulse 2s infinite' }}>
            <SliceMark size={44} />
          </div>
          <span style={{ fontSize: 13, color: '#6B6B6B', fontWeight: 500, letterSpacing: '0.1em' }}>LOADING</span>
        </div>
      </div>
    )
  }

  if (!user) return <LoginPage />

  return (
    <Routes>
      <Route path="/" element={<DashboardHome />} />
      <Route path="/w/:spaceId" element={<SpaceDashboard />} />
      <Route path="/w/:spaceId/notes" element={<DeepView />} />
      <Route path="/w/:spaceId/notes/*" element={<DeepView />} />
      <Route path="/w/:spaceId/:kind" element={<IndexView />} />
    </Routes>
  )
}

export function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <AppInner />
      </BrowserRouter>
    </AuthProvider>
  )
}
