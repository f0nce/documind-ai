const styles: Record<string, string> = {
  uploaded: "bg-blue-50 text-blue-700",
  processing: "bg-amber-50 text-amber-700",
  indexed: "bg-emerald-50 text-emerald-700",
  failed: "bg-rose-50 text-rose-700"
};

export function StatusBadge({ status }: { status: string }) {
  return <span className={`badge ${styles[status] || ""}`}>{status}</span>;
}
