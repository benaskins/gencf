# gencf

Reverse-engineer CloudFormation templates from existing AWS resources.

Given a starting resource ARN, `gencf` discovers the resource and (eventually) its transitive dependencies, then emits a deployable CloudFormation YAML file.

> **Status:** very early prototype. Today it handles a single `AWS::RDS::DBInstance` from an RDS ARN with no dependency walking. The proving case being built towards is an RDS for SQL Server instance with Active Directory integration, captured along with its subnet group, security groups, parameter/option groups, IAM role, and KMS key. See the [Roadmap](#roadmap).

## Prerequisites

- [Go](https://go.dev/dl/) 1.24 or newer
- AWS credentials configured locally — any of:
  - environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, optionally `AWS_SESSION_TOKEN`)
  - a profile in `~/.aws/credentials` or `~/.aws/config` (pass with `--profile`)
  - AWS SSO (`aws sso login --profile <name>`, then `--profile <name>`)
- IAM permissions on the resource you're describing. For the RDS slice, just `rds:DescribeDBInstances` (see [AWS Permissions](#aws-permissions))

## Install

### From source

```
git clone https://github.com/benaskins/gencf.git
cd gencf
go build -o ~/.local/bin/gencf ./cmd/gencf
```

Make sure `~/.local/bin` is on your `PATH`. Confirm with:

```
gencf --help
```

If you have [just](https://github.com/casey/just) installed, `just install` does the same thing.

## Quickstart

1. Confirm your AWS credentials work and find an RDS instance to point at:

   ```
   aws sts get-caller-identity --profile <your-profile>
   aws rds describe-db-instances --profile <your-profile> --region ap-southeast-2 \
     --query 'DBInstances[].DBInstanceArn' --output text
   ```

2. Run `gencf` against the ARN:

   ```
   gencf arn:aws:rds:ap-southeast-2:123456789012:db:my-sql-instance \
     --profile <your-profile> \
     --output rds-stack.yaml
   ```

3. Inspect `rds-stack.yaml`. Today this is a single `AWS::RDS::DBInstance` resource — none of its referenced subnet groups, security groups, etc. are pulled in yet.

To preview what would be emitted without writing a file:

```
gencf <arn> --profile <your-profile> --dry-run
```

## Usage

```
gencf <resource-arn> [flags]
```

| Flag | Description |
| --- | --- |
| `-o, --output` | Path to write the template. Default: stdout |
| `--profile` | AWS profile name. Default: standard credential chain |
| `--region` | Override the region from the ARN |
| `--format` | `yaml` (default) or `json` |
| `--dry-run` | List discovered resources without emitting a template |

## AWS Permissions

`gencf` only reads. The minimum policy for the RDS slice is:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow", "Action": "rds:DescribeDBInstances", "Resource": "*" }
  ]
}
```

As dependency walking is added you'll need to grant additional read actions: `ec2:Describe*` (subnets, VPCs, security groups), `iam:GetRole`, `iam:GetRolePolicy`, `kms:DescribeKey`, etc. The README will track these as they're added.

## Roadmap

1. [x] RDS DB instance — single resource
2. [ ] DB subnet group + subnets + VPC
3. [ ] Security groups
4. [ ] Parameter group, option group
5. [ ] IAM role for AD/S3 integration
6. [ ] KMS key
7. [ ] Parameterise account/region/password values (NoEcho for secrets)
8. [ ] Additional starting ARNs (EC2, Lambda, ECS)
9. [ ] `--format terraform` (stretch)

## Known limitations

- No dependency walking yet — the emitted template is not self-contained
- No parameterisation — account IDs, passwords, and environment-specific values are inlined
- No support for custom resources, deletion policies, or update/lifecycle behaviour
- Only the `rds:db` resource type is recognised today

## Feedback

This is a weekend prototype. Issues and suggestions welcome on [GitHub](https://github.com/benaskins/gencf/issues).
