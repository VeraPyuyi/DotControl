//go:build darwin

package activity

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"

	"github.com/dotcontrol/dotcontrol/internal/model"
)

// Start launches the installed, stable-identity activity helper. It never
// requests or works around TCC grants. Setup owns the app bundle location.
func Start(ctx context.Context, helper string) (*Monitor, error) {
	m := &Monitor{helperFailed: true}
	if helper == "" {
		return m, errors.New("activity helper is not installed")
	}
	ctx, cancel := context.WithCancel(ctx)
	m.close = cancel
	// TCC attributes Input Monitoring to the responsible process. A plain
	// child of the background agent would be judged by the agent binary, so
	// the helper is spawned as its own responsible process when supported.
	proc, stdout, err := spawnHelper(helper)
	if err != nil {
		cancel()
		return m, err
	}
	exited := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = proc.Kill()
		case <-exited:
		}
	}()
	m.helperFailed = false
	done := make(chan struct{})
	m.close = func() { cancel(); <-done }
	go func() {
		defer close(done)
		defer func() { _ = stdout.Close(); _, _ = proc.Wait(); close(exited) }()
		defer m.markHelperFailed()
		s := bufio.NewScanner(stdout)
		s.Buffer(make([]byte, 4096), 8192)
		for s.Scan() {
			var state struct {
				model.Activity
				Reason     string `json:"availability_reason"`
				Permission *bool  `json:"input_monitoring_granted"`
			}
			if json.Unmarshal(s.Bytes(), &state) == nil {
				m.updateSample(state.Activity, state.Reason, state.Permission)
			}
		}
	}()
	return m, nil
}
