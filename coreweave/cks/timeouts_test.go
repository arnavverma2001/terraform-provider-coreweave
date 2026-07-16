package cks

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestClusterOperationTimeoutsDefaults(t *testing.T) {
	t.Parallel()

	create, update, del, diags := clusterOperationTimeouts(context.Background(), timeouts.Value{})
	require.False(t, diags.HasError())
	require.Equal(t, defaultClusterCreateTimeout, create)
	require.Equal(t, defaultClusterUpdateTimeout, update)
	require.Equal(t, defaultClusterDeleteTimeout, del)
}

func TestClusterOperationTimeoutsUserSpecified(t *testing.T) {
	t.Parallel()

	value := timeouts.Value{
		Object: types.ObjectValueMust(
			map[string]attr.Type{
				"create": types.StringType,
				"update": types.StringType,
				"delete": types.StringType,
			},
			map[string]attr.Value{
				"create": types.StringValue("90m"),
				"update": types.StringValue("30m"),
				"delete": types.StringValue("15m"),
			},
		),
	}

	create, update, del, diags := clusterOperationTimeouts(context.Background(), value)
	require.False(t, diags.HasError())
	require.Equal(t, 90*time.Minute, create)
	require.Equal(t, 30*time.Minute, update)
	require.Equal(t, 15*time.Minute, del)
}
