import { Link, Route, Routes } from 'react-router'
import Admin from './pages/Admin.jsx'
import Cashier from './pages/Cashier.jsx'
import Home from './pages/Home.jsx'
import Tv from './pages/Tv.jsx'
import Zone from './pages/Zone.jsx'

// App chooses the page from the address: /tv shows <Tv />, and so on.
export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/tv" element={<Tv />} />
      <Route path="/cashier" element={<Cashier />} />
      <Route path="/cashier/password" element={<Cashier />} />
      <Route path="/zone" element={<Zone />} />
      <Route path="/admin" element={<Admin />} />
      <Route path="/admin/password" element={<Admin />} />
      <Route path="*" element={<NotFound />} />
    </Routes>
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
