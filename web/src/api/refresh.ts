export function createTokenRefresher(
  refresh: () => Promise<string>
): () => Promise<string> {
  let pending: Promise<string> | null = null
  return () => {
    if (!pending) {
      pending = refresh().finally(() => {
        pending = null
      })
    }
    return pending
  }
}
