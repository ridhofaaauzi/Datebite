import { useQuery } from "@tanstack/react-query";
import { CalendarDays, Dice5, MapPin, Sparkles, TrendingUp } from "lucide-react";
import { CardGridSkeleton } from "@/components/feedback/FoodLoader";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { fetchHistoryOverview } from "@/features/history/history-api";
import { queryKeys } from "@/lib/query-keys";

function formatDateID(iso: string): string {
  return new Intl.DateTimeFormat("id-ID", {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(iso));
}

export default function HistoryPage() {
  const { data, isLoading } = useQuery({
    queryKey: queryKeys.history,
    queryFn: fetchHistoryOverview,
  });

  if (isLoading) {
    return (
      <div className="space-y-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-extrabold">Riwayat Makan Bersama</h1>
          <p className="text-sm text-muted-foreground">
            Memuat riwayat kunjungan dan sesi matching...
          </p>
        </div>
        <CardGridSkeleton count={4} />
      </div>
    );
  }

  const visits = data?.visits ?? [];
  const sessions = data?.sessions ?? [];
  const topCategories = data?.topCategories ?? [];

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold">Riwayat Makan Bersama</h1>
        <p className="text-sm text-muted-foreground">
          Catat tempat yang sudah kalian kunjungi dan pantau riwayat sesi
          pemilihan makanan.
        </p>
      </div>

      {topCategories.length > 0 && (
        <Card className="space-y-2">
          <p className="flex items-center gap-1.5 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            <TrendingUp className="h-4 w-4 text-primary" />
            Kategori Paling Sering Dipilih
          </p>
          <div className="flex flex-wrap gap-2">
            {topCategories.map((stat) => (
              <Badge key={stat.categoryName} variant="default">
                {stat.categoryName} · {stat.count}x
              </Badge>
            ))}
          </div>
        </Card>
      )}

      <Tabs defaultValue="visits">
        <TabsList>
          <TabsTrigger value="visits">
            Tempat Dikunjungi ({visits.length})
          </TabsTrigger>
          <TabsTrigger value="sessions">
            Sesi Matching ({sessions.length})
          </TabsTrigger>
        </TabsList>

        <TabsContent value="visits">
          {visits.length === 0 ? (
            <Card className="p-6 text-center text-sm text-muted-foreground">
              Belum ada tempat makan yang dicatat. Tandai restoran dari halaman
              Restoran atau Wishlist sebagai "Dikunjungi".
            </Card>
          ) : (
            <div className="grid gap-3 sm:grid-cols-2">
              {visits.map((v) => (
                <Card key={v.id} className="space-y-2">
                  <CardHeader className="mb-0">
                    <CardTitle className="flex items-center gap-2 text-base">
                      <MapPin className="h-4 w-4 text-primary" />
                      {v.restaurantName ?? v.foodName ?? "Kunjungan Makan"}
                    </CardTitle>
                    {v.address && (
                      <CardDescription className="text-xs">
                        {v.address}
                      </CardDescription>
                    )}
                  </CardHeader>
                  <CardContent className="space-y-1.5">
                    {v.notes && (
                      <p className="text-xs text-muted-foreground">{v.notes}</p>
                    )}
                    <p className="flex items-center gap-1 text-xs text-muted-foreground">
                      <CalendarDays className="h-3.5 w-3.5" />
                      {formatDateID(v.visitedAt)}
                    </p>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </TabsContent>

        <TabsContent value="sessions">
          {sessions.length === 0 ? (
            <Card className="p-6 text-center text-sm text-muted-foreground">
              Belum ada sesi Food Matching atau Terserah Mode yang dijalankan.
            </Card>
          ) : (
            <div className="space-y-2.5">
              {sessions.map((s) => (
                <Card
                  key={s.id}
                  className="flex flex-wrap items-center justify-between gap-3 p-4"
                >
                  <div className="flex items-center gap-3">
                    <span className="inline-flex h-9 w-9 items-center justify-center rounded-2xl bg-accent text-primary">
                      {s.mode === "terserah" ? (
                        <Dice5 className="h-4 w-4" />
                      ) : (
                        <Sparkles className="h-4 w-4" />
                      )}
                    </span>
                    <div>
                      <p className="text-sm font-bold">
                        {s.selectedFoodName ?? "Belum memilih makanan"}
                      </p>
                      <p className="text-xs text-muted-foreground">
                        {s.mode === "terserah"
                          ? "Terserah Mode"
                          : "Food Matching"}
                        {s.categoryName ? ` · ${s.categoryName}` : ""} ·{" "}
                        {formatDateID(s.createdAt)}
                      </p>
                    </div>
                  </div>
                  <Badge
                    variant={s.status === "completed" ? "solid" : "secondary"}
                  >
                    {s.status === "completed" ? "Selesai" : "Berjalan"}
                  </Badge>
                </Card>
              ))}
            </div>
          )}
        </TabsContent>
      </Tabs>
    </div>
  );
}
