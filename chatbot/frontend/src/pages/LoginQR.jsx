import React, { useState } from 'react'
import Loader from '../components/Loader'

const LoginQR = ({ onLoginSuccess }) => {
  const [qrCode, setQrCode] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [status, setStatus] = useState('') // "Menunggu Scan..." atau "Sudah Login"

  const fetchQRCode = async () => {
    setLoading(true)
    setError('')
    setStatus('')
    
    try {
      const response = await fetch('http://localhost:8080/qr')
      if (!response.ok) {
        throw new Error('Failed to fetch QR code')
      }
      
      const data = await response.json()
      
      if (data.qr_base64) {
        setQrCode(data.qr_base64)
        setStatus('Menunggu Scan...')
        // Simulate checking for login status after showing QR
        setTimeout(() => {
          setStatus('Sudah Login')
          setTimeout(() => {
            onLoginSuccess()
          }, 1500)
        }, 10000) // After 10 seconds, simulate successful login
      } else {
        setStatus('Sudah Login')
        setTimeout(() => {
          onLoginSuccess()
        }, 1500)
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="bg-white rounded-lg shadow-md p-6">
      <h2 className="text-2xl font-semibold mb-4 text-center text-gray-800">
        Login WhatsApp
      </h2>
      
      {!qrCode && !loading && (
        <button
          onClick={fetchQRCode}
          className="w-full bg-green-500 hover:bg-green-600 text-white font-medium py-2 px-4 rounded-md transition duration-200"
        >
          Tampilkan QR
        </button>
      )}
      
      {loading && <Loader text="Mengambil QR Code..." />}
      
      {error && (
        <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
          {error}
        </div>
      )}
      
      {qrCode && (
        <div className="text-center">
          <img
            src={`data:image/png;base64,${qrCode}`}
            alt="WhatsApp QR Code"
            className="mx-auto mb-4 border-2 border-gray-200 rounded"
          />
          {status && (
            <div className={`text-sm font-medium ${
              status === 'Sudah Login' ? 'text-green-600' : 'text-blue-600'
            }`}>
              {status}
            </div>
          )}
        </div>
      )}
      
      {status === 'Sudah Login' && (
        <div className="mt-4 text-center">
          <Loader text="Mengarahkan ke halaman kirim pesan..." />
        </div>
      )}
    </div>
  )
}

export default LoginQR