"use client";

import Link from "next/link";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, apiError } from "@/lib/api";
import { StatusBadge } from "@/components/status-badge";

export default function DocumentsPage() {
  const qc = useQueryClient();
  const [workspaceId, setWorkspaceId] = useState("");
  const [filter, setFilter] = useState("");
  const { data: workspaces = [] } = useQuery({ queryKey: ["workspaces"], queryFn: async () => (await api.get("/api/workspaces")).data });
  const { data: docs = [] } = useQuery({
    queryKey: ["documents"],
    queryFn: async () => (await api.get("/api/documents")).data,
    refetchInterval: 3000,
  });
  const upload = useMutation({
    mutationFn: async (form: FormData) => (await api.post("/api/documents/upload", form)).data,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["documents"] }),
  });
  const filtered = docs.filter((doc: any) => doc.title.toLowerCase().includes(filter.toLowerCase()));

  return (
    <div>
      <div className="flex flex-wrap items-center justify-between gap-3"><h1 className="text-3xl font-bold">Documents</h1><span className="badge">PDF, DOCX, TXT</span></div>
      <section className="card mt-6 p-5">
        <h2 className="font-semibold">Upload document</h2>
        <form className="mt-4 grid gap-3 md:grid-cols-[1fr_1fr_auto]" onSubmit={(e) => { e.preventDefault(); upload.mutate(new FormData(e.currentTarget)); }}>
          <select className="input" name="workspace_id" required value={workspaceId} onChange={(e) => setWorkspaceId(e.target.value)}>
            <option value="">Select workspace</option>
            {workspaces.filter((ws: any) => ws.role !== "viewer").map((ws: any) => <option key={ws.id} value={ws.id}>{ws.name}</option>)}
          </select>
          <input className="input pt-2" name="file" type="file" required accept=".pdf,.docx,.txt" />
          <button className="btn btn-primary" disabled={upload.isPending}>{upload.isPending ? "Uploading..." : "Upload"}</button>
        </form>
        {upload.isError && <p className="mt-3 text-sm text-rose-600">{apiError(upload.error)}</p>}
      </section>
      <input className="input mt-6 max-w-md" placeholder="Filter documents" value={filter} onChange={(e) => setFilter(e.target.value)} />
      <div className="card mt-4 overflow-hidden"><table className="w-full text-left text-sm"><thead className="bg-muted"><tr><th className="p-3">Name</th><th className="p-3">Type</th><th className="p-3">Status</th><th className="p-3">Tags</th></tr></thead><tbody>{filtered.map((doc: any) => <tr className="border-t border-border" key={doc.id}><td className="p-3"><Link className="font-medium text-brand" href={`/documents/${doc.id}`}>{doc.title}</Link></td><td className="p-3 uppercase">{doc.file_type}</td><td className="p-3"><StatusBadge status={doc.status} /></td><td className="p-3">{doc.tags?.join(", ")}</td></tr>)}</tbody></table></div>
    </div>
  );
}
