package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseNameStatus(t *testing.T) {
	got := parseNameStatus([]byte("M\x00a.go\x00R087\x00old.go\x00new.go\x00A\x00b.go\x00"))
	want := []FileChange{
		{Status: "M", Path: "a.go"},
		{Status: "R", OldPath: "old.go", Path: "new.go"},
		{Status: "A", Path: "b.go"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParseRefs(t *testing.T) {
	out := []byte("aaa refs/heads/main\n" +
		"bbb refs/remotes/origin/HEAD\n" +
		"ccc refs/remotes/origin/main\n" +
		"ddd eee refs/tags/v1\n")
	refs := parseRefs(out)
	want := []Ref{
		{Name: "main", Kind: RefBranch, Target: "aaa"},
		{Name: "origin/main", Kind: RefRemote, Target: "ccc"},
		{Name: "v1", Kind: RefTag, Target: "eee"},
	}
	if len(refs) != len(want) {
		t.Fatalf("got %+v", refs)
	}
	for i := range want {
		if refs[i] != want[i] {
			t.Errorf("[%d] = %+v, want %+v", i, refs[i], want[i])
		}
	}
}

// TestRealRepo exercises the commands against a throwaway repository.
func TestRealRepo(t *testing.T) {
	dir := t.TempDir()
	sh := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Ann", "GIT_AUTHOR_EMAIL=ann@x",
			"GIT_COMMITTER_NAME=Ann", "GIT_COMMITTER_EMAIL=ann@x")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()

	sh("init", "-q", "-b", "main")
	r, err := Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if log, err := r.Log(ctx, false); err != nil || len(log) != 0 {
		t.Fatalf("empty repo log = %v, %v", log, err)
	}

	write("a.txt", "one\n")
	sh("add", ".")
	sh("commit", "-q", "-m", "first")
	sh("checkout", "-q", "-b", "feature")
	write("b.txt", "feature\n")
	sh("add", ".")
	sh("commit", "-q", "-m", "add b", "-m", "longer body")
	sh("checkout", "-q", "main")
	write("a.txt", "one\ntwo\n")
	sh("commit", "-qam", "second")
	sh("merge", "-q", "--no-ff", "-m", "merge feature", "feature")
	sh("tag", "-a", "v1", "-m", "release")

	log, err := r.Log(ctx, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 4 || log[0].Subject != "merge feature" || len(log[0].Parents) != 2 {
		t.Fatalf("log = %+v", log)
	}

	refs, err := r.Refs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var tag *Ref
	for i := range refs {
		if refs[i].Kind == RefTag {
			tag = &refs[i]
		}
	}
	if tag == nil || tag.Target != log[0].Hash {
		t.Errorf("annotated tag should be peeled to the merge commit: %+v", refs)
	}

	head, _ := r.Head(ctx)
	if head.Branch != "main" || head.Hash != log[0].Hash {
		t.Errorf("head = %+v", head)
	}

	var addB Commit
	for _, c := range log {
		if c.Subject == "add b" {
			addB = c
		}
	}
	d, err := r.Show(ctx, addB.Hash)
	if err != nil {
		t.Fatal(err)
	}
	if d.Body != "longer body" || len(d.Files) != 1 || d.Files[0] != (FileChange{Status: "A", Path: "b.txt"}) {
		t.Errorf("detail = %+v", d)
	}

	root, err := r.Show(ctx, log[len(log)-1].Hash)
	if err != nil || len(root.Files) != 1 || root.Files[0].Path != "a.txt" {
		t.Errorf("root detail = %+v, %v", root, err)
	}

	diff, err := r.Diff(ctx, addB.Hash, "b.txt", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(diff, "+feature") {
		t.Errorf("diff = %q", diff)
	}
}

func TestCommand(t *testing.T) {
	cases := map[string][]string{
		"git checkout feature/x":               {"checkout", "feature/x"},
		"git commit -m 'fix: it'\\''s broken'": {"commit", "-m", "fix: it's broken"},
		"git log '--format=%H %s'":             {"log", "--format=%H %s"},
		`git log $'--format=%H\x1f%s\x1e'`:     {"log", "--format=%H\x1f%s\x1e"},
		"git diff abc123^ abc123 -- ''":        {"diff", "abc123^", "abc123", "--", ""},
	}
	for want, args := range cases {
		if got := Command(args...); got != want {
			t.Errorf("Command(%q) = %s, want %s", args, got, want)
		}
	}
}

func TestObserve(t *testing.T) {
	r, err := Open(context.Background(), ".")
	if err != nil {
		t.Skip("not inside a git repository")
	}
	var events []Event
	r.Observe(func(e Event) { events = append(events, e) })
	r.read(context.Background(), "rev-parse", "HEAD")
	r.read(context.Background(), "rev-parse", "--verify", "no-such-ref")
	if len(events) != 4 {
		t.Fatalf("got %d events, want start+end for 2 commands", len(events))
	}
	if !events[0].Running || events[1].Running || events[0].ID != events[1].ID {
		t.Errorf("start/end pairing wrong: %+v", events[:2])
	}
	if events[1].ExitCode != 0 || events[1].Error != "" || events[1].Write {
		t.Errorf("ok read event = %+v", events[1])
	}
	if events[3].ExitCode == 0 || events[3].Error == "" {
		t.Errorf("failing command should report exit code and error: %+v", events[3])
	}
}
