package discover

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"

	"github.com/benaskins/gencf/internal/arn"
	"github.com/benaskins/gencf/internal/cfn"
)

func discoverRDS(ctx context.Context, cfg aws.Config, p arn.Parsed) (*Result, error) {
	switch p.ResourceType {
	case "db":
		return discoverRDSInstance(ctx, cfg, p)
	default:
		return nil, fmt.Errorf("unsupported rds resource type %q (only db is implemented)", p.ResourceType)
	}
}

func discoverRDSInstance(ctx context.Context, cfg aws.Config, p arn.Parsed) (*Result, error) {
	client := rds.NewFromConfig(cfg)
	out, err := client.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{
		DBInstanceIdentifier: aws.String(p.ResourceID),
	})
	if err != nil {
		return nil, fmt.Errorf("describe db instance %q: %w", p.ResourceID, err)
	}
	if len(out.DBInstances) == 0 {
		return nil, fmt.Errorf("no db instance found for identifier %q", p.ResourceID)
	}
	inst := out.DBInstances[0]

	res := cfn.Resource{
		Type:       "AWS::RDS::DBInstance",
		Properties: rdsInstanceProperties(inst),
	}

	r := &Result{}
	r.Add(logicalIDFromIdentifier(p.ResourceID), res)
	return r, nil
}

// rdsInstanceProperties maps the described instance to a minimal set of
// CloudFormation properties. This is intentionally conservative — only the
// fields needed to redeploy a SQL Server-style instance are included for now.
// Dependency walking (SubnetGroup, SecurityGroups, ParameterGroup, etc.) will
// follow in subsequent slices.
func rdsInstanceProperties(i rdstypes.DBInstance) map[string]interface{} {
	props := map[string]interface{}{
		"DBInstanceIdentifier": aws.ToString(i.DBInstanceIdentifier),
		"DBInstanceClass":      aws.ToString(i.DBInstanceClass),
		"Engine":               aws.ToString(i.Engine),
	}
	if v := aws.ToString(i.EngineVersion); v != "" {
		props["EngineVersion"] = v
	}
	if v := aws.ToInt32(i.AllocatedStorage); v != 0 {
		props["AllocatedStorage"] = fmt.Sprintf("%d", v)
	}
	if v := aws.ToString(i.StorageType); v != "" {
		props["StorageType"] = v
	}
	if v := aws.ToString(i.MasterUsername); v != "" {
		props["MasterUsername"] = v
	}
	if v := aws.ToString(i.LicenseModel); v != "" {
		props["LicenseModel"] = v
	}
	if i.MultiAZ != nil {
		props["MultiAZ"] = aws.ToBool(i.MultiAZ)
	}
	if i.PubliclyAccessible != nil {
		props["PubliclyAccessible"] = aws.ToBool(i.PubliclyAccessible)
	}
	if v := aws.ToInt32(i.BackupRetentionPeriod); v != 0 {
		props["BackupRetentionPeriod"] = int(v)
	}
	if v := aws.ToString(i.PreferredBackupWindow); v != "" {
		props["PreferredBackupWindow"] = v
	}
	if v := aws.ToString(i.PreferredMaintenanceWindow); v != "" {
		props["PreferredMaintenanceWindow"] = v
	}
	if i.StorageEncrypted != nil {
		props["StorageEncrypted"] = aws.ToBool(i.StorageEncrypted)
	}
	if v := aws.ToString(i.KmsKeyId); v != "" {
		props["KmsKeyId"] = v
	}
	if v := aws.ToString(i.CharacterSetName); v != "" {
		props["CharacterSetName"] = v
	}
	if v := aws.ToString(i.Timezone); v != "" {
		props["Timezone"] = v
	}
	if v := aws.ToInt32(i.Iops); v != 0 {
		props["Iops"] = int(v)
	}
	return props
}

// logicalIDFromIdentifier converts an AWS identifier (often kebab-case) into
// a CFN logical ID (alphanumeric, no hyphens). Falls back to "Resource" if
// stripping non-alphanumerics leaves nothing.
func logicalIDFromIdentifier(id string) string {
	var b strings.Builder
	upperNext := true
	for _, r := range id {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			if upperNext && r >= 'a' && r <= 'z' {
				r = r - 'a' + 'A'
			}
			b.WriteRune(r)
			upperNext = false
		default:
			upperNext = true
		}
	}
	if b.Len() == 0 {
		return "Resource"
	}
	return b.String()
}
