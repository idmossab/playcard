import { useState } from 'react'
import { newRequestId } from '../../api.js'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage, lookupBody } from '../cashier/common.jsx'

// The message for each error code of POST /api/cards/lookup.
const LOOKUP_ERRORS = {
  unknown_card: 'No card found.',
  bad_request: 'Please scan a card or type a phone number.',
}

// The message for each error code of block / unblock.
const STATUS_ERRORS = {
  unknown_card: 'Unknown card.',
  bad_request: 'Unknown card.',
}

// The message for each error code of POST /api/corrections. negative_balance is built apart (it has the balance).
const CORRECTION_ERRORS = {
  request_id_already_used: 'Already done.',
  bad_request: 'Write points or money (not both 0).',
  unknown_card: 'Unknown card.',
}

// serverDown is the message for status 0 (no answer).
const SERVER_DOWN = { ok: false, text: 'Server not reachable. Try again.' }

// CardsTab finds cards (by UID or phone), blocks / unblocks them, and adds corrections.
export default function CardsTab() {
  const [query, setQuery] = useState('')
  const [cards, setCards] = useState([])
  const [message, setMessage] = useState(null)
  const [busy, setBusy] = useState(false)

  // search runs on Enter or on the Search button.
  function search(event) {
    event.preventDefault() // stay on this page
    runSearch()
  }

  // runSearch asks the backend for the cards that match the text in the input.
  async function runSearch() {
    setBusy(true)
    setMessage(null)
    const { status, data } = await apiWithToken('POST', '/api/cards/lookup', lookupBody(query))
    setBusy(false)
    if (status === 200) {
      setCards(data.cards)
    } else {
      setCards([])
      setMessage(status === 0 ? SERVER_DOWN : { ok: false, text: errorMessage(data, LOOKUP_ERRORS) })
    }
  }

  // done: an action worked. Search again (to show the new status / balance), then the green message.
  async function done(text) {
    await runSearch()
    setMessage({ ok: true, text })
  }

  return (
    <div className="cards-tab">
      <form className="admin-card find-card" onSubmit={search}>
        <h2>Find a card</h2>
        <label htmlFor="card-query">Card UID or phone number</label>
        <div className="find-line">
          <input id="card-query" value={query} onChange={(e) => setQuery(e.target.value)} autoFocus />
          <button type="submit" disabled={busy || query.trim() === ''}>
            {busy ? 'Searching…' : 'Search'}
          </button>
        </div>
      </form>

      <hr />
      <MessageBox message={message} />

      {cards.length === 0 && message === null && <EmptyCards />}
      {cards.map((card) => (
        <AdminCardBox key={card.uid} card={card} onDone={done} onError={setMessage} />
      ))}
    </div>
  )
}

// EmptyCards is shown before the first search: a card picture and a short sentence.
function EmptyCards() {
  return (
    <div className="empty-state">
      <svg viewBox="0 0 56 36" width="110" height="70" fill="none" stroke="currentColor" strokeWidth="1.5" aria-hidden="true">
        <rect x="1" y="1" width="54" height="34" rx="5" />
        <rect x="8" y="13" width="10" height="8" rx="1.5" />
        <path d="M38 12c2 3 2 9 0 12M42 9c3 5 3 13 0 18M46 6c4 7 4 17 0 24" strokeLinecap="round" />
      </svg>
      <p>Card details will appear here after a search.</p>
    </div>
  )
}

// AdminCardBox shows one card, its Block / Unblock button and the correction form.
function AdminCardBox({ card, onDone, onError }) {
  const blocked = card.status === 'blocked'

  // changeStatus blocks or unblocks the card, after a confirmation.
  async function changeStatus() {
    const action = blocked ? 'unblock' : 'block'
    if (!window.confirm(`${blocked ? 'Unblock' : 'Block'} card #${card.number}?`)) {
      return
    }
    const { status, data } = await apiWithToken('POST', `/api/cards/${action}`, { number: card.number })
    if (status === 200) {
      onDone(`Card #${card.number} is now ${data.status === 'blocked' ? 'blocked' : 'active'}.`)
    } else {
      onError(status === 0 ? SERVER_DOWN : { ok: false, text: errorMessage(data, STATUS_ERRORS) })
    }
  }

  return (
    <div className="admin-card card-box">
      <div className="card-box-head">
        <span className="card-number">#{card.number}</span>
        <span className={blocked ? 'card-status blocked' : 'card-status'}>{card.status}</span>
        <span className="card-balance">{card.balance} points</span>
      </div>
      <dl className="card-facts">
        <dt>Parent</dt>
        <dd>{card.parent_name}</dd>
        <dt>Children</dt>
        <dd>{card.children.join(', ')}</dd>
      </dl>
      <div className="card-buttons">
        <button className={blocked ? '' : 'danger'} onClick={changeStatus}>
          {blocked ? 'Unblock card' : 'Block card'}
        </button>
      </div>
      <CorrectionForm card={card} onDone={onDone} onError={onError} />
    </div>
  )
}

// wholeNumber turns a text into a whole number ('' is 0), or null if it is not one.
function wholeNumber(text) {
  const number = Number(text.trim())
  return Number.isInteger(number) ? number : null
}

// CorrectionForm adds or removes points (and money) on one card, after a confirmation.
// request_id: a new one when the form changes or after a success; the same one after "no answer",
// so sending again can not save the correction twice.
function CorrectionForm({ card, onDone, onError }) {
  const [points, setPoints] = useState('')
  const [money, setMoney] = useState('')
  const [note, setNote] = useState('')
  const [requestId, setRequestId] = useState(newRequestId)
  const [busy, setBusy] = useState(false)

  // change updates one field and makes a new request_id: it is a new correction now.
  function change(setter, value) {
    setter(value)
    setRequestId(newRequestId())
  }

  // save checks the numbers, asks for a confirmation, then sends the correction.
  async function save(event) {
    event.preventDefault() // stay on this page
    const p = wholeNumber(points)
    const m = wholeNumber(money)
    if (p === null || m === null) {
      onError({ ok: false, text: 'Points and money must be whole numbers, like 20 or -90.' })
      return
    }
    if (!window.confirm(`Card #${card.number}: ${p} points, ${m} MAD. Continue?`)) {
      return
    }

    setBusy(true)
    const body = { number: card.number, points: p, money_mad: m, request_id: requestId }
    const { status, data } = await apiWithToken('POST', '/api/corrections', body)
    setBusy(false)

    if (status === 200) {
      setPoints('')
      setMoney('')
      setNote('')
      setRequestId(newRequestId())
      onDone(`Correction saved. New balance: ${data.balance}.`)
    } else if (status === 0) {
      onError(SERVER_DOWN) // keep the request_id: "Save" again is safe
    } else if (data.error === 'negative_balance') {
      onError({ ok: false, text: `The balance would go below 0 (balance ${data.balance}).` })
    } else {
      onError({ ok: false, text: errorMessage(data, CORRECTION_ERRORS) })
    }
  }

  return (
    <form className="correction-form" onSubmit={save}>
      <h3>Correction</h3>
      <label>
        Points (+ or -)
        <input value={points} onChange={(e) => change(setPoints, e.target.value)} placeholder="-90" />
      </label>
      <label>
        Money MAD (optional, + or -)
        <input value={money} onChange={(e) => change(setMoney, e.target.value)} placeholder="0" />
      </label>
      <label className="correction-note">
        Note (a reminder for you: the reason is not saved)
        <input value={note} onChange={(e) => setNote(e.target.value)} />
      </label>
      <button type="submit" disabled={busy || (points.trim() === '' && money.trim() === '')}>
        Save correction
      </button>
    </form>
  )
}
