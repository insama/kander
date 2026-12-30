package takeover

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/dualface/kander/v2/internal/cli"
	"github.com/dualface/kander/v2/internal/command"
	"github.com/dualface/kander/v2/internal/config"
	"github.com/dualface/kander/v2/internal/notify"
	"github.com/dualface/kander/v2/internal/remote"
)

func init() {
	cli.Register(NewCommand)
}

func fail(err error) int { return command.Fail(err) }

// NewCommand builds kander dismiss, which exits an agent and closes its container against the
// server.
func NewCommand() *cobra.Command {
	var timeout float64
	var wait bool
	c := command.RequireProject(&cobra.Command{
		Use:  "dismiss <task-id>",
		Args: command.Args(1, 1),
		RunE: func(_ *cobra.Command, args []string) error { return command.Exit(run(args[0], timeout, wait)) },
	})
	command.Seconds(c.Flags(), &timeout, "timeout", 120, "", "takeover.dismiss_timeout_must_be_a_finite_number_greater_than")
	c.Flags().BoolVar(&wait, "wait", false, "")
	_ = c.Flags().MarkHidden("wait")
	return c
}

func run(task string, timeout float64, wait bool) int {
	cfg, err := config.Load(false)
	if err != nil {
		return fail(err)
	}
	if err := remote.RequireBinding(cfg); err != nil {
		return fail(err)
	}
	if err := commandRemoteDismiss(cfg, task, timeout); err != nil {
		if !wait {
			return fail(err)
		}
		var notifyErr *notify.Error
		if !errors.As(err, &notifyErr) {
			return fail(err)
		}
		for i := 0; i < 20; i++ {
			time.Sleep(3 * time.Second)
			if retryErr := commandRemoteDismiss(cfg, task, timeout); retryErr == nil {
				return 0
			}
		}
		return fail(err)
	}
	return 0
}

// reportDismiss ends a dismiss that found nothing left to do or did it: the text line, or with
// --json the result object. outcome is "dismissed" or "target_gone".
func reportDismiss(text, task, outcome string) {
	if command.JSON() {
		_ = command.Result(struct {
			TaskID  string `json:"task_id"`
			Outcome string `json:"outcome"`
		}{task, outcome})
		return
	}
	fmt.Println(text)
}
