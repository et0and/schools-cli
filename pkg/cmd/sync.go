// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/stainless-sdks/schools-cli/internal/apiquery"
	"github.com/stainless-sdks/schools-go"
	"github.com/stainless-sdks/schools-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var syncGetStatus = cli.Command{
	Name:            "get-status",
	Usage:           "Get sync status",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleSyncGetStatus,
	HideHelpCommand: true,
}

var syncTrigger = cli.Command{
	Name:            "trigger",
	Usage:           "Trigger manual data sync",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleSyncTrigger,
	HideHelpCommand: true,
}

func handleSyncGetStatus(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Sync.GetStatus(ctx, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(os.Stdout, "sync get-status", obj, format, transform)
}

func handleSyncTrigger(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Sync.Trigger(ctx, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(os.Stdout, "sync trigger", obj, format, transform)
}
