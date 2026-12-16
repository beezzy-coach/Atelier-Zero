<script lang="ts">
  import '../app.css';
  import { page } from '$app/state';
  import { resolve } from '$app/paths';
  import { usingMock } from '#lib/api.svelte';

  let { children } = $props();

  const links = [
    { href: '/', label: 'Tableau de bord' },
    { href: '/arrets', label: 'Arrêts' },
    { href: '/maintenance', label: 'Maintenance' },
    { href: '/qualite', label: 'Qualité' },
    { href: '/securite', label: 'Sécurité' }
  ] as const;

  const isActive = (href: string) =>
    href === '/' ? page.url.pathname === resolve('/') : page.url.pathname.startsWith(resolve(href as '/'));
</script>

<header>
  <a class="brand" href={resolve('/')}>Atelier Zéro</a>
  <nav>
    {#each links as link (link.href)}
      <a href={resolve(link.href)} class:active={isActive(link.href)}>{link.label}</a>
    {/each}
  </nav>
</header>

{#if usingMock.value}
  <p class="notice">
    Données factices : l'API n'est pas joignable (ou version de démonstration). Lancez
    <code>docker compose up</code> pour travailler avec la base.
  </p>
{/if}

<main>
  {@render children()}
</main>
