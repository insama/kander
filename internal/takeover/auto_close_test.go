package takeover

import (
	"context"
	"io"
	"testing"

	"github.com/dualface/kander/v2/api"
	"github.com/dualface/kander/v2/internal/config"
	"github.com/dualface/kander/v2/internal/remote"
	"github.com/dualface/kander/v2/internal/terminal"
	"github.com/dualface/kander/v2/internal/testassert"
)

type containerBackend struct {
	terminal.Backend
}

func (containerBackend) Capabilities() terminal.Capabilities {
	return terminal.Capabilities{Container: true}
}

func TestObserveAutoCloseSession(t *testing.T) {
	savedConfig := loadAutoCloseConfig
	savedRetained := retainedForDismiss
	savedSpawn := spawnAutoCloseDismiss
	savedParse := parseDismissWindow
	defer func() {
		loadAutoCloseConfig = savedConfig
		retainedForDismiss = savedRetained
		spawnAutoCloseDismiss = savedSpawn
		parseDismissWindow = savedParse
	}()

	cfg := config.DefaultConfig()
	cfg.AutoCloseSessionOnDone = true
	loadAutoCloseConfig = func() (*config.Config, error) { return cfg, nil }

	t.Run("gates on target", func(t *testing.T) {
		testassert.Nil(t, observeAutoCloseSession(context.Background(), nil, api.Task{}, "todo"))
		testassert.Nil(t, observeAutoCloseSession(context.Background(), nil, api.Task{}, "archived"))
	})

	t.Run("gates on setting", func(t *testing.T) {
		cfg.AutoCloseSessionOnDone = false
		testassert.Nil(t, observeAutoCloseSession(context.Background(), nil, api.Task{}, "done"))
		cfg.AutoCloseSessionOnDone = true
	})

	t.Run("spawns dismiss for a dismissible done card", func(t *testing.T) {
		retainedForDismiss = func(_ *remote.Session, _ api.Task) (remote.RetainedExecution, error) {
			return remote.RetainedExecution{Window: "herdr:w1:t1:w1:p1"}, nil
		}
		parseDismissWindow = func(string) (terminal.Backend, terminal.Address, bool) {
			return containerBackend{}, terminal.Address{}, true
		}
		var spawned string
		spawnAutoCloseDismiss = func(_, _, task string) error { spawned = task; return nil }

		notice := observeAutoCloseSession(context.Background(), nil, api.Task{Claim: &api.ClaimView{ExecutionID: "exec-1"}}, "done")
		testassert.NotNil(t, notice)
		notice(io.Discard, api.Task{TaskID: "20260101-task"})
		testassert.Eq(t, spawned, "20260101-task")
	})

	t.Run("skips a card without a dismissible container", func(t *testing.T) {
		retainedForDismiss = func(_ *remote.Session, _ api.Task) (remote.RetainedExecution, error) {
			return remote.RetainedExecution{Window: "console"}, nil
		}
		parseDismissWindow = func(string) (terminal.Backend, terminal.Address, bool) {
			return containerBackend{}, terminal.Address{}, false
		}
		spawned := false
		spawnAutoCloseDismiss = func(_, _, _ string) error { spawned = true; return nil }

		notice := observeAutoCloseSession(context.Background(), nil, api.Task{Claim: &api.ClaimView{ExecutionID: "exec-1"}}, "done")
		testassert.NotNil(t, notice)
		notice(io.Discard, api.Task{TaskID: "20260101-task"})
		testassert.False(t, spawned)
	})
}
