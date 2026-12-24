import Link from "next/link";
import { AuthCard } from "@/components/auth/auth-card";
import { LoginForm } from "@/components/auth/login-form";

export default function LoginPage() {
  return (
    <AuthCard title="Granata" description="Log in to your account.">
      <div className="flex flex-col gap-4">
        <LoginForm />
        <p className="text-sm text-muted-foreground">
          Have an invitation?{" "}
          <Link href="/register" className="underline">
            Create an account
          </Link>
        </p>
      </div>
    </AuthCard>
  );
}
