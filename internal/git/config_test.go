package git

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigReadWrite(t *testing.T) {
	// Never touch the developer's real ~/.gitconfig.
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	ctx := context.Background()
	r, _, git := newTestRepo(t)

	changes := []ConfigChange{
		{Op: "set", Scope: "global", Key: "user.name", Value: "Global Name"},
		{Op: "set", Scope: "local", Key: "user.name", Value: "Repo Name"},
		{Op: "set", Scope: "global", Key: "core.editor", Value: "code --wait"},
		{Op: "remote-add", Name: "origin", URL: "https://example.com/a.git"},
		{Op: "remote-url", Name: "origin", URL: "git@example.com:a.git"},
		{Op: "remote-rename", Name: "origin", NewName: "upstream"},
	}
	cmds, err := ConfigCmds(changes)
	must(t, err)
	if got := cmds[2].String(); got != "git config --global core.editor 'code --wait'" {
		t.Errorf("command = %s", got)
	}
	must(t, r.Run(ctx, cmds...))

	entries, err := r.Config(ctx)
	must(t, err)
	effective := map[string]ConfigEntry{}
	for _, e := range entries {
		effective[e.Key] = e // later entries win
	}
	if e := effective["user.name"]; e.Value != "Repo Name" || e.Scope != "local" {
		t.Errorf("local should override global: %+v", e)
	}
	if e := effective["core.editor"]; e.Value != "code --wait" || e.Scope != "global" || !strings.Contains(e.Origin, "gitconfig") {
		t.Errorf("core.editor = %+v", e)
	}
	if e := effective["remote.upstream.url"]; e.Value != "git@example.com:a.git" {
		t.Errorf("remote url = %+v", e)
	}

	must(t, r.Run(ctx, mustCmd(t, ConfigChange{Op: "unset", Scope: "local", Key: "user.name"}),
		mustCmd(t, ConfigChange{Op: "remote-remove", Name: "upstream"})))
	if got := strings.TrimSpace(git("config", "user.name")); got != "Global Name" {
		t.Errorf("after unsetting local, global should apply: %q", got)
	}
	if strings.TrimSpace(git("remote")) != "" {
		t.Error("remote should be removed")
	}

	if _, err := ConfigCmds([]ConfigChange{{Op: "set", Scope: "system", Key: "a.b"}}); err == nil {
		t.Error("system scope must be rejected")
	}
}

func mustCmd(t *testing.T, c ConfigChange) Cmd {
	cmd, err := ConfigCmd(c)
	must(t, err)
	return cmd
}

func TestParseConfigValueless(t *testing.T) {
	got := parseConfig([]byte("local\x00file:.git/config\x00core.bare\nfalse\x00local\x00file:.git/config\x00flag.only\x00"))
	if len(got) != 2 || got[0].Value != "false" || got[1].Key != "flag.only" || got[1].Value != "" {
		t.Errorf("got %+v", got)
	}
}
