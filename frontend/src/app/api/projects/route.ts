export const runtime = "nodejs"

import { auth0 } from "@/src/lib/auth0"

const API_URL = process.env.API_URL || "http://backend:8080"

export async function GET() {
  const { token } = await auth0.getAccessToken()

  const res = await fetch(`${API_URL}/projects`, {
    headers: {
      Authorization: `Bearer ${token}`,
    },
  })

  return new Response(await res.text(), { status: res.status })
}

export async function POST(req: Request) {
  const token = await auth0.getAccessToken()
  const body = await req.json()

  const res = await fetch(`${API_URL}/projects`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${token.token}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify(body),
  })

  const data = await res.json()

  return Response.json(data)
}
