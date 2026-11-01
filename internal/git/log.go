package git

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
)

// Commit is one entry of the history.
type Commit struct {
	Hash        string   `json:"hash"`
	Parents     []string `json:"parents"`
	AuthorName  string   `json:"authorName"`
	AuthorEmail string   `json:"authorEmail"`
	AuthorTime  int64    `json:"authorTime"` // unix seconds
	Subject     string   `json:"subject"`
}

// RefKind classifies a ref for display.
type RefKind string

const (
	RefBranch RefKind = "branch"
	RefRemote RefKind = "remote"
	RefTag    RefKind = "tag"
)

// Ref is a named pointer to a commit.
type Ref struct {
	Name   string  `json:"name"` // short name, e.g. "main" or "origin/main"
	Kind   RefKind `json:"kind"`
	Target string  `json:"target"` // commit hash (annotated tags are peeled)
}

// Head describes what HEAD points at.
type Head struct {
	Hash   string `json:"hash"`   // empty in a repo without commits
	Branch string `json:"branch"` // empty when detached
}

const (
	fieldSep  = "\x1f"
	recordSep = "\x1e"
)

// Log returns every commit reachable from any branch, tag or (unless
// hideRemotes) remote-tracking branch, children always before parents.
func (r *Repo) Log(ctx context.Context, hideRemotes bool) ([]Commit, error) {
	format := strings.Join([]string{"%H", "%P", "%an", "%ae", "%at", "%s"}, fieldSep) + recordSep
	args := []string{"log", "--exclude=refs/stash"}
	if hideRemotes {
		args = append(args, "--exclude=refs/remotes/*")
	}
	args = append(args, "--all", "--topo-order", "--format="+format)
	out, err := r.read(ctx, args...)
	if err != nil {
		// A freshly initialised repo has no commits; that is not an error for us.
		if strings.Contains(err.Error(), "does not have any commits") {
			return nil, nil
		}
		return nil, err
	}
	return parseLog(out)
}

func parseLog(out []byte) ([]Commit, error) {
	var commits []Commit
	for _, rec := range bytes.Split(out, []byte(recordSep)) {
		rec = bytes.TrimLeft(rec, "\n")
		if len(rec) == 0 {
			continue
		}
		f := strings.Split(string(rec), fieldSep)
		if len(f) != 6 {
			return nil, fmt.Errorf("malformed log record: %q", rec)
		}
		t, err := strconv.ParseInt(f[4], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("bad author time %q: %w", f[4], err)
		}
		commits = append(commits, Commit{
			Hash:        f[0],
			Parents:     strings.Fields(f[1]),
			AuthorName:  f[2],
			AuthorEmail: f[3],
			AuthorTime:  t,
			Subject:     f[5],
		})
	}
	return commits, nil
}

// Refs lists local branches, remote branches and tags.
func (r *Repo) Refs(ctx context.Context) ([]Ref, error) {
	out, err := r.read(ctx, "for-each-ref", "--format=%(objectname) %(*objectname) %(refname)",
		"refs/heads", "refs/remotes", "refs/tags")
	if err != nil {
		return nil, err
	}
	return parseRefs(out), nil
}

func parseRefs(out []byte) []Ref {
	var refs []Ref
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		var target, name string
		switch len(f) {
		case 2: // lightweight ref: "<hash> <refname>"
			target, name = f[0], f[1]
		case 3: // annotated tag: "<tag-object> <peeled-commit> <refname>"
			target, name = f[1], f[2]
		default:
			continue
		}
		ref := Ref{Target: target}
		switch {
		case strings.HasPrefix(name, "refs/heads/"):
			ref.Kind, ref.Name = RefBranch, strings.TrimPrefix(name, "refs/heads/")
		case strings.HasPrefix(name, "refs/remotes/"):
			ref.Kind, ref.Name = RefRemote, strings.TrimPrefix(name, "refs/remotes/")
			if strings.HasSuffix(ref.Name, "/HEAD") {
				continue
			}
		case strings.HasPrefix(name, "refs/tags/"):
			ref.Kind, ref.Name = RefTag, strings.TrimPrefix(name, "refs/tags/")
		default:
			continue
		}
		refs = append(refs, ref)
	}
	return refs
}

// Head reports the current HEAD.
func (r *Repo) Head(ctx context.Context) (Head, error) {
	var h Head
	if out, err := r.read(ctx, "rev-parse", "--verify", "-q", "HEAD"); err == nil {
		h.Hash = strings.TrimSpace(string(out))
	}
	if out, err := r.read(ctx, "symbolic-ref", "-q", "--short", "HEAD"); err == nil {
		h.Branch = strings.TrimSpace(string(out))
	}
	return h, nil
}
