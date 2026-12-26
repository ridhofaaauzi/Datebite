import { useState, type FormEvent } from "react";
import { Eye, EyeOff } from "lucide-react";
import { Link, Navigate, useLocation, useNavigate } from "react-router-dom";
import { useToast } from "@/components/feedback/ToastContext";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { forgotPassword } from "@/features/auth/auth-api";
import { useAuth } from "@/features/auth/AuthContext";
import { getPasswordStrength } from "@/features/auth/password-utils";
import { ApiError } from "@/lib/api-client";
import { cn } from "@/lib/utils";

export default function AuthPage() {
  const { isAuthenticated, login, register } = useAuth();
  const { notify } = useToast();
  const navigate = useNavigate();
  const location = useLocation();
  const redirectTo =
    (location.state as { from?: string } | null)?.from ?? "/dashboard";

  const [loginEmail, setLoginEmail] = useState("");
  const [loginPassword, setLoginPassword] = useState("");
  const [showLoginPassword, setShowLoginPassword] = useState(false);

  const [regName, setRegName] = useState("");
  const [regEmail, setRegEmail] = useState("");
  const [regPassword, setRegPassword] = useState("");
  const [regConfirmPassword, setRegConfirmPassword] = useState("");
  const [showRegPassword, setShowRegPassword] = useState(false);
  const [showRegConfirm, setShowRegConfirm] = useState(false);

  const [submitting, setSubmitting] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});

  const [forgotEmail, setForgotEmail] = useState("");
  const [forgotSubmitting, setForgotSubmitting] = useState(false);
  const [forgotResult, setForgotResult] = useState<{
    message: string;
    devResetUrl?: string;
  } | null>(null);
  const [forgotError, setForgotError] = useState<string | null>(null);

  if (isAuthenticated) {
    return <Navigate to={redirectTo} replace />;
  }

  const strength = getPasswordStrength(regPassword);

  const handleLogin = async (e: FormEvent) => {
    e.preventDefault();
    setErrorMessage(null);
    setFieldErrors({});
    setSubmitting(true);
    try {
      await login({ email: loginEmail, password: loginPassword });
      notify("Berhasil masuk! Selamat datang kembali.", "success");
      navigate(redirectTo, { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMessage(err.message);
        setFieldErrors(err.fields ?? {});
      } else {
        setErrorMessage("Gagal terhubung ke server. Coba lagi.");
      }
    } finally {
      setSubmitting(false);
    }
  };

  const handleRegister = async (e: FormEvent) => {
    e.preventDefault();
    setErrorMessage(null);
    setFieldErrors({});

    if (regPassword !== regConfirmPassword) {
      setFieldErrors({
        confirmPassword: "Konfirmasi password tidak cocok",
      });
      return;
    }

    setSubmitting(true);
    try {
      await register({
        fullName: regName,
        email: regEmail,
        password: regPassword,
      });
      notify("Akun berhasil dibuat! Yuk mulai DateBite.", "success");
      navigate("/dashboard", { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setErrorMessage(err.message);
        setFieldErrors(err.fields ?? {});
      } else {
        setErrorMessage("Gagal terhubung ke server. Coba lagi.");
      }
    } finally {
      setSubmitting(false);
    }
  };

  const handleForgotSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setForgotError(null);
    setForgotResult(null);
    setForgotSubmitting(true);
    try {
      const res = await forgotPassword(forgotEmail);
      setForgotResult(res);
    } catch (err) {
      setForgotError(
        err instanceof ApiError
          ? err.message
          : "Gagal memproses permintaan reset password"
      );
    } finally {
      setForgotSubmitting(false);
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
        <CardHeader className="text-center">
          <CardTitle className="text-xl">Mulai Pilih Makanan Berdua</CardTitle>
          <CardDescription>
            Masuk ke akunmu atau daftar baru dalam beberapa detik.
          </CardDescription>
        </CardHeader>

        <CardContent>
          <Tabs
            defaultValue="login"
            onValueChange={() => {
              setErrorMessage(null);
              setFieldErrors({});
            }}
          >
            <TabsList className="grid w-full grid-cols-2">
              <TabsTrigger value="login">Masuk</TabsTrigger>
              <TabsTrigger value="register">Daftar</TabsTrigger>
            </TabsList>

            {errorMessage && (
              <div className="mt-4 rounded-2xl bg-destructive/10 px-4 py-2.5 text-xs font-medium text-destructive">
                {errorMessage}
              </div>
            )}

            <TabsContent value="login">
              <form onSubmit={handleLogin} className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="login-email">Email</Label>
                  <Input
                    id="login-email"
                    type="email"
                    required
                    placeholder="kamu@email.com"
                    value={loginEmail}
                    onChange={(e) => setLoginEmail(e.target.value)}
                  />
                  {fieldErrors.email && (
                    <p className="text-xs text-destructive">
                      {fieldErrors.email}
                    </p>
                  )}
                </div>

                <div className="space-y-1.5">
                  <div className="flex items-center justify-between">
                    <Label htmlFor="login-password">Password</Label>
                    <Dialog
                      onOpenChange={(open) => {
                        if (open) {
                          setForgotEmail(loginEmail);
                          setForgotError(null);
                          setForgotResult(null);
                        }
                      }}
                    >
                      <DialogTrigger asChild>
                        <button
                          type="button"
                          className="cursor-pointer text-xs font-semibold text-primary hover:underline"
                        >
                          Lupa password?
                        </button>
                      </DialogTrigger>
                      <DialogContent>
                        <DialogHeader>
                          <DialogTitle>Reset Password</DialogTitle>
                          <DialogDescription>
                            Masukkan email akunmu. Kami akan mengirimkan tautan
                            untuk membuat password baru (berlaku 30 menit).
                          </DialogDescription>
                        </DialogHeader>
                        <form
                          onSubmit={handleForgotSubmit}
                          className="space-y-4"
                        >
                          <div className="space-y-1.5">
                            <Label htmlFor="forgot-email">Email</Label>
                            <Input
                              id="forgot-email"
                              type="email"
                              required
                              placeholder="kamu@email.com"
                              value={forgotEmail}
                              onChange={(e) => setForgotEmail(e.target.value)}
                            />
                          </div>

                          {forgotError && (
                            <p className="rounded-xl bg-destructive/10 px-3 py-2 text-xs text-destructive">
                              {forgotError}
                            </p>
                          )}

                          {forgotResult && (
                            <div className="space-y-2 rounded-2xl bg-accent/60 p-3 text-xs">
                              <p className="font-medium text-foreground">
                                {forgotResult.message}
                              </p>
                              {forgotResult.devResetUrl && (
                                <p className="text-muted-foreground">
                                  Mode Dev (SMTP belum diatur):{" "}
                                  <a
                                    href={forgotResult.devResetUrl}
                                    className="font-semibold text-primary underline break-all"
                                  >
                                    Buka tautan reset sekarang
                                  </a>
                                </p>
                              )}
                            </div>
                          )}

                          <Button
                            type="submit"
                            className="w-full"
                            disabled={forgotSubmitting}
                          >
                            {forgotSubmitting
                              ? "Mengirim..."
                              : "Kirim Tautan Reset"}
                          </Button>
                        </form>
                      </DialogContent>
                    </Dialog>
                  </div>
                  <div className="relative">
                    <Input
                      id="login-password"
                      type={showLoginPassword ? "text" : "password"}
                      required
                      placeholder="Minimal 8 karakter"
                      className="pr-11"
                      value={loginPassword}
                      onChange={(e) => setLoginPassword(e.target.value)}
                    />
                    <button
                      type="button"
                      onClick={() => setShowLoginPassword((prev) => !prev)}
                      aria-label={
                        showLoginPassword
                          ? "Sembunyikan password"
                          : "Tampilkan password"
                      }
                      className="absolute top-1/2 right-3 -translate-y-1/2 cursor-pointer rounded-lg p-1 text-muted-foreground transition-colors hover:text-foreground"
                    >
                      {showLoginPassword ? (
                        <EyeOff className="h-4 w-4" />
                      ) : (
                        <Eye className="h-4 w-4" />
                      )}
                    </button>
                  </div>
                  {fieldErrors.password && (
                    <p className="text-xs text-destructive">
                      {fieldErrors.password}
                    </p>
                  )}
                </div>

                <Button type="submit" className="w-full" disabled={submitting}>
                  {submitting ? "Memproses..." : "Masuk"}
                </Button>
              </form>
            </TabsContent>

            <TabsContent value="register">
              <form onSubmit={handleRegister} className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="reg-name">Nama Lengkap</Label>
                  <Input
                    id="reg-name"
                    type="text"
                    required
                    placeholder="Contoh: Nadia Putri"
                    value={regName}
                    onChange={(e) => setRegName(e.target.value)}
                  />
                  {fieldErrors.fullName && (
                    <p className="text-xs text-destructive">
                      {fieldErrors.fullName}
                    </p>
                  )}
                </div>

                <div className="space-y-1.5">
                  <Label htmlFor="reg-email">Email</Label>
                  <Input
                    id="reg-email"
                    type="email"
                    required
                    placeholder="kamu@email.com"
                    value={regEmail}
                    onChange={(e) => setRegEmail(e.target.value)}
                  />
                  {fieldErrors.email && (
                    <p className="text-xs text-destructive">
                      {fieldErrors.email}
                    </p>
                  )}
                </div>

                <div className="space-y-1.5">
                  <Label htmlFor="reg-password">Password</Label>
                  <div className="relative">
                    <Input
                      id="reg-password"
                      type={showRegPassword ? "text" : "password"}
                      required
                      minLength={8}
                      placeholder="Minimal 8 karakter"
                      className="pr-11"
                      value={regPassword}
                      onChange={(e) => setRegPassword(e.target.value)}
                    />
                    <button
                      type="button"
                      onClick={() => setShowRegPassword((prev) => !prev)}
                      aria-label={
                        showRegPassword
                          ? "Sembunyikan password"
                          : "Tampilkan password"
                      }
                      className="absolute top-1/2 right-3 -translate-y-1/2 cursor-pointer rounded-lg p-1 text-muted-foreground transition-colors hover:text-foreground"
                    >
                      {showRegPassword ? (
                        <EyeOff className="h-4 w-4" />
                      ) : (
                        <Eye className="h-4 w-4" />
                      )}
                    </button>
                  </div>
                  {regPassword && (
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
                  {fieldErrors.password && (
                    <p className="text-xs text-destructive">
                      {fieldErrors.password}
                    </p>
                  )}
                </div>

                <div className="space-y-1.5">
                  <Label htmlFor="reg-confirm-password">
                    Konfirmasi Password
                  </Label>
                  <div className="relative">
                    <Input
                      id="reg-confirm-password"
                      type={showRegConfirm ? "text" : "password"}
                      required
                      minLength={8}
                      placeholder="Ketik ulang passwordmu"
                      className="pr-11"
                      value={regConfirmPassword}
                      onChange={(e) => setRegConfirmPassword(e.target.value)}
                    />
                    <button
                      type="button"
                      onClick={() => setShowRegConfirm((prev) => !prev)}
                      aria-label={
                        showRegConfirm
                          ? "Sembunyikan konfirmasi password"
                          : "Tampilkan konfirmasi password"
                      }
                      className="absolute top-1/2 right-3 -translate-y-1/2 cursor-pointer rounded-lg p-1 text-muted-foreground transition-colors hover:text-foreground"
                    >
                      {showRegConfirm ? (
                        <EyeOff className="h-4 w-4" />
                      ) : (
                        <Eye className="h-4 w-4" />
                      )}
                    </button>
                  </div>
                  {fieldErrors.confirmPassword && (
                    <p className="text-xs text-destructive">
                      {fieldErrors.confirmPassword}
                    </p>
                  )}
                </div>

                <Button type="submit" className="w-full" disabled={submitting}>
                  {submitting ? "Mendaftar..." : "Buat Akun"}
                </Button>
              </form>
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>
    </div>
  );
}
