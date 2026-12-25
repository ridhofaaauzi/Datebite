import { useQuery } from "@tanstack/react-query";
import { Users } from "lucide-react";
import { Link } from "react-router-dom";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { useAuth } from "@/features/auth/AuthContext";
import { fetchCurrentRoom } from "@/features/partner/partner-api";
import { queryKeys } from "@/lib/query-keys";

export default function DashboardPage() {
  const { user } = useAuth();
  const { data: room } = useQuery({
    queryKey: queryKeys.partnerRoom,
    queryFn: fetchCurrentRoom,
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold">
          Halo{user ? `, ${user.fullName}` : ""}! Mau makan apa hari ini?
        </h1>
        <p className="text-sm text-muted-foreground">
          Hubungkan pasanganmu, atur selera, lalu mulai Food Matching.
        </p>
      </div>

      <Card className="flex flex-wrap items-center justify-between gap-4">
        <div className="space-y-1">
          <div className="flex items-center gap-2">
            <Users className="h-4 w-4 text-primary" />
            <h2 className="font-bold">
              {room ? room.name : "Belum terhubung ke ruang bersama"}
            </h2>
            {room && (
              <Badge variant={room.members.length >= 2 ? "solid" : "default"}>
                {room.members.length}/{room.maxMembers} Anggota
              </Badge>
            )}
          </div>
          <p className="text-xs text-muted-foreground">
            {room
              ? `Kode undangan: ${room.inviteCode}`
              : "Buat ruang atau masukkan kode undangan untuk mulai makan berdua."}
          </p>
        </div>
        <Button variant="outline" size="sm" asChild>
          <Link to="/partner">{room ? "Kelola Ruang" : "Hubungkan Partner"}</Link>
        </Button>
      </Card>

      <div className="grid gap-4 sm:grid-cols-2">
        <Card className="space-y-3">
          <h2 className="text-lg font-bold">Food Matching</h2>
          <p className="text-sm text-muted-foreground">
            Temukan irisan makanan yang disukai oleh kalian berdua tanpa
            pantangan.
          </p>
          <Button asChild>
            <Link to="/matching">Mulai Matching</Link>
          </Button>
        </Card>

        <Card className="space-y-3">
          <h2 className="text-lg font-bold">Terserah Mode</h2>
          <p className="text-sm text-muted-foreground">
            Bingung memilih? Biarkan DateBite mengacak rekomendasi sesuai
            budget.
          </p>
          <Button variant="secondary" asChild>
            <Link to="/terserah">Putar Terserah Mode</Link>
          </Button>
        </Card>
      </div>
    </div>
  );
}
