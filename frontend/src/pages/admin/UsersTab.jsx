import { Fragment, useEffect, useState } from 'react'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage } from '../cashier/common.jsx'
import { SHORT_PASSWORD, passwordTooShort } from '../staff.jsx'

// The message for each error code of POST /api/users and POST /api/users/password.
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
      <table className="tx-table users-table">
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
      <tr>
        <td>{user.username}</td>
        <td>{user.role}</td>
        <td>
          {isMe ? (
            <span className="hint">(you)</span>
          ) : (
            <button className="secondary" onClick={onOpenReset}>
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
    <form className="add-device" onSubmit={add}>
      <h3>Add user</h3>
      <label>
        Username
        <input value={username} onChange={(e) => setUsername(e.target.value)} />
      </label>
      <label>
        Password
        <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} />
      </label>
      <label>
        Role
        <select value={role} onChange={(e) => setRole(e.target.value)}>
          <option value="cashier">cashier</option>
          <option value="admin">admin</option>
        </select>
      </label>
      <button type="submit" disabled={busy}>
        Add
      </button>
    </form>
  )
}
