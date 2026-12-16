<script lang="ts">
  import { api } from '#lib/api.svelte';
  import { dateTime } from '#lib/format';
  import type { MaintenanceRequest } from '#lib/types';

  let requests = $state<MaintenanceRequest[]>([]);

  $effect(() => {
    api.maintenanceRequests().then((r) => (requests = r));
  });
</script>

<h1>Maintenance</h1>

<h2>Demandes d'intervention</h2>
<table>
  <thead><tr><th>Date</th><th>Machine</th><th>Objet</th><th>Priorité</th><th>Statut</th></tr></thead>
  <tbody>
    {#each requests as r (r.id)}
      <tr>
        <td>{dateTime(r.createdAt)}</td>
        <td>#{r.machineId}</td>
        <td>{r.title}</td>
        <td>{r.priority}</td>
        <td>{r.status}</td>
      </tr>
    {:else}
      <tr><td colspan="5">Aucune demande pour l'instant.</td></tr>
    {/each}
  </tbody>
</table>

<div class="todo">
  <p>À construire :</p>
  <ul>
    <li>Créer une demande d'intervention et la suivre jusqu'au bon de travail (ATZ-025)</li>
    <li>Planning des interventions préventives, généré depuis les plans de maintenance (ATZ-011, ATZ-026)</li>
  </ul>
</div>
