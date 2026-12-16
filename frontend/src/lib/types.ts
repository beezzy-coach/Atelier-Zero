// Types des réponses de l'API (voir api/internal/httpapi).

export interface Machine {
  id: number;
  code: string;
  name: string;
  station: string;
  kind: string;
  ratePerHour: number;
  scrapPct: number;
  state: 'marche' | 'arret';
  stopCause: string | null;
}

export interface StopCause {
  code: string;
  label: string;
  category: 'planifie' | 'panne' | 'organisation' | 'reglage';
}

export interface Stop {
  id: number;
  machineId: number;
  causeCode: string;
  causeLabel: string;
  category: StopCause['category'];
  startedAt: string;
  endedAt: string | null;
  comment: string | null;
}

export interface MachineOee {
  machineId: number;
  code: string;
  name: string;
  availability: number | null;
  performance: number | null;
  quality: number | null;
  oee: number | null;
  good: number;
  scrap: number;
}

export interface DailyProduction {
  day: string;
  good: number;
  scrap: number;
}

export interface MaintenanceRequest {
  id: number;
  machineId: number;
  title: string;
  description: string | null;
  priority: 'basse' | 'normale' | 'urgente';
  status: 'ouverte' | 'en_cours' | 'cloturee';
  createdAt: string;
  closedAt: string | null;
}

export interface SafetyCheck {
  code: string;
  label: string;
  periodMonths: number;
  lastDoneOn: string | null;
  nextDueOn: string | null;
}
