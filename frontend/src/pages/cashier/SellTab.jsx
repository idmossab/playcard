import { useRef, useState } from 'react'
import { newRequestId } from '../../api.js'
import { apiWithToken } from '../../auth.js'

// The form when it is empty. Every input shows one of these values.
const EMPTY_FORM = { uid: '', number: '', type: 1, parentName: '', phone: '', child1: '', child2: '' }

// The message shown for each error code sent by POST /api/cards.
const ERROR_MESSAGES = {
  card_already_exists: 'This card is already sold.',
  number_already_used: 'This number is already used.',
  children_do_not_match_type: 'The number of children does not match the type.',
  empty_child_name: "Please write the child's name.",
  request_id_already_used: 'This sale was already done.',
  bad_request: 'Please check the form.',
  bad_type: 'Please check the form.',
}

// SellTab is the "Sell" tab: the form to sell a new card.
export default function SellTab() {
  const [form, setForm] = useState(EMPTY_FORM)
  const [requestId, setRequestId] = useState(newRequestId)
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState(null) // null, or { ok: true/false, text: '...' }

  // useRef gives us the real <input> elements, so we can move the focus to them.
  const uidInput = useRef(null)
  const numberInput = useRef(null)

  // change sets one field. The form is now a different sale, so it gets a new request_id.
  function change(field, value) {
    setForm({ ...form, [field]: value })
    setRequestId(newRequestId())
  }

  // uidKeyDown: the card reader types the UID and then presses Enter.
  // Here Enter must not send the form: it only moves to the Number field.
  function uidKeyDown(event) {
    if (event.key === 'Enter') {
      event.preventDefault()
      numberInput.current.focus()
    }
  }

  // sell sends the form to the backend and shows the answer.
  async function sell(event) {
    event.preventDefault() // stay on this page: React sends the request itself
    setBusy(true)
    setMessage(null)
    const { status, data } = await apiWithToken('POST', '/api/cards', saleBody(form, requestId))
    setBusy(false)

    if (status === 200) {
      setMessage({ ok: true, text: `Card #${data.number} sold. Collect ${data.card_price} MAD.` })
      setForm(EMPTY_FORM)
      setRequestId(newRequestId())
      uidInput.current.focus()
    } else if (status === 0) {
      // The sale may not have reached the server: keep the same request_id for the retry.
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: errorMessage(data) })
    }
  }

  return (
    <form className="sell-form" onSubmit={sell}>
      <h2>Sell a card</h2>

      <label>
        Card UID
        <input ref={uidInput} value={form.uid} onChange={(e) => change('uid', e.target.value)} onKeyDown={uidKeyDown} autoFocus />
      </label>

      <label>
        Number
        <input ref={numberInput} value={form.number} onChange={(e) => change('number', e.target.value)} inputMode="numeric" />
      </label>

      <TypeChoice type={form.type} onChange={(type) => change('type', type)} />

      <label>
        Parent name
        <input value={form.parentName} onChange={(e) => change('parentName', e.target.value)} />
      </label>

      <label>
        Phone (optional)
        <input value={form.phone} onChange={(e) => change('phone', e.target.value)} inputMode="tel" />
      </label>

      <label>
        Child 1
        <input value={form.child1} onChange={(e) => change('child1', e.target.value)} />
      </label>

      {form.type === 2 && (
        <label>
          Child 2
          <input value={form.child2} onChange={(e) => change('child2', e.target.value)} />
        </label>
      )}

      <button type="submit" disabled={busy || !isComplete(form)}>
        {busy ? 'Selling…' : 'Sell'}
      </button>

      <MessageBox message={message} />
    </form>
  )
}

// TypeChoice is the two radio buttons: 1 person or 2 persons.
function TypeChoice({ type, onChange }) {
  return (
    <fieldset className="type-choice">
      <legend>Type</legend>
      <label>
        <input type="radio" checked={type === 1} onChange={() => onChange(1)} />1 person
      </label>
      <label>
        <input type="radio" checked={type === 2} onChange={() => onChange(2)} />2 persons
      </label>
    </fieldset>
  )
}

// MessageBox shows the result of the last sale: green when it worked, red when not.
function MessageBox({ message }) {
  if (message === null) {
    return null
  }
  return <div className={message.ok ? 'message success' : 'message error-box'}>{message.text}</div>
}

// isComplete says if every required field is filled (and Number is a positive whole number).
function isComplete(form) {
  const filled = (text) => text.trim() !== ''
  const numberOK = /^[1-9][0-9]*$/.test(form.number.trim())
  const childrenOK = filled(form.child1) && (form.type === 1 || filled(form.child2))
  return filled(form.uid) && numberOK && filled(form.parentName) && childrenOK
}

// saleBody builds the JSON body of POST /api/cards from the form.
function saleBody(form, requestId) {
  const children = form.type === 2 ? [form.child1, form.child2] : [form.child1]
  return {
    card_uid: form.uid.trim(),
    number: Number(form.number.trim()),
    type: form.type,
    parent_name: form.parentName,
    parent_phone: form.phone,
    children: children,
    request_id: requestId,
  }
}

// errorMessage turns the error code of the answer into a sentence for the cashier.
function errorMessage(data) {
  const code = data && data.error ? data.error : 'unknown'
  return ERROR_MESSAGES[code] || `Something went wrong (${code}).`
}
