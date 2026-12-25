import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { CheckCircle2, Heart, Navigation, Star, Trash2 } from "lucide-react";
import { Link } from "react-router-dom";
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
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { recordVisit } from "@/features/history/history-api";
import {
  fetchWishlists,
  removeWishlist,
} from "@/features/wishlist/wishlist-api";
import { ApiError } from "@/lib/api-client";
import { queryKeys } from "@/lib/query-keys";

export default function WishlistPage() {
  const queryClient = useQueryClient();
  const { notify } = useToast();
  const [scope, setScope] = useState<"all" | "shared" | "personal">("all");

  const { data: items = [], isLoading } = useQuery({
    queryKey: [...queryKeys.wishlists, scope],
    queryFn: () => fetchWishlists(scope),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => removeWishlist(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.wishlists });
      notify("Restoran dihapus dari wishlist.", "info");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal menghapus wishlist",
        "error"
      );
    },
  });

  const visitMutation = useMutation({
    mutationFn: (restaurantId: string) => recordVisit({ restaurantId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.history });
      notify("Tercatat ke Riwayat Makan Bersama!", "success");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal mencatat riwayat",
        "error"
      );
    },
  });

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-extrabold">Wishlist Date</h1>
          <p className="text-sm text-muted-foreground">
            Daftar restoran favorit yang ingin kamu kunjungi sendiri atau
            bersama pasangan.
          </p>
        </div>
        <Button variant="outline" size="sm" asChild>
          <Link to="/restaurants">Jelajahi Restoran</Link>
        </Button>
      </div>

      <Tabs
        value={scope}
        onValueChange={(val) =>
          setScope(val as "all" | "shared" | "personal")
        }
      >
        <TabsList>
          <TabsTrigger value="all">Semua</TabsTrigger>
          <TabsTrigger value="shared">Bersama Pasangan</TabsTrigger>
          <TabsTrigger value="personal">Pribadi</TabsTrigger>
        </TabsList>
      </Tabs>

      {isLoading ? (
        <CardGridSkeleton count={4} />
      ) : items.length === 0 ? (
        <Card className="space-y-3 p-8 text-center">
          <Heart className="mx-auto h-8 w-8 text-primary/70" />
          <p className="text-sm text-muted-foreground">
            Belum ada restoran di wishlist ini. Yuk cari restoran dan simpan
            favoritmu!
          </p>
          <div>
            <Button asChild>
              <Link to="/restaurants">Cari Restoran</Link>
            </Button>
          </div>
        </Card>
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          {items.map((item) => (
            <Card
              key={item.id}
              className="flex flex-col justify-between gap-4"
            >
              <CardHeader className="mb-0">
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <CardTitle>{item.restaurantName}</CardTitle>
                    <CardDescription className="mt-0.5 text-xs">
                      {item.address}
                    </CardDescription>
                  </div>
                  <Badge variant={item.isShared ? "solid" : "secondary"}>
                    {item.isShared ? "Bersama" : "Pribadi"}
                  </Badge>
                </div>
              </CardHeader>

              <CardContent className="space-y-3">
                <div className="flex flex-wrap items-center gap-2">
                  {item.priceRangeLabel && (
                    <Badge variant="outline">{item.priceRangeLabel}</Badge>
                  )}
                  {item.rating !== undefined && (
                    <Badge variant="outline" className="gap-1">
                      <Star className="h-3 w-3 fill-primary text-primary" />
                      {item.rating.toFixed(1)}
                    </Badge>
                  )}
                  <span className="text-xs text-muted-foreground">
                    oleh {item.addedByName}
                  </span>
                </div>

                {item.notes && (
                  <p className="text-xs text-muted-foreground">
                    Catatan: {item.notes}
                  </p>
                )}

                <div className="flex flex-wrap gap-2 pt-1">
                  <Button size="sm" className="flex-1" asChild>
                    <a
                      href={item.googleMapsUrl}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      <Navigation className="h-3.5 w-3.5" />
                      Navigasi
                    </a>
                  </Button>
                  <Button
                    size="sm"
                    variant="secondary"
                    disabled={visitMutation.isPending}
                    onClick={() => visitMutation.mutate(item.restaurantId)}
                  >
                    <CheckCircle2 className="h-3.5 w-3.5" />
                    Dikunjungi
                  </Button>
                  <Dialog>
                    <DialogTrigger asChild>
                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-9 w-9 text-muted-foreground hover:text-destructive"
                        aria-label="Hapus wishlist"
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    </DialogTrigger>
                    <DialogContent>
                      <DialogHeader>
                        <DialogTitle>Hapus dari Wishlist?</DialogTitle>
                        <DialogDescription>
                          <strong>{item.restaurantName}</strong> akan dihapus
                          dari daftar wishlist{" "}
                          {item.isShared ? "bersama" : "pribadimu"}.
                        </DialogDescription>
                      </DialogHeader>
                      <div className="flex justify-end gap-2">
                        <DialogClose asChild>
                          <Button variant="outline">Batal</Button>
                        </DialogClose>
                        <DialogClose asChild>
                          <Button
                            variant="destructive"
                            disabled={deleteMutation.isPending}
                            onClick={() => deleteMutation.mutate(item.id)}
                          >
                            Ya, Hapus
                          </Button>
                        </DialogClose>
                      </div>
                    </DialogContent>
                  </Dialog>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
