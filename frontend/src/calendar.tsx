import { useLayoutEffect, useRef, useState, type CSSProperties, type KeyboardEvent, type ReactNode } from 'react'
import { dayInUTC, formatDay, type ActivityDay as Day } from './api'

const weekdays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun']

function CalendarLayout<T extends { date: string }>({
  days, variant, scrollWith, renderDay,
}: {
  days: T[]
  variant: 'activity' | 'habit'
  scrollWith?: string
  renderDay: (day: T, index: number) => ReactNode
}) {
  const viewport = useRef<HTMLDivElement>(null)
  const offset = (dayInUTC(days[0].date).getUTCDay() + 6) % 7
  const weeks = Math.ceil((days.length + offset) / 7)
  const months = new Map<number, string>()
  days.forEach(({ date }, index) => {
    if (index === 0 || date.endsWith('-01')) {
      const col = Math.floor((index + offset) / 7) + 1
      if (months.has(1) && col < 4) months.delete(1)
      months.set(col, formatDay(date, { month: 'short' }))
    }
  })

  useLayoutEffect(() => {
    const element = viewport.current
    if (!scrollWith || !element) return

    let rightEdge = element.scrollWidth - element.clientWidth
    element.scrollLeft = rightEdge
    const observer = new ResizeObserver(() => {
      const nextRightEdge = element.scrollWidth - element.clientWidth
      if (nextRightEdge > rightEdge && element.scrollLeft >= rightEdge - 1) {
        element.scrollLeft = nextRightEdge
      }
      rightEdge = nextRightEdge
    })
    observer.observe(element)
    return () => observer.disconnect()
  }, [scrollWith])

  return <div className={'calendar-layout ' + variant + '-calendar'} style={{ '--weeks': weeks } as CSSProperties}>
    <div className="calendar-weekdays" aria-hidden="true">
      {weekdays.map(day => <span key={day}>{day}</span>)}
    </div>
    <div className="calendar-viewport" ref={viewport}>
      <div className="calendar-months" aria-hidden="true">
        {[...months].map(([column, month]) =>
          <span key={column} style={{ gridColumn: column }}>{month}</span>)}
      </div>
      <div className="calendar-grid">
        {days.map((day, index) => {
          const position = index + offset
          return <div key={day.date} className="calendar-cell"
            style={{ gridColumn: Math.floor(position / 7) + 1, gridRow: position % 7 + 1 }}>
            {renderDay(day, index)}
          </div>
        })}
      </div>
    </div>
  </div>
}

export { CalendarLayout }

function activityLevel(day: Day) {
  if (!day.tracked) return 'none'
  if (!day.done) return '0'
  return String(Math.ceil(4 * day.done / day.tracked))
}

export const activityCount = (day: Day) => !day.tracked
  ? 'No habits tracked'
  : `${day.done} of ${day.tracked} ${day.tracked === 1 ? 'habit' : 'habits'} done`

export function ActivityGrid({ days, selected, select }: {
  days: Day[]
  selected: string
  select: (date: string) => void
}) {
  const [focusDate, setFocusDate] = useState('')
  const focusDay = days.some(day => day.date === focusDate) ? focusDate : selected
  const buttons = useRef(new Map<string, HTMLButtonElement>())

  function onKey(event: KeyboardEvent<HTMLButtonElement>, index: number) {
    const delta = { ArrowUp: -1, ArrowDown: 1, ArrowLeft: -7, ArrowRight: 7 } as Record<string, number>
    let next: number
    if (event.key === 'Home') next = 0
    else if (event.key === 'End') next = days.length - 1
    else if (event.key in delta) next = Math.min(days.length - 1, Math.max(0, index + delta[event.key]))
    else return

    event.preventDefault()
    const date = days[next].date
    setFocusDate(date)
    buttons.current.get(date)?.focus()
  }

  return <CalendarLayout days={days} variant="activity" scrollWith={days.at(-1)?.date}
    renderDay={(day, index) => {
      const label = `${formatDay(day.date)} · ${activityCount(day)}`
      return <button type="button" className="activity-day" data-level={activityLevel(day)}
        aria-label={label} title={label} aria-pressed={day.date === selected}
        tabIndex={day.date === focusDay ? 0 : -1}
        ref={node => {
          if (node) buttons.current.set(day.date, node)
          else buttons.current.delete(day.date)
        }}
        onKeyDown={event => onKey(event, index)}
        onClick={() => { setFocusDate(day.date); select(day.date) }} />
    }}
  />
}
