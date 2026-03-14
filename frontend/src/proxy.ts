import type { NextRequest } from "next/server"
import { auth0 } from "@/src/lib/auth0"

// This runs on all matched requests
export async function proxy(request: NextRequest) {
  // Auth0 will handle session checks automatically
  return auth0.middleware(request)
}

// Only match routes you want protected
export const config = {
  matcher: ["/((?!_next/static|_next/image|favicon.ico|sitemap.xml|robots.txt).*)"],
}
