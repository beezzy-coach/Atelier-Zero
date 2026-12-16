// Données factices affichées quand l'API n'est pas joignable (travail sur l'interface seule, démo en ligne).
import type {
  DailyProduction,
  Machine,
  MachineOee,
  MaintenanceRequest,
  SafetyCheck,
  Stop,
  StopCause
} from './types';

export const machines: Machine[] = [
  { id: 1, code: 'TOUR-01', name: 'Tour CN Mazak', station: 'Usinage', kind: 'tour', ratePerHour: 30, scrapPct: 2, state: 'marche', stopCause: null },
  { id: 2, code: 'FRAI-01', name: "Centre d'usinage 3 axes", station: 'Usinage', kind: 'fraiseuse', ratePerHour: 20, scrapPct: 3, state: 'arret', stopCause: 'Panne mécanique' },
  { id: 3, code: 'PLIE-01', name: 'Presse plieuse', station: 'Tôlerie', kind: 'presse', ratePerHour: 60, scrapPct: 1.5, state: 'marche', stopCause: null },
  { id: 4, code: 'SOUD-01', name: 'Robot de soudure', station: 'Assemblage', kind: 'robot', ratePerHour: 25, scrapPct: 2.5, state: 'marche', stopCause: null },
  { id: 5, code: 'CTRL-01', name: 'Poste de contrôle final', station: 'Contrôle', kind: 'controle', ratePerHour: 80, scrapPct: 0.5, state: 'marche', stopCause: null }
];

export const stopCauses: StopCause[] = [
  { code: 'PAUSE', label: 'Pause', category: 'planifie' },
  { code: 'PREV', label: 'Maintenance préventive', category: 'planifie' },
  { code: 'PANNE-MECA', label: 'Panne mécanique', category: 'panne' },
  { code: 'PANNE-ELEC', label: 'Panne électrique', category: 'panne' },
  { code: 'MATIERE', label: 'Manque de matière', category: 'organisation' },
  { code: 'REGLAGE', label: 'Changement de série', category: 'reglage' }
];

const today = new Date();
const at = (h: number, m = 0) => {
  const d = new Date(today);
  d.setHours(h, m, 0, 0);
  return d.toISOString();
};

export const stops: Stop[] = [
  { id: 3, machineId: 2, causeCode: 'PANNE-MECA', causeLabel: 'Panne mécanique', category: 'panne', startedAt: at(9, 40), endedAt: null, comment: 'Broche bloquée' },
  { id: 2, machineId: 3, causeCode: 'REGLAGE', causeLabel: 'Changement de série', category: 'reglage', startedAt: at(8, 15), endedAt: at(8, 50), comment: null },
  { id: 1, machineId: 1, causeCode: 'MATIERE', causeLabel: 'Manque de matière', category: 'organisation', startedAt: at(7, 0), endedAt: at(7, 25), comment: null }
];

export const oee: MachineOee[] = machines.map((m, i) => ({
  machineId: m.id,
  code: m.code,
  name: m.name,
  availability: [0.94, 0.71, 0.9, 0.97, 0.99][i],
  performance: null,
  quality: null,
  oee: null,
  good: [92, 41, 210, 88, 300][i],
  scrap: [2, 3, 4, 2, 1][i]
}));

export const daily: DailyProduction[] = Array.from({ length: 7 }, (_, i) => {
  const d = new Date(today);
  d.setDate(d.getDate() - (6 - i));
  return { day: d.toISOString().slice(0, 10), good: 2400 + ((i * 137) % 400), scrap: 40 + ((i * 17) % 30) };
});

export const maintenanceRequests: MaintenanceRequest[] = [];

export const safetyChecks: SafetyCheck[] = [
  { code: 'LEVAGE', label: 'Vérification des appareils de levage', periodMonths: 6, lastDoneOn: '2026-07-01', nextDueOn: '2027-01-01' },
  { code: 'ELEC', label: 'Vérification des installations électriques', periodMonths: 12, lastDoneOn: '2026-02-15', nextDueOn: '2027-02-15' },
  { code: 'EXTINCT', label: 'Vérification des extincteurs', periodMonths: 12, lastDoneOn: '2026-06-10', nextDueOn: '2027-06-10' }
];
