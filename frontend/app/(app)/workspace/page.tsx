"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { api, apiError } from "@/lib/api";

export default function WorkspacePage() {
  const qc = useQueryClient();
  const [name, setName] = useState("");
  const [selected, setSelected] = useState<any>(null);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("member");
  const { data: workspaces = [] } = useQuery({ queryKey: ["workspaces"], queryFn: async () => (await api.get("/api/workspaces")).data });
  const { data: members = [] } = useQuery({
    queryKey: ["workspace-members", selected?.id],
    queryFn: async () => (await api.get(`/api/workspaces/${selected.id}/members`)).data,
    enabled: Boolean(selected?.id),
  });
  const create = useMutation({ mutationFn: async () => (await api.post("/api/workspaces", { name })).data, onSuccess: () => { setName(""); qc.invalidateQueries({ queryKey: ["workspaces"] }); } });
  const invite = useMutation({ mutationFn: async () => (await api.post(`/api/workspaces/${selected.id}/invite`, { email, role })).data, onSuccess: () => { setEmail(""); qc.invalidateQueries({ queryKey: ["workspace-members", selected?.id] }); } });

  return <div><h1 className="text-3xl font-bold">Workspace</h1><section className="card mt-6 p-5"><h2 className="font-semibold">Create workspace</h2><div className="mt-4 flex gap-3"><input className="input max-w-md" value={name} onChange={(e) => setName(e.target.value)} placeholder="Acme Legal Ops" /><button className="btn btn-primary" disabled={!name.trim() || create.isPending} onClick={() => create.mutate()}>Create</button></div>{create.isError && <p className="mt-3 text-sm text-rose-600">{apiError(create.error)}</p>}</section><div className="mt-6 grid gap-4">{workspaces.map((ws: any) => <button className="card p-5 text-left" key={ws.id} onClick={() => setSelected(ws)}><div className="flex flex-wrap items-center justify-between gap-2"><div><h2 className="font-semibold">{ws.name}</h2><p className="text-sm text-slate-500">{ws.id}</p></div><span className="badge">{ws.role}</span></div></button>)}</div>{selected && <section className="card mt-6 p-5"><h2 className="font-semibold">{selected.name} members</h2>{["owner", "admin"].includes(selected.role) && <form className="mt-4 flex flex-wrap gap-3" onSubmit={(e) => { e.preventDefault(); invite.mutate(); }}><input className="input max-w-sm" type="email" required value={email} onChange={(e) => setEmail(e.target.value)} placeholder="registered-user@example.com" /><select className="input max-w-40" value={role} onChange={(e) => setRole(e.target.value)}><option value="admin">Admin</option><option value="member">Member</option><option value="viewer">Viewer</option></select><button className="btn btn-primary" disabled={invite.isPending}>Add member</button></form>}{invite.isError && <p className="mt-3 text-sm text-rose-600">{apiError(invite.error)}</p>}<div className="mt-5 grid gap-2">{members.map((member: any) => <div className="rounded-md border border-border p-3" key={member.id}><div className="flex justify-between gap-3"><div><p className="font-medium">{member.full_name || member.email}</p><p className="text-sm text-slate-500">{member.email}</p></div><span className="badge">{member.role}</span></div></div>)}</div></section>}</div>;
}
