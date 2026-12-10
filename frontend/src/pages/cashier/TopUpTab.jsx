import { useEffect, useRef, useState } from 'react'
import { newRequestId } from '../../api.js'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage, formatDateTime, onEnter } from './common.jsx'

// The quick amount buttons, in MAD.
const QUICK_AMOUNTS = [10, 20, 50, 100, 200]

// The smallest top-up the backend accepts (setting "min_topup").
const MIN_TOPUP = 10

// The message shown for each error code sent by POST /api/topups and /api/cards/lookup.
const ERROR_MESSAGES = {
  amount_too_small: 'Minimum top-up is 10 MAD.',
  card_blocked: 'This card is blocked.',
  unknown_card: 'Unknown card.',
  bad_request: 'Please scan a card.',
}

// TopUpTab adds points to a card. initialUid comes from the Search tab's "Top up" button ('' if none).
export default function TopUpTab({ initialUid }) {
  const [uid, setUid] = useState(initialUid)
  const [card, setCard] = useState(null) // the card found by lookup, or null
  const [amount, setAmount] = useState('')
  const [requestId, setRequestId] = useState(newRequestId)
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState(null)
  const [receipt, setReceipt] = useState(null) // the last top-up, shown as a receipt

  const amountInput = useRef(null)

  // When the tab opens with a UID from the Search tab, look the card up at once.
  useEffect(() => {
    if (initialUid !== '') {
      findCard(initialUid)
    }
  }, [initialUid])

  // findCard asks the backend for the card, to show the summary.
  async function findCard(uidText) {
    setMessage(null)
    setCard(null)
    const { status, data } = await apiWithToken('POST', '/api/cards/lookup', { card_uid: uidText.trim() })
    if (status === 200) {
      setCard(data.cards[0])
      amountInput.current.focus()
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: errorMessage(data, ERROR_MESSAGES) })
    }
  }

  // changeUid: a new UID is typed, so the old summary is wrong and this is a new top-up.
  function changeUid(text) {
    setUid(text)
    setCard(null)
    setRequestId(newRequestId())
  }

  // changeAmount: a new amount is a new top-up, so it gets a new request_id.
  function changeAmount(text) {
    setAmount(text)
    setRequestId(newRequestId())
  }

  // topUp sends the top-up and shows the receipt.
  async function topUp(event) {
    event.preventDefault()
    setBusy(true)
    setMessage(null)
    const body = { card_uid: card.uid, amount_mad: Number(amount), request_id: requestId }
    const { status, data } = await apiWithToken('POST', '/api/topups', body)
    setBusy(false)

    if (status === 200) {
      setReceipt({ number: card.number, paid: Number(amount), bonus: data.bonus, balance: data.balance, time: new Date() })
      setRequestId(newRequestId())
    } else if (status === 0) {
      // The top-up may not have reached the server: keep the same request_id for the retry.
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: errorMessage(data, ERROR_MESSAGES) })
    }
  }

  // newTopUp empties the tab for the next customer. The Card UID field gets the focus again (autoFocus).
  function newTopUp() {
    setUid('')
    setCard(null)
    setAmount('')
    setMessage(null)
    setReceipt(null)
  }

  if (receipt !== null) {
    return <Receipt receipt={receipt} onNew={newTopUp} />
  }

  const canTopUp = card !== null && card.status !== 'blocked' && amountOK(amount) && !busy

  return (
    <form className="topup-form" onSubmit={topUp}>
      <h2>Top up a card</h2>

      <label>
        Card UID
        <input value={uid} onChange={(e) => changeUid(e.target.value)} onKeyDown={onEnter(() => findCard(uid))} autoFocus />
      </label>

      <CardSummary card={card} />

      <label>
        Amount (MAD)
        <input ref={amountInput} value={amount} onChange={(e) => changeAmount(e.target.value)} inputMode="numeric" />
      </label>

      <QuickAmounts onChoose={(value) => changeAmount(String(value))} />

      <button type="submit" disabled={!canTopUp}>
        {busy ? 'Topping up…' : 'Top up'}
      </button>

      <MessageBox message={message} />
    </form>
  )
}

// amountOK says if the amount is a whole number of at least 10 MAD.
function amountOK(amount) {
  return /^[0-9]+$/.test(amount.trim()) && Number(amount) >= MIN_TOPUP
}

// CardSummary shows the card found for the scanned UID (nothing before the lookup).
function CardSummary({ card }) {
  if (card === null) {
    return <p className="hint">Scan the card (or type the UID and press Enter).</p>
  }
  return (
    <div className="card-summary">
      <span className="card-number">#{card.number}</span>
      <span>{card.parent_name}</span>
      <span className="card-balance">{card.balance} points</span>
      {card.status === 'blocked' && <p className="blocked">This card is blocked.</p>}
      {card.status !== 'blocked' && !card.first_topup_done && <p className="bonus-note">First top-up: bonus will apply</p>}
    </div>
  )
}

// QuickAmounts is one button per usual amount. type="button": a click must not send the form.
function QuickAmounts({ onChoose }) {
  return (
    <div className="quick-amounts">
      {QUICK_AMOUNTS.map((value) => (
        <button key={value} type="button" onClick={() => onChoose(value)}>
          {value}
        </button>
      ))}
    </div>
  )
}

// Receipt is the ticket for the customer. Only this part is printed (see @media print in style.css).
function Receipt({ receipt, onNew }) {
  return (
    <div className="receipt-page">
      <div className="receipt">
        <h3>Panda Land</h3>
        <p>{formatDateTime(receipt.time)}</p>
        <p>Card #{receipt.number}</p>
        <p>Paid: {receipt.paid} MAD</p>
        {receipt.bonus > 0 && <p>Bonus: {receipt.bonus} points</p>}
        <p className="receipt-balance">Balance: {receipt.balance} points</p>
        <p>Thank you!</p>
      </div>

      <div className="receipt-buttons">
        <button onClick={() => window.print()}>Print</button>
        <button onClick={onNew}>New top-up</button>
      </div>
    </div>
  )
}
