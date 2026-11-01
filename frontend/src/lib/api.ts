// Typed wrappers over the generated Wails bindings. The generated model
// classes are structurally identical to these interfaces; keeping our own
// types means the UI compiles before `wails build` regenerates bindings.
import * as App from '../../wailsjs/go/main/App'

export interface Commit {
  hash: string
  parents: string[]
  authorName: string
  authorEmail: string
  authorTime: number
  subject: string
}

export interface Segment {
  from: number
  to: number
  color: number
}

export interface Row {
  col: number
  color: number
  up: Segment[] | null
  down: Segment[] | null
  width: number
}

export interface Ref {
  name: string
  kind: 'branch' | 'remote' | 'tag'
  target: string
}

export interface Head {
  hash: string
  branch: string
}

export interface History {
  name: string
  root: string
  commits: Commit[] | null
  rows: Row[] | null
  refs: Ref[] | null
  head: Head
}

export interface FileChange {
  status: string
  path: string
  oldPath?: string
}

export interface CommitDetail extends Commit {
  committerName: string
  commitTime: number
  body: string
  files: FileChange[] | null
}

export const loadHistory = () => App.LoadHistory() as unknown as Promise<History>
export const commitDetail = (hash: string) => App.CommitDetail(hash) as unknown as Promise<CommitDetail>
export const fileDiff = (hash: string, path: string, oldPath = '') => App.FileDiff(hash, path, oldPath)

export interface CommandEvent {
  id: number
  command: string
  write: boolean
  start: number // unix ms
  running: boolean
  durationMs: number
  exitCode: number
  output: string
  error?: string
}

export const commandLog = () => App.CommandLog() as unknown as Promise<CommandEvent[]>

export interface Change {
  path: string
  oldPath?: string
  status: string // A M D R C T U ?
}

export interface Status {
  staged: Change[]
  unstaged: Change[]
  conflicted: Change[]
}

export type HunkOp = 'stage' | 'unstage' | 'discard'

export const status = () => App.Status() as unknown as Promise<Status>
export const workingDiff = (c: Change, staged: boolean) => App.WorkingDiff(c as any, staged)
export const stage = (paths: string[]) => App.Stage(paths)
export const stageAll = () => App.StageAll()
export const unstage = (paths: string[]) => App.Unstage(paths)
export const unstageAll = () => App.UnstageAll()
export const discardPlan = (paths: string[]) => App.DiscardPlan(paths)
export const discard = (paths: string[]) => App.Discard(paths)
export const hunkPlan = (diff: string, hunk: number, op: HunkOp) => App.HunkPlan(diff, hunk, op)
export const applyHunk = (diff: string, hunk: number, op: HunkOp) => App.ApplyHunk(diff, hunk, op)
export const commit = (summary: string, body: string, amend: boolean, stageAllFirst: boolean) =>
  App.Commit(summary, body, amend, stageAllFirst)
export const lastCommitMessage = () => App.LastCommitMessage()

export const WIP = '__wip__'
