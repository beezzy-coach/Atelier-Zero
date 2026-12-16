<script lang="ts">
  import { api } from '#lib/api.svelte';
  import { date } from '#lib/format';
  import type { SafetyCheck } from '#lib/types';

  let checks = $state<SafetyCheck[]>([]);

  $effect(() => {
    api.safetyChecks().then((c) => (checks = c));
  });
</script>

<h1>Sécurité</h1>

<h2>Vérifications réglementaires</h2>
<table>
  <thead>
    <tr><th>Vérification</th><th>Périodicité</th><th>Dernière</th><th>Prochaine échéance</th></tr>
  </thead>
  <tbody>
    {#each checks as c (c.code)}
      <tr>
        <td>{c.label}</td>
        <td>{c.periodMonths} mois</td>
        <td>{date(c.lastDoneOn)}</td>
        <td>{date(c.nextDueOn)}</td>
      </tr>
    {/each}
  </tbody>
</table>

<!-- TODO: À implémenter par le développeur (ATZ-030) — mettre en évidence les échéances proches ou dépassées
     et enregistrer une vérification réalisée. -->

<div class="todo">
  Registre des incidents et presque-accidents : à construire (ATZ-037).
</div>
