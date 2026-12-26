import { useState, type FormEvent } from "react";
import { CheckCircle2, Eye, EyeOff, KeyRound } from "lucide-react";
import { Link, useSearchParams } from "react-router-dom";
import { useToast } from "@/components/feedback/ToastContext";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { resetPassword } from "@/features/auth/auth-api";
import { getPasswordStrength } from "@/features/auth/password-utils";
import { ApiError } from "@/lib/api-client";
import { cn } from "@/lib/utils";

export default function ResetPasswordPage() {
  const [searchParams] = useSearchParams();
  const token = searchParams.get("token") ?? "";
  const { notify } = useToast();

  const [newPassword, setNewPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [showNew, setShowNew] = useState(false);
  const [showConfirm, setShowConfirm] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [done, setDone] = useState(false);

  const strength = getPasswordStrength(newPassword);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setErrorMessage(null);

    if (!token) {
      setErrorMessage("Token reset password tidak ditemukan pada tautan.");
      return;
    }
    if (newPassword.length < 8) {
      setErrorMessage("Password baru minimal 8 karakter.");
      return;
    }
    if (newPassword !== confirmPassword) {
      setErrorMessage("Konfirmasi password tidak cocok.");
      return;
    }

    setSubmitting(true);
    try {
      await resetPassword(token, newPassword);
      setDone(true);
      notify("Password berhasil diubah! Silakan masuk.", "success");
    } catch (err) {
      setErrorMessage(
        err instanceof ApiError
          ? err.message
          : "Gagal mereset password. Coba minta tautan baru."
      );
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="flex min-h-screen flex-col items-center justify-center px-4 py-8">
      <Link
        to="/"
        className="mb-6 text-2xl font-extrabold tracking-tight text-primary"
      >
        DateBite
      </Link>

      <Card className="w-full max-w-md p-6">
        {done ? (
          <div className="space-y-4 py-4 text-center">
            <CheckCircle2 className="mx-auto h-10 w-10 text-emerald-500" />
            <div className="space-y-1">
              <h1 className="text-xl font-extrabold">Password Diperbarui!</h1>
              <p className="text-sm text-muted-foreground">
                Silakan masuk kembali ke akun DateBite menggunakan password
                barumu.
              </p>
            </div>
            <Button asChild className="w-full">
              <Link to="/auth">Masuk Sekarang</Link>
            </Button>
          </div>
        ) : (
          <>
            <CardHeader className="text-center">
              <KeyRound className="mx-auto mb-2 h-7 w-7 text-primary" />
              <CardTitle className="text-xl">Buat Password Baru</CardTitle>
              <CardDescription>
                Masukkan password baru untuk mengamankan kembali akun DateBite
                kamu.
              </CardDescription>
            </CardHeader>

            <CardContent>
              {errorMessage && (
                <div className="mb-4 rounded-2xl bg-destructive/10 px-4 py-2.5 text-xs font-medium text-destructive">
                  {errorMessage}
                </div>
              )}

              <form onSubmit={handleSubmit} className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="new-password">Password Baru</Label>
                  <div className="relative">
                    <Input
                      id="new-password"
                      type={showNew ? "text" : "password"}
                      required
                      minLength={8}
                      placeholder="Minimal 8 karakter"
                      className="pr-11"
                      value={newPassword}
                      onChange={(e) => setNewPassword(e.target.value)}
                    />
                    <button
                      type="button"
                      onClick={() => setShowNew((prev) => !prev)}
                      aria-label={
                        showNew ? "Sembunyikan password" : "Tampilkan password"
                      }
                      className="absolute top-1/2 right-3 -translate-y-1/2 cursor-pointer rounded-lg p-1 text-muted-foreground hover:text-foreground"
                    >
                      {showNew ? (
                        <EyeOff className="h-4 w-4" />
                      ) : (
                        <Eye className="h-4 w-4" />
                      )}
                    </button>
                  </div>
                  {newPassword && (
                    <div className="space-y-1 pt-0.5">
                      <div className="grid grid-cols-3 gap-1.5">
                        {[1, 2, 3].map((step) => (
                          <div
                            key={step}
                            className={cn(
                              "h-1.5 rounded-full transition-colors",
                              strength.level >= step
                                ? strength.color
                                : "bg-secondary"
                            )}
                          />
                        ))}
                      </div>
                      <p className="text-[11px] font-medium text-muted-foreground">
                        Kekuatan password:{" "}
                        <span className="font-semibold text-foreground">
                          {strength.label}
                        </span>
                      </p>
                    </div>
                  )}
                </div>

                <div className="space-y-1.5">
                  <Label htmlFor="confirm-new-password">
                    Konfirmasi Password Baru
                  </Label>
                  <div className="relative">
                    <Input
                      id="confirm-new-password"
                      type={showConfirm ? "text" : "password"}
                      required
                      minLength={8}
                      placeholder="Ketik ulang password baru"
                      className="pr-11"
                      value={confirmPassword}
                      onChange={(e) => setConfirmPassword(e.target.value)}
                    />
                    <button
                      type="button"
                      onClick={() => setShowConfirm((prev) => !prev)}
                      aria-label={
                        showConfirm
                          ? "Sembunyikan konfirmasi password"
                          : "Tampilkan konfirmasi password"
                      }
                      className="absolute top-1/2 right-3 -translate-y-1/2 cursor-pointer rounded-lg p-1 text-muted-foreground hover:text-foreground"
                    >
                      {showConfirm ? (
                        <EyeOff className="h-4 w-4" />
                      ) : (
                        <Eye className="h-4 w-4" />
                      )}
                    </button>
                  </div>
                </div>

                <Button type="submit" className="w-full" disabled={submitting}>
                  {submitting ? "Menyimpan..." : "Simpan Password Baru"}
                </Button>

                <div className="text-center">
                  <Link
                    to="/auth"
                    className="text-xs font-medium text-muted-foreground hover:text-primary"
                  >
                    Kembali ke halaman Masuk
                  </Link>
                </div>
              </form>
            </CardContent>
          </>
        )}
      </Card>
    </div>
  );
}
