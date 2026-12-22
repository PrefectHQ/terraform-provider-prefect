package api_test

import (
	"encoding/json"
	"testing"

	"github.com/prefecthq/terraform-provider-prefect/internal/api"
)

func TestDeploymentUpdateCollections(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		update api.DeploymentUpdate
		want   string
	}{
		{
			name:   "nil collections are omitted",
			update: api.DeploymentUpdate{},
			want:   `{}`,
		},
		{
			name: "empty collections are sent",
			update: api.DeploymentUpdate{
				JobVariables:           map[string]any{},
				ParameterOpenAPISchema: map[string]any{},
				Parameters:             map[string]any{},
				PullSteps:              []api.PullStep{},
				Tags:                   []string{},
			},
			want: `{"job_variables":{},"parameter_openapi_schema":{},"parameters":{},"pull_steps":[],"tags":[]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tt.update)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if string(got) != tt.want {
				t.Errorf("payload = %s, want %s", got, tt.want)
			}
		})
	}
}
