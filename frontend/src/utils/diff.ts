export function changedKeys(
  before: Record<string, unknown> | null | undefined,
  after: Record<string, unknown> | null | undefined
): string[] {
  const keys = new Set([...Object.keys(before || {}), ...Object.keys(after || {})])
  return [...keys].filter((key) => JSON.stringify(before?.[key]) !== JSON.stringify(after?.[key]))
}

export function jsonLines(value: unknown): string[] {
  if (value === null || value === undefined) return ['—']
  try {
    return JSON.stringify(value, null, 2).split('\n')
  } catch {
    return [String(value)]
  }
}

export function lineMatchesKey(line: string, keys: string[]): boolean {
  return keys.some((key) => line.includes(`"${key}":`))
}
