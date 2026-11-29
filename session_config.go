package main

import "hiedra/internal/git"

// Config lists every configuration entry with its scope and origin.
func (s *Session) Config() ([]git.ConfigEntry, error) {
	return s.repo.Config(s.ctx)
}

// ConfigPlan returns the commands ApplyConfig would run, for the "Guardar"
// summary.
func (s *Session) ConfigPlan(changes []git.ConfigChange) ([]string, error) {
	cmds, err := git.ConfigCmds(changes)
	return render(cmds), err
}

// ApplyConfig runs a batch of configuration changes in order.
func (s *Session) ApplyConfig(changes []git.ConfigChange) error {
	cmds, err := git.ConfigCmds(changes)
	if err != nil {
		return err
	}
	return s.repo.Run(s.ctx, cmds...)
}
