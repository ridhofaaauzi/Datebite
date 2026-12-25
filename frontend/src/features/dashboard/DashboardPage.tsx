import { useQuery } from "@tanstack/react-query";
import {
  Bot,
  CheckCircle2,
  Circle,
  SlidersHorizontal,
  Sparkles,
  Users,
} from "lucide-react";
import { Link } from "react-router-dom";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useAuth } from "@/features/auth/AuthContext";
import { fetchCurrentRoom } from "@/features/partner/partner-api";
import { fetchUserPreferences } from "@/features/preferences/preferences-api";
import { queryKeys } from "@/lib/query-keys";
import { cn } from "@/lib/utils";

export default function DashboardPage() {
  const { user } = useAuth();
  const { data: room } = useQuery({
    queryKey: queryKeys.partnerRoom,
    queryFn: fetchCurrentRoom,
  });
  const { data: prefs } = useQuery({
    queryKey: queryKeys.preferences,
    queryFn: fetchUserPreferences,
  });

  const hasRoom = Boolean(room);
  const hasPrefs = (prefs?.items.length ?? 0) > 0;
  const steps = [
    {
      done: hasRoom,
      title: "Hubungkan Partner",
      desc: room
        ? `Tergabung di ${room.name} (${room.members.length}/2)`
        : "Buat ruang atau masukkan kode undangan",
      to: "/partner",
      cta: hasRoom ? "Lihat Ruang" : "Buat / Gabung",
    },
    {
      done: hasPrefs,
      title: "Atur Preferensi",
      desc: hasPrefs
        ? `${prefs?.items.length} makanan sudah ditandai`
        : "Tandai makanan favorit & pantanganmu",
      to: "/preferences",
      cta: hasPrefs ? "Ubah Selera" : "Atur Sekarang",
    },
    {
      done: false,
      title: "Mulai Pilih Makanan",
      desc: "Gunakan Food Matching, Terserah Mode, atau Tanya AI",
      to: "/matching",
      cta: "Mulai Matching",
    },
  ];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold">
          Halo{user ? `, ${user.fullName}` : ""}! Mau makan apa hari ini?
        </h1>
        <p className="text-sm text-muted-foreground">
          Ikuti 3 langkah singkat ini untuk menentukan makanan tanpa debat.
        </p>
      </div>

      <Card className="space-y-4">
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-bold uppercase tracking-wider text-muted-foreground">
            Langkah Mulai Cepat
          </h2>
          <Badge variant={hasRoom && hasPrefs ? "solid" : "secondary"}>
            {(hasRoom ? 1 : 0) + (hasPrefs ? 1 : 0)}/2 Siap
          </Badge>
        </div>

        <div className="grid gap-3 md:grid-cols-3">
          {steps.map((step, idx) => (
            <div
              key={step.title}
              className={cn(
                "flex flex-col justify-between gap-3 rounded-2xl border p-4",
                step.done
                  ? "border-primary/40 bg-accent/35"
                  : "border-border/70 bg-background/60"
              )}
            >
              <div className="space-y-1">
                <div className="flex items-center gap-2">
                  {step.done ? (
                    <CheckCircle2 className="h-4 w-4 shrink-0 text-primary" />
                  ) : (
                    <Circle className="h-4 w-4 shrink-0 text-muted-foreground" />
                  )}
                  <span className="text-sm font-bold">
                    {idx + 1}. {step.title}
                  </span>
                </div>
                <p className="text-xs text-muted-foreground">{step.desc}</p>
              </div>
              <Button
                variant={step.done ? "outline" : "secondary"}
                size="sm"
                className="w-full"
                asChild
              >
                <Link to={step.to}>{step.cta}</Link>
              </Button>
            </div>
          ))}
        </div>
      </Card>

      <div className="grid gap-4 sm:grid-cols-3">
        <Card className="flex flex-col justify-between space-y-3">
          <div className="space-y-1.5">
            <h2 className="flex items-center gap-2 text-base font-bold">
              <Sparkles className="h-4 w-4 text-primary" />
              Food Matching
            </h2>
            <p className="text-xs text-muted-foreground">
              Temukan irisan makanan favorit berdua tanpa pantangan.
            </p>
          </div>
          <Button size="sm" asChild>
            <Link to="/matching">Mulai Matching</Link>
          </Button>
        </Card>

        <Card className="flex flex-col justify-between space-y-3">
          <div className="space-y-1.5">
            <h2 className="flex items-center gap-2 text-base font-bold">
              <SlidersHorizontal className="h-4 w-4 text-primary" />
              Terserah Mode
            </h2>
            <p className="text-xs text-muted-foreground">
              Bingung memilih? Putar rekomendasi acak sesuai budget.
            </p>
          </div>
          <Button variant="secondary" size="sm" asChild>
            <Link to="/terserah">Putar Terserah</Link>
          </Button>
        </Card>

        <Card className="flex flex-col justify-between space-y-3">
          <div className="space-y-1.5">
            <h2 className="flex items-center gap-2 text-base font-bold">
              <Bot className="h-4 w-4 text-primary" />
              Tanya DateBite AI
            </h2>
            <p className="text-xs text-muted-foreground">
              Tulis keinginanmu dengan bahasa sehari-hari, AI pilihkan.
            </p>
          </div>
          <Button variant="outline" size="sm" asChild>
            <Link to="/ai">Coba Tanya AI</Link>
          </Button>
        </Card>
      </div>

      {room && (
        <Card className="flex flex-wrap items-center justify-between gap-3 py-4">
          <div className="flex items-center gap-2 text-sm">
            <Users className="h-4 w-4 text-primary" />
            <span>
              Ruang aktif: <strong>{room.name}</strong> · Kode{" "}
              <code className="rounded bg-secondary px-1.5 py-0.5 font-mono text-xs font-bold text-primary">
                {room.inviteCode}
              </code>
            </span>
          </div>
          <Button variant="ghost" size="sm" asChild>
            <Link to="/partner">Kelola Ruang</Link>
          </Button>
        </Card>
      )}
    </div>
  );
}
