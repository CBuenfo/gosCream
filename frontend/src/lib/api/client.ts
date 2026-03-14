export async function apiFetch<T>(path: string, options?: RequestInit): Promise<T> {
  const base = typeof window === "undefined" ? process.env.APP_BASE_URL : ""

  const res = await fetch(`${base}/api${path}`, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...(options?.headers || {}),
    },
  })

  if (!res.ok) {
    const text = await res.text()
    throw new Error(`API ${res.status}: ${text}`)
  }

  // Handle 204 (No Content)
  if (res.status === 204) {
    return undefined as T
  }

  const text = await res.text()

  // Handle empty responses safely
  if (!text) {
    return undefined as T
  }

  return JSON.parse(text)
}
