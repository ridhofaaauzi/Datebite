import type { ComponentProps } from "react";
import * as DialogPrimitive from "@radix-ui/react-dialog";
import { X } from "lucide-react";
import { cn } from "@/lib/utils";

export const Sheet = DialogPrimitive.Root;
export const SheetTrigger = DialogPrimitive.Trigger;
export const SheetClose = DialogPrimitive.Close;

interface SheetContentProps
  extends ComponentProps<typeof DialogPrimitive.Content> {
  side?: "left" | "right" | "bottom";
}

export function SheetContent({
  side = "bottom",
  className,
  children,
  ...props
}: SheetContentProps) {
  const positionClass =
    side === "left"
      ? "inset-y-0 left-0 h-full w-72 rounded-r-3xl"
      : side === "right"
        ? "inset-y-0 right-0 h-full w-72 rounded-l-3xl"
        : "inset-x-0 bottom-0 max-h-[85vh] rounded-t-3xl";

  return (
    <DialogPrimitive.Portal>
      <DialogPrimitive.Overlay className="fixed inset-0 z-50 bg-foreground/40 backdrop-blur-[2px]" />
      <DialogPrimitive.Content
        className={cn(
          "fixed z-50 border border-border bg-card p-6 text-card-foreground shadow-xl outline-none",
          positionClass,
          className
        )}
        {...props}
      >
        {children}
        <DialogPrimitive.Close
          aria-label="Tutup panel"
          className="absolute top-4 right-4 rounded-xl p-1.5 text-muted-foreground hover:bg-secondary hover:text-foreground"
        >
          <X className="h-4 w-4" />
        </DialogPrimitive.Close>
      </DialogPrimitive.Content>
    </DialogPrimitive.Portal>
  );
}

export function SheetTitle({
  className,
  ...props
}: ComponentProps<typeof DialogPrimitive.Title>) {
  return (
    <DialogPrimitive.Title
      className={cn("text-lg font-bold", className)}
      {...props}
    />
  );
}
