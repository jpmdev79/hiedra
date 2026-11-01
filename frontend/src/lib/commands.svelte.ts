// Live feed of git commands run by the backend, for the console.
import { EventsOn } from '../../wailsjs/runtime/runtime'
import { commandLog, type CommandEvent } from './api'

const MAX = 1000

export const commands = $state<{ list: CommandEvent[] }>({ list: [] })

// Insert or update by id, keeping the list ordered: a command's "finished"
// event replaces its "running" one.
function upsert(ev: CommandEvent) {
  const list = commands.list
  if (list.length === 0 || list[list.length - 1].id < ev.id) {
    list.push(ev)
    if (list.length > MAX) list.splice(0, list.length - MAX)
    return
  }
  const i = list.findLastIndex((e) => e.id === ev.id)
  if (i >= 0) {
    list[i] = ev
    return
  }
  // An old event (e.g. from the initial snapshot) arriving after newer ones.
  list.push(ev)
  list.sort((a, b) => a.id - b.id)
}

let started = false

export async function startCommandFeed() {
  if (started) return
  started = true
  EventsOn('git:command', upsert)
  for (const ev of await commandLog()) upsert(ev)
}

export function clearCommands() {
  commands.list = []
}
