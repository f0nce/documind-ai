"use client";

import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";

export default function DashboardPage() {
  const { data: stats } = useQuery({ queryKey: ["stats"], queryFn: async () => (await api.get("/api/dashboard/stats")).data });
  const { data: docs = [] } = useQuery({ queryKey: ["documents"], queryFn: async () => (await api.get("/api/documents")).data });
  const { data: activity = [] } = useQuery({ queryKey: ["activity"], queryFn: async () => (await api.get("/api/activity")).data });
  const cards = [
    ["Total documents", stats?.total_documents ?? 0],
    ["Processed", stats?.processed_documents ?? 0],
    ["Failed", stats?.failed_documents ?? 0],
    ["AI requests", stats?.total_ai_requests ?? 0]
  ];
  return <div><h1 className="text-3xl font-bold">Dashboard</h1><div className="mt-6 grid gap-4 md:grid-cols-4">{cards.map(([label, value]) => <div className="card p-5" key={label as string}><p className="text-sm text-slate-500">{label}</p><p className="mt-2 text-3xl font-bold">{value}</p></div>)}</div><div className="mt-6 grid gap-6 lg:grid-cols-2"><section className="card p-5"><h2 className="font-semibold">Recent documents</h2><div className="mt-4 grid gap-3">{docs.slice(0, 5).map((doc: any) => <div className="rounded-md border border-border p-3" key={doc.id}><p className="font-medium">{doc.title}</p><p className="text-sm text-slate-500">{doc.status}</p></div>)}</div></section><section className="card p-5"><h2 className="font-semibold">Recent activity</h2><div className="mt-4 grid gap-3">{activity.map((item: any, i: number) => <div className="rounded-md bg-muted p-3 text-sm" key={i}>{item.action}</div>)}</div></section></div></div>;
}
