package main

import (
	"context"
	"log"
	"path/filepath"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"kraken/internal/git"
	"kraken/internal/graph"
	"kraken/internal/watch"
)

// App is the bridge between the frontend and the repository.
type App struct {
	ctx         context.Context
	repo        *git.Repo
	watcher     *watch.Watcher // .git: refs, HEAD, index
	treeWatcher *watch.Watcher // working tree files
	log         commandLog
}

// History is everything the graph view needs.
type History struct {
	Name     string        `json:"name"`
	Root     string        `json:"root"`
	Commits  []git.Commit  `json:"commits"`
	Rows     []graph.Row   `json:"rows"`
	Refs     []git.Ref     `json:"refs"`
	Head     git.Head      `json:"head"`
	Branches []git.Branch  `json:"branches"`
	Stashes  []git.Stash   `json:"stashes"`
	Op       git.Operation `json:"op"` // merge/rebase in progress, if any
	Remotes  []string      `json:"remotes"`
	// LastFetch is when the remotes were last fetched (unix seconds, 0 = never).
	LastFetch int64 `json:"lastFetch"`
}

func NewApp(repo *git.Repo) *App {
	return &App{repo: repo}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.repo.Observe(func(ev git.Event) {
		a.log.record(ev)
		runtime.EventsEmit(ctx, "git:command", ev)
	})
	w, err := watch.Start(a.repo.GitDir, func() {
		runtime.EventsEmit(ctx, "repo:changed")
	})
	if err != nil {
		log.Printf("auto-refresh disabled: %v", err)
	}
	a.watcher = w
	go a.watchWorktree() // walking a large tree shouldn't delay the window
}

func (a *App) shutdown(context.Context) {
	for _, w := range []*watch.Watcher{a.watcher, a.treeWatcher} {
		if w != nil {
			w.Close()
		}
	}
}

// LoadHistory reads the full commit graph.
func (a *App) LoadHistory() (*History, error) {
	commits, err := a.repo.Log(a.ctx)
	if err != nil {
		return nil, err
	}
	refs, err := a.repo.Refs(a.ctx)
	if err != nil {
		return nil, err
	}
	head, err := a.repo.Head(a.ctx)
	if err != nil {
		return nil, err
	}
	branches, err := a.repo.Branches(a.ctx)
	if err != nil {
		return nil, err
	}
	stashes, err := a.repo.Stashes(a.ctx)
	if err != nil {
		return nil, err
	}
	remotes, err := a.repo.Remotes(a.ctx)
	if err != nil {
		return nil, err
	}
	return &History{
		Name:      filepath.Base(a.repo.Root),
		Root:      a.repo.Root,
		Commits:   commits,
		Rows:      graph.Layout(commits),
		Refs:      refs,
		Head:      head,
		Branches:  branches,
		Stashes:   stashes,
		Op:        a.repo.Operation(a.ctx),
		Remotes:   remotes,
		LastFetch: a.repo.LastFetch(),
	}, nil
}

// CommitDetail returns metadata and changed files of one commit. For a
// stash it also lists the untracked files it saved.
func (a *App) CommitDetail(hash string) (*git.CommitDetail, error) {
	d, err := a.repo.Show(a.ctx, hash)
	if err != nil || !a.isStash(hash) {
		return d, err
	}
	untracked, err := a.repo.StashUntracked(a.ctx, hash)
	d.Files = append(d.Files, untracked...)
	return d, err
}

// FileDiff returns the unified diff of one file in a commit (or stash).
func (a *App) FileDiff(hash, path, oldPath string) (string, error) {
	diff, err := a.repo.Diff(a.ctx, hash, path, oldPath)
	if err == nil && diff == "" && a.isStash(hash) {
		return a.repo.StashUntrackedDiff(a.ctx, hash, path)
	}
	return diff, err
}

// CommandLog returns the git commands run so far, oldest first.
func (a *App) CommandLog() []git.Event {
	return a.log.snapshot()
}
