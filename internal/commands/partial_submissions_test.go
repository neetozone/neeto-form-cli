package commands

import (
	"reflect"
	"testing"
)

func TestPartialSubmissionsShowReadsSetting(t *testing.T) {
	got, _, err := runCLI(t, `{"partial_submissions":{"enabled":true}}`, "forms", "partial-submissions", "show", "f1")
	if err != nil {
		t.Fatal(err)
	}
	if got.method != "GET" || got.path != "/api/external/v2/forms/f1/partial_submissions" {
		t.Errorf("request = %+v", got)
	}
}

func TestPartialSubmissionsEnableAndDisableSendTheSetting(t *testing.T) {
	for verb, enabled := range map[string]bool{"enable": true, "disable": false} {
		t.Run(verb, func(t *testing.T) {
			got, _, err := runCLI(t, `{"partial_submissions":{}}`, "forms", "partial-submissions", verb, "f1")
			if err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"partial_submissions": map[string]any{"enabled": enabled}}
			if got.method != "PATCH" || got.path != "/api/external/v2/forms/f1/partial_submissions" || !reflect.DeepEqual(got.body, want) {
				t.Errorf("request = %+v", got)
			}
		})
	}
}
