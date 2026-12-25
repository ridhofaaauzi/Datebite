import { cn } from "@/lib/utils";

interface FoodLoaderProps {
  message?: string;
  fullScreen?: boolean;
  className?: string;
}

const foodIcons = ["🍜", "🍔", "🍣"] as const;

export function FoodLoader({
  message = "Menyiapkan meja berdua...",
  fullScreen = false,
  className,
}: FoodLoaderProps) {
  return (
    <div
      role="status"
      aria-live="polite"
      className={cn(
        "flex flex-col items-center justify-center gap-4 py-14 text-center",
        fullScreen && "min-h-[60vh]",
        className
      )}
    >
      <div className="relative flex items-center justify-center rounded-full bg-accent px-6 py-4 shadow-xs ring-1 ring-primary/15">
        <div className="flex items-end gap-3 text-2xl">
          {foodIcons.map((icon, idx) => (
            <span
              key={icon}
              className="animate-food-hop inline-block select-none"
              style={{ animationDelay: `${idx * 160}ms` }}
              aria-hidden="true"
            >
              {icon}
            </span>
          ))}
        </div>
      </div>

      <div className="space-y-1">
        <p className="text-sm font-semibold text-foreground">{message}</p>
        <p className="text-xs text-muted-foreground">
          Less Thinking, More Eating
        </p>
      </div>
    </div>
  );
}

export function CardGridSkeleton({ count = 4 }: { count?: number }) {
  return (
    <div
      role="status"
      aria-label="Memuat data"
      className="grid gap-4 sm:grid-cols-2"
    >
      {Array.from({ length: count }).map((_, idx) => (
        <div
          key={idx}
          className="space-y-4 rounded-3xl border border-border/70 bg-card p-5 shadow-xs"
        >
          <div className="flex items-start justify-between gap-3">
            <div className="flex-1 space-y-2">
              <div className="datebite-shimmer h-5 w-2/3 rounded-xl" />
              <div className="datebite-shimmer h-3.5 w-4/5 rounded-lg" />
            </div>
            <div className="datebite-shimmer h-6 w-14 rounded-full" />
          </div>
          <div className="flex gap-2">
            <div className="datebite-shimmer h-6 w-24 rounded-full" />
            <div className="datebite-shimmer h-6 w-16 rounded-full" />
          </div>
          <div className="flex gap-2 pt-1">
            <div className="datebite-shimmer h-9 flex-1 rounded-2xl" />
            <div className="datebite-shimmer h-9 w-24 rounded-2xl" />
          </div>
        </div>
      ))}
    </div>
  );
}
