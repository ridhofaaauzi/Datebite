import { Link } from "react-router-dom";
import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";

export default function LandingPage() {
  return (
    <div className="mx-auto flex min-h-screen max-w-5xl flex-col justify-between px-5 py-8">
      <header className="flex items-center justify-between">
        <span className="text-xl font-extrabold text-[#FF6B4A]">DateBite</span>
        <div className="flex items-center gap-2">
          <Link to="/auth">
            <Button variant="ghost" size="sm">
              Masuk
            </Button>
          </Link>
          <Link to="/dashboard">
            <Button size="sm">Mulai Sekarang</Button>
          </Link>
        </div>
      </header>

      <section className="my-12 grid gap-8 md:grid-cols-2 md:items-center">
        <div className="space-y-5">
          <span className="inline-block rounded-full bg-[#FFF0E8] px-3.5 py-1 text-xs font-semibold text-[#FF6B4A]">
            Less Thinking, More Eating.
          </span>
          <h1 className="text-4xl font-extrabold tracking-tight sm:text-5xl">
            Nggak perlu debat lagi mau makan apa berdua.
          </h1>
          <p className="text-base text-[#7C6A63]">
            Cocokkan selera makanan pasangan atau temanmu dalam hitungan menit,
            atau biarkan <strong>Terserah Mode</strong> memilihkan makanan
            terbaik sesuai budget dan lokasi kalian.
          </p>
          <div className="flex flex-wrap gap-3">
            <Link to="/auth">
              <Button size="lg">Buat Ruang Makan</Button>
            </Link>
            <Link to="/terserah">
              <Button variant="outline" size="lg">
                Coba Terserah Mode
              </Button>
            </Link>
          </div>
        </div>

        <Card className="space-y-4 p-6">
          <p className="text-xs font-semibold uppercase tracking-wider text-[#FF6B4A]">
            Cara Kerja DateBite
          </p>
          <ol className="space-y-3 text-sm text-[#5C4B44]">
            <li>1. Buat ruang bersama dan bagikan kode undangan unik.</li>
            <li>2. Atur makanan favorit, pantangan, dan toleransi pedas.</li>
            <li>3. Mulai Food Matching atau aktifkan Terserah Mode.</li>
            <li>4. Temukan restoran terdekat sesuai budget & langsung navigasi.</li>
          </ol>
        </Card>
      </section>

      <footer className="text-center text-xs text-[#7C6A63]">
        DateBite — Because every date deserves a delicious decision.
      </footer>
    </div>
  );
}
