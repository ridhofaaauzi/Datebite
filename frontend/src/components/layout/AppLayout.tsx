import { useState } from "react";
import { NavLink, Outlet, useNavigate } from "react-router-dom";
import {
  Bot,
  Compass,
  Dice5,
  Download,
  Heart,
  History,
  Home,
  LogOut,
  Menu,
  Receipt,
  SlidersHorizontal,
  Sparkles,
  UserCircle2,
  Users,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { useAuth } from "@/features/auth/AuthContext";
import { usePwaInstall } from "@/hooks/usePwaInstall";
import { cn } from "@/lib/utils";

const navItems = [
  { to: "/dashboard", label: "Beranda", icon: Home },
  { to: "/partner", label: "Ruang", icon: Users },
  { to: "/preferences", label: "Selera", icon: SlidersHorizontal },
  { to: "/matching", label: "Match", icon: Sparkles },
  { to: "/terserah", label: "Terserah", icon: Dice5 },
  { to: "/ai", label: "Tanya AI", icon: Bot },
  { to: "/restaurants", label: "Restoran", icon: Compass },
  { to: "/wishlist", label: "Wishlist", icon: Heart },
  { to: "/history", label: "Riwayat", icon: History },
  { to: "/split-bill", label: "Split Bill", icon: Receipt },
  { to: "/profile", label: "Profil", icon: UserCircle2 },
];

export function AppLayout() {
  const { user, logout } = useAuth();
  const { canInstall, install } = usePwaInstall();
  const navigate = useNavigate();
  const [drawerOpen, setDrawerOpen] = useState(false);

  const handleLogout = async () => {
    setDrawerOpen(false);
    await logout();
    navigate("/auth", { replace: true });
  };

  return (
    <div className="min-h-screen bg-background pb-20 md:flex md:h-screen md:overflow-hidden md:pb-0">
      <aside className="hidden w-64 shrink-0 border-r border-border/70 bg-card p-5 md:flex md:h-screen md:flex-col">
        <div className="mb-6 flex shrink-0 items-center gap-2">
          <span className="inline-flex h-9 w-9 items-center justify-center rounded-2xl bg-primary font-extrabold text-primary-foreground">
            DB
          </span>
          <div>
            <p className="font-bold leading-tight">DateBite</p>
            <p className="text-xs text-muted-foreground">
              Less Thinking, More Eating
            </p>
          </div>
        </div>

        <nav className="flex flex-1 flex-col gap-1 overflow-y-auto pr-1">
          {navItems.map(({ to, label, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              className={({ isActive }) =>
                cn(
                  "flex items-center gap-3 rounded-2xl px-3.5 py-2.5 text-sm font-medium transition-colors",
                  isActive
                    ? "bg-accent font-semibold text-accent-foreground"
                    : "text-foreground/80 hover:bg-background"
                )
              }
            >
              <Icon className="h-4 w-4" />
              {label}
            </NavLink>
          ))}
        </nav>

        {canInstall && (
          <Button
            variant="secondary"
            size="sm"
            className="mt-3 w-full shrink-0"
            onClick={() => void install()}
          >
            <Download className="h-4 w-4 text-primary" />
            Install DateBite
          </Button>
        )}

        {user && (
          <div className="mt-4 shrink-0 border-t border-border/70 pt-4">
            <p className="truncate text-sm font-semibold">{user.fullName}</p>
            <p className="truncate text-xs text-muted-foreground">
              {user.email}
            </p>
            <Button
              variant="ghost"
              size="sm"
              className="mt-2 w-full justify-start px-2 text-muted-foreground hover:text-destructive"
              onClick={handleLogout}
            >
              <LogOut className="h-4 w-4" />
              Keluar
            </Button>
          </div>
        )}
      </aside>

      <div className="flex-1 md:h-screen md:overflow-y-auto">
        <header className="sticky top-0 z-30 flex items-center justify-between border-b border-border/70 bg-card/90 px-4 py-3 backdrop-blur md:hidden">
          <div className="flex items-center gap-2">
            <Sheet open={drawerOpen} onOpenChange={setDrawerOpen}>
              <SheetTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-9 w-9"
                  aria-label="Buka menu navigasi"
                >
                  <Menu className="h-5 w-5" />
                </Button>
              </SheetTrigger>
              <SheetContent side="left" className="flex flex-col">
                <SheetTitle className="mb-6 text-primary">DateBite</SheetTitle>
                <nav className="flex flex-1 flex-col gap-1">
                  {navItems.map(({ to, label, icon: Icon }) => (
                    <NavLink
                      key={to}
                      to={to}
                      onClick={() => setDrawerOpen(false)}
                      className={({ isActive }) =>
                        cn(
                          "flex items-center gap-3 rounded-2xl px-3.5 py-2.5 text-sm font-medium transition-colors",
                          isActive
                            ? "bg-accent font-semibold text-accent-foreground"
                            : "text-foreground/80 hover:bg-background"
                        )
                      }
                    >
                      <Icon className="h-4 w-4" />
                      {label}
                    </NavLink>
                  ))}
                </nav>
                {user && (
                  <div className="mt-4 border-t border-border/70 pt-4">
                    <p className="truncate text-sm font-semibold">
                      {user.fullName}
                    </p>
                    <p className="truncate text-xs text-muted-foreground">
                      {user.email}
                    </p>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="mt-2 w-full justify-start px-2 text-muted-foreground hover:text-destructive"
                      onClick={handleLogout}
                    >
                      <LogOut className="h-4 w-4" />
                      Keluar
                    </Button>
                  </div>
                )}
              </SheetContent>
            </Sheet>
            <span className="font-bold text-primary">DateBite</span>
          </div>

          <Button
            variant="ghost"
            size="sm"
            onClick={handleLogout}
            className="h-8 px-2 text-xs text-muted-foreground"
          >
            <LogOut className="h-3.5 w-3.5" />
            Keluar
          </Button>
        </header>

        <main className="mx-auto max-w-4xl p-4 sm:p-6">
          <Outlet />
        </main>
      </div>

      <nav className="fixed right-0 bottom-0 left-0 z-30 grid grid-cols-5 border-t border-border/70 bg-card px-2 py-2 md:hidden">
        {[
          navItems[0],
          navItems[3],
          navItems[4],
          navItems[5],
          navItems[6],
        ].map(({ to, label, icon: Icon }) => (
          <NavLink
            key={to}
            to={to}
            className={({ isActive }) =>
              cn(
                "flex flex-col items-center gap-1 rounded-xl py-1 text-[11px] font-medium",
                isActive ? "text-primary" : "text-muted-foreground"
              )
            }
          >
            <Icon className="h-4 w-4" />
            {label}
          </NavLink>
        ))}
      </nav>
    </div>
  );
}
