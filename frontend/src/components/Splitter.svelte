<script lang="ts">
  import { t } from '../lib/i18n.svelte'

  // A draggable divider. It reports how far it was dragged from where the
  // drag started; the parent turns that into a pane size and clamps it.
  let {
    direction,
    onstart,
    ondrag,
    title,
  }: {
    direction: 'col' | 'row' // col: vertical bar resizing widths; row: horizontal bar resizing heights
    onstart: () => void
    ondrag: (delta: number) => void
    title?: string // default: "Drag to resize", translated
  } = $props()

  let origin = 0
  let active = $state(false)

  function down(e: PointerEvent) {
    e.preventDefault()
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
    origin = direction === 'col' ? e.clientX : e.clientY
    active = true
    onstart()
  }

  function move(e: PointerEvent) {
    if (active) ondrag((direction === 'col' ? e.clientX : e.clientY) - origin)
  }
</script>

<div
  class="splitter {direction}"
  class:active
  role="separator"
  aria-orientation={direction === 'col' ? 'vertical' : 'horizontal'}
  title={title ?? t('Drag to resize')}
  onpointerdown={down}
  onpointermove={move}
  onpointerup={() => (active = false)}
  onpointercancel={() => (active = false)}
></div>

<style>
  .splitter {
    position: relative;
    z-index: 5;
    background: var(--border);
    flex-shrink: 0;
  }
  .splitter::after {
    content: '';
    position: absolute;
    inset: 0;
  }
  .col {
    width: 1px;
    cursor: col-resize;
  }
  .col::after {
    left: -3px;
    right: -3px;
  }
  .row {
    height: 1px;
    cursor: row-resize;
  }
  .row::after {
    top: -3px;
    bottom: -3px;
  }
  .splitter:hover,
  .splitter.active {
    background: var(--accent);
  }
</style>
