import { AuthCard } from "@/components/auth/auth-card";
import { ResetPasswordForm } from "@/components/auth/reset-password-form";

export default function ResetPasswordPage() {
  return (
    <AuthCard
      title="New password"
      description="An admin sent you this link. It works once and for 24 hours."
    >
      <ResetPasswordForm />
    </AuthCard>
  );
}
