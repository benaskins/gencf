// Command gencf reverse-engineers a CloudFormation template from an existing
// AWS resource ARN.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/benaskins/gencf/internal/arn"
	"github.com/benaskins/gencf/internal/awsclient"
	"github.com/benaskins/gencf/internal/cfn"
	"github.com/benaskins/gencf/internal/discover"
)

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	var (
		output  string
		profile string
		region  string
		format  string
		dryRun  bool
	)
	cmd := &cobra.Command{
		Use:           "gencf <resource-arn>",
		Short:         "Reverse-engineer a CloudFormation template from an AWS resource ARN",
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(c *cobra.Command, args []string) error {
			return run(c.Context(), runOpts{
				arnStr:  args[0],
				output:  output,
				profile: profile,
				region:  region,
				format:  format,
				dryRun:  dryRun,
			})
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", "path to write template (default: stdout)")
	cmd.Flags().StringVar(&profile, "profile", "", "AWS profile from shared credentials")
	cmd.Flags().StringVar(&region, "region", "", "override region (defaults to the ARN's region)")
	cmd.Flags().StringVar(&format, "format", "yaml", "output format: yaml or json")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "list discovered resources without emitting a template")
	return cmd
}

type runOpts struct {
	arnStr  string
	output  string
	profile string
	region  string
	format  string
	dryRun  bool
}

func run(ctx context.Context, opts runOpts) error {
	if ctx == nil {
		ctx = context.Background()
	}
	parsed, err := arn.Parse(opts.arnStr)
	if err != nil {
		return err
	}

	region := opts.region
	if region == "" {
		region = parsed.Region
	}
	cfg, err := awsclient.Load(ctx, opts.profile, region)
	if err != nil {
		return err
	}

	result, err := discover.Discover(ctx, cfg, parsed)
	if err != nil {
		return err
	}

	if opts.dryRun {
		for _, id := range result.LogicalIDs {
			fmt.Println(id, "—", result.Resources[id].Type)
		}
		return nil
	}

	tpl := cfn.NewTemplate(fmt.Sprintf("Reverse-engineered from %s", opts.arnStr))
	for _, id := range result.LogicalIDs {
		tpl.AddResource(id, result.Resources[id])
	}

	var data []byte
	switch opts.format {
	case "yaml", "":
		data, err = tpl.ToYAML()
	case "json":
		data, err = tpl.ToJSON()
	default:
		return fmt.Errorf("unknown format %q (expected yaml or json)", opts.format)
	}
	if err != nil {
		return err
	}

	if opts.output == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(opts.output, data, 0o644)
}
