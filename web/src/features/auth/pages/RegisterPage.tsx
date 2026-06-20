import { AuthShell } from '../components/AuthShell'
import { RegisterForm } from '../components/RegisterForm'

export function RegisterPage() {
  return (
    <AuthShell title="Create your account" subtitle="Set up your firm's Ledgerly workspace">
      <RegisterForm />
    </AuthShell>
  )
}
