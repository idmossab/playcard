import { useEffect, useState } from 'react'
import { apiWithToken, loadSession, onLoggedOut } from '../auth.js'
import CardsTab from './admin/CardsTab.jsx'
import DevicesTab from './admin/DevicesTab.jsx'
import ReportsTab from './admin/ReportsTab.jsx'
import SettingsTab from './admin/SettingsTab.jsx'
import UsersTab from './admin/UsersTab.jsx'
import { LoginForm, Tabs, TopBar } from './staff.jsx'

// The 5 tabs of the admin screen.
const TABS = [
  { id: 'settings', label: 'Settings' },
  { id: 'devices', label: 'Devices' },
  { id: 'users', label: 'Users' },
  { id: 'cards', label: 'Cards' },
  { id: 'reports', label: 'Reports' },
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

// AdminLayout is the screen after login: top bar, tabs, and the open tab.
// It uses the cashier page's look (same CSS classes).
function AdminLayout({ session, onLogout }) {
  const [tab, setTab] = useState('settings')

  // Check the token is still good when the layout opens and at each tab change.
  useEffect(() => {
    apiWithToken('GET', '/api/me')
  }, [tab])

  return (
    <div className="cashier">
      <TopBar title="Panda Land - Admin" username={session.username} onLogout={onLogout} />
      <Tabs tabs={TABS} current={tab} onChoose={setTab} />
      <main className="cashier-content">
        <TabContent tab={tab} username={session.username} />
      </main>
    </div>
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
