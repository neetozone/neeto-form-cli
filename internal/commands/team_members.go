package commands

import (
	"fmt"
	"slices"
	"strings"

	"github.com/neetozone/neeto-cli-commons/v2/output"
	"github.com/spf13/cobra"
)

var validTeamMemberSorts = []string{"created_at", "updated_at", "email", "first_name", "last_name"}

var teamMembersCmd = &cobra.Command{
	Use:   "team-members",
	Short: "Manage team members",
}

var teamMembersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List team members",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		params := paginationParams(cmd)
		if email, _ := cmd.Flags().GetString("email"); email != "" {
			params.Set("email", email)
		}
		sort, _ := cmd.Flags().GetString("sort")
		if sort != "" && !slices.Contains(validTeamMemberSorts, sort) {
			return fmt.Errorf("Invalid --sort %q. Valid values: %s.", sort, strings.Join(validTeamMemberSorts, ", "))
		}
		if err := setOrderParam(cmd, params); err != nil {
			return err
		}
		if sort == "" && params.Has("order") {
			sort = "created_at"
		}
		if sort != "" {
			params.Set("sort", sort)
		}

		data, err := c.Get("/team-members", params)
		if err != nil {
			return err
		}

		printList(data, "team_members", []output.Breadcrumb{
			{Label: "Show", Command: "neetoform team-members show <id>"},
		})
		return nil
	},
}

var teamMembersShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Show a team member",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		data, err := c.Get(fmt.Sprintf("/team-members/%s", args[0]), nil)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

var teamMembersCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Invite team members",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		emailsStr, _ := cmd.Flags().GetString("emails")
		role, _ := cmd.Flags().GetString("role")
		sendEmail, _ := cmd.Flags().GetBool("send-invitation-email")

		emails := splitCSV(emailsStr)

		body := map[string]interface{}{
			"emails":                emails,
			"send_invitation_email": sendEmail,
		}
		if role != "" {
			body["organization_role"] = role
		}

		if invitedBy, _ := cmd.Flags().GetString("invited-by"); invitedBy != "" {
			body["invited_by"] = invitedBy
		}

		data, err := c.Post("/team-members", body)
		if err != nil {
			return err
		}

		printActionResult(data, nil)
		return nil
	},
}

var teamMembersUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a team member",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		body := map[string]interface{}{}
		if v, _ := cmd.Flags().GetString("email"); v != "" {
			body["email"] = v
		}
		if v, _ := cmd.Flags().GetString("first-name"); v != "" {
			body["first_name"] = v
		}
		if v, _ := cmd.Flags().GetString("last-name"); v != "" {
			body["last_name"] = v
		}
		if v, _ := cmd.Flags().GetString("time-zone"); v != "" {
			body["time_zone"] = v
		}
		if v, _ := cmd.Flags().GetString("role"); v != "" {
			body["organization_role"] = v
		}

		data, err := c.Patch(fmt.Sprintf("/team-members/%s", args[0]), body)
		if err != nil {
			return err
		}

		printResource(data, nil)
		return nil
	},
}

var teamMembersDeleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Remove a team member",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		if err := c.Delete(fmt.Sprintf("/team-members/%s", args[0])); err != nil {
			return err
		}

		printMessage("Team member removed.")
		return nil
	},
}

func init() {
	addPaginationFlags(teamMembersListCmd)
	teamMembersListCmd.Flags().String("email", "", "Filter by email address")
	teamMembersListCmd.Flags().String("sort", "", "Sort field: created_at, updated_at, email, first_name or last_name")
	teamMembersListCmd.Flags().String("order", "", "Sort direction: asc (default) or desc")

	teamMembersCreateCmd.Flags().String("emails", "", "Comma-separated email addresses to invite")
	teamMembersCreateCmd.Flags().String("role", "", "Organization role name for the invited members; e.g. Admin, Standard, Editor, Reviewer (case-sensitive, must match a role in your workspace). Without it, active members keep their role and everyone else gets Standard")
	teamMembersCreateCmd.Flags().Bool("send-invitation-email", true, "Send invitation email")
	teamMembersCreateCmd.Flags().String("invited-by", "", "Email of an admin to send the invitation as")
	_ = teamMembersCreateCmd.MarkFlagRequired("emails")

	teamMembersUpdateCmd.Flags().String("email", "", "New email address")
	teamMembersUpdateCmd.Flags().String("first-name", "", "First name")
	teamMembersUpdateCmd.Flags().String("last-name", "", "Last name")
	teamMembersUpdateCmd.Flags().String("time-zone", "", "Time zone")
	teamMembersUpdateCmd.Flags().String("role", "", "Organization role name; e.g. Admin, Standard, Editor, Reviewer (case-sensitive, must match a role in your workspace)")

	teamMembersCmd.AddCommand(teamMembersListCmd)
	teamMembersCmd.AddCommand(teamMembersShowCmd)
	teamMembersCmd.AddCommand(teamMembersCreateCmd)
	teamMembersCmd.AddCommand(teamMembersUpdateCmd)
	teamMembersCmd.AddCommand(teamMembersDeleteCmd)
	register(func(root *cobra.Command) { root.AddCommand(teamMembersCmd) })
}
