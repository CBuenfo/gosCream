import type { NextRequest } from "next/server"
import { auth0 } from "./src/lib/auth0"

export async function middleware(req: NextRequest) {
  return auth0.middleware(req)
}

export const config = {
  matcher: ["/api/:path*", "/((?!_next/static|_next/image|favicon.ico).*)"],
}
