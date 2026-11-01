package main

import (
	"context"
	"errors"
	"time"

	"kraken/internal/git"
)

// remoteTimeout bounds network operations so an unreachable server can't
// leave the UI waiting forever.
const remoteTimeout = 5 * time.Minute

// errNoUpstream tells the UI to offer publishing the branch instead.
var errNoUpstream = errors.New("no-upstream")

func (a *App) remoteCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(a.ctx, remoteTimeout)
}

// currentBranch returns the checked-out branch, or an error when detached.
func (a *App) currentBranch() (*git.Branch, error) {
	branches, err := a.repo.Branches(a.ctx)
	if err != nil {
		return nil, err
	}
	for i := range branches {
		if branches[i].Current {
			return &branches[i], nil
		}
	}
	return nil, errors.New("HEAD está separado: haz checkout de una rama primero")
}

// FetchPlan returns the command Fetch would run.
func (a *App) FetchPlan() string { return git.FetchCmd().String() }

// Fetch downloads new commits from all remotes.
func (a *App) Fetch() error {
	ctx, cancel := a.remoteCtx()
	defer cancel()
	return a.repo.Run(ctx, git.FetchCmd())
}

func (a *App) pullCmd(mode string) (git.Cmd, error) {
	b, err := a.currentBranch()
	if err != nil {
		return git.Cmd{}, err
	}
	if b.Upstream == "" {
		return git.Cmd{}, errNoUpstream
	}
	return git.PullCmd(git.PullMode(mode)), nil
}

// PullPlan returns the command Pull would run ("ff-only", "rebase", "merge").
func (a *App) PullPlan(mode string) (string, error) {
	c, err := a.pullCmd(mode)
	return c.String(), err
}

// Pull integrates the upstream branch into the current one.
func (a *App) Pull(mode string) error {
	c, err := a.pullCmd(mode)
	if err != nil {
		return err
	}
	ctx, cancel := a.remoteCtx()
	defer cancel()
	return a.repo.Run(ctx, c)
}

func (a *App) pushCmd() (git.Cmd, error) {
	b, err := a.currentBranch()
	if err != nil {
		return git.Cmd{}, err
	}
	if b.Upstream == "" || b.Gone {
		return git.Cmd{}, errNoUpstream
	}
	return git.PushCmd(b.Remote, b.Name, b.RemoteBranch), nil
}

// PushPlan returns the command Push would run, or "no-upstream".
func (a *App) PushPlan() (string, error) {
	c, err := a.pushCmd()
	return c.String(), err
}

// Push uploads the current branch to its upstream.
func (a *App) Push() error {
	c, err := a.pushCmd()
	if err != nil {
		return err
	}
	ctx, cancel := a.remoteCtx()
	defer cancel()
	return a.repo.Run(ctx, c)
}

func (a *App) publishCmd(remote string) (git.Cmd, error) {
	b, err := a.currentBranch()
	if err != nil {
		return git.Cmd{}, err
	}
	return git.PublishCmd(remote, b.Name), nil
}

// PublishPlan returns the command Publish would run.
func (a *App) PublishPlan(remote string) (string, error) {
	c, err := a.publishCmd(remote)
	return c.String(), err
}

// Publish pushes the current branch for the first time and tracks it.
func (a *App) Publish(remote string) error {
	c, err := a.publishCmd(remote)
	if err != nil {
		return err
	}
	ctx, cancel := a.remoteCtx()
	defer cancel()
	return a.repo.Run(ctx, c)
}
