package objectstorage

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestObjectStorageOperationTimeoutsDefaults(t *testing.T) {
	t.Parallel()

	create, update, del, diags := objectStorageOperationTimeouts(context.Background(), timeouts.Value{}, false)
	require.False(t, diags.HasError())
	require.Equal(t, defaultObjectStorageTimeout, create)
	require.Equal(t, defaultObjectStorageTimeout, update)
	require.Equal(t, defaultObjectStorageTimeout, del)
}

func TestObjectStorageOperationTimeoutsOmitDelete(t *testing.T) {
	t.Parallel()

	create, update, del, diags := objectStorageOperationTimeouts(context.Background(), timeouts.Value{}, true)
	require.False(t, diags.HasError())
	require.Equal(t, defaultObjectStorageTimeout, create)
	require.Equal(t, defaultObjectStorageTimeout, update)
	require.Equal(t, time.Duration(0), del)
}

func TestObjectStorageOperationTimeoutsUserSpecified(t *testing.T) {
	t.Parallel()

	value := timeouts.Value{
		Object: types.ObjectValueMust(
			map[string]attr.Type{
				"create": types.StringType,
				"update": types.StringType,
				"delete": types.StringType,
			},
			map[string]attr.Value{
				"create": types.StringValue("10m"),
				"update": types.StringValue("2m"),
				"delete": types.StringValue("1m"),
			},
		),
	}

	create, update, del, diags := objectStorageOperationTimeouts(context.Background(), value, false)
	require.False(t, diags.HasError())
	require.Equal(t, 10*time.Minute, create)
	require.Equal(t, 2*time.Minute, update)
	require.Equal(t, time.Minute, del)
}
