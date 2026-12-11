import { Link } from 'react-router'
import { loadSession } from '../auth.js'

// The 4 stations shown on the home page. color picks the icon box colors in style.css.
const STATIONS = [
  { to: '/tv', title: 'TV', text: 'View active play times and the waiting list.', color: 'teal', icon: <TvIcon /> },
  { to: '/cashier', title: 'Cashier', text: 'Sell cards, add credit and print receipts.', color: 'orange', icon: <CashierIcon /> },
  { to: '/zone', title: 'Zone', text: 'Check children in and out of the play area.', color: 'teal', icon: <ZoneIcon /> },
  { to: '/admin', title: 'Admin', text: 'Review sales and manage settings.', color: 'grey', icon: <AdminIcon /> },
]

// The name shown next to the avatar for each role.
const ROLE_NAMES = { admin: 'Administrator', cashier: 'Cashier' }

// Home is the staff home page: one card per station.
export default function Home() {
  return (
    <div className="home">
      <HomeTopBar />
      <main className="home-main">
        <h1 className="home-title">Staff workspace</h1>
        <p className="home-subtitle">Select a station to continue.</p>
        <nav className="station-grid">
          {STATIONS.map((s) => (
            <StationCard key={s.to} station={s} />
          ))}
        </nav>
      </main>
    </div>
  )
}

// HomeTopBar: the logo and name on the left; the logged-in staff member on the right (if any).
function HomeTopBar() {
  const session = loadSession() // saved by the Cashier or Admin login
  return (
    <header className="home-top">
      <span className="home-brand">
        <PandaLogo />
        Panda Land
      </span>
      {session && (
        <span className="home-user">
          <span className="home-avatar">{session.username.charAt(0).toUpperCase()}</span>
          {ROLE_NAMES[session.role] || session.username}
        </span>
      )}
    </header>
  )
}

// StationCard is one big link: icon box, title, one line of text, and an arrow.
function StationCard({ station }) {
  return (
    <Link to={station.to} className="station-card">
      <span className={`station-icon ${station.color}`}>{station.icon}</span>
      <span className="station-text">
        <span className="station-title">{station.title}</span>
        <span>{station.text}</span>
      </span>
      <span className="station-arrow" aria-hidden="true">→</span>
    </Link>
  )
}

// PandaLogo is a simple panda face drawn with circles.
function PandaLogo() {
  return (
    <svg width="36" height="36" viewBox="0 0 36 36" aria-hidden="true">
      <circle cx="8" cy="8" r="6" fill="#1e293b" />
      <circle cx="28" cy="8" r="6" fill="#1e293b" />
      <circle cx="18" cy="20" r="14" fill="#fff" stroke="#1e293b" strokeWidth="2" />
      <ellipse cx="12" cy="18" rx="3.5" ry="4.5" fill="#1e293b" />
      <ellipse cx="24" cy="18" rx="3.5" ry="4.5" fill="#1e293b" />
      <circle cx="18" cy="25" r="2" fill="#1e293b" />
    </svg>
  )
}

// The 4 station icons: simple line drawings that use the text color (currentColor).
function TvIcon() {
  return (
    <svg viewBox="0 0 48 48" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round">
      <rect x="6" y="8" width="36" height="24" rx="2" />
      <path d="M24 32v7M16 40h16" />
    </svg>
  )
}

function CashierIcon() {
  return (
    <svg viewBox="0 0 48 48" fill="none" stroke="currentColor" strokeWidth="3" strokeLinejoin="round">
      <rect x="18" y="5" width="12" height="7" />
      <path d="M24 12v5M10 17h28l4 16H6zM6 33h36v8H6z" />
      <path d="M17 24h2M23 24h2M29 24h2M20 28h2M26 28h2" strokeLinecap="round" />
    </svg>
  )
}

function ZoneIcon() {
  return (
    <svg viewBox="0 0 48 48" fill="none" stroke="currentColor" strokeWidth="3" strokeLinejoin="round">
      <rect x="6" y="12" width="7" height="26" rx="3" />
      <rect x="35" y="12" width="7" height="26" rx="3" />
      <path d="M13 18h22M13 26h22" />
    </svg>
  )
}

function AdminIcon() {
  return (
    <svg viewBox="0 0 48 48" fill="none" stroke="currentColor" strokeWidth="3" strokeLinecap="round">
      <path d="M8 14h32M8 24h32M8 34h32" />
      <circle cx="18" cy="14" r="4" fill="#e2e8f0" />
      <circle cx="30" cy="24" r="4" fill="#e2e8f0" />
      <circle cx="16" cy="34" r="4" fill="#e2e8f0" />
    </svg>
  )
}
