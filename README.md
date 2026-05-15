# gencf

Reverse-engineer CloudFormation templates from existing AWS resources.

Given a starting resource ARN, `gencf` discovers the resource and (eventually) its transitive dependencies, then emits a deployable CloudFormation YAML file.

## Status

Early prototype. First slice handles a single `AWS::RDS::DBInstance` from an RDS ARN — no dependency walking yet.

## Usage

```
gencf <resource-arn> [--output stack.yaml] [--profile dev] [--region ap-southeast-2]
```

Example:

```
gencf arn:aws:rds:ap-southeast-2:123456789012:db:my-sql-instance --output rds-stack.yaml
```

Flags:

- `--output, -o` path to write YAML (default: stdout)
- `--profile` AWS profile (default: standard credential chain)
- `--region` override region from ARN
- `--format` `yaml` (default) or `json`
- `--dry-run` list discovered resources without emitting a template

## Install

```
just install
```

Builds and installs `gencf` to `~/.local/bin`.

## AWS Permissions

Read-only access to the services being reverse-engineered. For the RDS slice:

- `rds:DescribeDBInstances`

(More permissions will be required as dependency walking is added — EC2 for subnets/security groups, IAM for roles, KMS for keys, etc.)

## Roadmap

1. [x] RDS DB instance — single resource
2. [ ] DB subnet group + subnets + VPC
3. [ ] Security groups
4. [ ] Parameter group, option group
5. [ ] IAM role for AD/S3 integration
6. [ ] KMS key
7. [ ] Parameterise account/region/password values
8. [ ] Additional starting ARNs (EC2, Lambda, ECS)
