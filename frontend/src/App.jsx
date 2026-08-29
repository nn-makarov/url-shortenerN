import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider, useAuth } from './context/AuthContext'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import DashboardPage from './pages/DashboardPage'
import AnalyticsPage from './pages/AnalyticsPage'

function Splash() {
  return (
    <div className="flex min-h-screen items-center justify-center text-slate-500">
      Загружаем…
    </div>
  )
}

function PrivateRoute({ children }) {
  const { token, loading } = useAuth()

  if (loading) return <Splash />
  return token ? children : <Navigate to="/login" replace />
}

function GuestRoute({ children }) {
  const { token, loading } = useAuth()

  if (loading) return <Splash />
  return token ? <Navigate to="/" replace /> : children
}

function AppRoutes() {
  // Маршруты объявлены один раз, а не двумя разными наборами в зависимости
  // от наличия токена: так после логина не теряется адрес перехода.
  return (
    <Routes>
      <Route path="/login" element={<GuestRoute><LoginPage /></GuestRoute>} />
      <Route path="/register" element={<GuestRoute><RegisterPage /></GuestRoute>} />
      <Route path="/" element={<PrivateRoute><DashboardPage /></PrivateRoute>} />
      <Route path="/analytics/:id" element={<PrivateRoute><AnalyticsPage /></PrivateRoute>} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </AuthProvider>
  )
}
