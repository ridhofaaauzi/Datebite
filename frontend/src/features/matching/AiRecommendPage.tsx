import { useState, type FormEvent } from "react";
import { useMutation, useQuery } from "@tanstack/react-query";
import { Bot, Compass, Flame, Send, Sparkles, Users } from "lucide-react";
import { Link } from "react-router-dom";
import { FoodLoader } from "@/components/feedback/FoodLoader";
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
  requestAIRecommendation,
  type AIRecommendResponse,
} from "@/features/matching/matching-api";
import { fetchCurrentRoom } from "@/features/partner/partner-api";
import { ApiError } from "@/lib/api-client";
import { queryKeys } from "@/lib/query-keys";
import { formatRupiah } from "@/lib/utils";

const quickPrompts = [
  "Aku mau makan, tapi jangan yang berat, jangan pedas, jangan mahal.",
  "Lagi hujan dan dingin, pengen yang berkuah hangat di bawah 100rb.",
  "Pengen makanan Jepang atau Korea buat suasana spesial.",
  "Mau yang pedas dan mengenyangkan, tapi jangan seafood.",
];

export default function AiRecommendPage() {
  const { notify } = useToast();
  const [prompt, setPrompt] = useState("");
  const [result, setResult] = useState<AIRecommendResponse | null>(null);

  const { data: room, isLoading: roomLoading } = useQuery({
    queryKey: queryKeys.partnerRoom,
    queryFn: fetchCurrentRoom,
  });

  const aiMutation = useMutation({
    mutationFn: (text: string) => requestAIRecommendation(text),
    onSuccess: (data) => {
      setResult(data);
    },
    onError: (err) => {
      notify(
        err instanceof ApiError
          ? err.message
          : "Gagal memproses rekomendasi AI",
        "error"
      );
    },
  });

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (prompt.trim().length < 3) {
      notify("Tulis keinginan makanmu minimal 3 karakter.", "info");
      return;
    }
    aiMutation.mutate(prompt.trim());
  };

  if (roomLoading) {
    return <FoodLoader message="Menyiapkan DateBite AI..." />;
  }

  if (!room) {
    return (
      <Card className="space-y-4 p-6 text-center">
        <Users className="mx-auto h-8 w-8 text-primary" />
        <div className="space-y-1">
          <h1 className="text-xl font-extrabold">Hubungkan Ruang Dulu</h1>
          <p className="text-sm text-muted-foreground">
            Buat atau gabung ke ruang makan bersama agar DateBite AI bisa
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
        <h1 className="flex items-center gap-2 text-2xl font-extrabold">
          <Bot className="h-6 w-6 text-primary" />
          Tanya DateBite AI
        </h1>
        <p className="text-sm text-muted-foreground">
          Ceritakan keinginan makanmu dengan bahasa sehari-hari. AI akan
          memahami batasanmu sekaligus menjaga pantangan pasanganmu.
        </p>
      </div>

      <Card className="space-y-4">
        <form onSubmit={handleSubmit} className="space-y-3">
          <textarea
            rows={3}
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            placeholder="Contoh: Aku mau makan, tapi jangan yang berat, jangan pedas, jangan mahal..."
            className="w-full rounded-2xl border border-input bg-card p-3.5 text-sm text-foreground placeholder:text-muted-foreground outline-none focus:border-primary focus:ring-2 focus:ring-ring/25"
          />
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="text-xs text-muted-foreground">
              Aktif untuk ruang: <strong>{room.name}</strong>
            </span>
            <Button type="submit" disabled={aiMutation.isPending}>
              <Send className="h-4 w-4" />
              {aiMutation.isPending ? "Menganalisis..." : "Cari Rekomendasi"}
            </Button>
          </div>
        </form>

        <div className="space-y-2 pt-1">
          <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            Contoh Cepat
          </p>
          <div className="flex flex-wrap gap-2">
            {quickPrompts.map((example) => (
              <button
                key={example}
                type="button"
                onClick={() => {
                  setPrompt(example);
                  aiMutation.mutate(example);
                }}
                className="cursor-pointer rounded-2xl bg-secondary px-3 py-1.5 text-left text-xs font-medium text-secondary-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
              >
                &ldquo;{example}&rdquo;
              </button>
            ))}
          </div>
        </div>
      </Card>

      {result && (
        <div className="space-y-4 animate-in fade-in duration-300">
          <Card className="border-primary/40 bg-accent/40 space-y-3">
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div className="flex items-start gap-2">
                <Sparkles className="mt-0.5 h-5 w-5 shrink-0 text-primary" />
                <p className="text-sm font-semibold">{result.summary}</p>
              </div>
              {result.aiEngine && (
                <Badge variant="outline">
                  {result.aiEngine === "gemini" ? "Gemini AI" : "Smart Local AI"}
                </Badge>
              )}
            </div>
            <div className="flex flex-wrap gap-1.5">
              {result.interpretedConstraints.map((label) => (
                <Badge key={label} variant="solid">
                  {label}
                </Badge>
              ))}
            </div>
          </Card>

          {result.recommendations.length > 0 && (
            <div className="grid gap-4 sm:grid-cols-2">
              {result.recommendations.map((item) => (
                <Card
                  key={item.foodId}
                  className="flex flex-col justify-between gap-3"
                >
                  <CardHeader className="mb-0">
                    <div className="flex items-start justify-between gap-2">
                      <div>
                        <CardTitle>{item.foodName}</CardTitle>
                        <CardDescription>{item.categoryName}</CardDescription>
                      </div>
                      <Badge variant={item.rank === 1 ? "solid" : "secondary"}>
                        #{item.rank} Rekomendasi
                      </Badge>
                    </div>
                  </CardHeader>
                  <CardContent className="space-y-3">
                    {item.description && (
                      <p className="text-xs text-muted-foreground">
                        {item.description}
                      </p>
                    )}
                    <div className="flex flex-wrap gap-2">
                      <Badge variant="outline">
                        {formatRupiah(item.estimatedMinPrice)}–
                        {formatRupiah(item.estimatedMaxPrice)}
                      </Badge>
                      <Badge variant="outline" className="gap-1">
                        <Flame className="h-3 w-3 text-primary" />
                        Pedas Lv.{item.spiceLevel}
                      </Badge>
                    </div>
                    <Button size="sm" className="w-full" asChild>
                      <Link
                        to={`/restaurants?food=${encodeURIComponent(item.foodName)}&budget=${item.budgetTier}`}
                      >
                        <Compass className="h-3.5 w-3.5" />
                        Cari Restoran {item.foodName}
                      </Link>
                    </Button>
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
