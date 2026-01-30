// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/stainless-sdks/schools-cli/internal/apiquery"
	"github.com/stainless-sdks/schools-cli/internal/requestflag"
	"github.com/stainless-sdks/schools-go"
	"github.com/stainless-sdks/schools-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var schoolsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Get school by School ID",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "school-id",
			Required: true,
		},
	},
	Action:          handleSchoolsRetrieve,
	HideHelpCommand: true,
}

var schoolsList = cli.Command{
	Name:    "list",
	Usage:   "Get all schools with filtering",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "authority",
			Usage:     "Filter by education authority",
			QueryPath: "authority",
		},
		&requestflag.Flag[string]{
			Name:      "city",
			Usage:     "Filter by city (partial match)",
			QueryPath: "city",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Results per page (default: 20, max: 100)",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "name",
			Usage:     "Filter by school name (partial match)",
			QueryPath: "name",
		},
		&requestflag.Flag[string]{
			Name:      "org-type",
			Usage:     "Filter by organization type",
			QueryPath: "org_type",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "Page number (default: 1)",
			QueryPath: "page",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Filter by school status",
			QueryPath: "status",
		},
		&requestflag.Flag[string]{
			Name:      "suburb",
			Usage:     "Filter by suburb (partial match)",
			QueryPath: "suburb",
		},
	},
	Action:          handleSchoolsList,
	HideHelpCommand: true,
}

var schoolsByAuthority = cli.Command{
	Name:    "by-authority",
	Usage:   "Get schools by authority",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "authority",
			Required: true,
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			QueryPath: "limit",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			QueryPath: "page",
		},
	},
	Action:          handleSchoolsByAuthority,
	HideHelpCommand: true,
}

var schoolsByCity = cli.Command{
	Name:    "by-city",
	Usage:   "Get schools by city",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "city",
			Required: true,
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			QueryPath: "limit",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			QueryPath: "page",
		},
	},
	Action:          handleSchoolsByCity,
	HideHelpCommand: true,
}

var schoolsByStatus = cli.Command{
	Name:    "by-status",
	Usage:   "Get schools by status",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "status",
			Required: true,
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			QueryPath: "limit",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			QueryPath: "page",
		},
	},
	Action:          handleSchoolsByStatus,
	HideHelpCommand: true,
}

var schoolsBySuburb = cli.Command{
	Name:    "by-suburb",
	Usage:   "Get schools by suburb",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "suburb",
			Required: true,
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			QueryPath: "limit",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			QueryPath: "page",
		},
	},
	Action:          handleSchoolsBySuburb,
	HideHelpCommand: true,
}

var schoolsSearch = cli.Command{
	Name:    "search",
	Usage:   "Full-text search schools by name",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "q",
			Usage:     "Search query",
			Required:  true,
			QueryPath: "q",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Results per page (default: 20, max: 100)",
			QueryPath: "limit",
		},
		&requestflag.Flag[int64]{
			Name:      "page",
			Usage:     "Page number (default: 1)",
			QueryPath: "page",
		},
	},
	Action:          handleSchoolsSearch,
	HideHelpCommand: true,
}

func handleSchoolsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("school-id") && len(unusedArgs) > 0 {
		cmd.Set("school-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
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
	_, err = client.Schools.Get(ctx, cmd.Value("school-id").(string), options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(os.Stdout, "schools retrieve", obj, format, transform)
}

func handleSchoolsList(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	params := schools.SchoolListParams{}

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
	_, err = client.Schools.List(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(os.Stdout, "schools list", obj, format, transform)
}

func handleSchoolsByAuthority(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("authority") && len(unusedArgs) > 0 {
		cmd.Set("authority", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	params := schools.SchoolByAuthorityParams{}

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

	return client.Schools.ByAuthority(
		ctx,
		cmd.Value("authority").(string),
		params,
		options...,
	)
}

func handleSchoolsByCity(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("city") && len(unusedArgs) > 0 {
		cmd.Set("city", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	params := schools.SchoolByCityParams{}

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

	return client.Schools.ByCity(
		ctx,
		cmd.Value("city").(string),
		params,
		options...,
	)
}

func handleSchoolsByStatus(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("status") && len(unusedArgs) > 0 {
		cmd.Set("status", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	params := schools.SchoolByStatusParams{}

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

	return client.Schools.ByStatus(
		ctx,
		cmd.Value("status").(string),
		params,
		options...,
	)
}

func handleSchoolsBySuburb(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("suburb") && len(unusedArgs) > 0 {
		cmd.Set("suburb", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	params := schools.SchoolBySuburbParams{}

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

	return client.Schools.BySuburb(
		ctx,
		cmd.Value("suburb").(string),
		params,
		options...,
	)
}

func handleSchoolsSearch(ctx context.Context, cmd *cli.Command) error {
	client := schools.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	params := schools.SchoolSearchParams{}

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
	_, err = client.Schools.Search(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(os.Stdout, "schools search", obj, format, transform)
}
