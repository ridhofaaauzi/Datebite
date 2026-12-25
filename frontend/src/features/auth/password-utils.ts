export interface PasswordStrength {
  level: 0 | 1 | 2 | 3;
  label: string;
  color: string;
}

export function getPasswordStrength(password: string): PasswordStrength {
  if (!password) return { level: 0, label: "", color: "bg-secondary" };
  let score = 0;
  if (password.length >= 8) score++;
  if (/[A-Z]/.test(password) && /[a-z]/.test(password)) score++;
  if (/[0-9]/.test(password) || /[^A-Za-z0-9]/.test(password)) score++;

  if (score <= 1) return { level: 1, label: "Lemah", color: "bg-destructive" };
  if (score === 2) return { level: 2, label: "Sedang", color: "bg-amber-500" };
  return { level: 3, label: "Kuat", color: "bg-emerald-500" };
}
