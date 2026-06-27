"use client";

import { useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { api } from "@/lib/api";

export default function SearchPage() {
  const [query, setQuery] = useState("");
  const search = useMutation({ mutationFn: async (q: string) => (await api.post("/api/search", { query: q })).data });
  return <div><h1 className="text-3xl font-bold">Semantic search</h1><form className="mt-6 flex gap-3" onSubmit={(e) => { e.preventDefault(); search.mutate(query); }}><input className="input max-w-2xl" value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Search indexed documents by meaning" /><button className="btn btn-primary">Search</button></form><div className="mt-6 grid gap-4">{search.data?.results?.map((result: any, i: number) => <article className="card p-5" key={i}><div className="flex justify-between gap-4"><h2 className="font-semibold">{result.title}</h2><span className="badge">Score {Number(result.score).toFixed(2)}</span></div><p className="mt-3 text-sm text-slate-600">{result.content}</p></article>)}</div></div>;
}
