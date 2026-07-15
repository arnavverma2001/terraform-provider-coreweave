package inference

import (
	"context"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

const (
	defaultInferenceCreateTimeout = 45 * time.Minute
	defaultInferenceUpdateTimeout = 20 * time.Minute
	defaultInferenceDeleteTimeout = 20 * time.Minute
)

// inferenceOperationTimeouts resolves configured timeouts, falling back to the
// historical hardcoded defaults when the timeouts block is omitted.
func inferenceOperationTimeouts(ctx context.Context, t timeouts.Value) (create, update, del time.Duration, diags diag.Diagnostics) {
	create, d := t.Create(ctx, defaultInferenceCreateTimeout)
	diags.Append(d...)
	update, d = t.Update(ctx, defaultInferenceUpdateTimeout)
	diags.Append(d...)
	del, d = t.Delete(ctx, defaultInferenceDeleteTimeout)
	diags.Append(d...)
	return create, update, del, diags
}
