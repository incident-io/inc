package cmd

import (
	"github.com/google/uuid"
	"github.com/spf13/cobra"

	incident "github.com/incident-io/sdk-go"

	"github.com/incident-io/inc/internal/output"
)

var escalationsCmd = &cobra.Command{
	Use:   "escalations",
	Short: "Manage escalations and escalation paths",
}

// Live escalations

var escalationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List live escalations",
	RunE:  runEscalationsList,
}

var escalationsShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Get a single escalation",
	Args:  cobra.ExactArgs(1),
	RunE:  runEscalationsShow,
}

var escalationsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Trigger an escalation",
	RunE:  runEscalationsCreate,
}

// Escalation paths (config)

var escalationPathsCmd = &cobra.Command{
	Use:   "paths",
	Short: "Manage escalation path configurations",
}

var escalationPathsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List escalation paths",
	RunE:  runEscalationPathsList,
}

var escalationPathsShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Get a single escalation path",
	Args:  cobra.ExactArgs(1),
	RunE:  runEscalationPathsShow,
}

func init() {
	escalationsCreateCmd.Flags().String("title", "", "Escalation title (required)")
	_ = escalationsCreateCmd.MarkFlagRequired("title")
	escalationsCreateCmd.Flags().String("escalation-path-id", "", "Escalation path ID to follow")
	escalationsCreateCmd.Flags().String("description", "", "Additional details")

	escalationsCmd.AddCommand(escalationsListCmd)
	escalationsCmd.AddCommand(escalationsShowCmd)
	escalationsCmd.AddCommand(escalationsCreateCmd)

	escalationPathsCmd.AddCommand(escalationPathsListCmd)
	escalationPathsCmd.AddCommand(escalationPathsShowCmd)
	escalationsCmd.AddCommand(escalationPathsCmd)

	rootCmd.AddCommand(escalationsCmd)
}

func runEscalationsList(cmd *cobra.Command, args []string) error {
	c, err := newClient(cmd)
	if err != nil {
		return err
	}

	ctx := cmd.Context()
	pageSize, _ := cmd.Flags().GetInt("page-size")

	// Escalations max page_size is 50
	if pageSize > 50 {
		pageSize = 50
	}
	params := &incident.EscalationsV3ListParams{}
	ps := int64(pageSize)
	params.PageSize = &ps

	return paginate(cmd, "escalations", func(after *string) ([]byte, int, error) {
		params.After = after
		resp, err := c.EscalationsV3ListWithResponse(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		return resp.Body, resp.StatusCode(), nil
	}, PaginateOpts{DefaultFields: "id,title,status,urgency,created_at"})
}

func runEscalationsShow(cmd *cobra.Command, args []string) error {
	c, err := newClient(cmd)
	if err != nil {
		return err
	}

	id := args[0]
	resp, err := c.EscalationsV3ShowWithResponse(cmd.Context(), id)
	if err != nil {
		return err
	}
	if err := handleAPIResponse(resp.StatusCode(), resp.Body); err != nil {
		return err
	}

	format, jqExpr, fields := getOutputFlags(cmd)
	fields = withDefaultFields(format, fields, escalationRecordFields)
	data, err := output.UnwrapEnvelope(resp.Body, "escalation")
	if err != nil {
		return err
	}
	return printOutput(cmd, format, jqExpr, fields, data)
}

func runEscalationsCreate(cmd *cobra.Command, args []string) error {
	c, err := newClient(cmd)
	if err != nil {
		return err
	}

	title, _ := cmd.Flags().GetString("title")
	pathID, _ := cmd.Flags().GetString("escalation-path-id")
	description, _ := cmd.Flags().GetString("description")

	body := incident.EscalationsV3CreateJSONRequestBody{
		IdempotencyKey: uuid.New().String(),
		Title:          title,
	}
	if pathID != "" {
		body.EscalationPathId = &pathID
	}
	if description != "" {
		body.Description = &description
	}

	resp, err := c.EscalationsV3CreateWithResponse(cmd.Context(), body)
	if err != nil {
		return err
	}
	if err := handleAPIResponse(resp.StatusCode(), resp.Body); err != nil {
		return err
	}

	format, jqExpr, fields := getOutputFlags(cmd)
	fields = withDefaultFields(format, fields, escalationRecordFields)
	data, err := output.UnwrapEnvelope(resp.Body, "escalation")
	if err != nil {
		return err
	}
	return printOutput(cmd, format, jqExpr, fields, data)
}

func runEscalationPathsList(cmd *cobra.Command, args []string) error {
	c, err := newClient(cmd)
	if err != nil {
		return err
	}

	ctx := cmd.Context()
	pageSize, _ := cmd.Flags().GetInt("page-size")

	// Escalation paths max page_size is 25
	if pageSize > 25 {
		pageSize = 25
	}
	params := &incident.EscalationPathsV3ListParams{}
	ps := int64(pageSize)
	params.PageSize = &ps

	return paginate(cmd, "escalation_paths", func(after *string) ([]byte, int, error) {
		params.After = after
		resp, err := c.EscalationPathsV3ListWithResponse(ctx, params)
		if err != nil {
			return nil, 0, err
		}
		return resp.Body, resp.StatusCode(), nil
	}, PaginateOpts{DefaultFields: "id,name,current_responders"})
}

func runEscalationPathsShow(cmd *cobra.Command, args []string) error {
	c, err := newClient(cmd)
	if err != nil {
		return err
	}

	id := args[0]
	resp, err := c.EscalationPathsV3ShowWithResponse(cmd.Context(), id)
	if err != nil {
		return err
	}
	if err := handleAPIResponse(resp.StatusCode(), resp.Body); err != nil {
		return err
	}

	format, jqExpr, fields := getOutputFlags(cmd)
	fields = withDefaultFields(format, fields, escalationPathRecordFields)
	data, err := output.UnwrapEnvelope(resp.Body, "escalation_path")
	if err != nil {
		return err
	}
	return printOutput(cmd, format, jqExpr, fields, data)
}
