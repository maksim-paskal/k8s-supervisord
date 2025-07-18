/*
Copyright paskal.maksim@gmail.com
Licensed under the Apache License, Version 2.0 (the "License")
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package manager

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	"github.com/pkg/errors"
)

func NewThread() *Thread {
	thread := &Thread{
		RetryIntervalMax:  10 * time.Second,
		RetryIntervalStep: 1 * time.Second,
		Interval:          1 * time.Second,
		GracefullShutdown: 5 * time.Second,
	}

	return thread
}

type Thread struct {
	Name string `yaml:"name"`

	// If command fails, internal between executions
	// will be increased by ExecutionIntervalStep
	// until it reaches MaxExecutionInterval
	RetryIntervalMax         time.Duration `yaml:"retry-interval-max"`
	RetryIntervalStep        time.Duration `yaml:"retry-interval-step"`
	currentExecutionInterval time.Duration

	// Interval between executions
	Interval time.Duration `yaml:"interval"`

	// Max execution time for the command
	Timeout time.Duration `yaml:"timeout,omitempty"`

	// Wait for graceful shutdown the process
	GracefullShutdown time.Duration `yaml:"gracefull-shutdown"`

	// log command output to logger
	OutputToLogger bool `yaml:"output-to-logger"`

	// Command to execute
	Command []string `yaml:"command"`

	// isRunning indicates if the thread is currently running
	isRunning atomic.Bool
}

func (t *Thread) MergeDefaults(defaultThread *Thread) {
	if t.RetryIntervalMax == 0 {
		t.RetryIntervalMax = defaultThread.RetryIntervalMax
	}

	if t.RetryIntervalStep == 0 {
		t.RetryIntervalStep = defaultThread.RetryIntervalStep
	}

	if t.Interval == 0 {
		t.Interval = defaultThread.Interval
	}

	if t.GracefullShutdown == 0 {
		t.GracefullShutdown = defaultThread.GracefullShutdown
	}
}

func (t *Thread) Validate() error {
	if t.Name == "" {
		return errors.New("thread name must be set")
	}

	if len(t.Command) == 0 {
		return errors.New("command must be set")
	}

	return nil
}

func (t *Thread) logger() *slog.Logger {
	return slog.Default().With("name", t.Name)
}

type commandLogger struct {
	Name string
	Cmd  *exec.Cmd
}

func (c *commandLogger) Write(p []byte) (n int, err error) {
	if len(p) == 0 {
		return 0, nil
	}

	pid := -1
	if c.Cmd != nil && c.Cmd.Process != nil {
		pid = c.Cmd.Process.Pid
	}

	// Log the command output
	slog.With("name", c.Name).Info("Command output", "pid", pid, "output", string(p))
	return len(p), nil
}

func (t *Thread) sleep(ctx context.Context, duration time.Duration, reason string) {
	if duration <= 0 {
		t.logger().Debug("Skipping sleep", "reason", reason)
		return
	}

	t.logger().Debug("Sleeping", "duration", duration.String(), "reason", reason)

	select {
	case <-time.After(duration):
	case <-ctx.Done():
	}
}

func (t *Thread) execContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if t.Timeout == 0 {
		return ctx, func() {}
	}

	// For short-lived threads, we create a new context with timeout
	return context.WithTimeout(ctx, t.Timeout)
}

func (t *Thread) Ready() bool {
	return t.isRunning.Load()
}

func (t *Thread) exec(ctx context.Context) error {
	ctx, cancel := t.execContext(ctx)
	defer cancel()

	args := []string{}
	if len(t.Command) > 1 {
		args = t.Command[1:]
	}

	t.logger().Debug("Executing", "command", t.Command)

	cmd := exec.CommandContext(ctx, t.Command[0], args...)
	if t.OutputToLogger {
		cmd.Stdout = &commandLogger{Name: t.Name, Cmd: cmd}
		cmd.Stderr = &commandLogger{Name: t.Name, Cmd: cmd}
	} else {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}
	// try to gracefully shutdown the process
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}

		t.logger().Info("Try to interrupt command", "pid", cmd.Process.Pid)
		// Attempt to interrupt the process gracefully
		if err := cmd.Process.Signal(os.Interrupt); err == os.ErrProcessDone {
			return nil
		}

		// wait a bit for graceful shutdown
		t.sleep(ctx, t.GracefullShutdown, "graceful shutdown")

		return cmd.Process.Kill()
	}

	if err := cmd.Run(); err != nil {
		return errors.Wrap(err, "command execution failed")
	}

	return nil
}

func (t *Thread) resetNextInterval() {
	t.currentExecutionInterval = 0
}

// Wait for the next execution interval, increasing it by ExecutionIntervalStep
func (t *Thread) waitNextInterval(ctx context.Context) {
	if t.currentExecutionInterval >= t.RetryIntervalMax {
		t.currentExecutionInterval = t.RetryIntervalMax
	}

	t.sleep(ctx, t.currentExecutionInterval, "wait for next execution interval")

	t.currentExecutionInterval += t.RetryIntervalStep
}

func (t *Thread) Run(ctx context.Context) {
	t.logger().Info("Thread started", "params", t)

	for ctx.Err() == nil {
		t.logger().Debug("new execution cycle")

		t.isRunning.Store(true)

		if err := t.exec(ctx); err != nil {
			t.isRunning.Store(false)
			t.logger().Error("Thread execution failed", "error", err.Error())
			t.waitNextInterval(ctx)
		} else {
			t.isRunning.Store(true)
			t.resetNextInterval()
		}

		t.sleep(ctx, t.Interval, "wait interval between executions")
	}
}
