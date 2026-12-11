import { useEffect, useState } from 'react'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage } from '../cashier/common.jsx'

// The kinds of device the backend knows.
const KINDS = ['machine', 'zone_door', 'cinema_door', 'cashier', 'tv']

// The name shown for each kind.
const KIND_NAMES = { machine: 'Machine', zone_door: 'Zone door', cinema_door: 'Cinema door', cashier: 'Cashier', tv: 'TV' }

// The message for each error code of the device endpoints.
const DEVICE_ERRORS = {
  name_taken: 'This name is already used by another device.',
  bad_kind: 'Please choose a kind.',
  bad_price: 'A machine needs a price of 1 point or more.',
  unknown_device: 'This device does not exist.',
  bad_request: 'Please enter a name.',
}

// deviceError turns a failed answer into a red message.
function deviceError(status, data) {
  if (status === 0) {
    return { ok: false, text: 'Server not reachable. Try again.' }
  }
  return { ok: false, text: errorMessage(data, DEVICE_ERRORS) }
}

// priceNumber turns the price text into a whole number, or null if it is not one.
function priceNumber(text) {
  const price = Number(text)
  return text.trim() !== '' && Number.isInteger(price) ? price : null
}

// DevicesTab lists the devices; the admin can switch them on/off, change a machine's price,
// make a new key, and add a device. A new key is shown once, in a yellow box.
export default function DevicesTab() {
  const [devices, setDevices] = useState([])
  const [message, setMessage] = useState(null)
  const [newKey, setNewKey] = useState(null) // null, or { name, key } to show once

  // Load the list once, when the tab opens.
  useEffect(() => {
    loadDevices()
  }, [])

  // loadDevices reads the list from the server.
  async function loadDevices() {
    const { status, data } = await apiWithToken('GET', '/api/devices')
    if (status === 200) {
      setDevices(data.devices)
    } else {
      setMessage(deviceError(status, data))
    }
  }

  // update changes one device: body is { name, active } or { name, price }.
  async function update(body, okText) {
    setNewKey(null)
    const { status, data } = await apiWithToken('POST', '/api/devices/update', body)
    if (status === 200) {
      setMessage({ ok: true, text: okText })
      loadDevices()
    } else {
      setMessage(deviceError(status, data))
    }
  }

  // makeNewKey replaces a device's key, after a confirmation.
  async function makeNewKey(name) {
    if (!window.confirm('The old key will stop working. Continue?')) {
      return
    }
    const { status, data } = await apiWithToken('POST', '/api/devices/new-key', { name })
    if (status === 200) {
      setMessage(null)
      setNewKey({ name, key: data.api_key })
    } else {
      setNewKey(null)
      setMessage(deviceError(status, data))
    }
  }

  // deviceAdded runs after the Add device form worked.
  function deviceAdded(name, key) {
    setMessage(null)
    setNewKey({ name, key })
    loadDevices()
  }

  return (
    <div className="devices-tab">
      {/* Pinned at the top while scrolling, so the key and the messages are always seen. */}
      <div className="devices-notes">
        {newKey && <KeyBox name={newKey.name} apiKey={newKey.key} onClose={() => setNewKey(null)} />}
        <MessageBox message={message} />
      </div>
      <DeviceTable devices={devices} onUpdate={update} onNewKey={makeNewKey} onError={setMessage} />
      <AddDeviceForm onAdded={deviceAdded} onError={(m) => { setNewKey(null); setMessage(m) }} />
    </div>
  )
}

// DeviceTable is the list of devices, one row each.
function DeviceTable({ devices, onUpdate, onNewKey, onError }) {
  return (
    <table className="admin-table devices-table">
      <thead>
        <tr>
          <th>Device name</th>
          <th>Kind</th>
          <th>Price (points)</th>
          <th>Active</th>
          <th>Device key</th>
        </tr>
      </thead>
      <tbody>
        {devices.map((d) => (
          <DeviceRow key={d.id} device={d} onUpdate={onUpdate} onNewKey={onNewKey} onError={onError} />
        ))}
      </tbody>
    </table>
  )
}

// DeviceRow is one device. The price input has its own state: what the admin is typing.
function DeviceRow({ device, onUpdate, onNewKey, onError }) {
  const [price, setPrice] = useState(String(device.price ?? ''))

  // savePrice sends the new price of this machine.
  function savePrice() {
    const number = priceNumber(price)
    if (number === null) {
      onError({ ok: false, text: DEVICE_ERRORS.bad_price })
      return
    }
    onUpdate({ name: device.name, price: number }, `New price for ${device.name}: ${number} points.`)
  }

  // toggle switches the device on or off.
  function toggle() {
    const active = !device.active
    onUpdate({ name: device.name, active }, `${device.name} is now ${active ? 'on' : 'off'}.`)
  }

  return (
    <tr>
      <td>{device.name}</td>
      <td>{KIND_NAMES[device.kind] || device.kind}</td>
      <td>
        {device.kind === 'machine' ? (
          <span className="price-edit">
            <input value={price} onChange={(e) => setPrice(e.target.value)} />
            <button className="outline small" onClick={savePrice} disabled={price === String(device.price)}>
              Save
            </button>
          </span>
        ) : (
          '—'
        )}
      </td>
      <td>
        <span className="switch-line">
          <button className="switch" role="switch" aria-checked={device.active} aria-label={`${device.name} active`} onClick={toggle} />
          {device.active ? 'On' : 'Off'}
        </span>
      </td>
      <td>
        <button className="outline small" onClick={() => onNewKey(device.name)}>
          New key
        </button>
      </td>
    </tr>
  )
}

// AddDeviceForm adds a device. The price is asked only for a machine.
function AddDeviceForm({ onAdded, onError }) {
  const [name, setName] = useState('')
  const [kind, setKind] = useState('machine')
  const [price, setPrice] = useState('')
  const [busy, setBusy] = useState(false)

  // add sends the new device. The answer has its key, shown once.
  async function add(event) {
    event.preventDefault() // stay on this page
    const body = { name, kind }
    if (kind === 'machine') {
      body.price = priceNumber(price) // null makes the server answer bad_price
    }
    setBusy(true)
    const { status, data } = await apiWithToken('POST', '/api/devices', body)
    setBusy(false)
    if (status === 200) {
      onAdded(data.name, data.api_key)
      setName('')
      setPrice('')
    } else {
      onError(deviceError(status, data))
    }
  }

  return (
    <form className="admin-card add-device" onSubmit={add}>
      <h2>Add device</h2>
      <label>
        Name
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="machine-9" />
      </label>
      <label>
        Kind
        <select value={kind} onChange={(e) => setKind(e.target.value)}>
          {KINDS.map((k) => (
            <option key={k} value={k}>
              {KIND_NAMES[k]}
            </option>
          ))}
        </select>
      </label>
      {kind === 'machine' && (
        <label>
          Price (points)
          <input value={price} onChange={(e) => setPrice(e.target.value)} />
        </label>
      )}
      <button type="submit" disabled={busy}>
        Add device
      </button>
    </form>
  )
}

// KeyBox shows a device key once. Clicking the key selects it, so Ctrl+C copies it.
// The Copy button is shown only when the browser allows the clipboard
// (not on http://<ip-address>: there navigator.clipboard does not exist).
function KeyBox({ name, apiKey, onClose }) {
  const [copied, setCopied] = useState(false)

  // copy puts the key in the clipboard.
  async function copy() {
    try {
      await navigator.clipboard.writeText(apiKey)
      setCopied(true)
    } catch {
      setCopied(false) // refused: selecting the text still works
    }
  }

  return (
    <div className="key-box">
      <strong>Key for {name}. Copy this key now. It will not be shown again.</strong>
      <div className="key-line">
        <input readOnly value={apiKey} onClick={(e) => e.target.select()} onFocus={(e) => e.target.select()} />
        {navigator.clipboard && <button onClick={copy}>{copied ? 'Copied' : 'Copy'}</button>}
        <button className="secondary" onClick={onClose}>
          Done
        </button>
      </div>
    </div>
  )
}
