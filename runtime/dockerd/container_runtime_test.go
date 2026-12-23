//go:build dockerd

package dockerd_test

import (
	"testing"

	"github.com/frantjc/forge/runtime"
	"github.com/frantjc/forge/runtime/dockerd"
	"github.com/moby/moby/client"
	"github.com/stretchr/testify/require"
)

func TestContainerRuntime(t *testing.T) {
	cli, err := client.New(client.FromEnv)
	require.NoError(t, err)
	runtime.TestContainerRuntimeConformance(t, dockerd.New(cli, ""))
}
