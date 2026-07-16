package inference

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestInferenceOperationTimeoutsDefaults(t *testing.T) {
	t.Parallel()

	create, update, del, diags := inferenceOperationTimeouts(context.Background(), timeouts.Value{})
	require.False(t, diags.HasError())
	require.Equal(t, defaultInferenceCreateTimeout, create)
	require.Equal(t, defaultInferenceUpdateTimeout, update)
	require.Equal(t, defaultInferenceDeleteTimeout, del)
}

func TestInferenceOperationTimeoutsUserSpecified(t *testing.T) {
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

	create, update, del, diags := inferenceOperationTimeouts(context.Background(), value)
	require.False(t, diags.HasError())
	require.Equal(t, 90*time.Minute, create)
	require.Equal(t, 30*time.Minute, update)
	require.Equal(t, 15*time.Minute, del)
}
