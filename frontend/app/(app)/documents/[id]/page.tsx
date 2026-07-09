"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import { api } from "@/lib/api";
import { StatusBadge } from "@/components/status-badge";

export default function DocumentDetailPage() {
  const { id } = useParams();
  const { data: doc, isError } = useQuery({
    queryKey: ["document", id],
    queryFn: async () => (await api.get(`/api/documents/${id}`)).data,
    refetchInterval: (query) =>
      query.state.data?.status === "processing" ? 3000 : false,
  });

  if (isError) {
    return (
      <div className="card p-6 text-red-600">
        Could not load this document. Return to Documents and try again.
      </div>
    );
  }
  if (!doc) return <div className="card p-6">Loading document...</div>;

  return (
    <div>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-3xl font-bold">{doc.title}</h1>
          <p className="mt-1 text-sm text-slate-500">
            {doc.file_name} · {doc.file_type?.toUpperCase()}
          </p>
        </div>
        <Link className="btn btn-primary" href={`/documents/${doc.id}/chat`}>
          Open chat
        </Link>
      </div>
      <div className="mt-6 grid gap-4 md:grid-cols-4">
        <div className="card p-4">
          <p className="text-sm text-slate-500">Status</p>
          <div className="mt-2"><StatusBadge status={doc.status} /></div>
        </div>
        <div className="card p-4">
          <p className="text-sm text-slate-500">Uploaded</p>
          <p className="mt-2 font-medium">
            {new Date(doc.created_at).toLocaleString()}
          </p>
        </div>
        <div className="card p-4">
          <p className="text-sm text-slate-500">Size</p>
          <p className="mt-2 font-medium">{doc.file_size} bytes</p>
        </div>
        <div className="card p-4">
          <p className="text-sm text-slate-500">Tags</p>
          <p className="mt-2 font-medium">{doc.tags?.join(", ") || "None"}</p>
        </div>
      </div>
      <section className="card mt-6 p-5">
        <h2 className="font-semibold">AI summary and key points</h2>
        <pre className="mt-4 whitespace-pre-wrap text-sm text-slate-700">
          {doc.summary || "Summary will appear after local AI indexing completes."}
        </pre>
      </section>
      <section className="card mt-6 p-5">
        <h2 className="font-semibold">Extracted text preview</h2>
        <p className="mt-4 max-h-80 overflow-auto whitespace-pre-wrap text-sm text-slate-600">
          {doc.extracted_text || "No text extracted yet."}
        </p>
      </section>
    </div>
  );
}
