import { apiGet, apiPost, apiPut } from './api.js'

// The staff session is kept in the browser's localStorage, under this name,
// so it is still there after a page refresh.
const STORAGE_KEY = 'panda-session'

// saveSession keeps { token, username, role, expires_at } after a good login.
export function saveSession(session) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(session))
}

// loadSession returns the saved session, or null if there is none.
export function loadSession() {
  const text = localStorage.getItem(STORAGE_KEY)
  if (text === null) {
    return null
  }
  try {
    return JSON.parse(text)
  } catch {
    return null // the saved text is broken: act as if there is no session
  }
}

// clearSession forgets the session (logout, or the token is no longer valid).
export function clearSession() {
  localStorage.removeItem(STORAGE_KEY)
}

// whenLoggedOut is the function the page gave with onLoggedOut. It does nothing until then.
let whenLoggedOut = () => {}

// onLoggedOut tells auth.js what to do when the backend says the token is no longer valid.
// The page uses it to show the login form again.
export function onLoggedOut(fn) {
  whenLoggedOut = fn
}

// authHeader returns { Authorization: 'Bearer <token>' } with the saved token.
// Use it alone (with apiPost) only when a 401 must NOT log out, like a wrong old password.
export function authHeader() {
  const session = loadSession()
  return { Authorization: 'Bearer ' + (session ? session.token : '') }
}

// apiWithToken calls the backend like apiGet / apiPost, with "Authorization: Bearer <token>".
// method is 'GET', 'POST' or 'PUT'. On 401 it clears the session and calls the onLoggedOut function.
export async function apiWithToken(method, path, body) {
  const headers = authHeader()

  let answer
  if (method === 'GET') {
    answer = await apiGet(path, headers)
  } else if (method === 'PUT') {
    answer = await apiPut(path, body, headers)
  } else {
    answer = await apiPost(path, body, headers)
  }

  if (answer.status === 401) {
    clearSession()
    whenLoggedOut()
  }
  return answer
}
