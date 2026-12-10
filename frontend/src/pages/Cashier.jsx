import { useEffect, useState } from 'react'
import { apiPost } from '../api.js'
import { apiWithToken, clearSession, loadSession, onLoggedOut, saveSession } from '../auth.js'
import SearchTab from './cashier/SearchTab.jsx'
import SellTab from './cashier/SellTab.jsx'
import SessionTab from './cashier/SessionTab.jsx'
import TopUpTab from './cashier/TopUpTab.jsx'

// The 4 tabs of the cashier screen. The forms come in later steps.
const TABS = [
  { id: 'sell', label: 'Sell' },
  { id: 'topup', label: 'Top up' },
  { id: 'lookup', label: 'Search' },
  { id: 'session', label: 'Session' },
]

// Cashier is the /cashier page: the login form when nobody is logged in, else the layout.
export default function Cashier() {
  const [session, setSession] = useState(savedCashierSession)

  // When any call answers 401 (token unknown, e.g. after a server restart): back to login.
  useEffect(() => {
    onLoggedOut(() => setSession(null))
    return () => onLoggedOut(() => {}) // the page closes: forget our function
  }, [])

  if (session === null) {
    return <LoginForm onLogin={setSession} />
  }
  return <CashierLayout session={session} onLogout={() => setSession(null)} />
}

// mayUseCashier says if this role can use the cashier screen.
function mayUseCashier(role) {
  return role === 'cashier' || role === 'admin'
}

// savedCashierSession returns the saved session if its role may use this page, else null.
function savedCashierSession() {
  const session = loadSession()
  if (session !== null && mayUseCashier(session.role)) {
    return session
  }
  clearSession()
  return null
}

// LoginForm asks for the username and password, and calls onLogin with the new session.
function LoginForm({ onLogin }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(false)

  // login runs when the form is sent (button or Enter key).
  async function login(event) {
    event.preventDefault() // stay on this page: do not let the browser send the form itself
    setBusy(true)
    setError('')
    const { status, data } = await apiPost('/api/login', { username, password })
    setBusy(false)

    if (status === 200 && mayUseCashier(data.role)) {
      const session = { token: data.token, username: data.username, role: data.role, expires_at: data.expires_at }
      saveSession(session)
      onLogin(session)
    } else if (status === 0) {
      setError('Cannot reach the server')
    } else {
      setError('Wrong username or password')
    }
  }

  return (
    <div className="login-page">
      <form className="login-box" onSubmit={login}>
        <h1>Panda Land - Cashier</h1>
        <label>
          Username
          <input value={username} onChange={(e) => setUsername(e.target.value)} autoFocus />
        </label>
        <label>
          Password
          <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
        </label>
        {error !== '' && <p className="error">{error}</p>}
        <button type="submit" disabled={busy || username === '' || password === ''}>
          Log in
        </button>
      </form>
    </div>
  )
}

// CashierLayout is the screen after login: top bar, tabs, and the open tab.
function CashierLayout({ session, onLogout }) {
  const [tab, setTab] = useState('sell')
  const [topUpUid, setTopUpUid] = useState('') // the card the Search tab sends to the Top up tab

  // Check the token is still good when the layout opens and at each tab change.
  // A 401 here sends the page back to the login form (see apiWithToken).
  useEffect(() => {
    apiWithToken('GET', '/api/me')
  }, [tab])

  // chooseTab: a click on a tab. The Top up tab opened this way starts empty.
  function chooseTab(id) {
    setTopUpUid('')
    setTab(id)
  }

  // openTopUp: the "Top up" button of a card in the Search tab. Opens Top up with this card.
  function openTopUp(uid) {
    setTopUpUid(uid)
    setTab('topup')
  }

  return (
    <div className="cashier">
      <TopBar username={session.username} onLogout={onLogout} />
      <Tabs current={tab} onChoose={chooseTab} />
      <main className="cashier-content">
        <TabContent tab={tab} topUpUid={topUpUid} onTopUp={openTopUp} />
      </main>
    </div>
  )
}

// TopBar shows the title, who is logged in, and the logout button.
function TopBar({ username, onLogout }) {
  // logout ends the session on the server, then here, even if the server call fails.
  async function logout() {
    await apiWithToken('POST', '/api/logout')
    clearSession()
    onLogout()
  }

  return (
    <header className="cashier-top">
      <span className="cashier-title">Panda Land - Cashier</span>
      <span className="cashier-user">{username}</span>
      <button onClick={logout}>Log out</button>
    </header>
  )
}

// Tabs shows one button per tab; the open one is highlighted.
function Tabs({ current, onChoose }) {
  return (
    <nav className="tabs">
      {TABS.map((t) => (
        <button key={t.id} className={t.id === current ? 'tab active' : 'tab'} onClick={() => onChoose(t.id)}>
          {t.label}
        </button>
      ))}
    </nav>
  )
}

// TabContent shows the open tab. Tabs without a form yet show only their title.
function TabContent({ tab, topUpUid, onTopUp }) {
  if (tab === 'sell') {
    return <SellTab />
  }
  if (tab === 'topup') {
    return <TopUpTab initialUid={topUpUid} />
  }
  if (tab === 'lookup') {
    return <SearchTab onTopUp={onTopUp} />
  }
  if (tab === 'session') {
    return <SessionTab />
  }
  const current = TABS.find((t) => t.id === tab)
  return <h2>{current.label}</h2>
}
