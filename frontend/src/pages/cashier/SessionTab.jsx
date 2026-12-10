import { useState } from 'react'
import { newRequestId } from '../../api.js'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage, findCardByUid, onEnter } from './common.jsx'

// The messages for POST /api/extensions. not_enough_points is built apart: it shows the balance.
const EXTEND_ERRORS = {
  no_open_session: 'This card is not in the zone.',
  after_closing: 'Too late: the hall closes before.',
  hall_closed: 'The hall is closed.',
  card_blocked: 'This card is blocked.',
  unknown_card: 'Unknown card.',
}

// The messages for POST /api/zone/close-session.
const CLOSE_ERRORS = {
  no_open_session: 'This card has no open session.',
  unknown_card: 'Unknown card.',
  bad_request: 'Please type a card number.',
}

// SessionTab holds the two zone tools of the cashier.
export default function SessionTab() {
  return (
    <div className="session-tab">
      <ExtendBox />
      <CloseBox />
    </div>
  )
}

// ExtendBox adds one hour to the zone session of a scanned card.
function ExtendBox() {
  const [uid, setUid] = useState('')
  const [card, setCard] = useState(null)
  const [requestId, setRequestId] = useState(newRequestId)
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState(null)

  // findCard runs on Enter in the Card UID field (the reader presses it).
  async function findCard() {
    setMessage(null)
    setCard(null)
    const found = await findCardByUid(uid)
    setCard(found.card)
    setMessage(found.message)
  }

  // changeUid: a new UID means another card, so the summary is gone and the request_id is new.
  function changeUid(text) {
    setUid(text)
    setCard(null)
    setRequestId(newRequestId())
  }

  // addHour sends the extension and shows the new end time.
  async function addHour(event) {
    event.preventDefault()
    setBusy(true)
    setMessage(null)
    const { status, data } = await apiWithToken('POST', '/api/extensions', { card_uid: card.uid, request_id: requestId })
    setBusy(false)

    if (status === 200) {
      const text = `Card #${card.number}: now ends at ${data.ends_at}. ${data.price} points used. Balance: ${data.balance}.`
      setMessage({ ok: true, text })
      setCard({ ...card, balance: data.balance }) // show the new balance in the summary
      setRequestId(newRequestId())
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' }) // same request_id for the retry
    } else if (data.error === 'not_enough_points') {
      setMessage({ ok: false, text: `Not enough points (balance ${data.balance}). Top up first.` })
    } else {
      setMessage({ ok: false, text: errorMessage(data, EXTEND_ERRORS) })
    }
  }

  return (
    <form className="session-box" onSubmit={addHour}>
      <h2>Add one hour</h2>
      <label>
        Card UID
        <input value={uid} onChange={(e) => changeUid(e.target.value)} onKeyDown={onEnter(findCard)} autoFocus />
      </label>
      <CardLine card={card} />
      <button type="submit" disabled={busy || card === null}>
        {busy ? 'Adding…' : 'Add one hour'}
      </button>
      <MessageBox message={message} />
    </form>
  )
}

// CardLine is a one-line summary of the scanned card: number, parent, balance.
function CardLine({ card }) {
  if (card === null) {
    return <p className="hint">Scan the card (or type the UID and press Enter).</p>
  }
  return (
    <div className="card-summary">
      <span className="card-number">#{card.number}</span>
      <span>{card.parent_name}</span>
      <span className="card-balance">{card.balance} points</span>
    </div>
  )
}

// CloseBox closes the zone session of a card by its printed number,
// e.g. a child left without tapping, or a parent left the waiting list.
function CloseBox() {
  const [number, setNumber] = useState('')
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState(null)

  // closeSession asks for a confirmation, then closes the session.
  async function closeSession(event) {
    event.preventDefault()
    const cardNumber = Number(number)
    if (!window.confirm(`Close the session of card #${cardNumber}?`)) {
      return // the cashier clicked "Cancel"
    }
    setBusy(true)
    setMessage(null)
    const { status, data } = await apiWithToken('POST', '/api/zone/close-session', { number: cardNumber })
    setBusy(false)

    if (status === 200) {
      const wasWaiting = data.closed === 'waiting' ? ' (was waiting)' : ''
      setMessage({ ok: true, text: `Session of card #${cardNumber} closed.${wasWaiting}` })
      setNumber('')
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: errorMessage(data, CLOSE_ERRORS) })
    }
  }

  const numberOK = /^[1-9][0-9]*$/.test(number.trim())

  return (
    <form className="session-box" onSubmit={closeSession}>
      <h2>Close a session</h2>
      <label>
        Card number
        <input value={number} onChange={(e) => setNumber(e.target.value)} inputMode="numeric" />
      </label>
      <button type="submit" disabled={busy || !numberOK}>
        {busy ? 'Closing…' : 'Close session'}
      </button>
      <MessageBox message={message} />
    </form>
  )
}
