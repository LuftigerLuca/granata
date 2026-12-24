import Link from "next/link";
import { AuthCard } from "@/components/auth/auth-card";
import { RegisterForm } from "@/components/auth/register-form";

export default function RegisterPage() {
  return (
    <AuthCard
      title="Create an account"
      description="Granata is invitation-only. Enter your invitation code."
    >
      <div className="flex flex-col gap-4">
        <RegisterForm />
        <p className="text-sm text-muted-foreground">
          Already registered?{" "}
          <Link href="/login" className="underline">
            Log in
          </Link>
        </p>
      </div>
    </AuthCard>
  );
}
