import type { Metadata } from "next"
import { Auth0Provider } from "@auth0/nextjs-auth0/client"
import QueryProvider from "@/src/providers/QueryProvider"
import "./globals.css"

export const metadata: Metadata = {
  title: "Auth0 Next.js App",
  description: "Next.js app with Auth0 authentication",
}

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <Auth0Provider>
          <QueryProvider>{children}</QueryProvider>
        </Auth0Provider>
      </body>
    </html>
  )
}
