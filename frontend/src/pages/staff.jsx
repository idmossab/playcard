// Pieces shared by the staff pages (Cashier and Admin): login form, top bar, tabs.

import { useState } from 'react'
import { useLocation, useNavigate } from 'react-router'
import { apiPost } from '../api.js'
import { apiWithToken, authHeader, clearSession, saveSession } from '../auth.js'
import { MessageBox } from './cashier/common.jsx'

// passwordTooShort: the backend wants at least 8 characters. [...text] counts characters, not bytes.
export function passwordTooShort(password) {
  return [...password].length < 8
}

// The text shown when a password is too short.
export const SHORT_PASSWORD = 'The password needs at least 8 characters.'

// LoginForm asks for the username and password, and calls onLogin with the new session.
// mayUse(role) says if this role may use the page; if not, refusedText is shown and nothing is saved.
export function LoginForm({ title, mayUse, refusedText, onLogin }) {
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

    if (status === 200 && mayUse(data.role)) {
      const session = { token: data.token, username: data.username, role: data.role, expires_at: data.expires_at }
      saveSession(session)
      onLogin(session)
    } else if (status === 200) {
      setError(refusedText)
    } else if (status === 0) {
      setError('Cannot reach the server')
    } else {
      setError('Wrong username or password')
    }
  }

  return (
    <div className="login-page">
      <form className="login-box" onSubmit={login}>
        <h1>{title}</h1>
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

// logOut ends the session on the server, then here (even if the server call fails),
// then calls onLogout so the page shows the login form.
export async function logOut(onLogout) {
  await apiWithToken('POST', '/api/logout')
  clearSession()
  onLogout()
}

// TopBar shows the logo, "Panda Land - <station>", who is logged in, and the buttons.
// "Change password" opens the password page of this station (passwordPath).
export function TopBar({ station, username, passwordPath, onLogout }) {
  const navigate = useNavigate()

  return (
    <header className="cashier-top">
      <span className="cashier-title">
        <PandaLogo />
        <span className="brand-name">Panda Land</span> - {station}
      </span>
      <span className="cashier-user">{username}</span>
      <button className="outline" onClick={() => navigate(passwordPath)}>
        Change password
      </button>
      <button className="outline" onClick={() => logOut(onLogout)}>
        Log out
      </button>
    </header>
  )
}

// PandaLogo is a simple panda face drawn with circles.
export function PandaLogo() {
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

// ChangePasswordPage lets any staff change their own password (/admin/password, /cashier/password).
// homePath: where Cancel goes when there is no previous page (a direct link).
// After a change the backend removes all my tokens, so the page must log in again.
export function ChangePasswordPage({ homePath, onLogout }) {
  const navigate = useNavigate()
  const location = useLocation()
  const [oldPassword, setOldPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [repeat, setRepeat] = useState('')
  const [message, setMessage] = useState(null)
  const [busy, setBusy] = useState(false)
  const [done, setDone] = useState(false) // true after the change: only "Log in again" is left

  // cancel goes back to the previous page. key "default" means this page was opened first.
  function cancel() {
    if (location.key === 'default') {
      navigate(homePath)
    } else {
      navigate(-1)
    }
  }

  // logInAgain leaves this page first, so after the login the normal screen opens.
  function logInAgain() {
    navigate(homePath)
    onLogout()
  }

  // save checks the two new passwords here, then sends the change.
  async function save(event) {
    event.preventDefault() // stay on this page
    if (newPassword !== repeat) {
      setMessage({ ok: false, text: 'The two new passwords are not the same.' })
      return
    }
    if (passwordTooShort(newPassword)) {
      setMessage({ ok: false, text: SHORT_PASSWORD })
      return
    }

    // apiPost, not apiWithToken: a wrong old password also answers 401,
    // and that one must not log me out.
    setBusy(true)
    const body = { old_password: oldPassword, new_password: newPassword }
    const { status, data } = await apiPost('/api/me/password', body, authHeader())
    setBusy(false)

    if (status === 200) {
      clearSession() // my token no longer works
      setDone(true)
      setMessage({ ok: true, text: 'Password changed. Please log in again.' })
    } else if (status === 401 && data.error === 'bad_credentials') {
      setMessage({ ok: false, text: 'The old password is wrong.' })
    } else if (status === 401) {
      clearSession() // any other 401: my token is no longer valid
      onLogout()
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: SHORT_PASSWORD }) // 400 bad_request: the password rule
    }
  }

  return (
    <>
      <div className="breadcrumb">Account / Change password</div>
      <h1 className="page-title">Change password</h1>
      {done ? (
        <div className="admin-card password-card">
          <MessageBox message={message} />
          <button onClick={logInAgain}>Log in again</button>
        </div>
      ) : (
        <form className="admin-card password-card" onSubmit={save}>
          <label>
            Old password
            <input type="password" value={oldPassword} onChange={(e) => setOldPassword(e.target.value)} autoFocus />
          </label>
          <label>
            New password
            <input type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} />
          </label>
          <label>
            Repeat new password
            <input type="password" value={repeat} onChange={(e) => setRepeat(e.target.value)} />
          </label>
          <p className="password-help">At least 8 characters.</p>
          <MessageBox message={message} />
          <div className="password-buttons">
            <button type="submit" disabled={busy || oldPassword === '' || newPassword === ''}>
              Save
            </button>
            <button type="button" className="outline" onClick={cancel} disabled={busy}>
              Cancel
            </button>
          </div>
        </form>
      )}
    </>
  )
}

// Tabs shows one button per tab; the open one is highlighted.
export function Tabs({ tabs, current, onChoose }) {
  return (
    <nav className="tabs">
      {tabs.map((t) => (
        <button key={t.id} className={t.id === current ? 'tab active' : 'tab'} onClick={() => onChoose(t.id)}>
          {t.label}
        </button>
      ))}
    </nav>
  )
}
