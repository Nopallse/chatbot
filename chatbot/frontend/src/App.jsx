import React, { useState } from 'react'
import LoginQR from './pages/LoginQR'
import SendMessage from './pages/SendMessage'

function App() {
  const [isLoggedIn, setIsLoggedIn] = useState(false)

  return (
    <div className="min-h-screen bg-gray-100">
      <div className="container mx-auto px-4 py-8">
        <h1 className="text-3xl font-bold text-center mb-8 text-gray-800">
          WhatsApp Bot
        </h1>
        
        <div className="max-w-md mx-auto">
          {!isLoggedIn ? (
            <LoginQR onLoginSuccess={() => setIsLoggedIn(true)} />
          ) : (
            <SendMessage onLogout={() => setIsLoggedIn(false)} />
          )}
        </div>
      </div>
    </div>
  )
}

export default App