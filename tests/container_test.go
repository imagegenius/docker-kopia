package main

import (
	"cmp"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestKopiaVersion(t *testing.T) {
	image := cmp.Or(os.Getenv("TEST_IMAGE"), "kopia:local")
	c, err := testcontainers.Run(t.Context(), image,
		testcontainers.WithEntrypoint("/usr/local/bin/kopia", "--version"),
		testcontainers.WithWaitStrategy(wait.ForExit()),
	)
	testcontainers.CleanupContainer(t, c)
	require.NoError(t, err)

	state, err := c.State(t.Context())
	require.NoError(t, err)
	require.Zero(t, state.ExitCode, "kopia --version failed")
}
