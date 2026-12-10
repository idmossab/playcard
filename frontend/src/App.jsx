import { Link, Route, Routes } from 'react-router'
import Admin from './pages/Admin.jsx'
import Cashier from './pages/Cashier.jsx'
import Tv from './pages/Tv.jsx'
import Zone from './pages/Zone.jsx'

// App chooses the page from the address: /tv shows <Tv />, and so on.
export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/tv" element={<Tv />} />
      <Route path="/cashier" element={<Cashier />} />
      <Route path="/zone" element={<Zone />} />
      <Route path="/admin" element={<Admin />} />
      <Route path="*" element={<NotFound />} />
    </Routes>
  )
}

// Home lists the screens, to open one by hand.
function Home() {
  return (
    <main className="page">
      <h1>Panda Land</h1>
      <ul>
        <li><Link to="/tv">TV</Link></li>
        <li><Link to="/cashier">Cashier</Link></li>
        <li><Link to="/zone">Zone</Link></li>
        <li><Link to="/admin">Admin</Link></li>
      </ul>
    </main>
  )
}

// NotFound is shown for an address that is not in the list above.
function NotFound() {
  return (
    <main className="page">
      <h1>Page not found</h1>
      <Link to="/">Back</Link>
    </main>
  )
}
