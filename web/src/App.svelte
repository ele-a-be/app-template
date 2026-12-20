<script lang="ts">
  import { onMount } from 'svelte';

  type Locale = 'en' | 'es' | 'fr' | 'de' | 'pt' | 'it';
  type Info = {
    name: string;
    env: string;
    hostname: string;
    version: string;
  };

  const messages: Record<Locale, Record<string, string>> = {
    en: {
      badge: 'ele-a-be app template',
      title: 'A clean start.',
      subtitle: 'Go on the backend, Svelte on the front, one reproducible container. This is your app before it becomes yours.',
      status: 'Service status',
      environment: 'Environment',
      host: 'Host',
      version: 'Version',
      locales: 'Locales',
      loading: 'Loading runtime…',
      unavailable: 'Runtime info unavailable',
      language: 'Language',
      footer: 'Built by the ele-a-be app factory',
    },
    es: {
      badge: 'plantilla de aplicación ele-a-be',
      title: 'Un comienzo limpio.',
      subtitle: 'Go en el backend, Svelte en el frontend, un contenedor reproducible. Esta es tu aplicación antes de que sea tuya.',
      status: 'Estado del servicio',
      environment: 'Entorno',
      host: 'Host',
      version: 'Versión',
      locales: 'Idiomas',
      loading: 'Cargando entorno…',
      unavailable: 'Información del entorno no disponible',
      language: 'Idioma',
      footer: 'Creado por la fábrica de aplicaciones ele-a-be',
    },
    fr: {
      badge: 'modèle d’application ele-a-be',
      title: 'Un départ propre.',
      subtitle: 'Go côté backend, Svelte côté frontend, un conteneur reproductible. Voici votre application avant qu’elle ne devienne la vôtre.',
      status: 'État du service',
      environment: 'Environnement',
      host: 'Hôte',
      version: 'Version',
      locales: 'Langues',
      loading: 'Chargement de l’environnement…',
      unavailable: 'Informations d’environnement indisponibles',
      language: 'Langue',
      footer: 'Créé par la fabrique d’applications ele-a-be',
    },
    de: {
      badge: 'ele-a-be App-Vorlage',
      title: 'Ein sauberer Start.',
      subtitle: 'Go im Backend, Svelte im Frontend, ein reproduzierbarer Container. Das ist deine App, bevor sie deine wird.',
      status: 'Dienststatus',
      environment: 'Umgebung',
      host: 'Host',
      version: 'Version',
      locales: 'Sprachen',
      loading: 'Laufzeit wird geladen…',
      unavailable: 'Laufzeitinformationen nicht verfügbar',
      language: 'Sprache',
      footer: 'Erstellt von der ele-a-be App-Fabrik',
    },
    pt: {
      badge: 'modelo de aplicação ele-a-be',
      title: 'Um começo limpo.',
      subtitle: 'Go no backend, Svelte no frontend, um contentor reproduzível. Esta é a sua aplicação antes de se tornar sua.',
      status: 'Estado do serviço',
      environment: 'Ambiente',
      host: 'Anfitrião',
      version: 'Versão',
      locales: 'Idiomas',
      loading: 'A carregar ambiente…',
      unavailable: 'Informação do ambiente indisponível',
      language: 'Idioma',
      footer: 'Criado pela fábrica de aplicações ele-a-be',
    },
    it: {
      badge: 'modello di applicazione ele-a-be',
      title: 'Un inizio pulito.',
      subtitle: 'Go nel backend, Svelte nel frontend, un container riproducibile. Questa è la tua applicazione prima che diventi tua.',
      status: 'Stato del servizio',
      environment: 'Ambiente',
      host: 'Host',
      version: 'Versione',
      locales: 'Lingue',
      loading: 'Caricamento ambiente…',
      unavailable: 'Informazioni sull’ambiente non disponibili',
      language: 'Lingua',
      footer: 'Creato dalla fabbrica di applicazioni ele-a-be',
    },
  };

  const localeNames: Record<Locale, string> = {
    en: 'English',
    es: 'Español',
    fr: 'Français',
    de: 'Deutsch',
    pt: 'Português',
    it: 'Italiano',
  };

  function detectLocale(): Locale {
    const lang = (navigator.language || 'en').toLowerCase();
    for (const candidate of Object.keys(messages) as Locale[]) {
      if (lang === candidate || lang.startsWith(candidate + '-')) return candidate;
    }
    return 'en';
  }

  let locale = $state<Locale>('en');
  let info = $state<Info | null>(null);
  let infoError = $state(false);
  let t = $derived(messages[locale]);

  onMount(async () => {
    locale = detectLocale();
    document.documentElement.lang = locale;
    try {
      const response = await fetch('/api/info');
      if (!response.ok) throw new Error(`HTTP ${response.status}`);
      info = (await response.json()) as Info;
    } catch {
      infoError = true;
    }
  });

  function changeLocale() {
    document.documentElement.lang = locale;
  }

  function formatLocales() {
    return Object.values(localeNames).join(' · ');
  }
</script>

<svelte:head>
  <title>{t.title} · ele-a-be</title>
</svelte:head>

<div class="flex min-h-screen flex-col">
  <main class="mx-auto flex w-full max-w-5xl flex-1 flex-col justify-center px-5 py-12 sm:py-16">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <span class="inline-flex items-center gap-2 rounded-full border border-emerald-400/20 bg-emerald-400/10 px-3 py-1 text-[11px] font-medium tracking-wide text-emerald-300">
        <span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
        {t.badge}
      </span>
      <label class="flex items-center gap-2 text-xs text-zinc-500">
        <span>{t.language}</span>
        <select
          bind:value={locale}
          onchange={changeLocale}
          class="rounded-full border border-white/10 bg-white/[0.04] px-3 py-1.5 text-xs text-zinc-200 outline-none focus:border-emerald-400/50"
        >
          {#each Object.entries(localeNames) as [code, name]}
            <option value={code}>{name}</option>
          {/each}
        </select>
      </label>
    </div>

    <section class="mt-10 max-w-3xl">
      <h1 class="text-4xl font-semibold tracking-tight text-white sm:text-6xl">{t.title}</h1>
      <p class="mt-5 text-base leading-7 text-zinc-400 sm:text-lg">{t.subtitle}</p>
    </section>

    <section class="mt-12 grid gap-4 md:grid-cols-5">
      <div class="rounded-2xl border border-white/8 bg-white/[0.03] p-6 md:col-span-3">
        <div class="flex items-center justify-between gap-4">
          <h2 class="text-sm font-medium text-white">{t.status}</h2>
          <span class="inline-flex items-center gap-1.5 rounded-full border border-emerald-400/20 bg-emerald-400/10 px-2.5 py-0.5 text-[11px] text-emerald-300">
            <span class="h-1.5 w-1.5 rounded-full bg-emerald-400"></span>
            healthy
          </span>
        </div>

        {#if info}
          <dl class="mt-6 grid grid-cols-2 gap-5 text-sm sm:grid-cols-3">
            <div>
              <dt class="text-[11px] uppercase tracking-[0.14em] text-zinc-600">{t.environment}</dt>
              <dd class="mt-1 font-mono text-xs text-zinc-200">{info.env}</dd>
            </div>
            <div>
              <dt class="text-[11px] uppercase tracking-[0.14em] text-zinc-600">{t.host}</dt>
              <dd class="mt-1 truncate font-mono text-xs text-zinc-200">{info.hostname}</dd>
            </div>
            <div>
              <dt class="text-[11px] uppercase tracking-[0.14em] text-zinc-600">{t.version}</dt>
              <dd class="mt-1 font-mono text-xs text-zinc-200">{info.version}</dd>
            </div>
          </dl>
        {:else if infoError}
          <p class="mt-6 text-sm text-amber-200">{t.unavailable}</p>
        {:else}
          <p class="mt-6 text-sm text-zinc-500">{t.loading}</p>
        {/if}
      </div>

      <div class="rounded-2xl border border-white/8 bg-white/[0.03] p-6 md:col-span-2">
        <h2 class="text-sm font-medium text-white">{t.locales}</h2>
        <p class="mt-3 text-sm leading-6 text-zinc-400">{formatLocales()}</p>
        <p class="mt-5 border-t border-white/8 pt-4 font-mono text-[11px] text-zinc-600">GET /healthz · GET /api/info</p>
      </div>
    </section>
  </main>

  <footer class="border-t border-white/8 px-5 py-5 text-center text-[11px] text-zinc-600">
    {t.footer}
  </footer>
</div>
