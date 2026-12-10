// Small pieces shared by the cashier tabs.

// MessageBox shows the result of the last action: green when it worked, red when not.
// message is null (nothing to show) or { ok: true/false, text: '...' }.
export function MessageBox({ message }) {
  if (message === null) {
    return null
  }
  return <div className={message.ok ? 'message success' : 'message error-box'}>{message.text}</div>
}

// errorMessage turns the error code of an answer into a sentence, using the tab's list of messages.
export function errorMessage(data, messages) {
  const code = data && data.error ? data.error : 'unknown'
  return messages[code] || `Something went wrong (${code}).`
}

// onEnter returns a key handler for an input: Enter runs fn instead of sending the form.
// Used for the Card UID field: the USB reader types the UID and then presses Enter.
export function onEnter(fn) {
  return (event) => {
    if (event.key === 'Enter') {
      event.preventDefault()
      fn()
    }
  }
}

// The hall's time zone: dates are shown in Casablanca time, whatever the PC says.
const HALL_TIME = { timeZone: 'Africa/Casablanca', day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' }

// formatDateTime shows a JavaScript date as "10/12/2026, 18:40" (Casablanca time).
export function formatDateTime(date) {
  return date.toLocaleString('en-GB', HALL_TIME)
}

// ledgerTime turns a ledger "created_at" ("2026-12-10 18:40:02", in UTC) into a JavaScript date.
export function ledgerTime(createdAt) {
  return new Date(createdAt.replace(' ', 'T') + 'Z')
}
