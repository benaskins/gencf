// Package arn parses AWS resource ARNs and classifies them for dispatch
// to service-specific discoverers.
package arn

import (
	"fmt"
	"strings"

	awsarn "github.com/aws/aws-sdk-go-v2/aws/arn"
)

// Parsed is a parsed AWS resource ARN normalised for dispatch.
type Parsed struct {
	Raw          string
	Partition    string
	Service      string
	Region       string
	AccountID    string
	ResourceType string // e.g. "db" for arn:aws:rds:...:db:my-instance
	ResourceID   string // e.g. "my-instance"
}

// Parse parses an ARN string. RDS, IAM, S3, and EC2-style ARNs are normalised
// so ResourceType and ResourceID are populated consistently. Resources that
// use a flat resource (e.g. S3 buckets, "arn:aws:s3:::bucket") get an empty
// ResourceType and the whole tail as ResourceID.
func Parse(s string) (Parsed, error) {
	a, err := awsarn.Parse(s)
	if err != nil {
		return Parsed{}, fmt.Errorf("parse arn %q: %w", s, err)
	}
	p := Parsed{
		Raw:       s,
		Partition: a.Partition,
		Service:   a.Service,
		Region:    a.Region,
		AccountID: a.AccountID,
	}
	switch {
	case strings.Contains(a.Resource, "/"):
		// e.g. iam: "role/MyRole", ec2: "vpc/vpc-abc"
		parts := strings.SplitN(a.Resource, "/", 2)
		p.ResourceType = parts[0]
		p.ResourceID = parts[1]
	case strings.Contains(a.Resource, ":"):
		// e.g. rds: "db:my-instance", "subgrp:my-group"
		parts := strings.SplitN(a.Resource, ":", 2)
		p.ResourceType = parts[0]
		p.ResourceID = parts[1]
	default:
		p.ResourceID = a.Resource
	}
	return p, nil
}
