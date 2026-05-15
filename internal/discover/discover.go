// Package discover walks AWS resources starting from an ARN and produces
// CloudFormation resource models.
package discover

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/benaskins/gencf/internal/arn"
	"github.com/benaskins/gencf/internal/cfn"
)

// Result is the output of a discovery walk.
type Result struct {
	// Resources keyed by logical ID, in insertion order kept via the slice.
	LogicalIDs []string
	Resources  map[string]cfn.Resource
}

// Add adds a resource preserving insertion order.
func (r *Result) Add(logicalID string, res cfn.Resource) {
	if r.Resources == nil {
		r.Resources = map[string]cfn.Resource{}
	}
	if _, exists := r.Resources[logicalID]; !exists {
		r.LogicalIDs = append(r.LogicalIDs, logicalID)
	}
	r.Resources[logicalID] = res
}

// Discover dispatches to a service-specific walker based on the parsed ARN.
func Discover(ctx context.Context, cfg aws.Config, p arn.Parsed) (*Result, error) {
	switch p.Service {
	case "rds":
		return discoverRDS(ctx, cfg, p)
	default:
		return nil, fmt.Errorf("unsupported service %q (only rds is implemented)", p.Service)
	}
}
