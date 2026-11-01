package git

import (
	"context"
	"fmt"
	"strings"
)

// ConfigEntry is one key=value line of git's configuration.
type ConfigEntry struct {
	Scope  string `json:"scope"`  // system, global, local, worktree, command
	Origin string `json:"origin"` // e.g. file:/home/me/.gitconfig
	Key    string `json:"key"`
	Value  string `json:"value"`
}

// Config lists every configured entry in precedence order (later entries
// override earlier ones: system < global < local).
func (r *Repo) Config(ctx context.Context) ([]ConfigEntry, error) {
	out, err := r.read(ctx, "config", "--list", "--show-scope", "--show-origin", "-z")
	if err != nil {
		return nil, err
	}
	return parseConfig(out), nil
}

// parseConfig parses `--show-scope --show-origin -z` output: records of
// scope NUL origin NUL key LF value NUL (no LF for valueless booleans).
func parseConfig(out []byte) []ConfigEntry {
	tok := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	entries := []ConfigEntry{}
	for i := 0; i+2 < len(tok); i += 3 {
		key, value, _ := strings.Cut(tok[i+2], "\n")
		entries = append(entries, ConfigEntry{Scope: tok[i], Origin: tok[i+1], Key: key, Value: value})
	}
	return entries
}

// ConfigChange is one pending edit from the settings page.
type ConfigChange struct {
	// Op is set, unset, remote-add, remote-rename, remote-remove or remote-url.
	Op      string `json:"op"`
	Scope   string `json:"scope,omitempty"` // global or local, for set/unset
	Key     string `json:"key,omitempty"`
	Value   string `json:"value,omitempty"`
	Name    string `json:"name,omitempty"` // remote name
	NewName string `json:"newName,omitempty"`
	URL     string `json:"url,omitempty"`
}

// ConfigCmd turns a change into the git command that applies it. Remote
// edits only touch the local configuration; nothing talks to the server.
func ConfigCmd(c ConfigChange) (Cmd, error) {
	scope := func() (string, error) {
		if c.Scope != "global" && c.Scope != "local" {
			return "", fmt.Errorf("ámbito de configuración no válido: %q", c.Scope)
		}
		if strings.TrimSpace(c.Key) == "" {
			return "", fmt.Errorf("falta el nombre de la clave")
		}
		return "--" + c.Scope, nil
	}
	switch c.Op {
	case "set":
		s, err := scope()
		return Cmd{Args: []string{"config", s, c.Key, c.Value}}, err
	case "unset":
		s, err := scope()
		return Cmd{Args: []string{"config", s, "--unset-all", c.Key}}, err
	case "remote-add":
		return Cmd{Args: []string{"remote", "add", c.Name, c.URL}}, nil
	case "remote-rename":
		return Cmd{Args: []string{"remote", "rename", c.Name, c.NewName}}, nil
	case "remote-remove":
		return Cmd{Args: []string{"remote", "remove", c.Name}}, nil
	case "remote-url":
		return Cmd{Args: []string{"remote", "set-url", c.Name, c.URL}}, nil
	}
	return Cmd{}, fmt.Errorf("operación de configuración desconocida %q", c.Op)
}

// ConfigCmds builds the commands for a batch of changes, failing on the
// first invalid one so nothing partial is planned.
func ConfigCmds(changes []ConfigChange) ([]Cmd, error) {
	cmds := make([]Cmd, 0, len(changes))
	for _, c := range changes {
		cmd, err := ConfigCmd(c)
		if err != nil {
			return nil, err
		}
		cmds = append(cmds, cmd)
	}
	return cmds, nil
}
