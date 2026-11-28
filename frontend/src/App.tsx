import { NavLink, Navigate, Route, Routes } from 'react-router-dom'
import { motion } from 'framer-motion'
import CreateJobPage from './pages/CreateJobPage'
import HistoryPage from './pages/HistoryPage'
import CatalogPage from './pages/CatalogPage'
import ContactsPage from './pages/ContactsPage'
import AnalyticsPage from './pages/AnalyticsPage'
import { useResource } from './lib/hooks'
import type { Config } from './lib/api'
import { ThemeToggle } from './components/ThemeToggle'

const navigation = [
  { path: '/create', title: 'Создание задания' },
  { path: '/history', title: 'История заданий' },
  { path: '/catalog', title: 'Исполнители и треки' },
  { path: '/contacts', title: 'Контакты Telegram' },
  { path: '/analytics', title: 'Статистика и аналитика' },
]

export default function App() {
  const config = useResource<Config>('/config')
  return (
    <div className="app-shell">
      <aside className="sidebar">
        <NavLink to="/create" className="brand">
          <img className="brand-mark" src="/logo.svg" alt="" width="34" height="34" />
          <span>SoundScout</span>
        </NavLink>
        <nav aria-label="Основная навигация">
          {navigation.map((item) => (
            <NavLink
              key={item.path}
              to={item.path}
              className={({ isActive }) => `nav-item ${isActive ? 'active' : ''}`}
            >
              <span>{item.title}</span>
            </NavLink>
          ))}
        </nav>
      </aside>
      <main className="main-content">
        <div className="topbar">
          {config.data?.source_mode === 'demo' && (
            <span className="source-badge" title="Исполнители, треки и контакты вымышлены">
              Деморежим
            </span>
          )}
          <ThemeToggle />
        </div>
        {config.error && (
          <div className="notice notice-error" role="alert">
            API недоступен. Проверьте запуск сервера.
            <button className="text-button" onClick={config.refresh}>
              Повторить
            </button>
          </div>
        )}
        <motion.div
          className="page-content"
          initial={{ opacity: 0, y: 8 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.2 }}
        >
          <Routes>
            <Route path="/create" element={<CreateJobPage />} />
            <Route path="/history" element={<HistoryPage />} />
            <Route path="/catalog" element={<CatalogPage />} />
            <Route path="/contacts" element={<ContactsPage />} />
            <Route path="/analytics" element={<AnalyticsPage />} />
            <Route path="*" element={<Navigate to="/create" replace />} />
          </Routes>
        </motion.div>
      </main>
    </div>
  )
}
