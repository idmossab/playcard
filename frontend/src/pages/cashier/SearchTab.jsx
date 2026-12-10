import { useState } from 'react'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage, formatDateTime, ledgerTime } from './common.jsx'

// The message shown for each error code sent by POST /api/cards/lookup.
const ERROR_MESSAGES = {
  unknown_card: 'No card found.',
  bad_request: 'Please scan a card or type a phone number.',
}

// SearchTab finds cards by UID (scanned) or by the parent's phone.
// onTopUp(uid) opens the Top up tab for one card.
export default function SearchTab({ onTopUp }) {
  const [query, setQuery] = useState('')
  const [cards, setCards] = useState([])
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState(null)

  // search runs on Enter (the card reader presses it) or on the Search button.
  async function search(event) {
    event.preventDefault()
    setBusy(true)
    setMessage(null)
    setCards([])
    const { status, data } = await apiWithToken('POST', '/api/cards/lookup', lookupBody(query))
    setBusy(false)

    if (status === 200) {
      setCards(data.cards)
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: errorMessage(data, ERROR_MESSAGES) })
    }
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
        <CardBox key={card.uid} card={card} onTopUp={onTopUp} />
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

// CardBox shows everything about one card, and a button to top it up.
function CardBox({ card, onTopUp }) {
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

      <button onClick={() => onTopUp(card.uid)}>Top up</button>
    </div>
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
            <td>{formatDateTime(ledgerTime(row.created_at))}</td>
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
