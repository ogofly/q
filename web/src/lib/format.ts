export function dateLabel(ms: number): string {
  const date = new Date(ms)
  const today = new Date()
  const sameDay =
    date.getFullYear() === today.getFullYear() &&
    date.getMonth() === today.getMonth() &&
    date.getDate() === today.getDate()
  if (sameDay) {
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }
  return date.toLocaleDateString('zh-CN', { month: 'numeric', day: 'numeric' })
}

export function fullDate(ms: number): string {
  return new Date(ms).toLocaleString('zh-CN', {
    year: 'numeric',
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// Black or white, whichever contrasts more with the background. One of them is
// always at least 4.58:1, so the 4.5:1 requirement holds for any #RRGGBB.
export function onColor(hex?: string): string | undefined {
  if (!hex) return undefined
  const rgb = hex.replace('#', '')
  const channel = (v: number) => {
    const c = v / 255
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  }
  const r = channel(parseInt(rgb.slice(0, 2), 16))
  const g = channel(parseInt(rgb.slice(2, 4), 16))
  const b = channel(parseInt(rgb.slice(4, 6), 16))
  const luminance = 0.2126 * r + 0.7152 * g + 0.0722 * b
  const black = (luminance + 0.05) / 0.05
  const white = 1.05 / (luminance + 0.05)
  return black >= white ? '#111827' : '#ffffff'
}

export async function copyText(value: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(value)
    return true
  } catch {
    return false
  }
}
