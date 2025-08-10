import './globals.css'

export const metadata = {
  title: 'Hello Next.js + Golang',
  description: 'A minimal fullstack app using Next.js App Router and Gin',
}

export default function RootLayout({ children }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}
