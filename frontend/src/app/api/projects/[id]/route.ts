export const runtime = "nodejs"

import { auth0 } from "@/src/lib/auth0"

const API_URL = process.env.API_URL || "http://backend:8080"

export async function GET(req: Request, { params }: { params: { id: string } }) {
  const { token } = await auth0.getAccessToken()

  const res = await fetch(`${API_URL}/projects/${params.id}`, {
    headers: {
      Authorization: `Bearer ${token}`,
    },
  })

  return Response.json(await res.json())
}

export async function PUT(req: Request, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params
  const { token } = await auth0.getAccessToken()
  const body = await req.json()

  const res = await fetch(`${API_URL}/projects/${id}`, {
    method: "PUT",
    headers: {
      Authorization: `Bearer ${token}`,
      "Content-Type": "application/json",
    },
    body: JSON.stringify(body),
  })

  return new Response(res.body, { status: res.status })
}

export async function DELETE(req: Request, context: { params: Promise<{ id: string }> }) {
  const { id } = await context.params
  const { token } = await auth0.getAccessToken()

  const res = await fetch(`${API_URL}/projects/${id}`, {
    method: "DELETE",
    headers: {
      Authorization: `Bearer ${token}`,
    },
  })

  console.log("BACKEND DELETE RESPONSE:", res.status)

  if (res.status === 204) {
    return new Response(null, { status: 204 })
  }

  const text = await res.text()
  return new Response(text, { status: res.status })
}
