import { useEffect, useState, type FormEvent } from 'react'
import { Link, useLoaderData, useLocation, useNavigate, useRevalidator } from 'react-router-dom'
import { api, ApiError, formatDay, statusLabels, type ActivityDay, type ActivityHabit, type DashboardData, type DailyStatus } from './api'
import { activityCount, ActivityGrid } from './calendar'
import { useMutation } from './routing'

const activityGroups: DailyStatus[] = ['done', 'missed', '']

function DayBreakdown({ day, refresh }: { day: ActivityDay; refresh: ActivityDay[] }) {
  const navigate = useNavigate()
  const location = useLocation()
  const [detail, setDetail] = useState<{ date: string; habits?: ActivityHabit[]; error?: string }>()
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    setDetail(undefined)
    if (!day.tracked) return

    api<ActivityHabit[]>('/activity/' + day.date, { signal: controller.signal }).then(
      habits => {
        if (!controller.signal.aborted) setDetail({ date: day.date, habits })
      },
      error => {
        if (controller.signal.aborted) return
        if (error instanceof ApiError && error.status === 401) {
          const next = new URLSearchParams({ next: location.pathname + location.search, expired: '1' })
          navigate('/login?' + next, { replace: true })
          return
        }
        setDetail({ date: day.date, error: 'Couldn’t load the day’s activity.' })
      },
    )
    return () => controller.abort()
  }, [day.date, day.tracked, refresh, attempt, navigate, location.pathname, location.search])

  const current = detail?.date === day.date ? detail : undefined
  const habits = current?.habits
  return <section className="day-breakdown" aria-labelledby="selected-day">
    <div className="breakdown-heading" aria-live="polite">
      <h3 id="selected-day">{formatDay(day.date)}</h3>
      <span>{activityCount(day)}</span>
    </div>
    {day.tracked > 0 && !current && <p role="status" className="secondary-text">Loading activity…</p>}
    {current?.error && <div className="inline-actions">
      <p role="alert">{current.error}</p>
      <button className="button secondary" onClick={() => setAttempt(attempt + 1)}>Try again</button>
    </div>}
    {habits && <div className="activity-groups">
      {activityGroups.map(status => {
        const group = habits.filter(habit => habit.status === status)
        return <div key={status} className="activity-group">
          <h4><span className={'status-marker ' + (status || 'unlogged')} aria-hidden="true" />{statusLabels[status]} <span className="group-count">{group.length}</span></h4>
          {group.length > 0 && <ul>
            {group.map(habit => <li key={habit.id}><Link to={'/habits/' + habit.id + '/days/' + day.date}>{habit.name}</Link></li>)}
          </ul>}
        </div>
      })}
    </div>}
  </section>
}

function AddHabit({ close }: { close: () => void }) {
  const { busy, error, run } = useMutation()
  const { revalidate } = useRevalidator()

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const name = new FormData(event.currentTarget).get('name')
    void run(async () => {
      await api('/habits', { body: { name } })
      await revalidate()
      close()
    })
  }

  return <form className="panel compact-form" onSubmit={submit}>
    <label htmlFor="create-name">Habit name</label>
    <div className="inline-actions">
      <input id="create-name" name="name" autoFocus required maxLength={120} placeholder="e.g. Read" />
      <button className="button primary" disabled={busy}>{busy ? 'Adding…' : 'Add habit'}</button>
      <button className="button secondary" type="button" onClick={close} disabled={busy}>Cancel</button>
    </div>
    {error && <p className="error" role="alert">{error.fields.name?.[0] ?? error.message}</p>}
  </form>
}

function CheckIn({ habit }: { habit: DashboardData['habits'][number] }) {
  const { busy, error, run } = useMutation()
  const { revalidate } = useRevalidator()

  if (habit.todayStatus === 'done') return <span className="checked-today"><span aria-hidden="true">✓</span> Done today</span>
  if (!habit.canMarkToday) return <span className="secondary-text">Tracking hasn’t started</span>

  return <>
    <button className="button secondary" disabled={busy} aria-label={'Mark today done for ' + habit.name}
      onClick={() => void run(async () => {
        await api('/habits/' + habit.id + '/today/done', { body: {} })
        await revalidate()
      })}>{busy ? 'Saving…' : 'Mark today done'}</button>
    {error && <p className="error" role="alert">{error.message}</p>}
  </>
}

export function Dashboard() {
  const data = useLoaderData<DashboardData>()
  const [adding, setAdding] = useState(false)
  const [selected, setSelected] = useState('')
  const day = data.activity.find(item => item.date === selected) ?? data.activity.at(-1)!
  const today = data.activity.at(-1)!

  return <main className="shell" id="main">
    <header className="page-heading">
      <div>
        <h1>My habits</h1>
        <p><time dateTime={data.today}>{formatDay(data.today)}</time>{today.tracked > 0 && <> <span aria-hidden="true">·</span> {activityCount(today)} today</>}</p>
      </div>
      {!adding && <button className="button primary" onClick={() => setAdding(true)}><span aria-hidden="true">+</span> Add habit</button>}
    </header>
    {adding && <AddHabit close={() => {
      setAdding(false)
      requestAnimationFrame(() => document.querySelector<HTMLButtonElement>('.page-heading button')?.focus())
    }} />}
    {data.habits.length ? <ul className="habit-grid">
      {data.habits.map(habit => <li key={habit.id} className="panel habit-card">
        <h2><Link className="habit-link" to={'/habits/' + habit.id}>{habit.name}<span aria-hidden="true">→</span></Link></h2>
        <p>Since <time dateTime={habit.startDate}>{formatDay(habit.startDate, { dateStyle: 'medium' })}</time></p>
        <div className="card-action"><CheckIn habit={habit} /></div>
      </li>)}
    </ul> : <p className="panel empty-state">Add a habit to start tracking it.</p>}

    <section className="panel activity-panel" aria-labelledby="activity-title">
      <div className="panel-heading">
        <div>
          <h2 id="activity-title">Activity calendar</h2>
          <p>Last 12 months</p>
        </div>
        <div className="activity-legend" aria-label="Completion rate from zero to one hundred percent">
          <span>0%</span>
          {['0', '1', '2', '3', '4'].map(level => <span className="activity-swatch" key={level} data-level={level} aria-hidden="true" />)}
          <span>100%</span>
        </div>
      </div>
      <ActivityGrid days={data.activity} selected={day.date} select={setSelected} />
      <DayBreakdown day={day} refresh={data.activity} />
    </section>
  </main>
}
