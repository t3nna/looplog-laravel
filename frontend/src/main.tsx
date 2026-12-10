import { StrictMode, useEffect, type FormEvent } from 'react'
import { createRoot } from 'react-dom/client'
import {
  createBrowserRouter, RouterProvider, Link, NavLink, Outlet, redirect, useLocation, useNavigate,
  useNavigation, useRevalidator, useRouteError, useSearchParams,
} from 'react-router-dom'
import { api, ApiError, withStart, type DashboardData, type EntryData, type Habit, type HabitCalendarData } from './api'
import { ArchivePage, DailyEntryPage, HabitPage } from './habit'
import { Dashboard } from './dashboard'
import { protectedLoader, useMutation } from './routing'
import './styles.css'

function Brand() {
  return <Link className="brand" to="/"><span className="brand-mark" aria-hidden="true"><i /><i /><i /><i /></span>Looplog</Link>
}

function AppShell() {
  const { busy, error, run } = useMutation()
  const navigate = useNavigate()
  const location = useLocation()
  const navigation = useNavigation()

  useEffect(() => {
    document.getElementById('main')?.setAttribute('tabindex', '-1')
    document.getElementById('main')?.focus({ preventScroll: true })
  }, [location.pathname])

  return <>
    <a className="skip-link" href="#main">Skip to content</a>
    <header className="site-header">
      <div className="site-bar">
        <Brand />
        <nav className="site-nav" aria-label="Main navigation">
          <NavLink to="/" end>Dashboard</NavLink>
          <NavLink to="/archive">Archive</NavLink>
        </nav>
        <button className="button secondary sign-out" disabled={busy} onClick={() => void run(async () => {
          await api('/logout', { body: {} })
          navigate('/login', { replace: true })
        })}>{busy ? 'Signing out…' : 'Sign out'}</button>
      </div>
    </header>
    {error && <p className="shell error" role="alert">{error.message}</p>}
    {navigation.state !== 'idle' && <p role="status" className="sr-only">Loading page…</p>}
    <Outlet />
  </>
}

function destination(value: string | null) {
  if (!value) return '/'
  try {
    const target = new URL(value, window.location.origin)
    return target.origin === window.location.origin && /^\/(?:archive\/?|habits\/\d+(?:\/calendar|\/days\/\d{4}-\d{2}-\d{2})?\/?)?$/.test(target.pathname)
      ? target.pathname + target.search
      : '/'
  } catch {
    return '/'
  }
}

function LoginPage() {
  const { busy, error, run } = useMutation()
  const navigate = useNavigate()
  const [query] = useSearchParams()

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const { email, password } = Object.fromEntries(new FormData(event.currentTarget))
    void run(async () => {
      await api('/login', { body: { email, password } })
      navigate(destination(query.get('next')), { replace: true })
    })
  }

  return <main className="login-shell" id="main">
    <Brand />
    <section className="panel login-panel" aria-labelledby="login-title">
      <header><h1 id="login-title">Sign in</h1>
        {query.has('expired') && <p role="status">Your sign-in expired. Sign in again to continue.</p>}</header>
      <form className="entry-form" onSubmit={submit}>
        <div className="field">
          <label htmlFor="email">Email address</label>
          <input type="email" id="email" name="email" autoComplete="username" required />
        </div>
        <div className="field">
          <label htmlFor="password">Password</label>
          <input type="password" id="password" name="password" autoComplete="current-password" required />
        </div>
        {error && <p className="error" role="alert">{error.message}</p>}
        <button type="submit" className="button primary" disabled={busy}>{busy ? 'Signing in…' : 'Sign in'}</button>
      </form>
    </section>
  </main>
}

function PageError() {
  const error = useRouteError()
  const { revalidate, state } = useRevalidator()
  const missing = error instanceof ApiError && error.status === 404
  return <main className="shell narrow-shell" id="main">
    <section className="panel error-panel">
      <h1>{missing ? 'Page not found' : 'Couldn’t load the page'}</h1>
      {!missing && <p role="alert">{error instanceof ApiError ? error.message : 'Something went wrong.'}</p>}
      <div className="inline-actions">
        <Link className="button secondary" to="/">My habits</Link>
        {!missing && <button className="button primary" disabled={state !== 'idle'} onClick={() => void revalidate()}>Try again</button>}
      </div>
    </section>
  </main>
}

const calendarLoader = protectedLoader<HabitCalendarData>(({ params, request }) =>
  withStart('/habits/' + encodeURIComponent(params.habit!) + '/calendar', new URL(request.url).searchParams.get('start') || ''))

const router = createBrowserRouter([
  {
    path: '/login',
    loader: async ({ request }) => {
      try {
        await api('/session', { signal: request.signal })
        return redirect(destination(new URL(request.url).searchParams.get('next')))
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) return null
        throw error
      }
    },
    Component: LoginPage,
    ErrorBoundary: PageError,
    HydrateFallback: () => <p className="shell" role="status">Loading Looplog…</p>,
  },
  {
    Component: AppShell,
    HydrateFallback: () => <p className="shell" role="status">Loading Looplog…</p>,
    children: [
      {
        ErrorBoundary: PageError,
        children: [
          { index: true, loader: protectedLoader<DashboardData>(() => '/dashboard'), Component: Dashboard },
          { path: '/archive', loader: protectedLoader<Habit[]>(() => '/archive'), Component: ArchivePage },
          { path: '/habits/:habit', loader: calendarLoader, Component: HabitPage },
          { path: '/habits/:habit/calendar', loader: calendarLoader, Component: HabitPage },
          {
            path: '/habits/:habit/days/:day',
            loader: protectedLoader<EntryData>(({ params, request }) => withStart(
              '/habits/' + encodeURIComponent(params.habit!) + '/days/' + encodeURIComponent(params.day!),
              new URL(request.url).searchParams.get('start') || '',
            )),
            Component: DailyEntryPage,
          },
          { path: '*', loader: () => { throw new ApiError(404, 'Page not found') } },
        ],
      },
    ],
  },
])

createRoot(document.getElementById('root')!).render(<StrictMode><RouterProvider router={router} /></StrictMode>)
