import { useEffect, useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { apiWithToken, loadSession, onLoggedOut } from '../auth.js'
import CardsTab from './admin/CardsTab.jsx'
import DevicesTab from './admin/DevicesTab.jsx'
import ReportsTab from './admin/ReportsTab.jsx'
import SettingsTab from './admin/SettingsTab.jsx'
import UsersTab from './admin/UsersTab.jsx'
import { ChangePasswordPage, LoginForm, PandaLogo, logOut } from './staff.jsx'

// The 5 tabs of the admin screen, shown as links in the sidebar.
const TABS = [
  { id: 'settings', label: 'Settings', icon: <SlidersIcon /> },
  { id: 'devices', label: 'Devices', icon: <MonitorIcon /> },
  { id: 'users', label: 'Users', icon: <PeopleIcon /> },
  { id: 'cards', label: 'Cards', icon: <CardIcon /> },
  { id: 'reports', label: 'Reports', icon: <PageIcon /> },
]

// Admin is the /admin page: the login form when no admin is logged in, else the layout.
export default function Admin() {
  const [session, setSession] = useState(savedAdminSession)

  // When any call answers 401 (token unknown, e.g. after a server restart): back to login.
  useEffect(() => {
    onLoggedOut(() => setSession(null))
    return () => onLoggedOut(() => {}) // the page closes: forget our function
  }, [])

  if (session === null) {
    return (
      <LoginForm
        title="Panda Land - Admin"
        mayUse={(role) => role === 'admin'}
        refusedText="This page is for the admin only."
        onLogin={setSession}
      />
    )
  }
  return <AdminLayout session={session} onLogout={() => setSession(null)} />
}

// savedAdminSession returns the saved session if it is an admin's, else null.
// A cashier's saved session is kept: the cashier page in this browser stays logged in.
function savedAdminSession() {
  const session = loadSession()
  if (session !== null && session.role === 'admin') {
    return session
  }
  return null
}

// AdminLayout is the screen after login: the sidebar on the left, the open tab on the right.
// At /admin/password the right side shows the "Change password" page instead of a tab.
function AdminLayout({ session, onLogout }) {
  const [tab, setTab] = useState('settings')
  const navigate = useNavigate()
  const onPasswordPage = useLocation().pathname === '/admin/password'

  // Check the token is still good when the layout opens and at each tab change.
  useEffect(() => {
    apiWithToken('GET', '/api/me')
  }, [tab])

  const current = TABS.find((t) => t.id === tab)

  // chooseTab: a click on a sidebar link. From the password page it goes back to /admin.
  function chooseTab(id) {
    setTab(id)
    if (onPasswordPage) {
      navigate('/admin')
    }
  }

  // "cashier" too: the admin page reuses the staff buttons and messages.
  return (
    <div className="cashier admin">
      <Sidebar
        current={onPasswordPage ? null : tab}
        onChoose={chooseTab}
        username={session.username}
        onChangePassword={() => navigate('/admin/password')}
        onLogout={() => logOut(onLogout)}
      />
      <main className="admin-main">
        {onPasswordPage ? (
          <ChangePasswordPage homePath="/admin" onLogout={onLogout} />
        ) : (
          <>
            <div className="breadcrumb">Administration / {current.label}</div>
            <h1 className="page-title">{current.label}</h1>
            <TabContent tab={tab} username={session.username} />
          </>
        )}
      </main>
    </div>
  )
}

// Sidebar: the logo, one link per tab (the open one is green), and the user's links at the bottom.
function Sidebar({ current, onChoose, username, onChangePassword, onLogout }) {
  return (
    <nav className="admin-sidebar">
      <div className="admin-brand">
        <PandaLogo />
        Panda Land
        <span className="brand-dot" aria-hidden="true" />
      </div>
      {TABS.map((t) => (
        <button
          key={t.id}
          className={t.id === current ? 'side-link active' : 'side-link'}
          onClick={() => onChoose(t.id)}
          aria-current={t.id === current ? 'page' : undefined}
        >
          {t.icon}
          {t.label}
        </button>
      ))}
      <div className="side-bottom">
        <strong>{username}</strong>
        <button className="side-small" onClick={onChangePassword}>
          Change password
        </button>
        <button className="side-small" onClick={onLogout}>
          Log out
        </button>
      </div>
    </nav>
  )
}

// TabContent shows the open tab.
function TabContent({ tab, username }) {
  if (tab === 'settings') {
    return <SettingsTab />
  }
  if (tab === 'devices') {
    return <DevicesTab />
  }
  if (tab === 'users') {
    return <UsersTab myUsername={username} />
  }
  if (tab === 'cards') {
    return <CardsTab />
  }
  if (tab === 'reports') {
    return <ReportsTab />
  }
  return null
}

// The sidebar icons: small line drawings in the text color (currentColor).
function SlidersIcon() {
  return (
    <svg viewBox="0 0 24 24" className="side-icon" aria-hidden="true">
      <path d="M4 7h16M4 12h16M4 17h16" />
      <circle cx="9" cy="7" r="2" />
      <circle cx="15" cy="12" r="2" />
      <circle cx="8" cy="17" r="2" />
    </svg>
  )
}

function MonitorIcon() {
  return (
    <svg viewBox="0 0 24 24" className="side-icon" aria-hidden="true">
      <rect x="3" y="4" width="18" height="12" rx="1.5" />
      <path d="M12 16v4M8 20h8" />
    </svg>
  )
}

function PeopleIcon() {
  return (
    <svg viewBox="0 0 24 24" className="side-icon" aria-hidden="true">
      <circle cx="9" cy="8" r="3.5" />
      <path d="M2.5 20c0-4 3-6 6.5-6s6.5 2 6.5 6M16 4.5a3.5 3.5 0 0 1 0 7M18 14c2.5.5 4 2.5 4 6" />
    </svg>
  )
}

function CardIcon() {
  return (
    <svg viewBox="0 0 24 24" className="side-icon" aria-hidden="true">
      <rect x="3" y="5" width="18" height="14" rx="2" />
      <path d="M3 10h18M6 15h4" />
    </svg>
  )
}

function PageIcon() {
  return (
    <svg viewBox="0 0 24 24" className="side-icon" aria-hidden="true">
      <path d="M6 3h8l4 4v14H6z" />
      <path d="M14 3v4h4M9 12h6M9 16h6" />
    </svg>
  )
}
