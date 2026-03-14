import LoginButton from "@/src/components/LoginButton"
import LogoutButton from "@/src/components/LogoutButton"
import Projects from "@/src/components/Projects"
import Profile from "@/src/components/Profile"
import { auth0 } from "@/src/lib/auth0"

export default async function Home() {
  const session = await auth0.getSession()

  if (!session) {
    return (
      <>
        <h1>Welcome</h1>
        <LoginButton />
      </>
    )
  }

  return (
    <>
      <Profile />
      <Projects />
      <LogoutButton />
    </>
  )
}
