import { useRef, useState } from 'react'
import { newRequestId } from '../../api.js'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage, onEnter } from './common.jsx'

// The message shown for each error code sent by POST /api/cards/lookup.
const ERROR_MESSAGES = {
  unknown_card: 'No card found.',
  bad_request: 'Please scan a card or type a phone number.',
}

// The messages for POST /api/cards/replace.
const REPLACE_ERRORS = {
  session_open: 'The child is in the zone. Close the session first.',
  card_already_exists: 'This new card is already sold.',
  number_already_used: 'This number is already used.',
  request_id_already_used: 'Already done.',
  unknown_card: 'Unknown card.',
  bad_request: 'Please check the form.',
}

// SearchTab finds cards by UID (scanned) or by the parent's phone.
// onTopUp(uid) opens the Top up tab for one card.
export default function SearchTab({ onTopUp }) {
  const [query, setQuery] = useState('')
  const [cards, setCards] = useState([])
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState(null)

  // search runs on Enter (the card reader presses it) or on the Search button.
  function search(event) {
    event.preventDefault()
    runSearch(query)
  }

  // runSearch asks the backend for the cards that match the text, and shows them.
  async function runSearch(text) {
    setBusy(true)
    setMessage(null)
    setCards([])
    const { status, data } = await apiWithToken('POST', '/api/cards/lookup', lookupBody(text))
    setBusy(false)

    if (status === 200) {
      setCards(data.cards)
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: errorMessage(data, ERROR_MESSAGES) })
    }
  }

  // showReplaced: a card was replaced. Show the new card, then the green message.
  async function showReplaced(newUid, text) {
    setQuery(newUid)
    await runSearch(newUid)
    setMessage({ ok: true, text })
  }

  return (
    <div className="search-tab">
      <form className="search-form" onSubmit={search}>
        <label>
          Card UID or phone
          <input value={query} onChange={(e) => setQuery(e.target.value)} autoFocus />
        </label>
        <button type="submit" disabled={busy || query.trim() === ''}>
          {busy ? 'Searching…' : 'Search'}
        </button>
      </form>

      <MessageBox message={message} />

      {cards.map((card) => (
        <CardBox key={card.uid} card={card} onTopUp={onTopUp} onReplaced={showReplaced} />
      ))}
    </div>
  )
}

// lookupBody: a text with ":" is a card UID (e.g. 04:A1:B2:C3), anything else is a phone.
function lookupBody(query) {
  const text = query.trim()
  if (text.includes(':')) {
    return { card_uid: text }
  }
  return { phone: text }
}

// CardBox shows everything about one card, with buttons to top it up or replace it.
function CardBox({ card, onTopUp, onReplaced }) {
  const [replacing, setReplacing] = useState(false) // true: the replace form is open under the card

  return (
    <div className="card-box">
      <div className="card-box-head">
        <span className="card-number">#{card.number}</span>
        <span className={card.status === 'blocked' ? 'card-status blocked' : 'card-status'}>{card.status}</span>
        <span className="card-balance">{card.balance} points</span>
      </div>

      <dl className="card-facts">
        <dt>Type</dt>
        <dd>{card.type === 2 ? '2 persons' : '1 person'}</dd>
        <dt>Parent</dt>
        <dd>{card.parent_name}</dd>
        <dt>Phone</dt>
        <dd>{card.parent_phone || '-'}</dd>
        <dt>Children</dt>
        <dd>{card.children.join(', ')}</dd>
        <dt>First top-up done</dt>
        <dd>{card.first_topup_done ? 'yes' : 'no'}</dd>
        <dt>UID</dt>
        <dd>{card.uid}</dd>
      </dl>

      <TransactionTable rows={card.last_transactions} />

      <div className="card-buttons">
        <button onClick={() => onTopUp(card.uid)}>Top up</button>
        <button className="secondary" onClick={() => setReplacing(!replacing)}>
          {replacing ? 'Cancel replace' : 'Replace lost card'}
        </button>
      </div>

      {replacing && <ReplaceForm oldCard={card} onReplaced={onReplaced} />}
    </div>
  )
}

// ReplaceForm gives a lost card's points, parent and children to a new card. The old card is blocked.
function ReplaceForm({ oldCard, onReplaced }) {
  const [newUid, setNewUid] = useState('')
  const [newNumber, setNewNumber] = useState('')
  const [requestId, setRequestId] = useState(newRequestId)
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState(null)
  const numberInput = useRef(null)

  // change sets one field. A changed form is a new replacement, so it gets a new request_id.
  function change(setField, value) {
    setField(value)
    setRequestId(newRequestId())
  }

  // replace asks for a confirmation, then sends the replacement.
  async function replace(event) {
    event.preventDefault()
    if (!window.confirm(`Block card #${oldCard.number} and move its points to the new card?`)) {
      return // the cashier clicked "Cancel"
    }
    setBusy(true)
    setMessage(null)
    const body = { old_number: oldCard.number, new_card_uid: newUid.trim(), new_number: Number(newNumber), request_id: requestId }
    const { status, data } = await apiWithToken('POST', '/api/cards/replace', body)
    setBusy(false)

    if (status === 200) {
      const text = `Card #${data.old_number} blocked. New card #${data.new_number}, balance ${data.balance} points. Collect ${data.card_price} MAD.`
      onReplaced(newUid.trim(), text)
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' }) // same request_id for the retry
    } else {
      setMessage({ ok: false, text: errorMessage(data, REPLACE_ERRORS) })
    }
  }

  const complete = newUid.trim() !== '' && /^[1-9][0-9]*$/.test(newNumber.trim())

  return (
    <form className="replace-form" onSubmit={replace}>
      <h3>Replace card #{oldCard.number}</h3>
      <label>
        New card UID
        <input value={newUid} onChange={(e) => change(setNewUid, e.target.value)} onKeyDown={onEnter(() => numberInput.current.focus())} autoFocus />
      </label>
      <label>
        New number
        <input ref={numberInput} value={newNumber} onChange={(e) => change(setNewNumber, e.target.value)} inputMode="numeric" />
      </label>
      <button type="submit" disabled={busy || !complete}>
        {busy ? 'Replacing…' : 'Replace'}
      </button>
      <MessageBox message={message} />
    </form>
  )
}

// TransactionTable lists the card's last ledger rows, newest first.
function TransactionTable({ rows }) {
  if (rows.length === 0) {
    return <p>No transactions yet.</p>
  }
  return (
    <table className="tx-table">
      <thead>
        <tr>
          <th>Date</th>
          <th>Type</th>
          <th>Points</th>
          <th>MAD</th>
          <th>Who</th>
        </tr>
      </thead>
      <tbody>
        {rows.map((row, index) => (
          <tr key={index}>
            <td>{row.time}</td>
            <td>{row.type}</td>
            <td>{row.points}</td>
            <td>{row.money_mad}</td>
            <td>{row.staff_name || row.device_name}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
