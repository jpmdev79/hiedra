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

export interface Branch {
  name: string
  target: string
  current: boolean
  upstream?: string
  remote?: string
  remoteBranch?: string
  ahead: number
  behind: number
  gone: boolean
}

export interface Stash {
  ref: string
  hash: string
  message: string
  time: number
}

export interface Operation {
  kind: '' | 'merge' | 'rebase' | 'cherry-pick' | 'revert'
  ours: string
  theirs: string
  step: number
  total: number
}

export interface History {
  name: string
  root: string
  commits: Commit[] | null
  rows: Row[] | null
  refs: Ref[] | null
  head: Head
  branches: Branch[] | null
  stashes: Stash[] | null
  op: Operation
  remotes: string[] | null
  lastFetch: number // unix seconds, 0 = never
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

export interface ConflictSegment {
  conflict: boolean
  text?: string
  ours?: string
  base?: string
  theirs?: string
}

export interface Conflict {
  path: string
  segments: ConflictSegment[] | null
  hasOurs: boolean
  hasTheirs: boolean
}

export const checkout = (branch: string) => App.Checkout(branch)
export const checkoutDetached = (rev: string) => App.CheckoutDetached(rev)
export const trackRemote = (remoteRef: string) => App.TrackRemote(remoteRef)
export const createBranch = (name: string, rev: string, checkoutIt: boolean) => App.CreateBranch(name, rev, checkoutIt)
export const renameBranch = (from: string, to: string) => App.RenameBranch(from, to)
export const deleteBranchPlan = (name: string, force: boolean) => App.DeleteBranchPlan(name, force)
export const deleteBranch = (name: string, force: boolean) => App.DeleteBranch(name, force)
export const merge = (rev: string) => App.Merge(rev)
export const rebasePlan = (rev: string) => App.RebasePlan(rev)
export const rebase = (rev: string) => App.Rebase(rev)
export const abortPlan = () => App.AbortPlan()
export const abort = () => App.Abort()
export const continueOp = () => App.Continue()
export const conflictFor = (path: string) => App.ConflictFor(path) as unknown as Promise<Conflict>
export const resolveWith = (side: 'ours' | 'theirs', paths: string[]) => App.ResolveWith(side, paths)
export const markResolved = (paths: string[]) => App.MarkResolved(paths)
export const saveResolution = (path: string, content: string) => App.SaveResolution(path, content)

export type PullMode = 'ff-only' | 'rebase' | 'merge'

export const fetchPlan = () => App.FetchPlan()
export const fetchAll = () => App.Fetch()
export const pullPlan = (mode: PullMode) => App.PullPlan(mode)
export const pull = (mode: PullMode) => App.Pull(mode)
export const pushPlan = () => App.PushPlan()
export const push = () => App.Push()
export const publishPlan = (remote: string) => App.PublishPlan(remote)
export const publish = (remote: string) => App.Publish(remote)

export type ResetMode = 'soft' | 'mixed' | 'hard'

export const stashPlan = (msg: string, untracked: boolean) => App.StashPlan(msg, untracked)
export const stash = (msg: string, untracked: boolean) => App.Stash(msg, untracked)
export const stashApply = (hash: string) => App.StashApply(hash)
export const stashPop = (hash: string) => App.StashPop(hash)
export const stashDropPlan = (hash: string) => App.StashDropPlan(hash)
export const stashDrop = (hash: string) => App.StashDrop(hash)
export const cherryPick = (hash: string) => App.CherryPick(hash)
export const revert = (hash: string) => App.Revert(hash)
export const resetPlan = (mode: ResetMode, hash: string) => App.ResetPlan(mode, hash)
export const reset = (mode: ResetMode, hash: string) => App.Reset(mode, hash)
export const tagPlan = (name: string, hash: string, msg: string, annotated: boolean) => App.TagPlan(name, hash, msg, annotated)
export const createTag = (name: string, hash: string, msg: string, annotated: boolean) =>
  App.CreateTag(name, hash, msg, annotated)
export const deleteTagPlan = (name: string) => App.DeleteTagPlan(name)
export const deleteTag = (name: string) => App.DeleteTag(name)
export const pushTagPlan = (remote: string, name: string) => App.PushTagPlan(remote, name)
export const pushTag = (remote: string, name: string) => App.PushTag(remote, name)
