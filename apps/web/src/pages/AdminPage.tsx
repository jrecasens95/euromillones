import { FormEvent, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api } from "../api/client";
import { DrawTable } from "../components/DrawTable";
import type { Draw, DrawPayload } from "../types";
import { toDateInputValue } from "../utils/format";

const emptyForm: DrawPayload = {
  drawDate: "",
  n1: 0,
  n2: 0,
  n3: 0,
  n4: 0,
  n5: 0,
  star1: 0,
  star2: 0
};

export function AdminPage() {
  const queryClient = useQueryClient();
  const session = useQuery({ queryKey: ["session"], queryFn: api.me, retry: false });
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");

  const login = useMutation({
    mutationFn: () => api.login(email, password),
    onSuccess: (user) => {
      queryClient.setQueryData(["session"], user);
      setPassword("");
      setError("");
    },
    onError: (err) => setError(err.message)
  });

  if (session.isPending) {
    return <p className="text-slate-400">Comprobando sesión…</p>;
  }
  if (!session.data) {
    return (
      <section className="mx-auto max-w-md rounded-lg border border-slate-800 bg-slate-900/80 p-6">
        <h2 className="text-xl font-semibold text-white">Acceso de administración</h2>
        <form
          className="mt-6 space-y-4"
          onSubmit={(event) => {
            event.preventDefault();
            login.mutate();
          }}
        >
          <label className="field-label">
            Correo
            <input className="field-input" type="email" autoComplete="username" value={email} onChange={(event) => setEmail(event.target.value)} required />
          </label>
          <label className="field-label">
            Contraseña
            <input className="field-input" type="password" autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} required />
          </label>
          {error ? <p className="text-sm text-rose-300" role="alert">{error}</p> : null}
          <button className="btn-primary w-full" type="submit" disabled={login.isPending}>
            Entrar
          </button>
        </form>
      </section>
    );
  }

  return <AdminDraws userEmail={session.data.email} onLogout={() => queryClient.setQueryData(["session"], undefined)} />;
}

function AdminDraws({ userEmail, onLogout }: { userEmail: string; onLogout: () => void }) {
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<Draw | null>(null);
  const [form, setForm] = useState<DrawPayload>(emptyForm);
  const [error, setError] = useState("");
  const [syncMessage, setSyncMessage] = useState("");
  const draws = useQuery({ queryKey: ["draws", page], queryFn: () => api.draws(page, 10) });

  const save = useMutation({
    mutationFn: (payload: DrawPayload) => (editing ? api.updateDraw(editing.id, payload) : api.createDraw(payload)),
    onSuccess: () => {
      setForm(emptyForm);
      setEditing(null);
      setError("");
      queryClient.invalidateQueries({ queryKey: ["draws"] });
    },
    onError: (err) => setError(err.message)
  });
  const remove = useMutation({
    mutationFn: api.deleteDraw,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["draws"] }),
    onError: (err) => setError(err.message)
  });
  const logout = useMutation({ mutationFn: api.logout, onSuccess: onLogout, onError: (err) => setError(err.message) });
  const syncDraws = useMutation({
    mutationFn: api.syncDraws,
    onSuccess: (result) => {
      setError("");
      setSyncMessage(result.added === 1 ? "Se ha añadido 1 sorteo." : `Se han añadido ${result.added} sorteos.`);
      ["draws", "dashboard", "frequencies", "hot-cold", "positions", "delays", "pairs"].forEach((key) =>
        queryClient.invalidateQueries({ queryKey: [key] })
      );
    },
    onError: (err) => {
      setSyncMessage("");
      setError(err.message);
    }
  });
  const totalPages = Math.max(1, Math.ceil((draws.data?.total ?? 0) / (draws.data?.limit ?? 10)));

  function editDraw(draw: Draw) {
    setEditing(draw);
    setForm({
      drawDate: toDateInputValue(draw.drawDate),
      n1: draw.n1,
      n2: draw.n2,
      n3: draw.n3,
      n4: draw.n4,
      n5: draw.n5,
      star1: draw.star1,
      star2: draw.star2
    });
  }

  function handleSubmit(event: FormEvent) {
    event.preventDefault();
    save.mutate(form);
  }

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-xs font-semibold uppercase text-cyan-300">Sesión de administrador</p>
          <p className="mt-1 text-sm text-slate-400">{userEmail}</p>
        </div>
        <div className="flex gap-2">
          <button className="btn-primary" type="button" onClick={() => syncDraws.mutate()} disabled={syncDraws.isPending}>
            {syncDraws.isPending ? "Sincronizando…" : "Sincronizar sorteos"}
          </button>
          <button className="btn-secondary" type="button" onClick={() => logout.mutate()} disabled={logout.isPending}>
            Cerrar sesión
          </button>
        </div>
      </div>

      {syncMessage ? <p className="text-sm text-emerald-300" aria-live="polite">{syncMessage}</p> : null}
      {error ? <p className="text-sm text-rose-300" role="alert">{error}</p> : null}

      <div className="grid gap-6 xl:grid-cols-[380px_1fr]">
        <section className="rounded-lg border border-slate-800 bg-slate-900/80 p-4">
          <h2 className="text-lg font-semibold text-white">{editing ? "Editar sorteo" : "Añadir sorteo"}</h2>
          <form className="mt-4 space-y-4" onSubmit={handleSubmit}>
            <label className="field-label">
              Fecha
              <input className="field-input" type="date" value={form.drawDate} onChange={(event) => setForm({ ...form, drawDate: event.target.value })} required />
            </label>
            <div className="grid grid-cols-5 gap-2">
              {(["n1", "n2", "n3", "n4", "n5"] as const).map((key) => (
                <label key={key} className="field-label">
                  {key.toUpperCase()}
                  <input className="field-input" min={1} max={50} type="number" value={form[key] || ""} onChange={(event) => setForm({ ...form, [key]: Number(event.target.value) })} required />
                </label>
              ))}
            </div>
            <div className="grid grid-cols-2 gap-2">
              {(["star1", "star2"] as const).map((key) => (
                <label key={key} className="field-label">
                  {key === "star1" ? "Estrella 1" : "Estrella 2"}
                  <input className="field-input" min={1} max={12} type="number" value={form[key] || ""} onChange={(event) => setForm({ ...form, [key]: Number(event.target.value) })} required />
                </label>
              ))}
            </div>
            <div className="flex gap-2">
              <button className="btn-primary" type="submit" disabled={save.isPending}>{editing ? "Guardar" : "Crear"}</button>
              {editing ? <button className="btn-secondary" type="button" onClick={() => { setEditing(null); setForm(emptyForm); }}>Cancelar</button> : null}
            </div>
          </form>
        </section>

        <section className="space-y-4 overflow-x-auto">
          <DrawTable
            draws={draws.data?.draws ?? []}
            onEdit={editDraw}
            onDelete={(draw) =>
              window.confirm(`¿Eliminar el sorteo del ${toDateInputValue(draw.drawDate)}?`) && remove.mutate(draw.id)
            }
          />
          <div className="flex items-center justify-between">
            <button className="btn-secondary" type="button" disabled={page <= 1} onClick={() => setPage(page - 1)}>Anterior</button>
            <span className="text-sm text-slate-400">Página {page} de {totalPages}</span>
            <button className="btn-secondary" type="button" disabled={page >= totalPages} onClick={() => setPage(page + 1)}>Siguiente</button>
          </div>
        </section>
      </div>
    </div>
  );
}
