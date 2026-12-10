import { useEffect, useState } from 'react'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage } from '../cashier/common.jsx'

// The groups of settings, in the order they are shown. A key in no group goes in "Other".
const GROUPS = [
  {
    title: 'Prices',
    keys: ['card_price', 'min_topup', 'zone_1p_1h', 'zone_1p_2h', 'zone_1p_3h', 'zone_2p_1h', 'zone_2p_2h', 'zone_2p_3h', 'cinema_price'],
  },
  { title: 'Zone', keys: ['zone_capacity', 'warning_minutes', 'grace_minutes'] },
  { title: 'Cinema', keys: ['cinema_minutes', 'cinema_capacity'] },
  { title: 'First top-up bonus', keys: ['bonus_min_1', 'bonus_pct_1', 'bonus_min_2', 'bonus_pct_2'] },
  { title: 'Opening hours', keys: ['hours_mon', 'hours_tue', 'hours_wed', 'hours_thu', 'hours_fri', 'hours_sat', 'hours_sun'] },
]

// A simple label for each key. A key not in this list shows its own name.
const LABELS = {
  card_price: 'Card price (MAD)',
  min_topup: 'Minimum top-up (MAD)',
  zone_1p_1h: 'Zone, 1 child, 1 hour (points)',
  zone_1p_2h: 'Zone, 1 child, 2 hours (points)',
  zone_1p_3h: 'Zone, 1 child, 3 hours (points)',
  zone_2p_1h: 'Zone, 2 children, 1 hour (points)',
  zone_2p_2h: 'Zone, 2 children, 2 hours (points)',
  zone_2p_3h: 'Zone, 2 children, 3 hours (points)',
  cinema_price: 'Cinema (points)',
  zone_capacity: 'Children allowed in the zone',
  warning_minutes: 'Warning before the end (minutes)',
  grace_minutes: 'Extra time after the end (minutes)',
  cinema_minutes: 'Cinema show length (minutes)',
  cinema_capacity: 'Cinema seats',
  bonus_min_1: 'Bonus level 1: from (MAD)',
  bonus_pct_1: 'Bonus level 1: bonus (%)',
  bonus_min_2: 'Bonus level 2: from (MAD)',
  bonus_pct_2: 'Bonus level 2: bonus (%)',
  hours_mon: 'Monday',
  hours_tue: 'Tuesday',
  hours_wed: 'Wednesday',
  hours_thu: 'Thursday',
  hours_fri: 'Friday',
  hours_sat: 'Saturday',
  hours_sun: 'Sunday',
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

  return (
    <div className="settings-tab">
      {settingGroups(saved).map((group) => (
        <SettingGroup key={group.title} group={group} saved={saved} edited={edited} badKey={badKey} onChange={change} />
      ))}
      <div className="settings-buttons">
        <button onClick={save} disabled={busy || changedKeys.length === 0}>
          Save changes ({changedKeys.length})
        </button>
        <button className="secondary" onClick={cancel} disabled={busy || changedKeys.length === 0}>
          Cancel changes
        </button>
      </div>
      <MessageBox message={message} />
    </div>
  )
}

// settingGroups returns GROUPS, plus an "Other" group with the keys that are in no group.
function settingGroups(settings) {
  const known = GROUPS.flatMap((g) => g.keys)
  const other = Object.keys(settings).filter((key) => !known.includes(key)).sort()
  if (other.length === 0) {
    return GROUPS
  }
  return [...GROUPS, { title: 'Other', keys: other }]
}

// SettingGroup is one box with a title and one row per setting.
function SettingGroup({ group, saved, edited, badKey, onChange }) {
  return (
    <fieldset className="settings-group">
      <legend>{group.title}</legend>
      {group.keys
        .filter((key) => key in saved) // a key missing on the server is not shown
        .map((key) => (
          <SettingRow
            key={key}
            name={key}
            value={edited[key]}
            changed={edited[key] !== saved[key]}
            bad={key === badKey}
            onChange={(value) => onChange(key, value)}
          />
        ))}
    </fieldset>
  )
}

// SettingRow is one label and its input: yellow when changed, red when the server refused it.
function SettingRow({ name, value, changed, bad, onChange }) {
  let className = ''
  if (bad) {
    className = 'bad'
  } else if (changed) {
    className = 'changed'
  }
  return (
    <label className="setting-row">
      <span>{LABELS[name] || name}</span>
      <input className={className} value={value} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}
