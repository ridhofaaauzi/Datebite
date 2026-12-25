import { useEffect, useRef, useState, type ChangeEvent, type FormEvent } from "react";
import { useMutation } from "@tanstack/react-query";
import { Camera, Flame, Save, User as UserIcon } from "lucide-react";
import { useToast } from "@/components/feedback/ToastContext";
import { Badge } from "@/components/ui/badge";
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
import { Slider } from "@/components/ui/slider";
import {
  updateProfile,
  uploadProfileAvatar,
} from "@/features/auth/auth-api";
import { useAuth } from "@/features/auth/AuthContext";
import { ApiError } from "@/lib/api-client";

const spiceLabels = [
  "Tidak Pedas",
  "Sedikit Pedas",
  "Pedas Sedang",
  "Suka Pedas!",
] as const;

export default function ProfilePage() {
  const { user, setUser } = useAuth();
  const { notify } = useToast();
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const [fullName, setFullName] = useState(user?.fullName ?? "");
  const [avatarUrl, setAvatarUrl] = useState(user?.avatarUrl ?? "");
  const [spiceTolerance, setSpiceTolerance] = useState<0 | 1 | 2 | 3>(
    user?.spiceTolerance ?? 1
  );

  useEffect(() => {
    if (!user) return;
    setFullName(user.fullName);
    setAvatarUrl(user.avatarUrl ?? "");
    setSpiceTolerance(user.spiceTolerance);
  }, [user]);

  const mutation = useMutation({
    mutationFn: () =>
      updateProfile({
        fullName: fullName.trim(),
        avatarUrl: avatarUrl.trim() ? avatarUrl.trim() : null,
        spiceTolerance,
      }),
    onSuccess: (res) => {
      setUser(res.user);
      notify("Profil berhasil diperbarui!", "success");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal memperbarui profil",
        "error"
      );
    },
  });

  const avatarMutation = useMutation({
    mutationFn: (file: File) => uploadProfileAvatar(file),
    onSuccess: (res) => {
      setUser(res.user);
      setAvatarUrl(res.user.avatarUrl ?? "");
      notify("Foto profil berhasil diunggah!", "success");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal mengunggah foto profil",
        "error"
      );
    },
  });

  const handleFileChange = (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    if (file.size > 2 * 1024 * 1024) {
      notify("Ukuran foto maksimal 2 MB.", "error");
      return;
    }
    avatarMutation.mutate(file);
    e.target.value = "";
  };

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!fullName.trim()) {
      notify("Nama lengkap tidak boleh kosong", "error");
      return;
    }
    mutation.mutate();
  };

  const initials = (fullName || user?.fullName || "DB")
    .split(" ")
    .map((part) => part[0])
    .join("")
    .slice(0, 2)
    .toUpperCase();

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold">Profil Pengguna</h1>
        <p className="text-sm text-muted-foreground">
          Ubah nama tampilan, unggah foto profil, dan atur toleransi pedasmu.
        </p>
      </div>

      <Card className="max-w-xl p-6">
        <CardHeader>
          <div className="flex flex-wrap items-center gap-4">
            {avatarUrl.trim() ? (
              <img
                src={avatarUrl}
                alt={fullName}
                className="h-16 w-16 rounded-full border-2 border-primary/40 object-cover"
              />
            ) : (
              <div className="flex h-16 w-16 items-center justify-center rounded-full bg-accent text-xl font-extrabold text-primary">
                {initials || <UserIcon className="h-7 w-7" />}
              </div>
            )}
            <div className="flex-1">
              <CardTitle>{fullName || user?.fullName}</CardTitle>
              <CardDescription>{user?.email}</CardDescription>
              <div className="mt-2">
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/jpeg,image/png,image/webp,image/gif"
                  onChange={handleFileChange}
                  className="hidden"
                />
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={avatarMutation.isPending}
                  onClick={() => fileInputRef.current?.click()}
                >
                  <Camera className="h-3.5 w-3.5 text-primary" />
                  {avatarMutation.isPending
                    ? "Mengunggah..."
                    : "Unggah Foto (Maks 2 MB)"}
                </Button>
              </div>
            </div>
          </div>
        </CardHeader>

        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-5">
            <div className="space-y-1.5">
              <Label htmlFor="profile-name">Nama Lengkap</Label>
              <Input
                id="profile-name"
                value={fullName}
                onChange={(e) => setFullName(e.target.value)}
                placeholder="Nama lengkapmu"
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label htmlFor="profile-avatar">
                Atau URL Foto Profil (Opsional)
              </Label>
              <Input
                id="profile-avatar"
                type="url"
                value={avatarUrl}
                onChange={(e) => setAvatarUrl(e.target.value)}
                placeholder="https://contoh.com/foto.jpg"
              />
            </div>

            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <Label className="flex items-center gap-1.5">
                  <Flame className="h-4 w-4 text-primary" />
                  Toleransi Pedas
                </Label>
                <Badge variant="solid">{spiceLabels[spiceTolerance]}</Badge>
              </div>
              <Slider
                min={0}
                max={3}
                step={1}
                value={[spiceTolerance]}
                onValueChange={([val]) =>
                  setSpiceTolerance((val ?? 1) as 0 | 1 | 2 | 3)
                }
              />
              <div className="flex justify-between text-xs text-muted-foreground">
                {spiceLabels.map((label) => (
                  <span key={label}>{label}</span>
                ))}
              </div>
            </div>

            <Button
              type="submit"
              disabled={mutation.isPending}
              className="w-full sm:w-auto"
            >
              <Save className="h-4 w-4" />
              {mutation.isPending ? "Menyimpan..." : "Simpan Perubahan"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
