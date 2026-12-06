<script lang="ts">
  // Port of decolua/9router src/shared/components/ThemeToggle.js
  // Three states: dark -> light -> dracula -> dark (P7's 3-state toggle).
  type Theme = 'light' | 'dark' | 'dracula'
  let theme = $state<Theme>('dark')

  $effect(() => {
    const stored = localStorage.getItem('9router-theme')
    if (stored === 'light' || stored === 'dark' || stored === 'dracula') theme = stored
    apply(theme)
  })

  function apply(t: Theme) {
    // Dracula carries `dark` too, so dark-scoped rules stay active.
    document.documentElement.classList.toggle('dark', t !== 'light')
    document.documentElement.classList.toggle('light', t === 'light')
    document.documentElement.classList.toggle('dracula', t === 'dracula')
    localStorage.setItem('9router-theme', t)
  }

  function toggle() {
    theme = theme === 'dark' ? 'light' : theme === 'light' ? 'dracula' : 'dark'
    apply(theme)
  }
</script>

<button
  type="button"
  onclick={toggle}
  class="w-8 h-8 rounded-[8px] flex items-center justify-center text-text-muted hover:text-text-main hover:bg-surface-2 transition-colors cursor-pointer"
  aria-label={theme === 'dark' ? 'Switch to light mode' : theme === 'light' ? 'Switch to Dracula theme' : 'Switch to dark mode'}
>
  {#if theme === 'dark'}
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="w-4 h-4">
      <circle cx="12" cy="12" r="4" />
      <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
    </svg>
  {:else if theme === 'light'}
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="w-4 h-4">
      <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
    </svg>
  {:else}
    <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" class="w-4 h-4">
      <circle cx="13.5" cy="6.5" r=".5" fill="currentColor" />
      <circle cx="17.5" cy="10.5" r=".5" fill="currentColor" />
      <circle cx="8.5" cy="7.5" r=".5" fill="currentColor" />
      <circle cx="6.5" cy="12.5" r=".5" fill="currentColor" />
      <path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.926 0 1.648-.746 1.648-1.688 0-.437-.18-.835-.437-1.125-.29-.289-.438-.652-.438-1.125a1.64 1.64 0 0 1 1.668-1.668h1.996c3.051 0 5.555-2.503 5.555-5.554C21.965 6.012 17.461 2 12 2z" />
    </svg>
  {/if}
</button>