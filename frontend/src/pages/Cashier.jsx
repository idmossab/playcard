import { useEffect, useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { apiWithToken, clearSession, loadSession, onLoggedOut } from '../auth.js'
import SearchTab from './cashier/SearchTab.jsx'
import SellTab from './cashier/SellTab.jsx'
import SessionTab from './cashier/SessionTab.jsx'
import TopUpTab from './cashier/TopUpTab.jsx'
import { ChangePasswordPage, LoginForm, Tabs, TopBar } from './staff.jsx'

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
    return (
      <LoginForm
        title="Panda Land - Cashier"
        mayUse={mayUseCashier}
        refusedText="This page is for the cashier only."
        onLogin={setSession}
      />
    )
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

// CashierLayout is the screen after login: top bar, tabs, and the open tab.
// At /cashier/password the main area shows the "Change password" page instead of a tab.
function CashierLayout({ session, onLogout }) {
  const [tab, setTab] = useState('sell')
  const navigate = useNavigate()
  const onPasswordPage = useLocation().pathname === '/cashier/password'
  const [topUpUid, setTopUpUid] = useState('') // the card the Search tab sends to the Top up tab

  // Check the token is still good when the layout opens and at each tab change.
  // A 401 here sends the page back to the login form (see apiWithToken).
  useEffect(() => {
    apiWithToken('GET', '/api/me')
  }, [tab])

  // chooseTab: a click on a tab. The Top up tab opened this way starts empty.
  // From the password page it goes back to /cashier.
  function chooseTab(id) {
    setTopUpUid('')
    setTab(id)
    if (onPasswordPage) {
      navigate('/cashier')
    }
  }

  // openTopUp: the "Top up" button of a card in the Search tab. Opens Top up with this card.
  function openTopUp(uid) {
    setTopUpUid(uid)
    setTab('topup')
  }

  return (
    <div className="cashier">
      <TopBar station="Cashier" username={session.username} passwordPath="/cashier/password" onLogout={onLogout} />
      <Tabs tabs={TABS} current={onPasswordPage ? null : tab} onChoose={chooseTab} />
      <main className="cashier-content">
        {onPasswordPage ? (
          <ChangePasswordPage homePath="/cashier" onLogout={onLogout} />
        ) : (
          <TabContent tab={tab} topUpUid={topUpUid} onTopUp={openTopUp} />
        )}
      </main>
    </div>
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
