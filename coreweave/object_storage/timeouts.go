package objectstorage

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

const (
	defaultObjectStorageTimeout = 5 * time.Minute
)

// objectStorageOperationTimeouts resolves configured timeouts, falling back to
// the historical hardcoded 5m defaults when the timeouts block is omitted.
// omitDelete should be true for resources that do not poll during Delete.
func objectStorageOperationTimeouts(ctx context.Context, t timeouts.Value, omitDelete bool) (create, update, del time.Duration, diags diag.Diagnostics) {
	create, d := t.Create(ctx, defaultObjectStorageTimeout)
	diags.Append(d...)
	update, d = t.Update(ctx, defaultObjectStorageTimeout)
	diags.Append(d...)
	if !omitDelete {
		del, d = t.Delete(ctx, defaultObjectStorageTimeout)
		diags.Append(d...)
	}
	return create, update, del, diags
}
