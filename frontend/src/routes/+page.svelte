<script lang="ts">
  import { resolve } from '$app/paths';
  import { api } from '#lib/api.svelte';
  import { num, pct } from '#lib/format';
  import type { DailyProduction, Machine, MachineOee } from '#lib/types';

  let machines = $state<Machine[]>([]);
  let oee = $state<MachineOee[]>([]);
  let daily = $state<DailyProduction[]>([]);

  $effect(() => {
    api.machines().then((m) => (machines = m));
    api.oee().then((o) => (oee = o));
    api.daily(7).then((d) => (daily = d));
  });

  const oeeOf = (id: number) => oee.find((o) => o.machineId === id);
</script>

<h1>Tableau de bord</h1>

<h2>Machines aujourd'hui</h2>
<div class="grid">
  {#each machines as m (m.id)}
    {@const o = oeeOf(m.id)}
    <div class="card">
      <a href={resolve('/machines/[id]', { id: String(m.id) })}><strong>{m.name}</strong></a>
      <div>{m.code} · {m.station}</div>
      <p><span class="state {m.state}">{m.state === 'marche' ? 'En marche' : 'À l’arrêt'}</span></p>
      {#if m.stopCause}<p>Cause : {m.stopCause}</p>{/if}
      <p>Disponibilité : <strong>{pct(o?.availability ?? null)}</strong></p>
      <p>TRS : <strong>{pct(o?.oee ?? null)}</strong></p>
      <p>Pièces bonnes : {num(o?.good ?? 0)} · rebuts : {num(o?.scrap ?? 0)}</p>
    </div>
  {/each}
</div>

<!-- TODO: À implémenter par le développeur (ATZ-024) — tableau de bord TRS du jour : jauge par machine,
     code couleur selon les seuils définis par l'ingénieur procédés, rafraîchissement automatique. -->

<h2>Production des 7 derniers jours</h2>
<table>
  <thead>
    <tr><th>Jour</th><th>Pièces bonnes</th><th>Rebuts</th><th>Taux de rebut</th></tr>
  </thead>
  <tbody>
    {#each daily as d (d.day)}
      <tr>
        <td>{new Date(d.day).toLocaleDateString('fr-FR', { weekday: 'long', day: 'numeric', month: 'long' })}</td>
        <td>{num(d.good)}</td>
        <td>{num(d.scrap)}</td>
        <td>{pct(d.good + d.scrap > 0 ? d.scrap / (d.good + d.scrap) : null)}</td>
      </tr>
    {/each}
  </tbody>
</table>
