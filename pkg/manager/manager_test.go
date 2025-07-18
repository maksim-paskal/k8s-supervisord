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
package manager_test

import (
	"context"
	"testing"
	"time"

	"github.com/maksim-paskal/k8s-supervisord/pkg/manager"

	"github.com/stretchr/testify/require"
)

func TestNewManager(t *testing.T) {
	t.Parallel()

	manager := manager.NewThread()
	manager.Name = "test-thread"
	manager.Command = []string{"sleep", "1s"}

	require.Nil(t, manager.Validate())
	require.Equal(t, "test-thread", manager.Name)
	require.Equal(t, 10*time.Second, manager.RetryIntervalMax)
	require.Equal(t, 1*time.Second, manager.RetryIntervalStep)
	require.Equal(t, time.Duration(0), manager.Timeout)
	require.Equal(t, 5*time.Second, manager.GracefullShutdown)
	require.Equal(t, 1*time.Second, manager.Interval)
}

func TestProcess(t *testing.T) {
	t.Parallel()

	manager := manager.NewThread()
	manager.Name = "test-thread"
	manager.Command = []string{"sleep", "1s"}

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	manager.Run(ctx)
}

func TestFail(t *testing.T) {
	t.Parallel()

	manager := manager.NewThread()
	manager.Name = "test-thread"
	manager.Command = []string{"sleep1", "1s"}

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	manager.Run(ctx)
}
