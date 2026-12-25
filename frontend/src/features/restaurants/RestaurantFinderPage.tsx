import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  CheckCircle2,
  Heart,
  LocateFixed,
  MapPin,
  Navigation,
  Search,
  Star,
} from "lucide-react";
import { useSearchParams } from "react-router-dom";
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
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { recordVisit } from "@/features/history/history-api";
import { fetchCurrentRoom } from "@/features/partner/partner-api";
import { searchRestaurants } from "@/features/restaurants/restaurants-api";
import { addToWishlist } from "@/features/wishlist/wishlist-api";
import { useGeolocation } from "@/hooks/useGeolocation";
import { ApiError } from "@/lib/api-client";
import { queryKeys } from "@/lib/query-keys";
import { cn, formatDistanceKm } from "@/lib/utils";

const budgetOptions = [
  { value: undefined, label: "Semua Budget" },
  { value: 1, label: "< Rp50rb" },
  { value: 2, label: "Rp50rb–100rb" },
  { value: 3, label: "Rp100rb–200rb" },
  { value: 4, label: "> Rp200rb" },
] as const;

export default function RestaurantFinderPage() {
  const queryClient = useQueryClient();
  const { notify } = useToast();
  const [searchParams, setSearchParams] = useSearchParams();
  const initialFood = searchParams.get("food") ?? "";
  const initialBudget = searchParams.get("budget")
    ? Number(searchParams.get("budget"))
    : undefined;

  const [foodInput, setFoodInput] = useState(initialFood);
  const [foodQuery, setFoodQuery] = useState(initialFood);
  const [budgetTier, setBudgetTier] = useState<number | undefined>(
    initialBudget
  );

  const { coords, error: geoError, loading: geoLoading, requestLocation } =
    useGeolocation();

  const { data: room } = useQuery({
    queryKey: queryKeys.partnerRoom,
    queryFn: fetchCurrentRoom,
  });

  const { data, isLoading } = useQuery({
    queryKey: queryKeys.restaurants({
      food: foodQuery,
      budget: budgetTier,
      lat: coords?.latitude,
      lng: coords?.longitude,
    }),
    queryFn: () =>
      searchRestaurants({
        food: foodQuery,
        budget: budgetTier,
        lat: coords?.latitude,
        lng: coords?.longitude,
      }),
  });

  const wishlistMutation = useMutation({
    mutationFn: (restaurantId: string) =>
      addToWishlist({ restaurantId, shared: Boolean(room) }),
    onSuccess: (saved) => {
      queryClient.invalidateQueries({ queryKey: queryKeys.wishlists });
      notify(
        saved.isShared
          ? "Disimpan ke Wishlist Bersama!"
          : "Disimpan ke Wishlist Pribadi!",
        "success"
      );
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal menyimpan wishlist",
        "error"
      );
    },
  });

  const visitMutation = useMutation({
    mutationFn: (restaurantId: string) => recordVisit({ restaurantId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.history });
      notify("Berhasil dicatat ke Riwayat Makan Bersama!", "success");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal mencatat riwayat",
        "error"
      );
    },
  });

  const handleSearch = (e: FormEvent) => {
    e.preventDefault();
    setFoodQuery(foodInput);
    const next = new URLSearchParams();
    if (foodInput.trim()) next.set("food", foodInput.trim());
    if (budgetTier) next.set("budget", String(budgetTier));
    setSearchParams(next, { replace: true });
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <h1 className="text-2xl font-extrabold">Cari Restoran</h1>
          <p className="text-sm text-muted-foreground">
            Temukan tempat makan sesuai pilihan makanan, budget, dan jarak dari
            lokasimu.
          </p>
        </div>
        {data?.source && (
          <Badge variant={data.source === "local" ? "secondary" : "solid"}>
            {data.source === "osm"
              ? "Live OpenStreetMap"
              : data.source === "google_places"
                ? "Live Google Places"
                : "Data Lokal"}
          </Badge>
        )}
      </div>

      <Card className="space-y-4">
        <form onSubmit={handleSearch} className="flex flex-wrap gap-2">
          <div className="relative flex-1 min-w-[200px]">
            <Search className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={foodInput}
              onChange={(e) => setFoodInput(e.target.value)}
              placeholder="Cari makanan atau restoran (contoh: Bakso, Sate, Ramen)"
              className="pl-10"
            />
          </div>
          <Button type="submit">Cari</Button>
          <Button
            type="button"
            variant="outline"
            disabled={geoLoading}
            onClick={requestLocation}
          >
            <LocateFixed className="h-4 w-4 text-primary" />
            {geoLoading
              ? "Mendeteksi..."
              : coords
                ? "Lokasi Aktif"
                : "Gunakan Lokasiku"}
          </Button>
        </form>

        {geoError && <p className="text-xs text-destructive">{geoError}</p>}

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
      </Card>

      {isLoading ? (
        <div className="py-12 text-center text-sm text-muted-foreground">
          Mencari restoran yang cocok...
        </div>
      ) : (data?.restaurants.length ?? 0) === 0 ? (
        <Card className="p-6 text-center text-sm text-muted-foreground">
          Belum ditemukan restoran yang cocok dengan pencarianmu. Coba kata
          kunci lain atau longgarkan filter budget.
        </Card>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          {data?.restaurants.map((rest) => {
            const bbox = `${rest.longitude - 0.008},${rest.latitude - 0.006},${rest.longitude + 0.008},${rest.latitude + 0.006}`;
            const osmEmbedUrl = `https://www.openstreetmap.org/export/embed.html?bbox=${encodeURIComponent(
              bbox
            )}&layer=mapnik&marker=${rest.latitude},${rest.longitude}`;

            return (
              <Card
                key={rest.id}
                className="flex flex-col justify-between gap-4"
              >
                <CardHeader className="mb-0">
                  <div className="flex items-start justify-between gap-2">
                    <div>
                      <CardTitle>{rest.name}</CardTitle>
                      <CardDescription className="mt-0.5 text-xs">
                        {rest.address}
                      </CardDescription>
                    </div>
                    {rest.rating !== undefined && (
                      <Badge variant="solid" className="shrink-0 gap-1">
                        <Star className="h-3 w-3 fill-current" />
                        {rest.rating.toFixed(1)}
                      </Badge>
                    )}
                  </div>
                </CardHeader>

                <CardContent className="space-y-3">
                  <div className="flex flex-wrap gap-2">
                    {rest.priceRangeLabel && (
                      <Badge variant="secondary">{rest.priceRangeLabel}</Badge>
                    )}
                    {rest.distanceKm !== undefined && (
                      <Badge variant="outline">
                        {formatDistanceKm(rest.distanceKm)}
                      </Badge>
                    )}
                  </div>

                  {rest.foodTags && rest.foodTags.length > 0 && (
                    <div className="flex flex-wrap gap-1.5">
                      {rest.foodTags.slice(0, 4).map((tag) => (
                        <span
                          key={tag}
                          className="rounded-lg bg-background px-2 py-0.5 text-[11px] font-medium text-muted-foreground"
                        >
                          #{tag}
                        </span>
                      ))}
                    </div>
                  )}

                  <div className="flex flex-wrap gap-2 pt-1">
                    <Button size="sm" className="flex-1" asChild>
                      <a
                        href={rest.googleMapsUrl}
                        target="_blank"
                        rel="noopener noreferrer"
                      >
                        <Navigation className="h-3.5 w-3.5" />
                        Navigasi
                      </a>
                    </Button>

                    <Dialog>
                      <DialogTrigger asChild>
                        <Button size="sm" variant="outline">
                          <MapPin className="h-3.5 w-3.5" />
                          Peta
                        </Button>
                      </DialogTrigger>
                      <DialogContent className="max-w-lg">
                        <DialogHeader>
                          <DialogTitle>{rest.name}</DialogTitle>
                          <DialogDescription>{rest.address}</DialogDescription>
                        </DialogHeader>
                        <div className="overflow-hidden rounded-2xl border border-border">
                          <iframe
                            title={`Peta ${rest.name}`}
                            src={osmEmbedUrl}
                            className="h-64 w-full border-0"
                            loading="lazy"
                          />
                        </div>
                        <div className="mt-4 flex justify-end">
                          <Button size="sm" asChild>
                            <a
                              href={rest.googleMapsUrl}
                              target="_blank"
                              rel="noopener noreferrer"
                            >
                              <Navigation className="h-3.5 w-3.5" />
                              Buka di Google Maps
                            </a>
                          </Button>
                        </div>
                      </DialogContent>
                    </Dialog>
                  </div>

                  <div className="flex gap-2">
                    <Button
                      size="sm"
                      variant="secondary"
                      className="flex-1"
                      disabled={wishlistMutation.isPending}
                      onClick={() => wishlistMutation.mutate(rest.id)}
                    >
                      <Heart className="h-3.5 w-3.5 text-primary" />
                      Wishlist
                    </Button>
                    <Button
                      size="sm"
                      variant="ghost"
                      className="flex-1"
                      disabled={visitMutation.isPending}
                      onClick={() => visitMutation.mutate(rest.id)}
                    >
                      <CheckCircle2 className="h-3.5 w-3.5" />
                      Dikunjungi
                    </Button>
                  </div>
                </CardContent>
              </Card>
            );
          })}
        </div>
      )}
    </div>
  );
}
