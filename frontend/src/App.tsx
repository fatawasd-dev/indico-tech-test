import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom'
import ActivationPage from './pages/ActivationPage'

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/activation/:code" element={<ActivationPage />} />
        <Route path="*" element={<Navigate to="/activation/invalid" replace />} />
      </Routes>
    </BrowserRouter>
  )
}
