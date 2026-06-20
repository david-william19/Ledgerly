import { AuthShell } from '../components/AuthShell'
import { LoginForm } from '../components/LoginForm'

export function LoginPage() {
  return (
    <AuthShell title="Welcome back" subtitle="Sign in to your Ledgerly workspace">
      <LoginForm />
    </AuthShell>
  )
}
