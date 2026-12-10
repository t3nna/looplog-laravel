import { useState, type FormEvent } from 'react'
import { Link, useLoaderData, useNavigate, useRevalidator } from 'react-router-dom'
import { api, formatDay, statusLabels, withStart, type DailyStatus, type EntryData, type Habit, type HabitCalendarData } from './api'
import { CalendarLayout } from './calendar'
import { useMutation } from './routing'

function HabitActions({ habit }: { habit: Habit }) {
  const [mode, setMode] = useState<'rename' | 'archive' | null>(null)
  const { busy, error, run, clearError } = useMutation()
  const { revalidate } = useRevalidator()
  const navigate = useNavigate()

  function rename(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const name = new FormData(event.currentTarget).get('name')
    void run(async () => {
      await api('/habits/' + habit.id + '/rename', { body: { name } })
      await revalidate()
      setMode(null)
    })
  }

  if (!mode) return <div className="inline-actions">
    <button className="button secondary" onClick={() => setMode('rename')}>Rename habit</button>
    <button className="button secondary" onClick={() => setMode('archive')}>Archive habit</button>
  </div>

  const cancel = () => { setMode(null); clearError() }
  return <section className="panel compact-form">
    {mode === 'rename'
      ? <form onSubmit={rename}>
          <label htmlFor="rename-habit">Habit name</label>
          <div className="inline-actions">
            <input id="rename-habit" name="name" defaultValue={habit.name} required maxLength={120} autoFocus />
            <button className="button primary" disabled={busy}>{busy ? 'Saving…' : 'Save name'}</button>
            <button className="button secondary" type="button" onClick={cancel} disabled={busy}>Cancel</button>
          </div>
        </form>
      : <>
          <h2>Archive {habit.name}?</h2>
          <p>The habit will move to the archive and its entries will become read-only.</p>
          <div className="inline-actions">
            <button className="button secondary" onClick={cancel} disabled={busy}>Cancel</button>
            <button className="button danger" disabled={busy} onClick={() => void run(async () => {
              await api('/habits/' + habit.id + '/archive', { body: {} })
              navigate('/archive')
            })}>{busy ? 'Archiving…' : 'Archive habit'}</button>
          </div>
        </>}
    {error && <p role="alert" className="error">{error.fields.name?.[0] ?? error.message}</p>}
  </section>
}

export function HabitPage() {
  const calendar = useLoaderData<HabitCalendarData>()
  const { habit } = calendar
  const path = '/habits/' + habit.id
  const legend = [
    { state: 'done', label: 'Done' }, { state: 'missed', label: 'Didn’t do it' },
    { state: 'unlogged', label: 'Unlogged' }, { state: 'before-start', label: 'Before habit started' },
    habit.archivedOn ? { state: 'after-archive', label: 'After archive' } : { state: 'future', label: 'Future date' },
  ]

  return <main className="shell" id="main">
    <Link className="back-link" to={habit.archivedOn ? '/archive' : '/'}>
      <span aria-hidden="true">←</span> {habit.archivedOn ? 'Archive' : 'My habits'}
    </Link>
    <header className="page-heading">
      <div>
        <h1>{habit.name}</h1>
        <p>Started {formatDay(habit.startDate, { dateStyle: 'medium' })}
          {habit.archivedOn && <> <span aria-hidden="true">·</span> Archived {formatDay(habit.archivedOn, { dateStyle: 'medium' })}</>}</p>
      </div>
    </header>
    <section className="panel habit-calendar-panel" aria-labelledby="habit-calendar-title">
      <div className="panel-heading">
        <div><h2 id="habit-calendar-title">Habit calendar</h2><p>{calendar.caption}</p></div>
        <nav className="inline-actions" aria-label="Calendar windows">
          {calendar.earlierStart && <Link className="button secondary" to={withStart(path, calendar.earlierStart)}>Earlier 12 weeks</Link>}
          {calendar.laterStart && <Link className="button secondary" to={withStart(path, calendar.laterStart)}>Later 12 weeks</Link>}
          {calendar.showLatest && <Link className="button secondary" to={path}>Latest 12 weeks</Link>}
        </nav>
      </div>
      <CalendarLayout days={calendar.days} variant="habit" scrollWith={calendar.start}
        renderDay={day => {
          const label = <><time dateTime={day.date}>{Number(day.date.slice(-2))}</time>
            {day.hasNote && <span className="note-dot" aria-hidden="true" />}</>
          const className = 'habit-day ' + day.state + (day.date === calendar.today ? ' today' : '')
          return day.canOpen
            ? <Link className={className} title={day.label} aria-label={day.label}
                to={withStart(path + '/days/' + day.date, calendar.start)}>{label}</Link>
            : <span className={className} title={day.label}>
                <span aria-hidden="true">{label}</span><span className="sr-only">{day.label}</span>
              </span>
        }} />
      <ul className="calendar-legend">
        {legend.map(item => <li key={item.state}><span className={'status-marker ' + item.state} aria-hidden="true" />{item.label}</li>)}
        <li><span className="status-marker note" aria-hidden="true" />Has note</li>
      </ul>
    </section>
    {!habit.archivedOn && <HabitActions key={habit.id} habit={habit} />}
  </main>
}

function DailyEntryForm({ entry, returnTo }: { entry: EntryData; returnTo: string }) {
  const navigate = useNavigate()
  const { busy, error, run } = useMutation()

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const fields = new FormData(event.currentTarget)
    void run(async () => {
      await api('/habits/' + entry.habit.id + '/days/' + entry.date, {
        body: {
          status: fields.get('status') || null,
          note: fields.get('note'),
          original_status: entry.status || null,
          original_note_hash: entry.originalNoteHash,
        },
      })
      navigate(returnTo)
    })
  }

  return <form className="panel entry-form" onSubmit={submit}>
    <fieldset>
      <legend>Daily status</legend>
      <div className="status-options">
        {(['done', 'missed', ''] as DailyStatus[]).map(status => <label key={status}>
          <input type="radio" name="status" value={status} defaultChecked={entry.status === status} />
          <span>{statusLabels[status]}</span>
        </label>)}
      </div>
    </fieldset>
    <div className="field">
      <label htmlFor="note">Note <span className="secondary-text">(optional)</span></label>
      <textarea id="note" name="note" rows={6} defaultValue={entry.note} />
    </div>
    {error && <p className="error" role="alert">{error.fields.status?.[0] ?? error.message}</p>}
    <div className="inline-actions">
      <button className="button primary" disabled={busy}>{busy ? 'Saving…' : 'Save entry'}</button>
      <Link className="button secondary" to={returnTo}>Cancel</Link>
    </div>
  </form>
}

export function DailyEntryPage() {
  const entry = useLoaderData<EntryData>()
  const returnTo = withStart('/habits/' + entry.habit.id, entry.calendarStart)

  return <main className="shell narrow-shell" id="main">
    <Link className="back-link" to={returnTo}><span aria-hidden="true">←</span> {entry.habit.name}</Link>
    <header className="page-heading">
      <div><h1>{formatDay(entry.date)}</h1><p>{entry.readOnly ? 'Archived habit · Read-only entry' : 'Daily entry'}</p></div>
    </header>
    {entry.readOnly
      ? <section className="panel entry-form">
          <p><strong>Daily status</strong><br />{statusLabels[entry.status]}</p>
          <div><strong>Note</strong><p className="read-only-note">{entry.note || 'No note'}</p></div>
        </section>
      : <DailyEntryForm entry={entry} returnTo={returnTo} key={entry.habit.id + ':' + entry.date} />}
  </main>
}

export function ArchivePage() {
  const habits = useLoaderData<Habit[]>()
  return <main className="shell" id="main">
    <header className="page-heading"><div><h1>Archive</h1><p>Habit history you can still revisit.</p></div></header>
    {habits.length > 0 ? <ul className="habit-grid">
      {habits.map(habit => <li className="panel habit-card" key={habit.id}>
        <h2><Link className="habit-link" to={'/habits/' + habit.id}>{habit.name}<span aria-hidden="true">→</span></Link></h2>
        <p>Archived {formatDay(habit.archivedOn!, { dateStyle: 'medium' })}</p>
      </li>)}
    </ul> : <p className="panel empty-state">No archived habits yet.</p>}
  </main>
}
