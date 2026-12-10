// Small pieces shared by the cashier tabs.

import { apiWithToken } from '../../auth.js'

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

// lookupBody: a text with ":" is a card UID (e.g. 04:A1:B2:C3), anything else is a phone.
export function lookupBody(query) {
  const text = query.trim()
  if (text.includes(':')) {
    return { card_uid: text }
  }
  return { phone: text }
}

// findCardByUid looks one card up (POST /api/cards/lookup).
// It returns { card, message }: the card found (or null), and a red message to show (or null).
export async function findCardByUid(uid) {
  const { status, data } = await apiWithToken('POST', '/api/cards/lookup', { card_uid: uid.trim() })
  if (status === 200) {
    return { card: data.cards[0], message: null }
  }
  if (status === 0) {
    return { card: null, message: { ok: false, text: 'Server not reachable. Try again.' } }
  }
  const messages = { unknown_card: 'Unknown card.', bad_request: 'Please scan a card.' }
  return { card: null, message: { ok: false, text: errorMessage(data, messages) } }
}
