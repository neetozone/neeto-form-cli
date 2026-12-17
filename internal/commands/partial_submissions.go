package commands

import (
	"net/http"

	"github.com/spf13/cobra"
)

var partialSubmissionsCmd = &cobra.Command{
	Use:   "partial-submissions",
	Short: "Manage whether a form collects partial submissions",
}

func newPartialSubmissionsToggleCmd(verb, short string, enabled bool) *cobra.Command {
	return saveCmd(verb+" <form-id>", short, 1, http.MethodPatch, formResource("partial_submissions"), printResource,
		func(*cobra.Command) (map[string]any, error) {
			return map[string]any{"partial_submissions": map[string]any{"enabled": enabled}}, nil
		})
}

func init() {
	partialSubmissionsCmd.AddCommand(
		showCmd("show <form-id>", "Show whether a form collects partial submissions", 1, formResource("partial_submissions")),
		newPartialSubmissionsToggleCmd("enable", "Start collecting partial submissions", true),
		newPartialSubmissionsToggleCmd("disable", "Stop collecting partial submissions", false),
	)
	formsCmd.AddCommand(partialSubmissionsCmd)
}
