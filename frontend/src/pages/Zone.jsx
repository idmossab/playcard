import { useEffect, useRef, useState } from 'react'
import { useSearchParams } from 'react-router'
import { apiPost, newRequestId } from '../api.js'

// How long a screen stays before going back to "Tap your card", without a tap or a touch.
const LONG_WAIT_MS = 30 * 1000 // screens where the parent has to choose
const SHORT_WAIT_MS = 8 * 1000 // result screens: the next family is waiting

// The screens where the parent still has something to choose: they keep the long wait.
const CHOICE_SCREENS = ['packages', 'waiting', 'retry']

// The text for each "reason" a package can not be chosen.
const REASONS = {
  after_closing: 'Ends after closing',
  not_enough_points: 'Not enough points',
}

// The message for each error code of POST /api/zone/card.
const CARD_ERRORS = {
  session_already_open: 'This card is inside the zone.',
  hall_closed: 'The hall is closed.',
  unknown_card: 'Unknown card.',
  card_blocked: 'This card is blocked. Please see the cashier.',
}

// The message for each error code of POST /api/zone/enter. not_your_turn is built apart (it has a position).
const ENTER_ERRORS = {
  not_enough_points: 'Not enough points. Please see the cashier.',
  after_closing: 'This package ends after closing.',
  hall_closed: 'The hall is closed.',
  session_already_open: 'This card is already inside.',
  card_blocked: 'This card is blocked. Please see the cashier.',
  unknown_card: 'Unknown card.',
  bad_package: 'Please choose a package.',
}

// What the tablet shows. The page is always on exactly one of these screens:
//   { kind: 'idle' }                                "Tap your card"
//   { kind: 'reading' }                             while the backend reads the card
//   { kind: 'packages', answer, uid, busy }         a card with no session: the packages
//   { kind: 'waiting', answer, uid, busy }          a card on the waiting list
//   { kind: 'welcome', endsAt, balance }            green: the children can go in
//   { kind: 'queued', position }                    yellow: the card joined the waiting list
//   { kind: 'retry', request }                      no answer: "Try again" sends the same request
//   { kind: 'message', text }                       an error for this card
//   { kind: 'out' }                                 the backend can not be reached
// busy is true while an entry is being sent: then every button is greyed out.
const IDLE = { kind: 'idle' }

// Zone is the tablet at the zone door. Open it as /zone?key=<the zone door's device key>.
export default function Zone() {
  const [searchParams] = useSearchParams()
  const key = searchParams.get('key') || ''
  const [screen, setScreen] = useState(IDLE)
  const [lastTouch, setLastTouch] = useState(Date.now()) // changes at every tap or touch

  // Back to Idle after a while. Each new screen or touch starts a new timer;
  // the cleanup stops the old one, so only the last timer can fire.
  useEffect(() => {
    if (screen.kind === 'idle') {
      return
    }
    const wait = CHOICE_SCREENS.includes(screen.kind) ? LONG_WAIT_MS : SHORT_WAIT_MS
    const timer = setTimeout(() => setScreen(IDLE), wait)
    return () => clearTimeout(timer)
  }, [screen, lastTouch])

  // readCard runs when the card reader has typed a UID and pressed Enter.
  async function readCard(uid) {
    setLastTouch(Date.now())
    setScreen({ kind: 'reading' })
    const { status, data } = await apiPost('/api/zone/card', { card_uid: uid }, { 'X-Device-Key': key })
    setScreen(screenForAnswer(status, data, uid))
  }

  // choose runs when a button asks to enter (a package, or "Enter now").
  // Each tap makes a new request_id.
  function choose(uid, pkg) {
    sendEntry({ card_uid: uid, package: pkg, request_id: newRequestId() })
  }

  // sendEntry sends one entry request. "Try again" calls it again with the SAME request,
  // so if the first one did reach the server, the card is not charged twice.
  async function sendEntry(request) {
    setScreen({ ...screen, busy: true })
    const { status, data } = await apiPost('/api/zone/enter', request, { 'X-Device-Key': key })
    setScreen(screenForEntry(status, data, request))
  }

  return (
    <div className="zone" onPointerDown={() => setLastTouch(Date.now())}>
      <CardReaderInput onCard={readCard} />
      <ZoneScreen screen={screen} onChoose={choose} onRetry={sendEntry} onCancel={() => setScreen(IDLE)} />
    </div>
  )
}

// screenForAnswer chooses the screen from the backend's answer to POST /api/zone/card.
// uid is kept in the screen: the entry request needs it.
function screenForAnswer(status, data, uid) {
  if (status === 0 || status === 401) {
    return { kind: 'out' }
  }
  if (status === 200 && data.waiting) {
    return { kind: 'waiting', answer: data, uid, busy: false }
  }
  if (status === 200) {
    return { kind: 'packages', answer: data, uid, busy: false }
  }
  return { kind: 'message', text: errorText(data, CARD_ERRORS) }
}

// screenForEntry chooses the screen from the backend's answer to POST /api/zone/enter.
function screenForEntry(status, data, request) {
  if (status === 0) {
    return { kind: 'retry', request } // keep the request (and its request_id) for "Try again"
  }
  if (status === 401) {
    return { kind: 'out' }
  }
  if (status === 200 && data.status === 'active') {
    return { kind: 'welcome', endsAt: data.ends_at, balance: data.balance }
  }
  if (status === 200 && data.status === 'waiting') {
    return { kind: 'queued', position: data.position }
  }
  if (status === 200) {
    return { kind: 'message', text: 'This session is already finished.' } // a very late retry
  }
  if (data.error === 'not_your_turn') {
    return { kind: 'message', text: `Not your turn yet. You are number ${data.position}.` }
  }
  return { kind: 'message', text: errorText(data, ENTER_ERRORS) }
}

// errorText turns an error code into a sentence, using one of the lists above.
function errorText(data, messages) {
  const code = data.error || 'unknown'
  return messages[code] || `Something went wrong (${code}).`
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
function ZoneScreen({ screen, onChoose, onRetry, onCancel }) {
  if (screen.kind === 'out') {
    return <OutOfService />
  }
  if (screen.kind === 'reading') {
    return <BigText text="Reading card…" />
  }
  if (screen.kind === 'packages') {
    return <PackageChoice screen={screen} onChoose={onChoose} onCancel={onCancel} />
  }
  if (screen.kind === 'waiting') {
    return <WaitingInfo screen={screen} onChoose={onChoose} onCancel={onCancel} />
  }
  if (screen.kind === 'welcome') {
    return <Welcome endsAt={screen.endsAt} balance={screen.balance} />
  }
  if (screen.kind === 'queued') {
    return <Queued position={screen.position} />
  }
  if (screen.kind === 'retry') {
    return <TryAgain onRetry={() => onRetry(screen.request)} onCancel={onCancel} />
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

// PackageChoice shows the card and its 3 packages. Tapping an allowed package enters (or joins the line).
function PackageChoice({ screen, onChoose, onCancel }) {
  const answer = screen.answer
  return (
    <div className="zone-page">
      <CardHeader card={answer.card} />
      <WaitNote zoneFull={answer.zone_full} waitingCount={answer.waiting_count} />
      <div className="packages">
        {answer.packages.map((p) => (
          <PackageButton key={p.package} pkg={p} busy={screen.busy} onChoose={() => onChoose(screen.uid, p.package)} />
        ))}
      </div>
      <CancelButton onCancel={onCancel} busy={screen.busy} />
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
function PackageButton({ pkg, busy, onChoose }) {
  return (
    <button className="package" disabled={!pkg.allowed || busy} onClick={onChoose}>
      <span className="package-name">{pkg.package}</span>
      <span className="package-price">{pkg.price} points</span>
      {!pkg.allowed && <span className="package-reason">{REASONS[pkg.reason] || pkg.reason}</span>}
    </button>
  )
}

// WaitingInfo shows the place in line of a card that is already waiting.
// When it is the card's turn, "Enter now" enters with the package chosen when it started waiting.
function WaitingInfo({ screen, onChoose, onCancel }) {
  const waiting = screen.answer.waiting
  return (
    <div className="zone-page">
      <CardHeader card={screen.answer.card} />
      <div className="zone-center">
        <div className="zone-big">You are number {waiting.position} in line.</div>
        {waiting.your_turn && (
          <>
            <div className="zone-medium">It's your turn! Package: {waiting.package}</div>
            <button className="zone-enter-now" disabled={screen.busy} onClick={() => onChoose(screen.uid, waiting.package)}>
              Enter now
            </button>
          </>
        )}
      </div>
      {waiting.your_turn && <CancelButton onCancel={onCancel} busy={screen.busy} />}
    </div>
  )
}

// Welcome is the big green screen after entering.
function Welcome({ endsAt, balance }) {
  return (
    <div className="zone-center zone-welcome">
      <div className="zone-big">Welcome! Ends at {endsAt}</div>
      <div className="zone-medium">Balance: {balance} points</div>
      <div className="zone-big">The door is open</div>
    </div>
  )
}

// Queued is the big yellow screen after joining the waiting list.
function Queued({ position }) {
  return (
    <div className="zone-center zone-queued">
      <div className="zone-big">The zone is full. You are number {position} in line.</div>
      <div className="zone-medium">Nothing is paid now. Tap your card again when it's your turn.</div>
    </div>
  )
}

// TryAgain is shown when the entry got no answer. "Try again" resends the same request.
function TryAgain({ onRetry, onCancel }) {
  return (
    <div className="zone-center">
      <div className="zone-big">No connection.</div>
      <button className="zone-enter-now" onClick={onRetry}>
        Try again
      </button>
      <CancelButton onCancel={onCancel} />
    </div>
  )
}

// CancelButton goes back to "Tap your card".
function CancelButton({ onCancel, busy }) {
  return (
    <button className="zone-cancel" onClick={onCancel} disabled={busy}>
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
