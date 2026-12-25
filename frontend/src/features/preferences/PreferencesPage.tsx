import { useEffect, useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Flame, Save, ThumbsDown, ThumbsUp } from "lucide-react";
import { CardGridSkeleton } from "@/components/feedback/FoodLoader";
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
import { Slider } from "@/components/ui/slider";
import {
  fetchFoodCatalog,
  fetchUserPreferences,
  saveUserPreferences,
} from "@/features/preferences/preferences-api";
import { ApiError } from "@/lib/api-client";
import { queryKeys } from "@/lib/query-keys";
import { cn, formatRupiah } from "@/lib/utils";
import type { PreferenceLevel } from "@/types/api";

const spiceLabels = [
  "Tidak Pedas",
  "Sedikit Pedas",
  "Pedas Sedang",
  "Suka Pedas!",
] as const;

export default function PreferencesPage() {
  const queryClient = useQueryClient();
  const { notify } = useToast();

  const [selectedCategory, setSelectedCategory] = useState<string>("all");
  const [spiceTolerance, setSpiceTolerance] = useState<0 | 1 | 2 | 3>(1);
  const [prefMap, setPrefMap] = useState<Record<string, PreferenceLevel>>({});
  const [dirty, setDirty] = useState(false);

  const catalogQuery = useQuery({
    queryKey: queryKeys.foods,
    queryFn: fetchFoodCatalog,
  });

  const prefsQuery = useQuery({
    queryKey: queryKeys.preferences,
    queryFn: fetchUserPreferences,
  });

  useEffect(() => {
    if (!prefsQuery.data) return;
    setSpiceTolerance(prefsQuery.data.spiceTolerance);
    const nextMap: Record<string, PreferenceLevel> = {};
    for (const item of prefsQuery.data.items) {
      nextMap[item.foodId] = item.preference;
    }
    setPrefMap(nextMap);
    setDirty(false);
  }, [prefsQuery.data]);

  const saveMutation = useMutation({
    mutationFn: () => {
      const foods = catalogQuery.data?.foods ?? [];
      const items = foods.map((f) => ({
        foodId: f.id,
        preference: prefMap[f.id] ?? ("neutral" as PreferenceLevel),
      }));
      return saveUserPreferences({ spiceTolerance, items });
    },
    onSuccess: (saved) => {
      queryClient.setQueryData(queryKeys.preferences, saved);
      setDirty(false);
      notify("Preferensi makanan berhasil disimpan!", "success");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal menyimpan preferensi",
        "error"
      );
    },
  });

  const togglePreference = (foodId: string, target: "like" | "dislike") => {
    setPrefMap((prev) => ({
      ...prev,
      [foodId]: prev[foodId] === target ? "neutral" : target,
    }));
    setDirty(true);
  };

  const filteredFoods = useMemo(() => {
    const foods = catalogQuery.data?.foods ?? [];
    if (selectedCategory === "all") return foods;
    return foods.filter((f) => f.categoryId === selectedCategory);
  }, [catalogQuery.data, selectedCategory]);

  const likedCount = Object.values(prefMap).filter((v) => v === "like").length;
  const dislikedCount = Object.values(prefMap).filter(
    (v) => v === "dislike"
  ).length;

  if (catalogQuery.isLoading || prefsQuery.isLoading) {
    return (
      <div className="space-y-4">
        <div className="space-y-1">
          <h1 className="text-2xl font-extrabold">Preferensi Makanan</h1>
          <p className="text-sm text-muted-foreground">
            Memuat daftar makanan dan preferensimu...
          </p>
        </div>
        <CardGridSkeleton count={6} />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-extrabold">Preferensi Makanan</h1>
          <p className="text-sm text-muted-foreground">
            Tandai makanan favorit dan pantanganmu. Makanan pantangan tidak akan
            pernah direkomendasikan.
          </p>
        </div>

        <Button
          onClick={() => saveMutation.mutate()}
          disabled={!dirty || saveMutation.isPending}
        >
          <Save className="h-4 w-4" />
          {saveMutation.isPending ? "Menyimpan..." : "Simpan Preferensi"}
        </Button>
      </div>

      <Card>
        <CardHeader>
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center gap-2 text-base">
              <Flame className="h-4 w-4 text-primary" />
              Toleransi Pedas
            </CardTitle>
            <Badge variant="solid">{spiceLabels[spiceTolerance]}</Badge>
          </div>
          <CardDescription>
            Saat matching berdua, sistem akan memakai batas pedas yang aman
            untuk kalian berdua.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Slider
            min={0}
            max={3}
            step={1}
            value={[spiceTolerance]}
            onValueChange={([val]) => {
              setSpiceTolerance((val ?? 1) as 0 | 1 | 2 | 3);
              setDirty(true);
            }}
          />
          <div className="flex justify-between text-xs text-muted-foreground">
            {spiceLabels.map((label) => (
              <span key={label}>{label}</span>
            ))}
          </div>
        </CardContent>
      </Card>

      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap gap-2">
          <button
            type="button"
            onClick={() => setSelectedCategory("all")}
            className={cn(
              "cursor-pointer rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors",
              selectedCategory === "all"
                ? "bg-primary text-primary-foreground"
                : "bg-card text-muted-foreground hover:bg-secondary"
            )}
          >
            Semua
          </button>
          {(catalogQuery.data?.categories ?? []).map((cat) => (
            <button
              key={cat.id}
              type="button"
              onClick={() => setSelectedCategory(cat.id)}
              className={cn(
                "cursor-pointer rounded-full px-3.5 py-1.5 text-xs font-semibold transition-colors",
                selectedCategory === cat.id
                  ? "bg-primary text-primary-foreground"
                  : "bg-card text-muted-foreground hover:bg-secondary"
              )}
            >
              {cat.icon ? `${cat.icon} ` : ""}
              {cat.name}
            </button>
          ))}
        </div>

        <div className="flex items-center gap-2 text-xs">
          <Badge>{likedCount} Disukai</Badge>
          <Badge variant="destructive">{dislikedCount} Pantangan</Badge>
        </div>
      </div>

      <div className="grid gap-3 sm:grid-cols-2">
        {filteredFoods.map((food) => {
          const state = prefMap[food.id] ?? "neutral";
          return (
            <Card
              key={food.id}
              className={cn(
                "flex flex-col justify-between gap-3 p-4 transition-colors",
                state === "like" && "border-primary/60 bg-accent/40",
                state === "dislike" && "border-destructive/50 bg-destructive/5"
              )}
            >
              <div>
                <div className="flex items-start justify-between gap-2">
                  <h3 className="font-bold">{food.name}</h3>
                  <Badge variant="secondary" className="shrink-0">
                    {formatRupiah(food.estimatedMinPrice)}–
                    {formatRupiah(food.estimatedMaxPrice)}
                  </Badge>
                </div>
                {food.description && (
                  <p className="mt-1 text-xs text-muted-foreground">
                    {food.description}
                  </p>
                )}
              </div>

              <div className="flex items-center gap-2">
                <Button
                  type="button"
                  size="sm"
                  variant={state === "like" ? "primary" : "outline"}
                  className="flex-1"
                  onClick={() => togglePreference(food.id, "like")}
                >
                  <ThumbsUp className="h-3.5 w-3.5" />
                  Suka
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant={state === "dislike" ? "destructive" : "outline"}
                  className="flex-1"
                  onClick={() => togglePreference(food.id, "dislike")}
                >
                  <ThumbsDown className="h-3.5 w-3.5" />
                  Hindari
                </Button>
              </div>
            </Card>
          );
        })}
      </div>
    </div>
  );
}
