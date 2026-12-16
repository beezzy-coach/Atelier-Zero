<script lang="ts">
  import { api } from '#lib/api.svelte';
  import { dateTime, minutesBetween } from '#lib/format';
  import type { Machine, Stop, StopCause } from '#lib/types';

  let machines = $state<Machine[]>([]);
  let causes = $state<StopCause[]>([]);
  let stops = $state<Stop[]>([]);

  let machineId = $state<number | null>(null);
  let causeCode = $state('');
  let comment = $state('');
  let message = $state('');

  async function load() {
    [machines, causes, stops] = await Promise.all([api.machines(), api.stopCauses(), api.stops(undefined, 1)]);
  }

  $effect(() => {
    load();
  });

  async function declare(event: SubmitEvent) {
    event.preventDefault();
    if (!machineId || !causeCode) return;
    try {
      await api.startStop(machineId, causeCode, comment);
      message = 'Arrêt enregistré.';
      comment = '';
      await load();
    } catch (e) {
      message = (e as Error).message;
    }
  }

  async function restart(stop: Stop) {
    try {
      await api.endStop(stop.id);
      await load();
    } catch (e) {
      message = (e as Error).message;
    }
  }

  const machineName = (id: number) => machines.find((m) => m.id === id)?.name ?? `#${id}`;
</script>

<h1>Arrêts machine</h1>

<!-- Formulaire simple. TODO: À implémenter par le développeur (ATZ-022) — déclaration d'arrêt en deux touches
     sur tablette : grands boutons par machine puis par cause, utilisables avec des gants. -->
<form class="card" onsubmit={declare}>
  <h2>Déclarer un arrêt</h2>
  <p>
    <label>
      Machine
      <select bind:value={machineId} required>
        <option value={null} disabled>Choisir…</option>
        {#each machines.filter((m) => m.state === 'marche') as m (m.id)}
          <option value={m.id}>{m.name}</option>
        {/each}
      </select>
    </label>
  </p>
  <p>
    <label>
      Cause
      <select bind:value={causeCode} required>
        <option value="" disabled>Choisir…</option>
        {#each causes as c (c.code)}
          <option value={c.code}>{c.label}</option>
        {/each}
      </select>
    </label>
  </p>
  <p><label>Commentaire <input bind:value={comment} maxlength="200" /></label></p>
  <button type="submit">Enregistrer l'arrêt</button>
  {#if message}<p>{message}</p>{/if}
</form>

<h2>Arrêts des dernières 24 heures</h2>
<table>
  <thead><tr><th>Machine</th><th>Début</th><th>Durée</th><th>Cause</th><th></th></tr></thead>
  <tbody>
    {#each stops as s (s.id)}
      <tr>
        <td>{machineName(s.machineId)}</td>
        <td>{dateTime(s.startedAt)}</td>
        <td>{minutesBetween(s.startedAt, s.endedAt)} min</td>
        <td>{s.causeLabel}</td>
        <td>
          {#if !s.endedAt}<button onclick={() => restart(s)}>Machine redémarrée</button>{/if}
        </td>
      </tr>
    {:else}
      <tr><td colspan="5">Aucun arrêt.</td></tr>
    {/each}
  </tbody>
</table>
