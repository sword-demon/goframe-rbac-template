const MAX_NAME_LENGTH = 40

function normalize(value: string): string {
  return value.trim().replace(/\s+/g, ' ')
}

export function buildGreeting(name: string): string {
  const normalized = normalize(name)
  const safe =
    normalized.length > MAX_NAME_LENGTH
      ? normalized.slice(0, MAX_NAME_LENGTH) + '…'
      : normalized
  return 'Hello, ' + (safe || 'stranger') + '!'
}
