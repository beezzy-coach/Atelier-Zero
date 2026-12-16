// Client de l'API. Si l'API ne répond pas, on renvoie les données factices et on le signale (bandeau).
import * as mock from './mockData';
import type {
  DailyProduction,
  Machine,
  MachineOee,
  MaintenanceRequest,
  SafetyCheck,
  Stop,
  StopCause
} from './types';

const API_URL: string = import.meta.env.VITE_API_URL ?? 'http://localhost:8000';
const DEMO = import.meta.env.VITE_DEMO === 'true';

/** Passe à true dès qu'une donnée factice a été utilisée. */
export const usingMock = $state({ value: DEMO });

async function get<T>(path: string, fallback: T): Promise<T> {
  if (DEMO) return fallback;
  try {
    const res = await fetch(`${API_URL}${path}`);
    if (!res.ok) throw new Error(`${res.status}`);
    return (await res.json()) as T;
  } catch {
    usingMock.value = true;
    return fallback;
  }
}

async function post(path: string, body?: unknown): Promise<void> {
  if (DEMO) throw new Error('Action indisponible en mode démonstration');
  const res = await fetch(`${API_URL}${path}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body)
  });
  if (!res.ok) {
    const err = (await res.json().catch(() => ({}))) as { error?: string };
    throw new Error(err.error ?? `Erreur ${res.status}`);
  }
}

export const api = {
  machines: () => get<Machine[]>('/api/machines', mock.machines),
  machine: (id: number) =>
    get<Machine>(`/api/machines/${id}`, mock.machines.find((m) => m.id === id) ?? mock.machines[0]),
  stopCauses: () => get<StopCause[]>('/api/stop-causes', mock.stopCauses),
  stops: (machineId?: number, days = 7) =>
    get<Stop[]>(
      `/api/stops?days=${days}${machineId ? `&machine_id=${machineId}` : ''}`,
      mock.stops.filter((s) => !machineId || s.machineId === machineId)
    ),
  oee: (date?: string) => get<MachineOee[]>(`/api/oee${date ? `?date=${date}` : ''}`, mock.oee),
  daily: (days = 7) => get<DailyProduction[]>(`/api/production/daily?days=${days}`, mock.daily),
  maintenanceRequests: () =>
    get<MaintenanceRequest[]>('/api/maintenance/requests', mock.maintenanceRequests),
  safetyChecks: () => get<SafetyCheck[]>('/api/safety/checks', mock.safetyChecks),

  startStop: (machineId: number, causeCode: string, comment?: string) =>
    post('/api/stops', { machineId, causeCode, comment: comment || null }),
  endStop: (stopId: number) => post(`/api/stops/${stopId}/end`)
};
