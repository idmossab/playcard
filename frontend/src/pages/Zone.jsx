import { useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { apiPost } from '../api.js'

// Any screen except Idle goes back to Idle after this long without a tap or a touch.
const BACK_TO_IDLE_MS = 30 * 1000

// The text for each "reason" a package can not be chosen.
const REASONS = {
  after_closing: 'Ends after closing',
  not_enough_points: 'Not enough points',
}

// The message for each error code of POST /api/zone/card.
const ERRORS = {
  session_already_open: 'This card is inside the zone.',
  hall_closed: 'The hall is closed.',
  unknown_card: 'Unknown card.',
  card_blocked: 'This card is blocked. Please see the cashier.',
}

// What the tablet shows. The page is always on exactly one of these screens:
//   { kind: 'idle' }                          "Tap your card"
//   { kind: 'reading' }                       while the backend answers
//   { kind: 'packages', answer }              a card with no session: the packages
//   { kind: 'waiting', answer }               a card on the waiting list
//   { kind: 'message', text }                 an error for this card
//   { kind: 'out' }                           the backend can not be reached
const IDLE = { kind: 'idle' }

// Zone is the tablet at the zone door. Open it as /zone?key=<the zone door's device key>.
export default function Zone() {
  const [searchParams] = useSearchParams()
  const key = searchParams.get('key') || ''
  const [screen, setScreen] = useState(IDLE)
  const [lastTouch, setLastTouch] = useState(Date.now()) // changes at every tap or touch

  // Back to Idle after 30 seconds. Each new screen or touch starts a new timer;
  // the cleanup stops the old one, so only the last timer can fire.
  useEffect(() => {
    if (screen.kind === 'idle') {
      return
    }
    const timer = setTimeout(() => setScreen(IDLE), BACK_TO_IDLE_MS)
    return () => clearTimeout(timer)
  }, [screen, lastTouch])

  // readCard runs when the card reader has typed a UID and pressed Enter.
  async function readCard(uid) {
    setLastTouch(Date.now())
    setScreen({ kind: 'reading' })
    const { status, data } = await apiPost('/api/zone/card', { card_uid: uid }, { 'X-Device-Key': key })
    setScreen(screenForAnswer(status, data))
  }

  return (
    <div className="zone" onPointerDown={() => setLastTouch(Date.now())}>
      <CardReaderInput onCard={readCard} />
      <ZoneScreen screen={screen} onCancel={() => setScreen(IDLE)} />
    </div>
  )
}

// screenForAnswer chooses the screen from the backend's answer to POST /api/zone/card.
function screenForAnswer(status, data) {
  if (status === 0 || status === 401) {
    return { kind: 'out' }
  }
  if (status === 200 && data.waiting) {
    return { kind: 'waiting', answer: data }
  }
  if (status === 200) {
    return { kind: 'packages', answer: data }
  }
  const code = data.error || 'unknown'
  return { kind: 'message', text: ERRORS[code] || `Something went wrong (${code}).` }
}

// CardReaderInput is an invisible input that always keeps the focus.
// The USB card reader works like a keyboard: it types the UID and presses Enter.
function CardReaderInput({ onCard }) {
  const input = useRef(null)

  // keepFocus gives the focus back when something else took it (a tap on a button, for example).
  // setTimeout: wait until the browser has finished moving the focus away, then take it back.
  function keepFocus() {
    setTimeout(() => input.current && input.current.focus(), 0)
  }

  // keyDown: on Enter, the UID is complete. Empty the input and send the UID.
  function keyDown(event) {
    if (event.key !== 'Enter') {
      return
    }
    const uid = input.current.value.trim()
    input.current.value = ''
    if (uid !== '') {
      onCard(uid)
    }
  }

  // inputMode="none": the tablet must not open its on-screen keyboard for this input.
  return <input ref={input} className="reader-input" onKeyDown={keyDown} onBlur={keepFocus} inputMode="none" autoFocus aria-hidden="true" />
}

// ZoneScreen draws the current screen.
function ZoneScreen({ screen, onCancel }) {
  if (screen.kind === 'out') {
    return <OutOfService />
  }
  if (screen.kind === 'reading') {
    return <BigText text="Reading card…" />
  }
  if (screen.kind === 'packages') {
    return <PackageChoice answer={screen.answer} onCancel={onCancel} />
  }
  if (screen.kind === 'waiting') {
    return <WaitingInfo answer={screen.answer} onCancel={onCancel} />
  }
  if (screen.kind === 'message') {
    return <BigText text={screen.text} onCancel={onCancel} />
  }
  return <Idle />
}

// Idle invites the parent to tap the card.
function Idle() {
  return (
    <div className="zone-center">
      <div className="zone-icon">💳</div>
      <div className="zone-big">Tap your card</div>
    </div>
  )
}

// BigText shows one message in the middle of the screen (with a Cancel button if onCancel is given).
function BigText({ text, onCancel }) {
  return (
    <div className="zone-center">
      <div className="zone-big">{text}</div>
      {onCancel && <CancelButton onCancel={onCancel} />}
    </div>
  )
}

// CardHeader shows who the card belongs to: number, parent, children, balance.
function CardHeader({ card }) {
  return (
    <div className="zone-card">
      <span className="zone-card-number">#{card.number}</span>
      <div className="zone-card-people">
        <div>{card.parent_name}</div>
        <div className="zone-children">{card.children.join(' & ')}</div>
      </div>
      <span className="zone-balance">{card.balance} points</span>
    </div>
  )
}

// PackageChoice shows the card and its 3 packages. (Choosing one comes in the next step.)
function PackageChoice({ answer, onCancel }) {
  return (
    <div className="zone-page">
      <CardHeader card={answer.card} />
      <WaitNote zoneFull={answer.zone_full} waitingCount={answer.waiting_count} />
      <div className="packages">
        {answer.packages.map((p) => (
          <PackageButton key={p.package} pkg={p} />
        ))}
      </div>
      <CancelButton onCancel={onCancel} />
    </div>
  )
}

// WaitNote warns that choosing a package puts the card on the waiting list.
function WaitNote({ zoneFull, waitingCount }) {
  if (zoneFull) {
    return <div className="zone-note">The zone is full. You will join the waiting list ({waitingCount} waiting).</div>
  }
  if (waitingCount > 0) {
    return <div className="zone-note">Other cards are waiting. You will join the waiting list ({waitingCount} waiting).</div>
  }
  return null
}

// PackageButton is one big package button: "2h" and its price, greyed out with a reason if not allowed.
function PackageButton({ pkg }) {
  return (
    <button className="package" disabled={!pkg.allowed}>
      <span className="package-name">{pkg.package}</span>
      <span className="package-price">{pkg.price} points</span>
      {!pkg.allowed && <span className="package-reason">{REASONS[pkg.reason] || pkg.reason}</span>}
    </button>
  )
}

// WaitingInfo shows the place in line of a card that is already waiting.
function WaitingInfo({ answer, onCancel }) {
  const waiting = answer.waiting
  return (
    <div className="zone-page">
      <CardHeader card={answer.card} />
      <div className="zone-center">
        <div className="zone-big">You are number {waiting.position} in line</div>
        <div className="zone-medium">Package: {waiting.package}</div>
        {waiting.your_turn && <div className="zone-your-turn">It's your turn!</div>}
      </div>
      <CancelButton onCancel={onCancel} />
    </div>
  )
}

// CancelButton goes back to "Tap your card".
function CancelButton({ onCancel }) {
  return (
    <button className="zone-cancel" onClick={onCancel}>
      Cancel
    </button>
  )
}

// OutOfService covers the screen when the backend can not be reached (or the key is wrong).
function OutOfService() {
  return (
    <div className="zone-center zone-out">
      <div className="zone-big">Out of service</div>
    </div>
  )
}
