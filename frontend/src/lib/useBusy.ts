import { useCallback, useRef, useState } from "react"

export function useBusy() {
  const inFlight = useRef(false)
  const [busy, setBusy] = useState(false)

  const run = useCallback(async (fn: () => Promise<void>) => {
    if (inFlight.current) return
    inFlight.current = true
    setBusy(true)
    try {
      await fn()
    } finally {
      inFlight.current = false
      setBusy(false)
    }
  }, [])

  return { busy, run }
}
