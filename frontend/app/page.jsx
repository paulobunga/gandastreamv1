'use client'

import { useEffect, useState } from 'react'

export default function HomePage() {
  const [msg, setMsg] = useState('Loading...')
  const [error, setError] = useState(null)

  useEffect(() => {
    fetch('http://localhost:8081/api/hello')
      .then(res => res.json())
      .then(data => setMsg(data.message))
      .catch(err => {
        setError('Could not reach backend. Make sure the Go server is running on port 8080.')
        setMsg('')
      })
  }, [])

  return (
    <main style={{ fontFamily: 'system-ui, sans-serif', padding: 24 }}>
      <h1>Hello from Next.js App Router (React) 👋</h1>
      <p>This page fetches a message from a Golang Gin backend running at <code>http://localhost:8080/api/hello</code>.</p>

      <div style={{ marginTop: 20, padding: 16, border: '1px solid #eaeaea', borderRadius: 8 }}>
        <h2>Backend response:</h2>
        {error ? <p style={{ color: 'crimson' }}>{error}</p> : <p>{msg}</p>}
      </div>

      <footer style={{ marginTop: 24, color: '#666' }}>
        <small>Run backend: <code>go run ./backend</code> &middot; Run frontend: <code>cd frontend && npm install && npm run dev</code></small>
      </footer>
    </main>
  )
}
