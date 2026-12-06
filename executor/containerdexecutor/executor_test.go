package containerdexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	ctd "github.com/containerd/containerd/v2/client"
	"github.com/moby/buildkit/executor"
	gatewayapi "github.com/moby/buildkit/frontend/gateway/pb"
	"github.com/stretchr/testify/require"
)

func TestContainerdUnknownExitStatus(t *testing.T) {
	// There are assumptions in the containerd executor that the UnknownExitStatus
	// used in errdefs.ExitError matches the variable in the containerd package.
	if ctd.UnknownExitStatus != gatewayapi.UnknownExitStatus {
		t.Fatalf("containerd.UnknownExitStatus != errdefs.UnknownExitStatus")
	}
}

func TestContainerdRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
	}{
		{name: "dot_dot", id: ".."},
		{name: "traversal", id: "../escape"},
		{name: "nested_traversal", id: "foo/../../escape"},
		{name: "windows_traversal", id: `..\escape`},
		{name: "dash", id: "abc-123"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			root := filepath.Join(base, "executor")
			require.NoError(t, os.MkdirAll(root, 0o711))

			w := &containerdExecutor{
				root:    root,
				running: make(map[string]*containerState),
			}

			_, err := w.Run(context.TODO(), tc.id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
			require.ErrorContains(t, err, "invalid container id")
			require.Empty(t, w.running)

			_, err = os.Stat(filepath.Join(base, "escape"))
			require.ErrorIs(t, err, os.ErrNotExist)
		})
	}
}
