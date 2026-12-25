import { useState } from "react";
import { Check, Copy, Plus, Receipt, Trash2 } from "lucide-react";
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
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { cn, formatRupiah } from "@/lib/utils";

type Owner = "me" | "partner" | "shared";

interface BillItem {
  id: number;
  name: string;
  price: number;
  owner: Owner;
}

export default function SplitBillPage() {
  const { notify } = useToast();
  const [mode, setMode] = useState<"equal" | "itemized">("itemized");

  // Equal mode state
  const [equalTotal, setEqualTotal] = useState("150000");

  // Itemized mode state
  const [items, setItems] = useState<BillItem[]>([
    { id: 1, name: "Bakso Special", price: 35000, owner: "me" },
    { id: 2, name: "Mie Ayam Pangsit", price: 32000, owner: "partner" },
    { id: 3, name: "Dimsum Sharing", price: 45000, owner: "shared" },
  ]);
  const [newName, setNewName] = useState("");
  const [newPrice, setNewPrice] = useState("");
  const [newOwner, setNewOwner] = useState<Owner>("shared");

  // Shared charges
  const [taxPercent, setTaxPercent] = useState("10");
  const [servicePercent, setServicePercent] = useState("5");
  const [copied, setCopied] = useState(false);

  const taxRate = Math.max(0, Number(taxPercent) || 0) / 100;
  const serviceRate = Math.max(0, Number(servicePercent) || 0) / 100;
  const multiplier = 1 + taxRate + serviceRate;

  let myTotal = 0;
  let partnerTotal = 0;

  if (mode === "equal") {
    const base = Math.max(0, Number(equalTotal) || 0);
    const grand = base * multiplier;
    myTotal = Math.round(grand / 2);
    partnerTotal = Math.round(grand - myTotal);
  } else {
    let mySub = 0;
    let partnerSub = 0;
    for (const item of items) {
      if (item.owner === "me") mySub += item.price;
      else if (item.owner === "partner") partnerSub += item.price;
      else {
        mySub += item.price / 2;
        partnerSub += item.price / 2;
      }
    }
    myTotal = Math.round(mySub * multiplier);
    partnerTotal = Math.round(partnerSub * multiplier);
  }

  const grandTotal = myTotal + partnerTotal;

  const handleAddItem = () => {
    const priceNum = Number(newPrice);
    if (!newName.trim() || !priceNum || priceNum <= 0) {
      notify("Isi nama menu dan harga yang valid.", "info");
      return;
    }
    setItems((prev) => [
      ...prev,
      { id: Date.now(), name: newName.trim(), price: priceNum, owner: newOwner },
    ]);
    setNewName("");
    setNewPrice("");
  };

  const handleCopySummary = async () => {
    const summary = [
      "🍽️ Ringkasan Split Bill DateBite",
      `Total Tagihan: ${formatRupiah(grandTotal)} (termasuk pajak ${taxPercent}% & service ${servicePercent}%)`,
      `• Bagian Kamu: ${formatRupiah(myTotal)}`,
      `• Bagian Partner: ${formatRupiah(partnerTotal)}`,
    ].join("\n");

    try {
      await navigator.clipboard.writeText(summary);
      setCopied(true);
      notify("Ringkasan Split Bill disalin!", "success");
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      notify("Gagal menyalin ringkasan", "error");
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="flex items-center gap-2 text-2xl font-extrabold">
          <Receipt className="h-6 w-6 text-primary" />
          Split Bill Berdua
        </h1>
        <p className="text-sm text-muted-foreground">
          Hitung patungan makan bersama secara adil, lengkap dengan pajak dan
          service charge.
        </p>
      </div>

      <Tabs
        value={mode}
        onValueChange={(v) => setMode(v as "equal" | "itemized")}
      >
        <TabsList>
          <TabsTrigger value="itemized">Per Menu</TabsTrigger>
          <TabsTrigger value="equal">Bagi Rata (50/50)</TabsTrigger>
        </TabsList>

        <TabsContent value="itemized" className="space-y-4">
          <Card className="space-y-4">
            <CardHeader className="mb-0">
              <CardTitle className="text-base">Tambah Pesanan</CardTitle>
            </CardHeader>
            <CardContent className="space-y-3">
              <div className="grid gap-2 sm:grid-cols-3">
                <Input
                  placeholder="Nama menu (mis. Es Teh)"
                  value={newName}
                  onChange={(e) => setNewName(e.target.value)}
                />
                <Input
                  type="number"
                  min={0}
                  placeholder="Harga (Rp)"
                  value={newPrice}
                  onChange={(e) => setNewPrice(e.target.value)}
                />
                <div className="flex gap-1">
                  {(
                    [
                      { v: "me", l: "Kamu" },
                      { v: "partner", l: "Partner" },
                      { v: "shared", l: "Berdua" },
                    ] as const
                  ).map((opt) => (
                    <button
                      key={opt.v}
                      type="button"
                      onClick={() => setNewOwner(opt.v)}
                      className={cn(
                        "flex-1 cursor-pointer rounded-xl text-xs font-semibold transition-colors",
                        newOwner === opt.v
                          ? "bg-primary text-primary-foreground"
                          : "bg-secondary text-secondary-foreground"
                      )}
                    >
                      {opt.l}
                    </button>
                  ))}
                </div>
              </div>
              <Button size="sm" onClick={handleAddItem}>
                <Plus className="h-4 w-4" />
                Tambah Item
              </Button>
            </CardContent>
          </Card>

          <Card className="space-y-2">
            {items.length === 0 ? (
              <p className="py-4 text-center text-sm text-muted-foreground">
                Belum ada item pesanan.
              </p>
            ) : (
              items.map((item) => (
                <div
                  key={item.id}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-2xl border border-border/70 px-3.5 py-2.5"
                >
                  <div>
                    <p className="text-sm font-semibold">{item.name}</p>
                    <p className="text-xs text-muted-foreground">
                      {formatRupiah(item.price)}
                    </p>
                  </div>
                  <div className="flex items-center gap-2">
                    <Badge
                      variant={item.owner === "shared" ? "solid" : "secondary"}
                    >
                      {item.owner === "me"
                        ? "Kamu"
                        : item.owner === "partner"
                          ? "Partner"
                          : "Berdua"}
                    </Badge>
                    <Button
                      size="icon"
                      variant="ghost"
                      className="h-8 w-8 text-muted-foreground hover:text-destructive"
                      onClick={() =>
                        setItems((prev) => prev.filter((i) => i.id !== item.id))
                      }
                      aria-label="Hapus item"
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                </div>
              ))
            )}
          </Card>
        </TabsContent>

        <TabsContent value="equal">
          <Card className="space-y-3">
            <Label htmlFor="equal-total">Subtotal Tagihan (Sebelum Pajak)</Label>
            <Input
              id="equal-total"
              type="number"
              min={0}
              value={equalTotal}
              onChange={(e) => setEqualTotal(e.target.value)}
            />
          </Card>
        </TabsContent>
      </Tabs>

      <Card className="grid gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <Label htmlFor="tax-pct">Pajak / PB1 (%)</Label>
          <Input
            id="tax-pct"
            type="number"
            min={0}
            max={50}
            value={taxPercent}
            onChange={(e) => setTaxPercent(e.target.value)}
          />
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="srv-pct">Service Charge (%)</Label>
          <Input
            id="srv-pct"
            type="number"
            min={0}
            max={50}
            value={servicePercent}
            onChange={(e) => setServicePercent(e.target.value)}
          />
        </div>
      </Card>

      <Card className="border-primary/60 bg-accent/40 space-y-4 p-6">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div>
            <CardDescription>Total Keseluruhan</CardDescription>
            <p className="text-3xl font-extrabold text-primary">
              {formatRupiah(grandTotal)}
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={handleCopySummary}>
            {copied ? (
              <>
                <Check className="h-4 w-4 text-primary" />
                Tersalin
              </>
            ) : (
              <>
                <Copy className="h-4 w-4" />
                Salin untuk WhatsApp
              </>
            )}
          </Button>
        </div>

        <div className="grid gap-3 sm:grid-cols-2">
          <div className="rounded-2xl bg-card p-4">
            <p className="text-xs font-medium text-muted-foreground">
              Bagian Kamu
            </p>
            <p className="text-xl font-extrabold">{formatRupiah(myTotal)}</p>
          </div>
          <div className="rounded-2xl bg-card p-4">
            <p className="text-xs font-medium text-muted-foreground">
              Bagian Partner
            </p>
            <p className="text-xl font-extrabold">
              {formatRupiah(partnerTotal)}
            </p>
          </div>
        </div>
      </Card>
    </div>
  );
}
