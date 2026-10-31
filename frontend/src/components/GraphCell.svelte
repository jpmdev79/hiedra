<script lang="ts">
  import type { Row } from '../lib/api'
  import { laneColor } from '../lib/format'

  let { row, width, height, lane, isHead, isMerge }: {
    row: Row
    width: number
    height: number
    lane: number
    isHead: boolean
    isMerge: boolean
  } = $props()

  const x = (col: number) => lane / 2 + col * lane
  const mid = $derived(height / 2)

  // Straight lines stay straight; lane changes bend with a vertical S-curve.
  function path(from: number, to: number, y1: number, y2: number) {
    const x1 = x(from), x2 = x(to)
    if (x1 === x2) return `M${x1} ${y1}V${y2}`
    const ym = (y1 + y2) / 2
    return `M${x1} ${y1}C${x1} ${ym} ${x2} ${ym} ${x2} ${y2}`
  }
</script>

<svg {width} {height} class="cell">
  {#each row.up ?? [] as s}
    <path d={path(s.from, s.to, 0, mid)} stroke={laneColor(s.color)} />
  {/each}
  {#each row.down ?? [] as s}
    <path d={path(s.from, s.to, mid, height)} stroke={laneColor(s.color)} />
  {/each}
  {#if isHead}
    <circle cx={x(row.col)} cy={mid} r="8" class="head-ring" stroke={laneColor(row.color)} />
  {/if}
  {#if isMerge}
    <circle cx={x(row.col)} cy={mid} r="4" class="merge" stroke={laneColor(row.color)} />
  {:else}
    <circle cx={x(row.col)} cy={mid} r="5.5" fill={laneColor(row.color)} class="node" />
  {/if}
</svg>

<style>
  .cell {
    display: block;
    overflow: visible;
  }
  path {
    fill: none;
    stroke-width: 2;
  }
  .node {
    stroke: var(--bg);
    stroke-width: 1.5;
  }
  .merge {
    fill: var(--bg);
    stroke-width: 2.5;
  }
  .head-ring {
    fill: none;
    stroke-width: 2;
    opacity: 0.6;
  }
</style>
