"use client";

import { useParams } from "next/navigation";
import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, apiError } from "@/lib/api";

type Message = { role: "user" | "assistant"; content: string; sources?: any[] };

export default function DocumentChatPage() {
  const { id } = useParams();
  const qc = useQueryClient();
  const [question, setQuestion] = useState("");
  const { data: messages = [] } = useQuery<Message[]>({ queryKey: ["messages", id], queryFn: async () => (await api.get(`/api/documents/${id}/messages`)).data });
  const ask = useMutation({
    mutationFn: async (q: string) => (await api.post(`/api/documents/${id}/chat`, { question: q })).data,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["messages", id] }),
  });

  return <div><h1 className="text-3xl font-bold">Document chat</h1><section className="card mt-6 flex min-h-[60vh] flex-col p-5"><div className="flex-1 space-y-4 overflow-auto">{messages.length === 0 && <div className="rounded-md bg-muted p-4 text-sm text-slate-600">Ask about obligations, dates, clauses, risks, or definitions. Answers are generated locally with Ollama and grounded in retrieved chunks.</div>}{messages.map((m, i) => <div className={`rounded-lg p-4 ${m.role === "user" ? "ml-auto max-w-xl bg-brand text-white" : "max-w-3xl bg-muted"}`} key={i}><p className="whitespace-pre-wrap">{m.content}</p>{m.sources && <div className="mt-3 text-xs text-slate-600">{m.sources.map((s, idx) => <p key={idx}>Source: {s.title}, chunk {s.chunk_index}, score {Number(s.score).toFixed(2)}</p>)}</div>}</div>)}</div>{ask.isError && <p className="mt-3 text-sm text-rose-600">{apiError(ask.error)}</p>}<form className="mt-4 flex gap-3" onSubmit={(e) => { e.preventDefault(); const value = question.trim(); if (value) { ask.mutate(value); setQuestion(""); } }}><input className="input" value={question} onChange={(e) => setQuestion(e.target.value)} placeholder="What are the main obligations in this contract?" /><button className="btn btn-primary" disabled={ask.isPending}>{ask.isPending ? "Thinking..." : "Ask"}</button></form></section></div>;
}
