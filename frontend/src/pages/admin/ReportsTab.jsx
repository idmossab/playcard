import { useEffect, useState } from 'react'
import { apiWithToken } from '../../auth.js'
import { MessageBox, errorMessage } from '../cashier/common.jsx'

// A simple name for each ledger type. An unknown type shows its own name.
const TYPE_LABELS = {
  card_sale: 'Card sales',
  topup: 'Top-ups',
  bonus: 'Bonus',
  zone: 'Zone',
  extension: 'Extra hour',
  cinema: 'Cinema',
  machine: 'Machines',
  transfer: 'Card replaced',
  correction: 'Corrections',
}

// The 4 kinds of points spending, always shown (0 when nothing was spent).
const SPENT_TYPES = ['machine', 'zone', 'cinema', 'extension']

// Month names, to write "2026-12-11" as "11 December 2026".
const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December']

// longDate turns the server's "YYYY-MM-DD" into "11 December 2026".
// Only text is cut: no Date object, so no time zone can change the day.
function longDate(day) {
  const [year, month, date] = day.split('-')
  return `${Number(date)} ${MONTHS[Number(month) - 1]} ${year}`
}

// The message for each error code of GET /api/reports/day.
const REPORT_ERRORS = {
  bad_date: 'This date is not valid.',
}

// ReportsTab shows the report of one day. An empty date means today (the server decides "today").
export default function ReportsTab() {
  const [date, setDate] = useState('') // "YYYY-MM-DD" from the date input, or '' for today
  const [report, setReport] = useState(null)
  const [message, setMessage] = useState(null)

  // Show today's report when the tab opens.
  useEffect(() => {
    loadReport('')
  }, [])

  // loadReport asks the server for the report of one day.
  async function loadReport(day) {
    setMessage(null)
    const { status, data } = await apiWithToken('GET', '/api/reports/day?date=' + encodeURIComponent(day))
    if (status === 200) {
      setReport(data)
    } else {
      setReport(null)
      const text = status === 0 ? 'Server not reachable. Try again.' : errorMessage(data, REPORT_ERRORS)
      setMessage({ ok: false, text })
    }
  }

  // show runs on the Show button (or Enter in the date input).
  function show(event) {
    event.preventDefault() // stay on this page
    loadReport(date)
  }

  return (
    <div className="reports-tab">
      <form className="report-controls" onSubmit={show}>
        <label htmlFor="report-date">Date</label>
        <input id="report-date" type="date" value={date} onChange={(e) => setDate(e.target.value)} />
        <span className="hint">Leave blank for today</span>
        <button type="submit" className="push-right">
          Show
        </button>
        <button type="button" className="outline" onClick={() => window.print()} disabled={report === null}>
          <PrinterIcon />
          Print report
        </button>
      </form>
      <MessageBox message={message} />
      {report && <DayReport report={report} />}
    </div>
  )
}

// DayReport is the report itself: the only thing printed (on A4).
function DayReport({ report }) {
  const spent = SPENT_TYPES.map((type) => [type, report.points_spent[type] || 0])
  return (
    <div className="admin-card day-report">
      <h2>Daily report</h2>
      <div className="report-date">{longDate(report.date)}</div>
      <div className="report-stats">
        <Stat label="Money today" value={`${report.money_total} MAD`} />
        <Stat label="Bonus points given" value={report.bonus_given} />
        <Stat label="Ledger rows" value={report.rows} />
      </div>
      <SmallTable title="Points spent" unit="points" rows={spent} emptyText="Nothing spent" />
      <SmallTable title="Money by type" unit="MAD" rows={Object.entries(report.money_by_type)} emptyText="No transactions" />
      <StaffTable staff={report.by_staff} />
    </div>
  )
}

// Stat is one big number with its label above.
function Stat({ label, value }) {
  return (
    <div className="report-stat">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  )
}

// SmallTable is a 2-column table: a type and an amount. rows is a list of [type, amount].
function SmallTable({ title, unit, rows, emptyText }) {
  return (
    <>
      <h3>{title}</h3>
      {rows.length === 0 ? (
        <div className="report-empty">{emptyText}</div>
      ) : (
        <table className="report-table">
          <tbody>
            {rows.map(([type, amount]) => (
              <tr key={type}>
                <td>{TYPE_LABELS[type] || type}</td>
                <td className="amount">
                  {amount} {unit}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}

// StaffTable shows what each staff member did that day.
function StaffTable({ staff }) {
  return (
    <>
      <h3>By staff</h3>
      {staff.length === 0 ? (
        <div className="report-empty">No staff activity</div>
      ) : (
        <table className="report-table">
          <thead>
            <tr>
              <th>Username</th>
              <th className="amount">Money</th>
              <th className="amount">Rows</th>
            </tr>
          </thead>
          <tbody>
            {staff.map((s) => (
              <tr key={s.username}>
                <td>{s.username}</td>
                <td className="amount">{s.money} MAD</td>
                <td className="amount">{s.rows}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </>
  )
}

// PrinterIcon is the small printer on the "Print report" button.
function PrinterIcon() {
  return (
    <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" strokeWidth="1.8" aria-hidden="true">
      <path d="M7 9V3h10v6M7 17H4v-7h16v7h-3M7 14h10v7H7z" />
    </svg>
  )
}
