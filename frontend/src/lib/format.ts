// Mise en forme à la française.

export const pct = (v: number | null): string =>
  v === null ? '—' : `${(v * 100).toLocaleString('fr-FR', { maximumFractionDigits: 1 })} %`;

export const num = (v: number): string => v.toLocaleString('fr-FR');

export const dateTime = (iso: string): string =>
  new Date(iso).toLocaleString('fr-FR', { dateStyle: 'short', timeStyle: 'short' });

export const date = (iso: string | null): string =>
  iso ? new Date(iso).toLocaleDateString('fr-FR') : '—';

export const minutesBetween = (from: string, to: string | null): number =>
  Math.round(((to ? new Date(to) : new Date()).getTime() - new Date(from).getTime()) / 60000);
