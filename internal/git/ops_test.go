package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestStashLifecycle(t *testing.T) {
	ctx := context.Background()
	r, write, git := newTestRepo(t)
	write("a.txt", "1\n")
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("base", "", false)))

	write("a.txt", "2\n")
	write("new.txt", "untracked\n")
	must(t, r.Run(ctx, StashPushCmd("trabajo a medias", true)))
	if st, _ := r.Status(ctx); !st.Empty() {
		t.Fatalf("stash should clean the tree: %+v", st)
	}
	stashes, _ := r.Stashes(ctx)
	if len(stashes) != 1 || !strings.Contains(stashes[0].Message, "trabajo a medias") {
		t.Fatalf("stashes = %+v", stashes)
	}
	hash := stashes[0].Hash

	// Content: tracked change via Show, untracked via the third parent.
	d, err := r.Show(ctx, hash)
	must(t, err)
	if len(d.Files) != 1 || d.Files[0].Path != "a.txt" {
		t.Errorf("tracked files = %+v", d.Files)
	}
	untracked, err := r.StashUntracked(ctx, hash)
	must(t, err)
	if len(untracked) != 1 || untracked[0].Path != "new.txt" {
		t.Errorf("untracked = %+v", untracked)
	}
	if diff, _ := r.StashUntrackedDiff(ctx, hash, "new.txt"); !strings.Contains(diff, "+untracked") {
		t.Errorf("untracked diff = %q", diff)
	}

	// A second stash shifts positions; refs are resolved by hash.
	write("a.txt", "3\n")
	must(t, r.Run(ctx, StashPushCmd("", false)))
	ref, err := r.StashRef(ctx, hash)
	must(t, err)
	if ref != "stash@{1}" {
		t.Fatalf("ref = %s", ref)
	}
	must(t, r.Run(ctx, StashApplyCmd(ref)))
	if b, _ := os.ReadFile(filepath.Join(r.Root, "new.txt")); string(b) != "untracked\n" {
		t.Errorf("apply should restore untracked files")
	}
	git("checkout", "--", ".")
	git("clean", "-fdq")
	must(t, r.Run(ctx, StashDropCmd(ref)))
	if _, err := r.StashRef(ctx, hash); err == nil {
		t.Error("dropped stash should be gone")
	}
	ref0, _ := r.StashRef(ctx, mustStashHash(t, r))
	must(t, r.Run(ctx, StashPopCmd(ref0)))
	if s, _ := r.Stashes(ctx); len(s) != 0 {
		t.Errorf("pop should remove the stash: %+v", s)
	}
}

func mustStashHash(t *testing.T, r *Repo) string {
	s, err := r.Stashes(context.Background())
	if err != nil || len(s) == 0 {
		t.Fatalf("no stash: %v", err)
	}
	return s[0].Hash
}

func TestCherryPickRevertReset(t *testing.T) {
	ctx := context.Background()
	r, write, git := newTestRepo(t)
	write("a.txt", "1\n")
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("base", "", false)))
	git("checkout", "-qb", "side")
	write("b.txt", "b\n")
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("add b", "", false)))
	pick := git("rev-parse", "HEAD")
	git("checkout", "-q", "main")

	must(t, r.Run(ctx, CherryPickCmd(strings.TrimSpace(pick), false)))
	if got := git("log", "-1", "--format=%s"); got != "add b\n" {
		t.Fatalf("cherry-pick subject = %q", got)
	}
	must(t, r.Run(ctx, RevertCmd("HEAD", false)))
	if _, err := os.Stat(filepath.Join(r.Root, "b.txt")); !os.IsNotExist(err) {
		t.Error("revert should remove b.txt")
	}
	if !strings.HasPrefix(git("log", "-1", "--format=%s"), `Revert "add b"`) {
		t.Errorf("revert subject = %q", git("log", "-1", "--format=%s"))
	}

	// soft keeps changes staged, mixed unstaged, hard drops them.
	base := strings.TrimSpace(git("rev-parse", "HEAD~2"))
	for _, tc := range []struct {
		mode             ResetMode
		staged, unstaged bool
	}{{"soft", true, false}, {"mixed", false, true}, {"hard", false, false}} {
		write("c.txt", "c\n")
		must(t, r.Run(ctx, StageAllCmd(), CommitCmd("add c", "", false)))
		cmd, err := ResetCmd(tc.mode, base)
		must(t, err)
		must(t, r.Run(ctx, cmd))
		st, _ := r.Status(ctx)
		if (len(st.Staged) > 0) != tc.staged || (len(st.Unstaged) > 0) != tc.unstaged {
			t.Errorf("%s: status = %+v", tc.mode, st)
		}
		git("reset", "-q", "--hard", base)
		git("clean", "-fdq")
	}
	if _, err := ResetCmd("bogus", base); err == nil {
		t.Error("unknown mode should fail")
	}
}

func TestTags(t *testing.T) {
	ctx := context.Background()
	r, write, git := newTestRepo(t)
	write("a.txt", "1\n")
	must(t, r.Run(ctx, StageAllCmd(), CommitCmd("base", "", false)))
	head := strings.TrimSpace(git("rev-parse", "HEAD"))

	must(t, r.Run(ctx, TagCmd("light", head, "", false), TagCmd("v1.0", head, "Primera versión", true)))
	if typ := strings.TrimSpace(git("cat-file", "-t", "v1.0")); typ != "tag" {
		t.Errorf("v1.0 should be annotated, got %s", typ)
	}
	if typ := strings.TrimSpace(git("cat-file", "-t", "light")); typ != "commit" {
		t.Errorf("light should be lightweight, got %s", typ)
	}

	origin := filepath.Join(t.TempDir(), "o.git")
	if out, err := exec.Command("git", "init", "-q", "--bare", origin).CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	git("remote", "add", "origin", origin)
	must(t, r.Run(ctx, PushTagCmd("origin", "v1.0")))
	if out, _ := exec.Command("git", "-C", origin, "tag").Output(); strings.TrimSpace(string(out)) != "v1.0" {
		t.Errorf("remote tags = %q", out)
	}
	must(t, r.Run(ctx, DeleteTagCmd("light")))
	if strings.Contains(git("tag"), "light") {
		t.Error("tag should be deleted")
	}
}

func TestCherryPickConflictContinue(t *testing.T) {
	ctx := context.Background()
	r, write, git := conflictRepo(t)
	pick := strings.TrimSpace(git("rev-parse", "feature"))

	if err := r.Run(ctx, CherryPickCmd(pick, false)); err == nil {
		t.Fatal("cherry-pick should stop on the conflict")
	}
	op := r.Operation(ctx)
	if op.Kind != "cherry-pick" || op.Ours != "main" || op.Theirs != "feature" {
		t.Fatalf("operation = %+v", op)
	}
	write("f.txt", "1\nresolved\n3\n4\n5\n6\n7\n8 feature\n")
	must(t, r.Run(ctx, MarkResolvedCmd("f.txt"), ContinueCmd(op.Kind)))
	if r.Operation(ctx).Kind != "" {
		t.Fatal("cherry-pick should be finished")
	}
	if got := git("log", "-1", "--format=%s"); got != "feature edit\n" {
		t.Errorf("picked commit subject = %q", got)
	}
}
