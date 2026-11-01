// Commit message drafts per tab, kept while browsing other commits or tabs.
export interface Draft {
  summary: string
  body: string
  amend: boolean
}

const drafts = $state<Record<string, Draft>>({})

export function draftFor(tab: string): Draft {
  drafts[tab] ??= { summary: '', body: '', amend: false }
  return drafts[tab]
}
