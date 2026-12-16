<script lang="ts">
  import { page } from '$app/state';
  import { api } from '#lib/api.svelte';
  import { dateTime, minutesBetween } from '#lib/format';
  import type { Machine, Stop } from '#lib/types';

  let machine = $state<Machine | null>(null);
  let stops = $state<Stop[]>([]);

  $effect(() => {
    const id = Number(page.params.id);
    api.machine(id).then((m) => (machine = m));
    api.stops(id, 7).then((s) => (stops = s));
  });
</script>

{#if machine}
  <h1>{machine.name}</h1>
  <p>
    {machine.code} · {machine.station} · cadence nominale {machine.ratePerHour} pièces/h ·
    <span class="state {machine.state}">{machine.state === 'marche' ? 'En marche' : 'À l’arrêt'}</span>
  </p>

  <div class="todo">
    Fiche équipement (plans, documentation, historique des pannes, pièces de rechange) : à construire
    à partir des fiches rédigées par l'équipe métier (ATZ-021, ATZ-010).
  </div>

  <h2>Arrêts des 7 derniers jours</h2>
  <table>
    <thead><tr><th>Début</th><th>Durée</th><th>Cause</th><th>Commentaire</th></tr></thead>
    <tbody>
      {#each stops as s (s.id)}
        <tr>
          <td>{dateTime(s.startedAt)}</td>
          <td>{minutesBetween(s.startedAt, s.endedAt)} min{s.endedAt ? '' : ' (en cours)'}</td>
          <td>{s.causeLabel}</td>
          <td>{s.comment ?? ''}</td>
        </tr>
      {:else}
        <tr><td colspan="4">Aucun arrêt.</td></tr>
      {/each}
    </tbody>
  </table>
{/if}
