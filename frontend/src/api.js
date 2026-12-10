// Small helpers to call the Go backend. Each one returns { status, data }:
// status is the HTTP code (200, 400, 401...), or 0 when the backend did not answer;
// data is the JSON answer (null when status is 0).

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

// apiPut sends body as JSON with PUT, e.g. apiPut('/api/settings', { zone_1p_1h: '35' }).
export async function apiPut(path, body, headers = {}) {
  return callBackend(path, {
    method: 'PUT',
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

  try {
    const data = await response.json()
    return { status: response.status, data }
  } catch {
    // Our backend always answers JSON. A text answer comes from something in between,
    // e.g. the Vite dev proxy ("502 Bad Gateway") when the Go server is off.
    return { status: 0, data: null }
  }
}

// newRequestId makes a random id (32 hex characters) for one sale or top-up.
// The backend refuses a request_id it has already seen, so a retry is never counted twice.
// (Not crypto.randomUUID: it only exists on https or localhost, and the hall PC uses http://<server-ip>.)
export function newRequestId() {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}
