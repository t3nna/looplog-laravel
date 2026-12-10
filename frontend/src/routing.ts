import { useState } from 'react'
import { redirect, useLocation, useNavigate, type LoaderFunctionArgs } from 'react-router-dom'
import { api, ApiError } from './api'

function loginPath(url: URL, expired = false) {
  const query = new URLSearchParams({ next: url.pathname + url.search })
  if (expired) query.set('expired', '1')
  return '/login?' + query
}

export const protectedLoader = <T>(path: (args: LoaderFunctionArgs) => string) =>
  async (args: LoaderFunctionArgs) => {
    try {
      return await api<T>(path(args), { signal: args.request.signal })
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) throw redirect(loginPath(new URL(args.request.url)))
      throw error
    }
  }

export function useMutation() {
  const location = useLocation()
  const navigate = useNavigate()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<ApiError | null>(null)

  async function run(action: () => Promise<void>) {
    setBusy(true)
    setError(null)
    try {
      await action()
    } catch (failure) {
      if (failure instanceof ApiError && failure.status === 401) {
        navigate(loginPath(new URL(location.pathname + location.search, window.location.origin), true), { replace: true })
      } else {
        setError(failure instanceof ApiError ? failure : new ApiError(0, 'Something went wrong. Try again.'))
      }
    } finally {
      setBusy(false)
    }
  }

  return { busy, error, run, clearError: () => setError(null) }
}
