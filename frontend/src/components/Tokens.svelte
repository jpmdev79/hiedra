<script lang="ts">
  // One line of highlighted code, or the plain text while (or when) there
  // are no tokens. Colours come from the .hl-* classes in style.css.
  import type { Tok } from '../lib/highlight'

  let { toks, text = '' }: { toks?: Tok[] | null; text?: string } = $props()
</script>

{#if toks}{#each toks as t}{#if t.c || t.f}<span
        class={t.c ? `hl-${t.c}` : undefined}
        class:hl-i={(t.f ?? 0) & 1}
        class:hl-b={(t.f ?? 0) & 2}
        class:hl-u={(t.f ?? 0) & 4}>{t.t}</span
      >{:else}{t.t}{/if}{/each}{:else}{text}{/if}
