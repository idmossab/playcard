import { Fragment, useEffect, useState } from 'react'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage } from '../cashier/common.jsx'
import { SHORT_PASSWORD, passwordTooShort } from '../staff.jsx'

// The message for each error code of POST /api/users and POST /api/users/password.
// The name shown for each role.
const ROLE_NAMES = { admin: 'Admin', cashier: 'Cashier' }

const USER_ERRORS = {
  username_taken: 'This username is already used.',
  bad_role: 'Please choose a role.',
  bad_request: SHORT_PASSWORD,
  unknown_user: 'This user does not exist.',
}

// userError turns a failed answer into a red message.
function userError(status, data) {
  if (status === 0) {
    return { ok: false, text: 'Server not reachable. Try again.' }
  }
  return { ok: false, text: errorMessage(data, USER_ERRORS) }
}

// UsersTab lists the staff users, adds one, and resets a password.
// myUsername is the admin who is logged in: their own row has no "Reset password".
export default function UsersTab({ myUsername }) {
  const [users, setUsers] = useState([])
  const [message, setMessage] = useState(null)
  const [resetFor, setResetFor] = useState('') // the username whose reset form is open, '' = none

  // Load the list once, when the tab opens.
  useEffect(() => {
    loadUsers()
  }, [])

  // loadUsers reads the list from the server.
  async function loadUsers() {
    const { status, data } = await apiWithToken('GET', '/api/users')
    if (status === 200) {
      setUsers(data.users)
    } else {
      setMessage(userError(status, data))
    }
  }

  // userAdded runs after the Add user form worked.
  function userAdded(username) {
    setMessage({ ok: true, text: `User ${username} added.` })
    loadUsers()
  }

  // passwordReset runs after a reset worked: close the form.
  function passwordReset(username) {
    setResetFor('')
    setMessage({ ok: true, text: `Password changed. ${username} must log in again.` })
  }

  return (
    <div className="users-tab">
      <MessageBox message={message} />
      <h2>Directory</h2>
      <table className="admin-table">
        <thead>
          <tr>
            <th>Username</th>
            <th>Role</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {users.map((u) => (
            <UserRow
              key={u.id}
              user={u}
              isMe={u.username === myUsername}
              resetOpen={u.username === resetFor}
              onOpenReset={() => setResetFor(u.username === resetFor ? '' : u.username)}
              onReset={passwordReset}
              onError={setMessage}
            />
          ))}
        </tbody>
      </table>
      <AddUserForm onAdded={userAdded} onError={setMessage} />
    </div>
  )
}

// UserRow is one user. When resetOpen is true, a second row under it holds the reset form.
// Fragment: two <tr> side by side, without a wrapper (a <div> is not allowed in a table).
function UserRow({ user, isMe, resetOpen, onOpenReset, onReset, onError }) {
  return (
    <Fragment>
      <tr className={isMe ? 'my-row' : ''}>
        <td>
          <span className="user-name">
            <span className="user-avatar">{user.username.charAt(0).toUpperCase()}</span>
            {user.username}
            {isMe && <span className="you-badge">You</span>}
          </span>
        </td>
        <td>{ROLE_NAMES[user.role] || user.role}</td>
        <td className="row-action">
          {!isMe && (
            <button className="outline small" onClick={onOpenReset}>
              Reset password
            </button>
          )}
        </td>
      </tr>
      {resetOpen && (
        <tr>
          <td colSpan="3">
            <ResetPasswordForm username={user.username} onReset={onReset} onError={onError} />
          </td>
        </tr>
      )}
    </Fragment>
  )
}

// ResetPasswordForm sets a new password for another user. Their tokens stop working.
function ResetPasswordForm({ username, onReset, onError }) {
  const [password, setPassword] = useState('')
  const [busy, setBusy] = useState(false)

  // save checks the length here, then sends the new password.
  async function save(event) {
    event.preventDefault() // stay on this page
    if (passwordTooShort(password)) {
      onError({ ok: false, text: SHORT_PASSWORD })
      return
    }
    setBusy(true)
    const { status, data } = await apiWithToken('POST', '/api/users/password', { username, new_password: password })
    setBusy(false)
    if (status === 200) {
      onReset(username)
    } else {
      onError(userError(status, data))
    }
  }

  return (
    <form className="inline-form" onSubmit={save}>
      <label>
        New password for {username}
        <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoFocus />
      </label>
      <button type="submit" disabled={busy || password === ''}>
        Save
      </button>
    </form>
  )
}

// AddUserForm adds a cashier or an admin.
function AddUserForm({ onAdded, onError }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [role, setRole] = useState('cashier')
  const [showPassword, setShowPassword] = useState(false) // the eye button shows the password
  const [busy, setBusy] = useState(false)

  // add checks the form here, then sends it.
  async function add(event) {
    event.preventDefault() // stay on this page
    if (username.trim() === '') {
      onError({ ok: false, text: 'Please enter a username.' })
      return
    }
    if (passwordTooShort(password)) {
      onError({ ok: false, text: SHORT_PASSWORD })
      return
    }
    setBusy(true)
    const { status, data } = await apiWithToken('POST', '/api/users', { username, password, role })
    setBusy(false)
    if (status === 200) {
      onAdded(data.username)
      setUsername('')
      setPassword('')
    } else {
      onError(userError(status, data))
    }
  }

  return (
    <form className="admin-card admin-form" onSubmit={add}>
      <h2>Add user</h2>
      <label>
        Username
        <input value={username} onChange={(e) => setUsername(e.target.value)} />
      </label>
      <label>
        Password
        <span className="password-field">
          <input type={showPassword ? 'text' : 'password'} value={password} onChange={(e) => setPassword(e.target.value)} />
          <button
            type="button"
            className="eye-button"
            onClick={() => setShowPassword(!showPassword)}
            aria-label={showPassword ? 'Hide password' : 'Show password'}
          >
            <EyeIcon />
          </button>
        </span>
      </label>
      <label>
        Role
        <select value={role} onChange={(e) => setRole(e.target.value)}>
          <option value="cashier">Cashier</option>
          <option value="admin">Admin</option>
        </select>
      </label>
      <div>
        <button type="submit" disabled={busy}>
          Add user
        </button>
      </div>
    </form>
  )
}

// EyeIcon is the small eye drawn in the password field.
function EyeIcon() {
  return (
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
      <path d="M2 12s3.5-6 10-6 10 6 10 6-3.5 6-10 6-10-6-10-6z" />
      <circle cx="12" cy="12" r="3" />
    </svg>
  )
}
