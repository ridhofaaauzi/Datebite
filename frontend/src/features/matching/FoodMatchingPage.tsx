import { useEffect, useState } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import {
  CheckCircle2,
  Compass,
  Flame,
  Heart,
  LayoutGrid,
  Layers,
  Radio,
  SkipForward,
  Sparkles,
  Users,
} from "lucide-react";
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
  castCollaborativeVote,
  getMatchingSession,
  getRoomEventsUrl,
  selectMatchingFood,
  startMatchingSession,
  type MatchingSession,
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

export default function FoodMatchingPage() {
  const { notify } = useToast();
  const [budgetTier, setBudgetTier] = useState<number | undefined>(undefined);
  const [categoryId, setCategoryId] = useState<string>("");
  const [session, setSession] = useState<MatchingSession | null>(null);
  const [skippedIds, setSkippedIds] = useState<string[]>([]);
  const [viewMode, setViewMode] = useState<"deck" | "grid">("deck");
  const [swipeAnim, setSwipeAnim] = useState<"idle" | "left" | "right">("idle");
  const [liveConnected, setLiveConnected] = useState(false);

  const { data: room, isLoading: roomLoading } = useQuery({
    queryKey: queryKeys.partnerRoom,
    queryFn: fetchCurrentRoom,
  });

  useEffect(() => {
    if (!room) return;
    const url = getRoomEventsUrl();
    if (!url) return;

    const es = new EventSource(url);
    es.addEventListener("connected", () => setLiveConnected(true));
    es.addEventListener("session_started", (e) => {
      try {
        const data = JSON.parse((e as MessageEvent).data) as {
          sessionId?: string;
          message?: string;
        };
        if (data.sessionId) {
          getMatchingSession(data.sessionId)
            .then((s) => {
              setSession(s);
              setSkippedIds([]);
            })
            .catch(() => {});
        }
        if (data.message) notify(data.message, "info");
      } catch {
        // ignore malformed event
      }
    });
    es.addEventListener("vote_cast", (e) => {
      try {
        const data = JSON.parse((e as MessageEvent).data) as {
          message?: string;
        };
        if (data.message) notify(data.message, "info");
      } catch {
        // ignore
      }
    });
    es.addEventListener("match_found", (e) => {
      try {
        const data = JSON.parse((e as MessageEvent).data) as {
          sessionId?: string;
          message?: string;
        };
        if (data.sessionId) {
          getMatchingSession(data.sessionId)
            .then((s) => setSession(s))
            .catch(() => {});
        }
        if (data.message) notify(data.message, "success");
      } catch {
        // ignore
      }
    });
    es.onerror = () => setLiveConnected(false);

    return () => {
      es.close();
      setLiveConnected(false);
    };
  }, [room, notify]);

  const { data: catalog } = useQuery({
    queryKey: queryKeys.foods,
    queryFn: fetchFoodCatalog,
  });

  const startMutation = useMutation({
    mutationFn: () =>
      startMatchingSession({
        budgetTier,
        categoryId: categoryId || undefined,
      }),
    onSuccess: (created) => {
      setSession(created);
      setSkippedIds([]);
      setSwipeAnim("idle");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal memulai Food Matching",
        "error"
      );
    },
  });

  const selectMutation = useMutation({
    mutationFn: ({
      sessionId,
      foodId,
    }: {
      sessionId: string;
      foodId: string;
    }) => selectMatchingFood(sessionId, foodId),
    onSuccess: (updated) => {
      setSession(updated);
      setSwipeAnim("idle");
      notify("It's a Match! Yuk cari restorannya.", "success");
    },
    onError: (err) => {
      setSwipeAnim("idle");
      notify(
        err instanceof ApiError ? err.message : "Gagal memilih makanan",
        "error"
      );
    },
  });

  const voteMutation = useMutation({
    mutationFn: ({
      sessionId,
      foodId,
    }: {
      sessionId: string;
      foodId: string;
    }) => castCollaborativeVote(sessionId, foodId),
    onSuccess: (res) => {
      setSession(res.session);
      setSwipeAnim("idle");
      if (res.matched) {
        notify("It's a Match! Kalian berdua sepakat!", "success");
      } else {
        notify(
          `Vote tersimpan (${res.votesCount}/${res.needed}). Menunggu partner memilih!`,
          "info"
        );
      }
    },
    onError: (err) => {
      setSwipeAnim("idle");
      notify(
        err instanceof ApiError ? err.message : "Gagal mengirim vote",
        "error"
      );
    },
  });

  const handleDeckSkip = (foodId: string) => {
    setSwipeAnim("left");
    window.setTimeout(() => {
      setSkippedIds((prev) => [...prev, foodId]);
      setSwipeAnim("idle");
    }, 220);
  };

  const handleDeckSelect = (sessionId: string, foodId: string) => {
    setSwipeAnim("right");
    window.setTimeout(() => {
      if (room && room.members.length >= 2) {
        voteMutation.mutate({ sessionId, foodId });
      } else {
        selectMutation.mutate({ sessionId, foodId });
      }
    }, 180);
  };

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
            Kamu perlu membuat atau bergabung ke ruang makan bersama sebelum
            memulai Food Matching.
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

  const visibleResults = (session?.results ?? []).filter(
    (item) => !skippedIds.includes(item.foodId)
  );
  const selectedItem = session?.results.find((r) => r.isSelected);
  const activeCard = visibleResults[0];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <div className="flex items-center gap-2">
            <h1 className="text-2xl font-extrabold">Food Matching</h1>
            {liveConnected && (
              <Badge variant="default" className="gap-1">
                <Radio className="h-3 w-3 animate-pulse text-primary" />
                Live Ruang
              </Badge>
            )}
          </div>
          <p className="text-sm text-muted-foreground">
            Sistem akan mencari irisan selera kalian di{" "}
            <strong>{room.name}</strong> dan otomatis mengeluarkan semua makanan
            pantangan.
          </p>
        </div>

        {session && !selectedItem && visibleResults.length > 0 && (
          <div className="inline-flex rounded-2xl bg-secondary p-1">
            <button
              type="button"
              onClick={() => setViewMode("deck")}
              className={cn(
                "inline-flex cursor-pointer items-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-semibold transition-colors",
                viewMode === "deck"
                  ? "bg-card text-primary shadow-xs"
                  : "text-muted-foreground"
              )}
            >
              <Layers className="h-3.5 w-3.5" />
              Kartu
            </button>
            <button
              type="button"
              onClick={() => setViewMode("grid")}
              className={cn(
                "inline-flex cursor-pointer items-center gap-1.5 rounded-xl px-3 py-1.5 text-xs font-semibold transition-colors",
                viewMode === "grid"
                  ? "bg-card text-primary shadow-xs"
                  : "text-muted-foreground"
              )}
            >
              <LayoutGrid className="h-3.5 w-3.5" />
              Semua
            </button>
          </div>
        )}
      </div>

      <Card className="space-y-4">
        <div className="space-y-2">
          <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            Filter Budget
          </p>
          <div className="flex flex-wrap gap-2">
            {budgetOptions.map((opt) => (
              <button
                key={opt.label}
                type="button"
                onClick={() => setBudgetTier(opt.value)}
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
            Kategori Makanan
          </p>
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => setCategoryId("")}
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
                onClick={() => setCategoryId(cat.id)}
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
          disabled={startMutation.isPending}
          onClick={() => startMutation.mutate()}
        >
          <Sparkles className="h-4 w-4" />
          {startMutation.isPending
            ? "Mencocokkan Selera..."
            : session
              ? "Cocokkan Ulang"
              : "Mulai Food Matching"}
        </Button>
      </Card>

      {selectedItem && (
        <Card className="border-primary bg-accent/60 p-6 animate-in fade-in zoom-in-95 duration-300">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="space-y-1">
              <Badge variant="solid" className="gap-1">
                <Heart className="h-3 w-3 fill-current" />
                It&apos;s a Match!
              </Badge>
              <h2 className="text-3xl font-extrabold">
                {selectedItem.foodName}
              </h2>
              <p className="text-sm text-muted-foreground">
                {selectedItem.categoryName} · Estimasi{" "}
                {formatRupiah(selectedItem.estimatedMinPrice)}–
                {formatRupiah(selectedItem.estimatedMaxPrice)}
              </p>
            </div>
            <Button asChild size="lg">
              <Link
                to={`/restaurants?food=${encodeURIComponent(selectedItem.foodName)}${
                  budgetTier ? `&budget=${budgetTier}` : ""
                }`}
              >
                <Compass className="h-4 w-4" />
                Cari Restoran
              </Link>
            </Button>
          </div>
        </Card>
      )}

      {session && !selectedItem && (
        <div className="space-y-4">
          {session.message && (
            <p className="rounded-2xl border border-border/70 bg-card px-4 py-3 text-sm text-muted-foreground">
              {session.message}
            </p>
          )}

          {visibleResults.length === 0 ? (
            <Card className="space-y-3 p-6 text-center">
              <p className="text-sm text-muted-foreground">
                Tidak ada kandidat tersisa. Coba ubah filter budget/kategori
                atau klik <strong>Cocokkan Ulang</strong>.
              </p>
            </Card>
          ) : viewMode === "deck" && activeCard ? (
            <div className="mx-auto max-w-md space-y-3">
              <div className="relative">
                {visibleResults.length > 1 && (
                  <div className="pointer-events-none absolute inset-x-3 -bottom-2.5 h-full rounded-3xl border border-border/60 bg-card/70" />
                )}
                <Card
                  className={cn(
                    "relative space-y-5 p-6 shadow-md transition-all duration-200",
                    swipeAnim === "left" &&
                      "-translate-x-16 -rotate-6 opacity-0",
                    swipeAnim === "right" &&
                      "translate-x-16 rotate-6 scale-105 border-primary opacity-0"
                  )}
                >
                  <div className="flex items-center justify-between">
                    <Badge
                      variant={activeCard.matchedBoth ? "solid" : "secondary"}
                    >
                      {activeCard.matchedBoth
                        ? "Cocok Berdua!"
                        : "Alternatif Aman"}
                    </Badge>
                    <span className="text-xs font-medium text-muted-foreground">
                      {visibleResults.length} kandidat tersisa
                    </span>
                  </div>

                  <div className="space-y-2 py-2 text-center">
                    <p className="text-xs font-semibold uppercase tracking-wider text-primary">
                      {activeCard.categoryName}
                    </p>
                    <h2 className="text-3xl font-extrabold">
                      {activeCard.foodName}
                    </h2>
                    {activeCard.description && (
                      <p className="text-sm text-muted-foreground">
                        {activeCard.description}
                      </p>
                    )}
                  </div>

                  <div className="flex justify-center gap-2">
                    <Badge variant="outline">
                      {formatRupiah(activeCard.estimatedMinPrice)}–
                      {formatRupiah(activeCard.estimatedMaxPrice)}
                    </Badge>
                    <Badge variant="outline" className="gap-1">
                      <Flame className="h-3 w-3 text-primary" />
                      Pedas Lv.{activeCard.spiceLevel}
                    </Badge>
                  </div>

                  <div className="grid grid-cols-2 gap-3 pt-2">
                    <Button
                      size="lg"
                      variant="outline"
                      onClick={() => handleDeckSkip(activeCard.foodId)}
                    >
                      <SkipForward className="h-4 w-4" />
                      Lewati
                    </Button>
                    <Button
                      size="lg"
                      disabled={selectMutation.isPending}
                      onClick={() =>
                        handleDeckSelect(session.id, activeCard.foodId)
                      }
                    >
                      <Heart className="h-4 w-4 fill-current" />
                      Pilih Ini!
                    </Button>
                  </div>
                </Card>
              </div>
            </div>
          ) : (
            <div className="grid gap-4 sm:grid-cols-2">
              {visibleResults.map((item) => (
                <Card
                  key={item.foodId}
                  className="flex flex-col justify-between gap-4"
                >
                  <CardHeader className="mb-0">
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <CardTitle>{item.foodName}</CardTitle>
                        <CardDescription>{item.categoryName}</CardDescription>
                      </div>
                      <Badge variant={item.matchedBoth ? "solid" : "secondary"}>
                        {item.matchedBoth ? "Cocok Berdua!" : "Alternatif Aman"}
                      </Badge>
                    </div>
                  </CardHeader>

                  <CardContent className="space-y-3">
                    {item.description && (
                      <p className="text-xs text-muted-foreground">
                        {item.description}
                      </p>
                    )}
                    <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                      <Badge variant="outline">
                        {formatRupiah(item.estimatedMinPrice)}–
                        {formatRupiah(item.estimatedMaxPrice)}
                      </Badge>
                      <Badge variant="outline" className="gap-1">
                        <Flame className="h-3 w-3 text-primary" />
                        Pedas Lv.{item.spiceLevel}
                      </Badge>
                    </div>

                    <div className="flex gap-2 pt-1">
                      <Button
                        size="sm"
                        className="flex-1"
                        disabled={selectMutation.isPending}
                        onClick={() =>
                          selectMutation.mutate({
                            sessionId: session.id,
                            foodId: item.foodId,
                          })
                        }
                      >
                        <CheckCircle2 className="h-4 w-4" />
                        Pilih Ini
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() =>
                          setSkippedIds((prev) => [...prev, item.foodId])
                        }
                      >
                        <SkipForward className="h-4 w-4" />
                        Lewati
                      </Button>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
