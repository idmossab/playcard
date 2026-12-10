import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router'
import { apiGet } from '../api.js'

// Tv is the screen above the play zone. Open it as /tv?key=<the TV's device key>.
// It asks the backend every 2 seconds and shows the children and the waiting list.
export default function Tv() {
  const [searchParams] = useSearchParams()
  const key = searchParams.get('key') || ''

  const [screen, setScreen] = useState(null) // the last good answer of GET /api/tv
  const [broken, setBroken] = useState(false) // true when the last call failed

  useEffect(() => {
    // load calls the backend once and keeps the answer.
    async function load() {
      const { status, data } = await apiGet('/api/tv', { 'X-Device-Key': key })
      if (status === 200) {
        setScreen(data)
        setBroken(false)
      } else {
        setBroken(true) // 0 (server off), 401 (bad key), or any other error
      }
    }

    load() // at once, then every 2 seconds
    const timer = setInterval(load, 2000)
    return () => clearInterval(timer) // the page closes: stop the timer
  }, [key])

  if (broken) {
    return <OutOfService />
  }
  if (screen === null) {
    return <div className="tv" /> // the first answer is not here yet
  }
  return (
    <div className="tv">
      <TopBar now={screen.now} />
      <div className="tv-body">
        <KidList kids={screen.kids} />
        <WaitingList waiting={screen.waiting} />
      </div>
    </div>
  )
}

// TopBar shows the name of the hall and the time.
function TopBar({ now }) {
  return (
    <header className="tv-top">
      <span>Panda Land</span>
      <span>{now}</span>
    </header>
  )
}

// KidList shows one tile per child, in the order the API gives (most urgent first).
function KidList({ kids }) {
  if (kids.length === 0) {
    return (
      <main className="kid-list empty">
        <Bilingual fr="Aucun enfant" ar="ما كاين حتى دري" />
      </main>
    )
  }
  return (
    <main className={'kid-list ' + tileSize(kids.length)}>
      {kids.map((kid) => (
        <KidTile key={kid.card_number + '-' + kid.name} kid={kid} />
      ))}
    </main>
  )
}

// tileSize picks the size of the tiles from the number of children,
// so that up to 40 children fit on one screen (see .tiles-... in style.css).
function tileSize(count) {
  if (count <= 12) {
    return 'tiles-large' // 4 x 3
  }
  if (count <= 24) {
    return 'tiles-medium' // 6 x 4
  }
  return 'tiles-small' // 8 x 5
}

// KidTile is one child. Its color comes from the API: green, orange, red, red_blink or out.
function KidTile({ kid }) {
  return (
    <div className={'kid-tile ' + kid.color}>
      <div className="kid-number">{kid.card_number}</div>
      <div className="kid-name">{kid.name}</div>
      <div className="kid-time">
        {kid.color === 'out' ? <Bilingual fr="Sorti" ar="خرج" /> : kid.minutes_left + ' min'}
      </div>
      <div className="kid-ends">→ {kid.ends_at}</div>
    </div>
  )
}

// WaitingList shows the cards waiting to enter, in order. The one whose turn it is stands out.
function WaitingList({ waiting }) {
  return (
    <aside className="waiting">
      <h2>
        <Bilingual fr="En attente" ar="كيتسناو" />
      </h2>
      {waiting.map((w) => (
        <div key={w.card_number} className={w.your_turn ? 'waiting-card your-turn' : 'waiting-card'}>
          <div className="waiting-number">{w.card_number}</div>
          {w.your_turn && <Bilingual fr="C'est votre tour" ar="دابا دورك" />}
        </div>
      ))}
    </aside>
  )
}

// OutOfService covers the whole screen while the backend can not be reached.
function OutOfService() {
  return (
    <div className="tv out-of-service">
      <span>Hors service</span>
    </div>
  )
}

// Bilingual shows a text in French, with the Arabic under it.
function Bilingual({ fr, ar }) {
  return (
    <span className="bilingual">
      <span>{fr}</span>
      <span dir="rtl">{ar}</span>
    </span>
  )
}
