import { useEffect, useState } from 'react'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage } from '../cashier/common.jsx'

// Every key the cards below show. A key from the server that is not here goes in "Other".
const SHOWN_KEYS = [
  'card_price', 'min_topup', 'cinema_price',
  'zone_1p_1h', 'zone_1p_2h', 'zone_1p_3h', 'zone_2p_1h', 'zone_2p_2h', 'zone_2p_3h',
  'zone_capacity', 'warning_minutes', 'grace_minutes',
  'cinema_minutes', 'cinema_capacity',
  'bonus_min_1', 'bonus_pct_1', 'bonus_min_2', 'bonus_pct_2',
  'hours_mon', 'hours_tue', 'hours_wed', 'hours_thu', 'hours_fri', 'hours_sat', 'hours_sun',
]

// The days of the "Opening hours" table: [setting key, label].
const DAYS = [
  ['hours_mon', 'Monday'],
  ['hours_tue', 'Tuesday'],
  ['hours_wed', 'Wednesday'],
  ['hours_thu', 'Thursday'],
  ['hours_fri', 'Friday'],
  ['hours_sat', 'Saturday'],
  ['hours_sun', 'Sunday'],
]

// A simple label for each key. A key not in this list shows its own name.
const LABELS = {
  card_price: 'Card price',
  min_topup: 'Minimum top-up',
  zone_1p_1h: 'Zone package, 1 child, 1 hour',
  zone_1p_2h: 'Zone package, 1 child, 2 hours',
  zone_1p_3h: 'Zone package, 1 child, 3 hours',
  zone_2p_1h: 'Zone package, 2 children, 1 hour',
  zone_2p_2h: 'Zone package, 2 children, 2 hours',
  zone_2p_3h: 'Zone package, 2 children, 3 hours',
  cinema_price: 'Cinema price',
  zone_capacity: 'Maximum children',
  warning_minutes: 'End warning',
  grace_minutes: 'Extra time',
  cinema_minutes: 'Show length',
  cinema_capacity: 'Seats',
  bonus_min_1: 'Bonus level 1, from (MAD)',
  bonus_pct_1: 'Bonus level 1, bonus (%)',
  bonus_min_2: 'Bonus level 2, from (MAD)',
  bonus_pct_2: 'Bonus level 2, bonus (%)',
  hours_mon: 'Opening hours, Monday',
  hours_tue: 'Opening hours, Tuesday',
  hours_wed: 'Opening hours, Wednesday',
  hours_thu: 'Opening hours, Thursday',
  hours_fri: 'Opening hours, Friday',
  hours_sat: 'Opening hours, Saturday',
  hours_sun: 'Opening hours, Sunday',
}

// The message for each error code of PUT /api/settings (the key name is added after it).
const SAVE_ERRORS = {
  bad_value: 'This value is not valid:',
  unknown_setting: 'Unknown setting:',
}

// SettingsTab shows every setting in an input and saves only the changed ones.
// saved = the values the server gave; edited = the values in the inputs.
// A key is "changed" when its two values are different.
export default function SettingsTab() {
  const [saved, setSaved] = useState(null) // null until the server answers
  const [edited, setEdited] = useState({})
  const [badKey, setBadKey] = useState('') // the input to show in red
  const [message, setMessage] = useState(null)
  const [busy, setBusy] = useState(false)

  // Load the settings once, when the tab opens.
  useEffect(() => {
    loadSettings()
  }, [])

  // loadSettings reads every setting from the server.
  async function loadSettings() {
    const { status, data } = await apiWithToken('GET', '/api/settings')
    if (status === 200) {
      showServerValues(data.settings)
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Try again.' })
    } else {
      setMessage({ ok: false, text: errorMessage(data, {}) })
    }
  }

  // showServerValues puts the server's values in both states: nothing is changed any more.
  function showServerValues(settings) {
    setSaved(settings)
    setEdited(settings)
    setBadKey('')
  }

  // changedKeys lists the keys whose input is different from the server value.
  const changedKeys = saved === null ? [] : Object.keys(edited).filter((key) => edited[key] !== saved[key])

  // save sends only the changed keys. If one value is bad, the server saves nothing.
  async function save() {
    const changes = {}
    for (const key of changedKeys) {
      changes[key] = edited[key]
    }
    setBusy(true)
    const { status, data } = await apiWithToken('PUT', '/api/settings', changes)
    setBusy(false)

    if (status === 200) {
      showServerValues(data.settings)
      setMessage({ ok: true, text: 'Saved.' })
    } else if (status === 0) {
      setMessage({ ok: false, text: 'Server not reachable. Nothing was saved. Try again.' })
    } else if (data.key) {
      setBadKey(data.key)
      setMessage({ ok: false, text: `${errorMessage(data, SAVE_ERRORS)} ${LABELS[data.key] || data.key} (${data.key}). Nothing was saved.` })
    } else {
      setMessage({ ok: false, text: errorMessage(data, SAVE_ERRORS) })
    }
  }

  // cancel puts back the values from the server.
  function cancel() {
    showServerValues(saved)
    setMessage(null)
  }

  // change is called when one input is typed in.
  function change(key, value) {
    setEdited({ ...edited, [key]: value })
  }

  if (saved === null) {
    return message ? <MessageBox message={message} /> : <p>Loading…</p>
  }

  // form: everything an input needs, passed down as one prop.
  const form = { saved, edited, badKey, onChange: change }
  const otherKeys = Object.keys(saved).filter((key) => !SHOWN_KEYS.includes(key)).sort()

  return (
    <div className="settings-tab">
      <h1>Settings</h1>
      <div className="settings-columns">
        <div className="settings-column">
          <PricesCard form={form} />
          <ZoneCard form={form} />
          <CinemaCard form={form} />
        </div>
        <div className="settings-column">
          <BonusCard form={form} />
          <HoursCard form={form} />
          {otherKeys.length > 0 && <OtherCard keys={otherKeys} form={form} />}
        </div>
      </div>
      <MessageBox message={message} />
      <div className="settings-buttons">
        <button className="outline" onClick={cancel} disabled={busy || changedKeys.length === 0}>
          Cancel changes
        </button>
        <button onClick={save} disabled={busy || changedKeys.length === 0}>
          Save changes ({changedKeys.length})
        </button>
      </div>
    </div>
  )
}

// inputClass: red when the server refused this key, yellow when changed, else nothing.
function inputClass(form, key, changed) {
  if (key === form.badKey) {
    return 'bad'
  }
  return changed ? 'changed' : ''
}

// SettingInput is the input of one setting, with its unit ("MAD", "min"...) inside on the right.
function SettingInput({ name, unit, form }) {
  const changed = form.edited[name] !== form.saved[name]
  return (
    <span className="setting-input">
      <input
        className={inputClass(form, name, changed)}
        value={form.edited[name] ?? ''}
        onChange={(e) => form.onChange(name, e.target.value)}
        aria-label={LABELS[name] || name}
      />
      {unit && <span className="setting-unit">{unit}</span>}
    </span>
  )
}

// SettingRow is one line: the label on the left, the input on the right.
function SettingRow({ label, name, unit, form }) {
  return (
    <div className="setting-row">
      <span>{label}</span>
      <SettingInput name={name} unit={unit} form={form} />
    </div>
  )
}

// SettingsCard is one white card with an icon and a title.
function SettingsCard({ icon, title, children }) {
  return (
    <section className="settings-card">
      <h2>
        {icon}
        {title}
      </h2>
      {children}
    </section>
  )
}

// PricesCard: the 3 simple prices, then the 6 zone packages in a small table.
function PricesCard({ form }) {
  return (
    <SettingsCard icon={<TagIcon />} title="Prices">
      <SettingRow label="Card price" name="card_price" unit="MAD" form={form} />
      <SettingRow label="Minimum top-up" name="min_topup" unit="MAD" form={form} />
      <SettingRow label="Cinema" name="cinema_price" unit="points" form={form} />
      <h3>Zone packages (points)</h3>
      <table className="settings-table">
        <thead>
          <tr>
            <th>Children</th>
            <th>1 hour</th>
            <th>2 hours</th>
            <th>3 hours</th>
          </tr>
        </thead>
        <tbody>
          <PackageRow label="1 child" persons="1" form={form} />
          <PackageRow label="2 children" persons="2" form={form} />
        </tbody>
      </table>
    </SettingsCard>
  )
}

// PackageRow is one line of the packages table: zone_1p_1h, zone_1p_2h, zone_1p_3h (or 2p).
function PackageRow({ label, persons, form }) {
  return (
    <tr>
      <th>{label}</th>
      {['1h', '2h', '3h'].map((hours) => (
        <td key={hours}>
          <SettingInput name={`zone_${persons}p_${hours}`} form={form} />
        </td>
      ))}
    </tr>
  )
}

// ZoneCard: places and timing in the play zone.
function ZoneCard({ form }) {
  return (
    <SettingsCard icon={<PeopleIcon />} title="Zone">
      <SettingRow label="Maximum children" name="zone_capacity" form={form} />
      <SettingRow label="End warning" name="warning_minutes" unit="min" form={form} />
      <SettingRow label="Extra time" name="grace_minutes" unit="min" form={form} />
    </SettingsCard>
  )
}

// CinemaCard: show length and seats.
function CinemaCard({ form }) {
  return (
    <SettingsCard icon={<FilmIcon />} title="Cinema">
      <SettingRow label="Show length" name="cinema_minutes" unit="min" form={form} />
      <SettingRow label="Seats" name="cinema_capacity" form={form} />
    </SettingsCard>
  )
}

// BonusCard: the 2 levels of the first top-up bonus, in a table.
function BonusCard({ form }) {
  return (
    <SettingsCard icon={<GiftIcon />} title="First top-up bonus">
      <table className="settings-table">
        <thead>
          <tr>
            <th>Level</th>
            <th>From (MAD)</th>
            <th>Bonus (%)</th>
          </tr>
        </thead>
        <tbody>
          {['1', '2'].map((level) => (
            <tr key={level}>
              <th>{level}</th>
              <td>
                <SettingInput name={`bonus_min_${level}`} form={form} />
              </td>
              <td>
                <SettingInput name={`bonus_pct_${level}`} form={form} />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </SettingsCard>
  )
}

// HoursCard: one row per day, with an "Opens" and a "Closes" time input.
function HoursCard({ form }) {
  return (
    <SettingsCard icon={<ClockIcon />} title="Opening hours">
      <table className="settings-table">
        <thead>
          <tr>
            <th>Day</th>
            <th>Opens</th>
            <th>Closes</th>
          </tr>
        </thead>
        <tbody>
          {DAYS.map(([name, day]) => (
            <HoursRow key={name} name={name} day={day} form={form} />
          ))}
        </tbody>
      </table>
    </SettingsCard>
  )
}

// splitHours turns "10:00-20:00" into ["10:00", "20:00"]. A broken value gives empty parts.
function splitHours(value) {
  const [opens = '', closes = ''] = (value || '').split('-')
  return [opens, closes]
}

// HoursRow shows ONE setting ("10:00-20:00") as two time inputs.
// Changing one input joins both parts back into one "HH:MM-HH:MM" text.
function HoursRow({ name, day, form }) {
  const [opens, closes] = splitHours(form.edited[name])
  const [savedOpens, savedCloses] = splitHours(form.saved[name])

  return (
    <tr>
      <th>{day}</th>
      <td>
        <input
          type="time"
          className={inputClass(form, name, opens !== savedOpens)}
          value={opens}
          onChange={(e) => form.onChange(name, `${e.target.value}-${closes}`)}
          aria-label={`${day} opens`}
        />
      </td>
      <td>
        <input
          type="time"
          className={inputClass(form, name, closes !== savedCloses)}
          value={closes}
          onChange={(e) => form.onChange(name, `${opens}-${e.target.value}`)}
          aria-label={`${day} closes`}
        />
      </td>
    </tr>
  )
}

// OtherCard shows the settings this page does not know yet, with their key as the label.
function OtherCard({ keys, form }) {
  return (
    <SettingsCard icon={<TagIcon />} title="Other">
      {keys.map((key) => (
        <SettingRow key={key} label={key} name={key} form={form} />
      ))}
    </SettingsCard>
  )
}

// The card icons: small line drawings in the teal accent color (currentColor).
function TagIcon() {
  return (
    <svg viewBox="0 0 24 24" className="card-icon" aria-hidden="true">
      <path d="M3 12V4h8l10 10-8 8z" />
      <circle cx="7.5" cy="8.5" r="1.5" />
    </svg>
  )
}

function PeopleIcon() {
  return (
    <svg viewBox="0 0 24 24" className="card-icon" aria-hidden="true">
      <circle cx="9" cy="8" r="3.5" />
      <path d="M2.5 20c0-4 3-6 6.5-6s6.5 2 6.5 6M16 4.5a3.5 3.5 0 0 1 0 7M18 14c2.5.5 4 2.5 4 6" />
    </svg>
  )
}

function FilmIcon() {
  return (
    <svg viewBox="0 0 24 24" className="card-icon" aria-hidden="true">
      <rect x="3" y="5" width="18" height="14" rx="1" />
      <path d="M7 5v14M17 5v14M3 9h4M3 15h4M17 9h4M17 15h4" />
    </svg>
  )
}

function GiftIcon() {
  return (
    <svg viewBox="0 0 24 24" className="card-icon" aria-hidden="true">
      <rect x="3" y="8" width="18" height="5" />
      <path d="M5 13v8h14v-8M12 8v13M12 8c-2-4-6-4-6-1.5S10 8 12 8c2 0 6 1 6-1.5S14 4 12 8" />
    </svg>
  )
}

function ClockIcon() {
  return (
    <svg viewBox="0 0 24 24" className="card-icon" aria-hidden="true">
      <circle cx="12" cy="12" r="9" />
      <path d="M12 7v5l3 2" />
    </svg>
  )
}
