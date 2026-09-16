export function short(s?: string | null, n = 6): string {
  if (!s) return "—"
  if (s.length <= n * 2 + 3) return s
  return `${s.slice(0, n + 2)}…${s.slice(-n)}`
}

export function ts(s?: string | null): string {
  if (!s) return "—"
  try {
    return new Date(s).toLocaleString()
  } catch {
    return s
  }
}
