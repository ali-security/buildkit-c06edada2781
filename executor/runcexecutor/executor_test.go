//go:build linux

package runcexecutor

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/moby/buildkit/executor"
	"github.com/stretchr/testify/require"
)

func TestRunInvalidContainerID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   string
	}{
		{name: "dot_dot", id: ".."},
		{name: "traversal", id: "../escape"},
		{name: "nested_traversal", id: "foo/../../escape"},
		{name: "absolute", id: "/tmp/escape"},
		{name: "dash", id: "abc-123"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			base := t.TempDir()
			root := filepath.Join(base, "executor")
			require.NoError(t, os.MkdirAll(root, 0o711))

			w := &runcExecutor{
				root:    root,
				running: make(map[string]chan error),
			}

			_, err := w.Run(context.TODO(), tc.id, executor.Mount{}, nil, executor.ProcessInfo{}, nil)
			require.ErrorContains(t, err, "invalid container id")
			require.Empty(t, w.running)

			_, err = os.Stat(filepath.Join(base, "escape"))
			require.ErrorIs(t, err, os.ErrNotExist)
		})
	}
}
