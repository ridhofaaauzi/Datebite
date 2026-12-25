import { useState, type FormEvent } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Copy, DoorOpen, Sparkles, UserPlus, Users } from "lucide-react";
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
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  createPartnerRoom,
  fetchCurrentRoom,
  joinPartnerRoom,
  leavePartnerRoom,
} from "@/features/partner/partner-api";
import { ApiError } from "@/lib/api-client";
import { queryKeys } from "@/lib/query-keys";

export default function PartnerRoomPage() {
  const queryClient = useQueryClient();
  const { notify } = useToast();

  const [roomName, setRoomName] = useState("Ruang Makan Berdua");
  const [inviteCode, setInviteCode] = useState("");
  const [copied, setCopied] = useState(false);

  const { data: room, isLoading } = useQuery({
    queryKey: queryKeys.partnerRoom,
    queryFn: fetchCurrentRoom,
  });

  const createMutation = useMutation({
    mutationFn: (name: string) => createPartnerRoom(name),
    onSuccess: (created) => {
      queryClient.setQueryData(queryKeys.partnerRoom, created);
      notify("Ruang berhasil dibuat! Bagikan kode undangannya.", "success");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal membuat ruang",
        "error"
      );
    },
  });

  const joinMutation = useMutation({
    mutationFn: (code: string) => joinPartnerRoom(code),
    onSuccess: (joined) => {
      queryClient.setQueryData(queryKeys.partnerRoom, joined);
      setInviteCode("");
      notify("Berhasil bergabung ke ruang makan bersama!", "success");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal bergabung ke ruang",
        "error"
      );
    },
  });

  const leaveMutation = useMutation({
    mutationFn: (roomID: string) => leavePartnerRoom(roomID),
    onSuccess: () => {
      queryClient.setQueryData(queryKeys.partnerRoom, null);
      notify("Kamu telah keluar dari ruang bersama.", "info");
    },
    onError: (err) => {
      notify(
        err instanceof ApiError ? err.message : "Gagal keluar dari ruang",
        "error"
      );
    },
  });

  const handleCopyCode = async (code: string) => {
    try {
      await navigator.clipboard.writeText(code);
      setCopied(true);
      notify("Kode undangan disalin!", "success");
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      notify("Gagal menyalin kode", "error");
    }
  };

  const handleCreate = (e: FormEvent) => {
    e.preventDefault();
    createMutation.mutate(roomName);
  };

  const handleJoin = (e: FormEvent) => {
    e.preventDefault();
    if (!inviteCode.trim()) return;
    joinMutation.mutate(inviteCode.trim());
  };

  if (isLoading) {
    return (
      <div className="py-12 text-center text-sm text-muted-foreground">
        Memuat informasi ruang makan...
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold">Ruang Makan Bersama</h1>
        <p className="text-sm text-muted-foreground">
          Hubungkan akunmu dengan pasangan atau teman untuk mulai mencocokkan
          makanan.
        </p>
      </div>

      {room ? (
        <Card className="space-y-5 p-6">
          <div className="flex flex-wrap items-start justify-between gap-3">
            <div>
              <div className="flex items-center gap-2">
                <h2 className="text-xl font-bold">{room.name}</h2>
                <Badge
                  variant={
                    room.members.length >= 2 ? "solid" : "default"
                  }
                >
                  {room.members.length}/{room.maxMembers} Anggota
                </Badge>
              </div>
              <p className="mt-1 text-sm text-muted-foreground">
                {room.members.length < 2
                  ? "Bagikan kode di bawah ini agar pasanganmu bisa bergabung."
                  : "Kalian sudah terhubung! Yuk atur selera atau mulai Food Matching."}
              </p>
            </div>

            <Dialog>
              <DialogTrigger asChild>
                <Button
                  variant="ghost"
                  size="sm"
                  className="text-muted-foreground hover:text-destructive"
                >
                  <DoorOpen className="h-4 w-4" />
                  Keluar Ruang
                </Button>
              </DialogTrigger>
              <DialogContent>
                <DialogHeader>
                  <DialogTitle>Keluar dari ruang ini?</DialogTitle>
                  <DialogDescription>
                    Kamu bisa membuat ruang baru atau bergabung dengan kode lain
                    setelah keluar.
                  </DialogDescription>
                </DialogHeader>
                <div className="flex justify-end gap-2">
                  <DialogClose asChild>
                    <Button variant="outline">Batal</Button>
                  </DialogClose>
                  <Button
                    variant="destructive"
                    disabled={leaveMutation.isPending}
                    onClick={() => leaveMutation.mutate(room.id)}
                  >
                    {leaveMutation.isPending ? "Keluar..." : "Ya, Keluar"}
                  </Button>
                </div>
              </DialogContent>
            </Dialog>
          </div>

          <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl bg-background p-4">
            <div>
              <p className="text-xs font-medium text-muted-foreground">
                Kode Undangan
              </p>
              <p className="font-mono text-2xl font-extrabold tracking-widest text-primary">
                {room.inviteCode}
              </p>
            </div>
            <Button
              variant="outline"
              size="sm"
              onClick={() => handleCopyCode(room.inviteCode)}
            >
              {copied ? (
                <>
                  <Check className="h-4 w-4 text-primary" />
                  Tersalin
                </>
              ) : (
                <>
                  <Copy className="h-4 w-4" />
                  Salin Kode
                </>
              )}
            </Button>
          </div>

          <div className="space-y-2">
            <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              Anggota Ruang
            </p>
            <div className="grid gap-2 sm:grid-cols-2">
              {room.members.map((member) => (
                <div
                  key={member.userId}
                  className="flex items-center justify-between rounded-2xl border border-border/70 px-4 py-3"
                >
                  <span className="text-sm font-semibold">
                    {member.fullName}
                  </span>
                  <Badge variant="secondary">
                    {member.role === "owner" ? "Pembuat" : "Partner"}
                  </Badge>
                </div>
              ))}
            </div>
          </div>

          <div className="flex flex-wrap gap-3 pt-1">
            <Button asChild>
              <Link to="/preferences">Atur Preferensi Makanan</Link>
            </Button>
            <Button variant="secondary" asChild>
              <Link to="/matching">
                <Sparkles className="h-4 w-4" />
                Mulai Food Matching
              </Link>
            </Button>
          </div>
        </Card>
      ) : (
        <div className="grid gap-4 md:grid-cols-2">
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Users className="h-5 w-5 text-primary" />
                Buat Ruang Baru
              </CardTitle>
              <CardDescription>
                Buat ruang makan bersama dan dapatkan kode undangan unik.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleCreate} className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="room-name">Nama Ruang</Label>
                  <Input
                    id="room-name"
                    value={roomName}
                    onChange={(e) => setRoomName(e.target.value)}
                    placeholder="Contoh: Dinner Malam Minggu"
                    maxLength={80}
                  />
                </div>
                <Button
                  type="submit"
                  className="w-full"
                  disabled={createMutation.isPending}
                >
                  {createMutation.isPending ? "Membuat..." : "Buat Ruang"}
                </Button>
              </form>
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <UserPlus className="h-5 w-5 text-primary" />
                Gabung Pakai Kode
              </CardTitle>
              <CardDescription>
                Sudah dapat kode dari pasanganmu? Masukkan di sini.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleJoin} className="space-y-4">
                <div className="space-y-1.5">
                  <Label htmlFor="invite-code">Kode Undangan</Label>
                  <Input
                    id="invite-code"
                    value={inviteCode}
                    onChange={(e) =>
                      setInviteCode(e.target.value.toUpperCase())
                    }
                    placeholder="DATE-8291"
                    className="font-mono uppercase tracking-wider"
                    required
                  />
                </div>
                <Button
                  type="submit"
                  variant="secondary"
                  className="w-full"
                  disabled={joinMutation.isPending}
                >
                  {joinMutation.isPending ? "Bergabung..." : "Gabung Ruang"}
                </Button>
              </form>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
