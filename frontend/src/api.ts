export type DailyStatus = '' | 'done' | 'missed'

export const statusLabels = {
  '': 'Unlogged',
  done: 'Done',
  missed: 'Didn’t do it',
} satisfies Record<DailyStatus, string>

export interface Habit {
  id: string
  name: string
  startDate: string
  archivedOn: string | null
}

export interface HabitCard extends Habit {
  todayStatus: DailyStatus
  canMarkToday: boolean
}

export interface ActivityDay {
  date: string
  done: number
  tracked: number
}

export interface ActivityHabit {
  id: string
  name: string
  status: DailyStatus
}

export interface DashboardData {
  today: string
  habits: HabitCard[]
  activity: ActivityDay[]
}

export interface CalendarDay {
  date: string
  label: string
  state: 'done' | 'missed' | 'unlogged' | 'before-start' | 'after-archive' | 'future'
  canOpen: boolean
  hasNote: boolean
}

export interface HabitCalendarData {
  habit: Habit
  today: string
  days: CalendarDay[]
  caption: string
  start: string
  earlierStart: string
  laterStart: string
  showLatest: boolean
}

export interface EntryData {
  habit: Habit
  date: string
  calendarStart: string
  status: DailyStatus
  note: string
  originalNoteHash: string
  readOnly: boolean
}

export class ApiError extends Error {
  constructor(public status: number, message: string, public fields: Record<string, string[]> = {}) {
    super(message)
  }
}

export async function api<T>(
  path: string,
  options: { signal?: AbortSignal; body?: object } = {},
): Promise<T> {
  const { signal, body } = options
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (body !== undefined) headers['Content-Type'] = 'application/json'

  let response: Response
  try {
    response = await fetch('/api' + path, {
      method: body === undefined ? 'GET' : 'POST',
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal,
    })
  } catch (error) {
    if (signal?.aborted) throw error
    throw new ApiError(0, 'Couldn’t connect to Looplog. Try again.')
  }

  if (!response.ok) {
    const data = await response.json().catch(() => ({}))
    const message = response.status >= 500
      ? 'Looplog couldn’t complete the request. Try again.'
      : response.status === 429
        ? 'Too many sign-in attempts. Wait a minute and try again.'
        : data.message || 'Looplog couldn’t complete the request.'
    throw new ApiError(response.status, message, data.errors)
  }
  if (response.status === 204) return undefined as T
  return response.json()
}

export const dayInUTC = (value: string) => new Date(value + 'T00:00:00Z')

export function formatDay(value: string, options: Intl.DateTimeFormatOptions = { dateStyle: 'full' }) {
  return new Intl.DateTimeFormat('en', { ...options, timeZone: 'UTC' }).format(dayInUTC(value))
}

export const withStart = (path: string, start: string) => start ? path + '?start=' + encodeURIComponent(start) : path
