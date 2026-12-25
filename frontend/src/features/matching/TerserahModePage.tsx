import { useEffect, useRef, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Compass, Dice5, RefreshCw, Users } from "lucide-react";
import { Link } from "react-router-dom";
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
import {
  runTerserahMode,
  type TerserahResponse,
} from "@/features/matching/matching-api";
import { fetchCurrentRoom } from "@/features/partner/partner-api";
import { fetchFoodCatalog } from "@/features/preferences/preferences-api";
import { ApiError } from "@/lib/api-client";
import { queryKeys } from "@/lib/query-keys";
import { cn, formatRupiah } from "@/lib/utils";

const budgetOptions = [
  { value: undefined, label: "Semua Budget" },
  { value: 1, label: "< Rp50rb" },
  { value: 2, label: "Rp50rb–100rb" },
  { value: 3, label: "Rp100rb–200rb" },
  { value: 4, label: "> Rp200rb" },
] as const;

const fallbackSpinNames = [
  "Bakso",
  "Sate Ayam",
  "Ramen",
  "Mie Ayam",
  "Nasi Goreng",
  "Dimsum",
  "Burger",
];

export default function TerserahModePage() {
  const { notify } = useToast();
  const [budgetTier, setBudgetTier] = useState<number | undefined>(undefined);
  const [categoryId, setCategoryId] = useState<string>("");
  const [result, setResult] = useState<TerserahResponse | null>(null);
  const [seenPrimaryIds, setSeenPrimaryIds] = useState<string[]>([]);
  const [isSpinning, setIsSpinning] = useState(false);
  const [rouletteLabel, setRouletteLabel] = useState("Mengacak...");
  const spinTimerRef = useRef<number | null>(null);

  const { data: room, isLoading: roomLoading } = useQuery({
    queryKey: queryKeys.partnerRoom,
    queryFn: fetchCurrentRoom,
  });

  const { data: catalog } = useQuery({
    queryKey: queryKeys.foods,
    queryFn: fetchFoodCatalog,
  });

  useEffect(() => {
    return () => {
      if (spinTimerRef.current) {
        window.clearInterval(spinTimerRef.current);
      }
    };
  }, []);

  const spinMutation = useMutation({
    mutationFn: async (excludeFoodIds: string[]) => {
      const names =
        catalog?.foods.map((f) => f.name).filter(Boolean) ?? fallbackSpinNames;
      setIsSpinning(true);
      let idx = 0;
      spinTimerRef.current = window.setInterval(() => {
        setRouletteLabel(names[idx % names.length]);
        idx += 1;
      }, 85);

      const [data] = await Promise.all([
        runTerserahMode({
          budgetTier,
          categoryId: categoryId || undefined,
          excludeFoodIds,
        }),
        new Promise((resolve) => window.setTimeout(resolve, 750)),
      ]);
      return data;
    },
    onSuccess: (data) => {
      if (spinTimerRef.current) {
        window.clearInterval(spinTimerRef.current);
        spinTimerRef.current = null;
      }
      setIsSpinning(false);
      setResult(data);
      if (data.primary) {
        const nextPrimaryId = data.primary.foodId;
        setSeenPrimaryIds((prev) =>
          prev.includes(nextPrimaryId)
            ? [nextPrimaryId]
            : [...prev, nextPrimaryId]
        );
      }
    },
    onError: (err) => {
      if (spinTimerRef.current) {
        window.clearInterval(spinTimerRef.current);
        spinTimerRef.current = null;
      }
      setIsSpinning(false);
      notify(
        err instanceof ApiError
          ? err.message
          : "Gagal menjalankan Terserah Mode",
        "error"
      );
    },
  });

  if (roomLoading) {
    return (
      <div className="py-12 text-center text-sm text-muted-foreground">
        Memuat ruang makan...
      </div>
    );
  }

  if (!room) {
    return (
      <Card className="space-y-4 p-6 text-center">
        <Users className="mx-auto h-8 w-8 text-primary" />
        <div className="space-y-1">
          <h1 className="text-xl font-extrabold">Hubungkan Ruang Dulu</h1>
          <p className="text-sm text-muted-foreground">
            Buat atau gabung ke ruang makan bersama agar Terserah Mode bisa
            menghormati pantangan kalian berdua.
          </p>
        </div>
        <div>
          <Button asChild>
            <Link to="/partner">Buka Ruang Bersama</Link>
          </Button>
        </div>
      </Card>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold">Terserah Mode</h1>
        <p className="text-sm text-muted-foreground">
          Keduanya bilang &quot;terserah&quot;? Atur filter, lalu biarkan
          DateBite memilih secara acak tanpa melanggar pantangan.
        </p>
      </div>

      <Card className="space-y-4">
        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            Budget
          </p>
          <div className="flex flex-wrap gap-2">
            {budgetOptions.map((opt) => (
              <button
                key={opt.label}
                type="button"
                onClick={() => {
                  setBudgetTier(opt.value);
                  setSeenPrimaryIds([]);
                }}
                className={cn(
                  "cursor-pointer rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors",
                  budgetTier === opt.value
                    ? "bg-primary text-primary-foreground"
                    : "bg-secondary text-secondary-foreground hover:bg-accent"
                )}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>

        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            Kategori
          </p>
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => {
                setCategoryId("");
                setSeenPrimaryIds([]);
              }}
              className={cn(
                "cursor-pointer rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors",
                categoryId === ""
                  ? "bg-primary text-primary-foreground"
                  : "bg-secondary text-secondary-foreground hover:bg-accent"
              )}
            >
              Semua Kategori
            </button>
            {(catalog?.categories ?? []).map((cat) => (
              <button
                key={cat.id}
                type="button"
                onClick={() => {
                  setCategoryId(cat.id);
                  setSeenPrimaryIds([]);
                }}
                className={cn(
                  "cursor-pointer rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors",
                  categoryId === cat.id
                    ? "bg-primary text-primary-foreground"
                    : "bg-secondary text-secondary-foreground hover:bg-accent"
                )}
              >
                {cat.icon ? `${cat.icon} ` : ""}
                {cat.name}
              </button>
            ))}
          </div>
        </div>

        <Button
          size="lg"
          className="w-full sm:w-auto"
          disabled={spinMutation.isPending || isSpinning}
          onClick={() => spinMutation.mutate([])}
        >
          <Dice5
            className={cn("h-5 w-5", isSpinning && "animate-spin")}
          />
          {isSpinning ? "Memutar Pilihan..." : "Putar Terserah Mode!"}
        </Button>
      </Card>

      {isSpinning && (
        <Card className="border-primary/50 bg-accent/50 p-8 text-center">
          <Dice5 className="mx-auto mb-3 h-10 w-10 animate-spin text-primary" />
          <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            Sedang memilihkan makanan terbaik...
          </p>
          <p className="mt-2 text-3xl font-extrabold text-primary transition-all">
            {rouletteLabel}
          </p>
        </Card>
      )}

      {!isSpinning && result && (
        <div className="space-y-4">
          {result.primary ? (
            <Card className="border-primary/70 bg-accent/40 p-6 animate-in fade-in zoom-in-95 duration-300">
              <div className="space-y-4">
                <div className="flex flex-wrap items-start justify-between gap-3">
                  <div className="space-y-1">
                    <Badge variant="solid">Rekomendasi Utama</Badge>
                    <h2 className="text-3xl font-extrabold">
                      {result.primary.foodName}
                    </h2>
                    <p className="text-sm text-muted-foreground">
                      {result.primary.categoryName} · Estimasi{" "}
                      {formatRupiah(result.primary.estimatedMinPrice)}–
                      {formatRupiah(result.primary.estimatedMaxPrice)}
                    </p>
                  </div>
                </div>

                {result.primary.description && (
                  <p className="text-sm text-foreground/80">
                    {result.primary.description}
                  </p>
                )}

                <div className="flex flex-wrap gap-3 pt-1">
                  <Button asChild size="lg">
                    <Link
                      to={`/restaurants?food=${encodeURIComponent(result.primary.foodName)}${
                        budgetTier ? `&budget=${budgetTier}` : ""
                      }`}
                    >
                      <Compass className="h-4 w-4" />
                      Cari Restoran {result.primary.foodName}
                    </Link>
                  </Button>
                  <Button
                    variant="outline"
                    size="lg"
                    disabled={spinMutation.isPending}
                    onClick={() => spinMutation.mutate(seenPrimaryIds)}
                  >
                    <RefreshCw className="h-4 w-4" />
                    Spin Ulang
                  </Button>
                </div>
              </div>
            </Card>
          ) : (
            <Card className="p-6 text-center text-sm text-muted-foreground">
              {result.message}
            </Card>
          )}

          {result.alternatives.length > 0 && (
            <div className="space-y-2">
              <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                Alternatif Lainnya
              </p>
              <div className="grid gap-3 sm:grid-cols-3">
                {result.alternatives.map((alt) => (
                  <Card key={alt.foodId} className="space-y-2 p-4">
                    <CardHeader className="mb-0">
                      <CardTitle className="text-base">{alt.foodName}</CardTitle>
                      <CardDescription className="text-xs">
                        {alt.categoryName}
                      </CardDescription>
                    </CardHeader>
                    <CardContent className="space-y-2">
                      <p className="text-xs text-muted-foreground">
                        {formatRupiah(alt.estimatedMinPrice)}–
                        {formatRupiah(alt.estimatedMaxPrice)}
                      </p>
                      <Button
                        variant="secondary"
                        size="sm"
                        className="w-full"
                        asChild
                      >
                        <Link
                          to={`/restaurants?food=${encodeURIComponent(alt.foodName)}${
                            budgetTier ? `&budget=${budgetTier}` : ""
                          }`}
                        >
                          Cari Restoran
                        </Link>
                      </Button>
                    </CardContent>
                  </Card>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
