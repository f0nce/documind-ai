export default function SettingsPage() {
  return <div><h1 className="text-3xl font-bold">Settings</h1><section className="card mt-6 p-5"><h2 className="font-semibold">Local AI configuration</h2><div className="mt-4 grid gap-3 text-sm text-slate-600"><p>LLM provider: Ollama</p><p>Default chat model: llama3.2:3b</p><p>Default embeddings: sentence-transformers/all-MiniLM-L6-v2</p><p>Vector dimension: 384</p></div></section></div>;
}
