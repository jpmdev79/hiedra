<script lang="ts">
  // Hiedra logo: the ivy leaf with the graph as veins, or the "h" monogram
  // for small sizes. Drawn in currentColor; cut-outs use --logo-cut.
  let { variant = 'leaf', size = 18 }: { variant?: 'leaf' | 'mono'; size?: number } = $props()
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
  {#if variant === 'leaf'}
    <path
      fill="currentColor"
      d="M32 60 C25 53 13 51 6 41 C12 38 17 36 18 32 C10 28 5 20 7 11 C15 12 21 15 25 19 C25 12 28 7 32 3 C36 7 39 12 39 19 C43 15 49 12 57 11 C59 20 54 28 46 32 C47 36 52 38 58 41 C51 51 39 53 32 60 Z"
    />
    <g class="cut-stroke" fill="none" stroke-width="3" stroke-linecap="round">
      <path d="M32 55 V16" />
      <path d="M32 48 C27 48 22 45 17 42" />
      <path d="M32 32 C37 32 41 26 45 22" />
    </g>
    <g class="cut-fill">
      <circle cx="32" cy="48" r="3.6" />
      <circle cx="32" cy="32" r="3.6" />
      <circle cx="32" cy="16" r="3.6" />
      <circle cx="17" cy="42" r="2.8" />
      <circle cx="45" cy="22" r="2.8" />
    </g>
  {:else}
    <g fill="none" stroke="currentColor" stroke-width="5.5" stroke-linecap="round">
      <path d="M20 58 V16" />
      <path d="M20 38 C20 26 44 26 44 38 V58" />
    </g>
    <path fill="currentColor" d="M20 16 C20 8 27 3 36 3 C35 11 29 16 20 16 Z" />
    <g class="cut-stroke" fill="currentColor" stroke-width="2.5">
      <circle cx="20" cy="50" r="5" />
      <circle cx="44" cy="50" r="5" />
    </g>
  {/if}
</svg>

<style>
  svg {
    flex-shrink: 0;
  }
  .cut-stroke {
    stroke: var(--logo-cut, var(--bg));
  }
  .cut-fill {
    fill: var(--logo-cut, var(--bg));
  }
</style>
