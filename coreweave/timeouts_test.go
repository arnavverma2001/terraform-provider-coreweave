package coreweave

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPollTimeoutWithoutDeadline(t *testing.T) {
	t.Parallel()

	configured := 5 * time.Minute
	got := PollTimeout(context.Background(), configured)
	require.Equal(t, configured, got)
}

func TestPollTimeoutUsesRemainingDeadline(t *testing.T) {
	t.Parallel()

	configured := 5 * time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Millisecond)
	defer cancel()

	time.Sleep(40 * time.Millisecond)

	got := PollTimeout(ctx, configured)
	require.Greater(t, got, time.Duration(0))
	require.Less(t, got, configured)
	require.LessOrEqual(t, got, 90*time.Millisecond)
}

func TestPollTimeoutExpiredDeadline(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	time.Sleep(5 * time.Millisecond)

	got := PollTimeout(ctx, 5*time.Minute)
	require.Equal(t, time.Duration(0), got)
}
