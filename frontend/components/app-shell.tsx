"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { BarChart3, FileText, LogOut, Search, Settings, Shield, Users } from "lucide-react";
import { useAuthStore } from "@/lib/auth-store";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

const nav = [
  { href: "/dashboard", label: "Dashboard", icon: BarChart3 },
  { href: "/documents", label: "Documents", icon: FileText },
  { href: "/search", label: "Search", icon: Search },
  { href: "/workspace", label: "Workspace", icon: Users },
  { href: "/settings", label: "Settings", icon: Settings },
  { href: "/admin", label: "Admin", icon: Shield }
];

export function AppShell({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const logout = useAuthStore((s) => s.logout);
  const { data: me } = useQuery({ queryKey: ["me"], queryFn: async () => (await api.get("/api/me")).data });
  const visibleNav = nav.filter((item) => item.href !== "/admin" || me?.is_admin);
  return (
    <div className="min-h-screen lg:grid lg:grid-cols-[240px_1fr]">
      <aside className="border-r border-border bg-white p-5">
        <Link href="/dashboard" className="text-xl font-bold">DocuMind AI</Link>
        <nav className="mt-8 grid gap-1">
          {visibleNav.map((item) => <Link className="flex items-center gap-3 rounded-md px-3 py-2 text-sm hover:bg-muted" href={item.href} key={item.href}><item.icon size={18} />{item.label}</Link>)}
        </nav>
        <button className="btn btn-secondary mt-8 w-full" onClick={async () => { try { const refreshToken = localStorage.getItem("documind_refresh_token"); if (refreshToken) await api.post("/api/auth/logout", { refresh_token: refreshToken }); } finally { logout(); router.push("/login"); } }}><LogOut size={16} /> Logout</button>
      </aside>
      <main className="p-6 lg:p-8">{children}</main>
    </div>
  );
}
