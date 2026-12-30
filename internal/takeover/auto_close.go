package takeover

import (
	"context"
	"io"
	"os"

	"github.com/dualface/kander/v2/api"
	"github.com/dualface/kander/v2/internal/config"
	"github.com/dualface/kander/v2/internal/process"
	"github.com/dualface/kander/v2/internal/remote"
)

var (
	loadAutoCloseConfig = func() (*config.Config, error) { return config.Load(false) }
	retainedForDismiss  = func(session *remote.Session, task api.Task) (remote.RetainedExecution, error) {
		return session.RetainedForDismiss(task)
	}
	spawnAutoCloseDismiss = func(exe, cwd, task string) error {
		cmd := process.Command(exe, "dismiss", "--wait", task)
		cmd.Dir = cwd
		cmd.Env = process.DaemonEnvironment()
		process.Detach(cmd)
		return cmd.Start()
	}
)

func init() { remote.RegisterMoveObserver(observeAutoCloseSession) }

func observeAutoCloseSession(_ context.Context, session *remote.Session, before api.Task, target string) func(io.Writer, api.Task) {
	if target != "done" {
		return nil
	}
	cfg, err := loadAutoCloseConfig()
	if err != nil || !cfg.AutoCloseSessionOnDone {
		return nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	claim := before.Claim
	return func(_ io.Writer, after api.Task) {
		if claim == nil {
			return
		}
		card := after
		card.Claim = claim
		local, err := retainedForDismiss(session, card)
		if err != nil {
			return
		}
		backend, _, parsed := parseDismissWindow(local.Window)
		if !parsed || !backend.Capabilities().Container {
			return
		}
		_ = spawnAutoCloseDismiss(exe, cwd, after.TaskID)
	}
}
