// Package git wraps the git command-line client.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync/atomic"
	"time"
)

// Repo is a git working tree on the local filesystem.
type Repo struct {
	Root   string // top-level directory of the working tree
	GitDir string // absolute path to the .git directory

	observer func(Event)
	nextID   atomic.Int64
}

// Event reports one git invocation: once when it starts (Running) and once
// when it finishes.
type Event struct {
	ID         int64  `json:"id"`
	Command    string `json:"command"` // shell-quoted, runnable from the repo root
	Write      bool   `json:"write"`   // false for read-only queries
	Start      int64  `json:"start"`   // unix milliseconds
	Running    bool   `json:"running"`
	DurationMs int64  `json:"durationMs"`
	ExitCode   int    `json:"exitCode"`
	Output     string `json:"output"` // stdout+stderr, truncated
	Error      string `json:"error,omitempty"`
}

// maxEventOutput bounds the output kept per event; `git log` on a large repo
// produces megabytes nobody will read in the console.
const maxEventOutput = 16 << 10

// Open resolves path to the enclosing repository.
func Open(ctx context.Context, path string) (*Repo, error) {
	res := run(ctx, path, []string{"rev-parse", "--show-toplevel", "--absolute-git-dir"})
	if res.err != nil {
		return nil, fmt.Errorf("%s is not a git repository: %w", path, res.err)
	}
	lines := strings.Split(strings.TrimSpace(string(res.stdout)), "\n")
	if len(lines) != 2 {
		return nil, fmt.Errorf("unexpected rev-parse output: %q", res.stdout)
	}
	return &Repo{Root: lines[0], GitDir: lines[1]}, nil
}

// Observe registers fn to receive an Event for every command run on r. It
// may be called concurrently.
func (r *Repo) Observe(fn func(Event)) { r.observer = fn }

// read runs a query that doesn't change the repository.
func (r *Repo) read(ctx context.Context, args ...string) ([]byte, error) {
	return r.exec(ctx, false, args)
}

// write runs a command that changes the repository, index or working tree.
func (r *Repo) write(ctx context.Context, args ...string) ([]byte, error) {
	return r.exec(ctx, true, args)
}

func (r *Repo) exec(ctx context.Context, write bool, args []string) ([]byte, error) {
	ev := Event{
		ID:      r.nextID.Add(1),
		Command: Command(args...),
		Write:   write,
		Start:   time.Now().UnixMilli(),
		Running: true,
	}
	r.emit(ev)

	res := run(ctx, r.Root, args)

	ev.Running = false
	ev.DurationMs = time.Now().UnixMilli() - ev.Start
	ev.ExitCode = res.exitCode
	ev.Output = truncate(string(res.stdout)+string(res.stderr), maxEventOutput)
	if res.err != nil {
		ev.Error = res.err.Error()
	}
	r.emit(ev)
	return res.stdout, res.err
}

func (r *Repo) emit(ev Event) {
	if r.observer != nil {
		r.observer(ev)
	}
}

type result struct {
	stdout, stderr []byte
	exitCode       int
	err            error
}

func run(ctx context.Context, dir string, args []string) result {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir, "--no-pager"}, args...)...)
	cmd.Env = append(cmd.Environ(), "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	res := result{}
	if err := cmd.Run(); err != nil {
		res.exitCode = -1
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			res.exitCode = exitErr.ExitCode()
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			res.err = fmt.Errorf("git %s: %s", args[0], msg)
		} else {
			res.err = fmt.Errorf("git %s: %w", args[0], err)
		}
	}
	res.stdout, res.stderr = stdout.Bytes(), stderr.Bytes()
	return res
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + fmt.Sprintf("\n… (%d bytes más)", len(s)-n)
}

// Command renders a git invocation as a shell command line that can be pasted
// into a terminal at the repository root.
func Command(args ...string) string {
	var b strings.Builder
	b.WriteString("git")
	for _, a := range args {
		b.WriteByte(' ')
		b.WriteString(shellQuote(a))
	}
	return b.String()
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	safe := true
	control := false
	for _, c := range s {
		switch {
		case c < 0x20 || c == 0x7f:
			control = true
			safe = false
		case !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			strings.ContainsRune("_@%+=:,./-^~", c)):
			safe = false
		}
	}
	if safe {
		return s
	}
	if control {
		// Bash/zsh ANSI-C quoting keeps separators like \x1f visible and exact.
		var b strings.Builder
		b.WriteString("$'")
		for i := 0; i < len(s); i++ {
			switch c := s[i]; {
			case c == '\'' || c == '\\':
				b.WriteByte('\\')
				b.WriteByte(c)
			case c < 0x20 || c == 0x7f:
				fmt.Fprintf(&b, `\x%02x`, c)
			default:
				b.WriteByte(c)
			}
		}
		b.WriteByte('\'')
		return b.String()
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
