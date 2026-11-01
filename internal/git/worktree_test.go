package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func newTestRepo(t *testing.T) (*Repo, func(string, string), func(...string) string) {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Ann", "GIT_AUTHOR_EMAIL=ann@x",
			"GIT_COMMITTER_NAME=Ann", "GIT_COMMITTER_EMAIL=ann@x")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return string(out)
	}
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "user.name", "Ann")
	git("config", "user.email", "ann@x")
	r, err := Open(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	return r, write, git
}

func paths(cs []Change) string {
	var s []string
	for _, c := range cs {
		s = append(s, c.Status+" "+c.Path)
	}
	return strings.Join(s, ", ")
}

func TestStatusAndStaging(t *testing.T) {
	ctx := context.Background()
	r, write, git := newTestRepo(t)

	// Before the first commit: untracked file, stage it, unstage without HEAD.
	write("a.txt", "1\n2\n3\n")
	st, err := r.Status(ctx)
	if err != nil || paths(st.Unstaged) != "? a.txt" || len(st.Staged) != 0 {
		t.Fatalf("status = %+v, %v", st, err)
	}
	if d, err := r.WorkingDiff(ctx, st.Unstaged[0], false); err != nil || !strings.Contains(d, "+2") {
		t.Fatalf("untracked diff = %q, %v", d, err)
	}
	must(t, r.Run(ctx, StageCmd("a.txt")))
	must(t, r.Run(ctx, UnstageCmd(r.HasHead(ctx), "a.txt")))
	st, _ = r.Status(ctx)
	if paths(st.Unstaged) != "? a.txt" {
		t.Fatalf("after unstage without HEAD: %+v", st)
	}

	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("first", "", false)))
	if msg, _ := r.LastMessage(ctx); msg != "first" {
		t.Fatalf("message = %q", msg)
	}

	// Edits far apart in one file give two hunks; stage only the second.
	lines := []string{}
	for i := 1; i <= 20; i++ {
		lines = append(lines, string(rune('a'+i)))
	}
	write("b.txt", strings.Join(lines, "\n")+"\n")
	must(t, r.Run(ctx, StageCmd("b.txt"), CommitCmd("add b", "", false)))
	lines[0], lines[19] = "FIRST", "LAST"
	write("b.txt", strings.Join(lines, "\n")+"\n")

	st, _ = r.Status(ctx)
	var b Change
	for _, c := range st.Unstaged {
		if c.Path == "b.txt" {
			b = c
		}
	}
	diff, err := r.WorkingDiff(ctx, b, false)
	if err != nil || strings.Count(diff, "\n@@") != 2 {
		t.Fatalf("expected 2 hunks:\n%s", diff)
	}
	cmd, err := HunkCmd(diff, 1, HunkStage)
	must(t, err)
	if !strings.Contains(cmd.String(), "git apply --whitespace=nowarn --cached <<'PATCH'") {
		t.Errorf("command display = %s", cmd)
	}
	must(t, r.Run(ctx, cmd))
	staged := git("diff", "--cached", "b.txt")
	if !strings.Contains(staged, "+LAST") || strings.Contains(staged, "+FIRST") {
		t.Fatalf("only the second hunk should be staged:\n%s", staged)
	}

	// Unstage that hunk again from the staged diff.
	st, _ = r.Status(ctx)
	sdiff, _ := r.WorkingDiff(ctx, Change{Path: "b.txt", Status: "M"}, true)
	cmd, err = HunkCmd(sdiff, 0, HunkUnstage)
	must(t, err)
	must(t, r.Run(ctx, cmd))
	if out := git("diff", "--cached"); out != "" {
		t.Fatalf("index should be clean:\n%s", out)
	}

	// Discard the first hunk from the working tree, then everything else.
	diff, _ = r.WorkingDiff(ctx, b, false)
	cmd, _ = HunkCmd(diff, 0, HunkDiscard)
	must(t, r.Run(ctx, cmd))
	if wt := git("diff", "b.txt"); strings.Contains(wt, "FIRST") || !strings.Contains(wt, "LAST") {
		t.Fatalf("first hunk should be discarded:\n%s", wt)
	}
	write("new.txt", "x\n")
	st, _ = r.Status(ctx)
	cmds := DiscardCmds(st.Unstaged)
	if len(cmds) != 2 || cmds[1].String() != "git clean -f -- new.txt" {
		t.Fatalf("discard plan = %v", cmds)
	}
	must(t, r.Run(ctx, cmds...))
	if st, _ = r.Status(ctx); !st.Empty() {
		t.Fatalf("tree should be clean: %+v", st)
	}

	// Amend keeps a single commit on top.
	write("c.txt", "c\n")
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("add b (amended)", "with body", true)))
	if msg, _ := r.LastMessage(ctx); msg != "add b (amended)\n\nwith body" {
		t.Fatalf("amended message = %q", msg)
	}
	if n := strings.Count(git("log", "--oneline"), "\n"); n != 2 {
		t.Fatalf("amend should not add a commit, have %d", n)
	}
}

func TestParseStatusRenameAndConflict(t *testing.T) {
	out := "2 R. N... 100644 100644 100644 abc abc R100 new.go\x00old.go\x00" +
		"1 .M N... 100644 100644 100644 abc abc a b.go\x00" +
		"u UU N... 100644 100644 100644 100644 a b c c.go\x00" +
		"? d e.txt\x00"
	st, err := parseStatus([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Staged) != 1 || st.Staged[0] != (Change{Path: "new.go", OldPath: "old.go", Status: "R"}) {
		t.Errorf("staged = %+v", st.Staged)
	}
	if paths(st.Unstaged) != "M a b.go, ? d e.txt" {
		t.Errorf("unstaged = %s", paths(st.Unstaged))
	}
	if paths(st.Conflicted) != "U c.go" {
		t.Errorf("conflicted = %+v", st.Conflicted)
	}
}

func TestHeredocDelimiter(t *testing.T) {
	c := Cmd{Args: []string{"apply"}, Stdin: "PATCH\n"}
	if s := c.String(); !strings.HasSuffix(s, "<<'PATCH2'\nPATCH\nPATCH2") {
		t.Errorf("delimiter must not clash with content: %q", s)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
