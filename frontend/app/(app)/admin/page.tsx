"use client";

import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

export default function AdminPage() {
  const { data: users = [] } = useQuery({ queryKey: ["admin-users"], queryFn: async () => (await api.get("/api/admin/users")).data });
  const { data: docs = [] } = useQuery({ queryKey: ["admin-docs"], queryFn: async () => (await api.get("/api/admin/documents")).data });
  const { data: requests = [] } = useQuery({ queryKey: ["admin-ai"], queryFn: async () => (await api.get("/api/admin/ai-requests")).data });
  return <div><h1 className="text-3xl font-bold">Admin</h1><div className="mt-6 grid gap-4 md:grid-cols-4">{[["Users", users.length], ["Documents", docs.length], ["AI requests", requests.length], ["Queue status", "NATS online"]].map(([k, v]) => <div className="card p-5" key={k as string}><p className="text-sm text-slate-500">{k}</p><p className="mt-2 text-2xl font-bold">{v}</p></div>)}</div><section className="card mt-6 p-5"><h2 className="font-semibold">Failed jobs</h2><p className="mt-3 text-sm text-slate-600">Failures are written to activity logs and document status.</p></section></div>;
}
