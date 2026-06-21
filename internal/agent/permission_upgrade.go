package agent

import (
	"context"

	"tilcode/internal/permission"
)

type ApprovalUpgrader func(ctx context.Context, req *ApprovalRequest) (permission.Outcome, bool)
