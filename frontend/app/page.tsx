import Link from "next/link";
import { BrainCircuit, Database, FileSearch, Lock, Workflow, Zap } from "lucide-react";

const features = [
  ["Local AI", "Ollama and Sentence Transformers keep inference on your machine.", BrainCircuit],
  ["Async processing", "NATS workers extract, chunk, embed, and summarize files.", Workflow],
  ["Semantic search", "PostgreSQL with pgvector searches across indexed knowledge.", FileSearch],
  ["Secure teams", "JWT auth, workspace roles, and audit activity are built in.", Lock],
  ["Storage stack", "MinIO stores originals while Postgres tracks metadata.", Database],
  ["SaaS ready", "Dashboard, admin views, error states, and clean architecture.", Zap]
];

export default function LandingPage() {
  return (
    <main className="bg-white">
      <section className="border-b border-border">
        <div className="mx-auto grid min-h-[88vh] max-w-7xl items-center gap-10 px-6 py-16 lg:grid-cols-[1.05fr_.95fr]">
          <div>
            <p className="text-sm font-semibold uppercase tracking-wide text-brand">No paid AI API required</p>
            <h1 className="mt-4 max-w-4xl text-5xl font-bold leading-tight text-ink lg:text-6xl">Turn your documents into searchable AI knowledge.</h1>
            <p className="mt-6 max-w-2xl text-lg text-slate-600">DocuMind AI is a full-stack document workflow platform with local RAG, async processing, team workspaces, semantic search, and a production-style Go/Python/Next.js architecture.</p>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link className="btn btn-primary" href="/register">Create account</Link>
              <Link className="btn btn-secondary" href="/login">Login</Link>
            </div>
          </div>
          <div className="rounded-lg border border-border bg-slate-950 p-4 text-slate-100 shadow-2xl">
            <div className="grid gap-3">
              {["Upload contract.pdf", "NATS event document.uploaded", "Worker extracts chunks", "pgvector stores embeddings", "Ollama answers with citations"].map((step, index) => (
                <div className="rounded-md border border-white/10 bg-white/5 p-4" key={step}>
                  <span className="text-xs text-teal-300">0{index + 1}</span>
                  <p className="mt-1 font-medium">{step}</p>
                </div>
              ))}
            </div>
          </div>
        </div>
      </section>
      <section className="mx-auto max-w-7xl px-6 py-16">
        <h2 className="text-3xl font-bold">Built like a real SaaS platform</h2>
        <div className="mt-8 grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {features.map(([title, text, Icon]) => <div className="card p-5" key={title as string}><Icon className="text-brand" /><h3 className="mt-4 font-semibold">{title as string}</h3><p className="mt-2 text-sm text-slate-600">{text as string}</p></div>)}
        </div>
      </section>
      <section className="border-y border-border bg-muted">
        <div className="mx-auto grid max-w-7xl gap-8 px-6 py-16 lg:grid-cols-3">
          {["Upload", "Process", "Ask and search"].map((title, i) => <div key={title}><span className="text-sm font-bold text-accent">Step {i + 1}</span><h3 className="mt-2 text-xl font-semibold">{title}</h3><p className="mt-2 text-slate-600">Documents move from storage to local AI indexing, then become searchable knowledge with citations.</p></div>)}
        </div>
      </section>
      <section className="mx-auto max-w-7xl px-6 py-16">
        <h2 className="text-3xl font-bold">Pricing mock</h2>
        <div className="mt-8 grid gap-4 md:grid-cols-3">
          {["Starter", "Team", "Portfolio Pro"].map((tier) => <div className="card p-6" key={tier}><h3 className="text-xl font-semibold">{tier}</h3><p className="mt-4 text-3xl font-bold">$0</p><p className="mt-2 text-sm text-slate-600">Runs locally with your own hardware.</p></div>)}
        </div>
      </section>
    </main>
  );
}
