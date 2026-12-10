// Small helpers to call the Go backend. Each one returns { status, data }:
// status is the HTTP code (200, 400, 401...), or 0 when the server could not be reached;
// data is the JSON answer, or null.

// apiGet calls the backend with GET, e.g. apiGet('/api/tv', { 'X-Device-Key': key }).
export async function apiGet(path, headers = {}) {
  return callBackend(path, { headers })
}

// apiPost sends body as JSON with POST, e.g. apiPost('/api/login', { username, password }).
export async function apiPost(path, body, headers = {}) {
  return callBackend(path, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', ...headers },
    body: JSON.stringify(body),
  })
}

// callBackend does the real fetch and reads the JSON answer.
async function callBackend(path, options) {
  let response
  try {
    response = await fetch(path, options)
  } catch {
    return { status: 0, data: null } // no network, or the server is off
  }

  let data = null
  try {
    data = await response.json()
  } catch {
    data = null // the answer was not JSON
  }
  return { status: response.status, data }
}
