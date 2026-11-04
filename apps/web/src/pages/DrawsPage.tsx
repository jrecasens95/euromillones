import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { api } from "../api/client";
import { DrawTable } from "../components/DrawTable";

export function DrawsPage() {
  const [page, setPage] = useState(1);
  const draws = useQuery({ queryKey: ["draws", page], queryFn: () => api.draws(page, 10) });
  const totalPages = Math.max(1, Math.ceil((draws.data?.total ?? 0) / (draws.data?.limit ?? 10)));

  return (
    <section className="space-y-4 overflow-x-auto">
      <DrawTable draws={draws.data?.draws ?? []} />
      <div className="flex items-center justify-between">
        <button className="btn-secondary" type="button" disabled={page <= 1} onClick={() => setPage(page - 1)}>
          Anterior
        </button>
        <span className="text-sm text-slate-400">
          Página {page} de {totalPages}
        </span>
        <button
          className="btn-secondary"
          type="button"
          disabled={page >= totalPages}
          onClick={() => setPage(page + 1)}
        >
          Siguiente
        </button>
      </div>
    </section>
  );
}
