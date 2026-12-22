package resources_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/prefecthq/terraform-provider-prefect/internal/api"
	"github.com/prefecthq/terraform-provider-prefect/internal/testutils"
)

type deploymentConfig struct {
	Workspace      string
	WorkspaceIDArg string

	DeploymentName         string
	DeploymentResourceName string

	ConcurrencyLimit       int64
	CollisionStrategy      string
	Description            string
	EnforceParameterSchema bool
	Entrypoint             string
	JobVariables           string
	Parameters             string
	Path                   string
	Paused                 bool
	PullSteps              []api.PullStep
	Tags                   []string
	Version                string
	WorkPoolName           string
	WorkQueueName          string
	ParameterOpenAPISchema string

	FlowName string

	StorageDocumentName string
}

func fixtureAccDeployment(cfg deploymentConfig) string {
	tmpl := `
{{.Workspace}}

resource "prefect_block" "test_gh_repository" {
	name = "{{.StorageDocumentName}}"
	type_slug = "secret"

	data = jsonencode({
		"value": "test-value"
	})

	{{.WorkspaceIDArg}}
}

resource "prefect_work_pool" "{{.WorkPoolName}}" {
  name         = "{{.WorkPoolName}}"
  type         = "kubernetes"
  paused       = false
	{{.WorkspaceIDArg}}
}

resource "prefect_flow" "{{.FlowName}}" {
	name = "{{.FlowName}}"
	tags = [{{range .Tags}}"{{.}}", {{end}}]

	{{.WorkspaceIDArg}}
}

resource "prefect_deployment" "{{.DeploymentName}}" {
	name = "{{.DeploymentName}}"
	description = "{{.Description}}"
	concurrency_limit = {{.ConcurrencyLimit}}
	concurrency_options = {
		collision_strategy = "{{.CollisionStrategy}}"
	}
	enforce_parameter_schema = {{.EnforceParameterSchema}}
	entrypoint = "{{.Entrypoint}}"
	flow_id = prefect_flow.{{.FlowName}}.id
	job_variables = jsonencode(
		{{.JobVariables}}
	)
	parameters = jsonencode({
		"some-parameter": "{{.Parameters}}"
	})
	path = "{{.Path}}"
	paused = {{.Paused}}
	tags = [{{range .Tags}}"{{.}}", {{end}}]
	version = "{{.Version}}"
	work_pool_name = "{{.WorkPoolName}}"
	work_queue_name = "{{.WorkQueueName}}"
	parameter_openapi_schema = jsonencode({{.ParameterOpenAPISchema}})
	pull_steps = [
	  {{range .PullSteps}}
	  {
			{{- with .PullStepSetWorkingDirectory }}
			type = "set_working_directory"
			directory = "{{.Directory}}"
			{{- end}}

			{{- with .PullStepGitClone }}
			type = "git_clone"
			repository = "{{.Repository}}"
			{{-   if .Branch }}
			branch = "{{.Branch}}"
			{{-   end }}
			{{-   if .AccessToken }}
			access_token = "{{.AccessToken}}"
			{{-   end }}
			{{-   if .IncludeSubmodules }}
			include_submodules = {{.IncludeSubmodules}}
			{{-   end }}
			{{-   if .Credentials }}
			credentials = "{{.Credentials}}"
			{{-   end }}
			{{-   if .Requires }}
			requires = "{{.Requires}}"
			{{-   end }}
			{{- end }}

			{{- with .PullStepRunShellScript }}
			type = "run_shell_script"
			{{-   if .Script }}
			script = "{{.Script}}"
			{{-   end }}
			{{-   if .Directory }}
			directory = "{{.Directory}}"
			{{-   end }}
			{{-   if .ExpandEnvVars }}
			expand_env_vars = {{.ExpandEnvVars}}
			{{-   end }}
			{{-   if .StreamOutput }}
			stream_output = {{.StreamOutput}}
			{{-   end }}
			{{-   if .Credentials }}
			credentials = "{{.Credentials}}"
			{{-   end }}
			{{-   if .Requires }}
			requires = "{{.Requires}}"
			{{-   end }}
			{{-   if .Env }}
			env = {
				{{- range $key, $value := .Env }}
				"{{$key}}" = "{{$value}}"
				{{- end }}
			}
			{{-   end }}
			{{- end }}

			{{- with .PullStepPipInstallRequirements }}
			type = "pip_install_requirements"
			{{-   if .Directory }}
			directory = "{{.Directory}}"
			{{-   end }}
			{{-   if .RequirementsFile }}
			requirements_file = "{{.RequirementsFile}}"
			{{-   end }}
			{{-   if .StreamOutput }}
			stream_output = {{.StreamOutput}}
			{{-   end }}
			{{-   if .Credentials }}
			credentials = "{{.Credentials}}"
			{{-   end }}
			{{-   if .Requires }}
			requires = "{{.Requires}}"
			{{-   end }}
			{{- end }}

			{{- with .PullStepPullFromAzureBlobStorage }}
			type = "pull_from_azure_blob_storage"
			{{-   if .Container }}
			container = "{{.Container}}"
			{{-   end}}
			{{-   if .Folder }}
			folder = "{{.Folder}}"
			{{-   end}}
			{{-   if .Credentials }}
			credentials = "{{.Credentials}}"
			{{-   end }}
			{{-   if .Requires }}
			requires = "{{.Requires}}"
			{{-   end }}
			{{- end }}

			{{- with .PullStepPullFromGCS }}
			type = "pull_from_gcs"
			{{-   if .Bucket }}
			bucket = "{{.Bucket}}"
			{{-   end}}
			{{-   if .Folder }}
			folder = "{{.Folder}}"
			{{-   end}}
			{{-   if .Credentials }}
			credentials = "{{.Credentials}}"
			{{-   end }}
			{{-   if .Requires }}
			requires = "{{.Requires}}"
			{{-   end }}
			{{- end }}

			{{- with .PullStepPullFromS3 }}
			type = "pull_from_s3"
			{{-   if .Bucket }}
			bucket = "{{.Bucket}}"
			{{-   end}}
			{{-   if .Folder }}
			folder = "{{.Folder}}"
			{{-   end}}
			{{-   if .Credentials }}
			credentials = "{{.Credentials}}"
			{{-   end }}
			{{-   if .Requires }}
			requires = "{{.Requires}}"
			{{-   end }}
			{{- end }}
		},
		{{end}}
	]
	storage_document_id = prefect_block.test_gh_repository.id

	{{.WorkspaceIDArg}}
	depends_on = [prefect_flow.{{.FlowName}}]
}
`

	return testutils.RenderTemplate(tmpl, cfg)
}

//nolint:paralleltest // we use the resource.ParallelTest helper instead
func TestAccResource_deployment_with_global_concurrency_limit(t *testing.T) {
	// Deployment-level global concurrency limits are a Prefect Cloud feature.
	// Customer-managed servers accept `global_concurrency_limit_id` on
	// create/update for compatibility but deliberately do not persist it (it is
	// excluded from the response), so the value comes back null and Terraform
	// reports an inconsistent result after apply. Skip this test on CM.
	testutils.SkipTestsIfCM(t)

	workspace := testutils.NewEphemeralWorkspace()
	deploymentName := testutils.NewRandomPrefixedString()
	flowName := testutils.NewRandomPrefixedString()
	gcl1Name := testutils.NewRandomPrefixedString()
	gcl2Name := testutils.NewRandomPrefixedString()

	// Configuration for creating deployment with first global concurrency limit
	cfgCreate := fmt.Sprintf(`
%[1]s

resource "prefect_flow" "%[2]s" {
	name = "%[2]s"
	%[3]s
}

resource "prefect_global_concurrency_limit" "test1" {
	name = "%[4]s"
	limit = 5
	%[3]s
}

resource "prefect_global_concurrency_limit" "test2" {
	name = "%[5]s"
	limit = 10
	%[3]s
}

resource "prefect_deployment" "%[6]s" {
	name = "%[6]s"
	flow_id = prefect_flow.%[2]s.id
	global_concurrency_limit_id = prefect_global_concurrency_limit.test1.id
	%[3]s
}
`, workspace.Resource, flowName, workspace.IDArg, gcl1Name, gcl2Name, deploymentName)

	// Configuration for updating deployment to use second global concurrency limit
	cfgUpdate := fmt.Sprintf(`
%[1]s

resource "prefect_flow" "%[2]s" {
	name = "%[2]s"
	%[3]s
}

resource "prefect_global_concurrency_limit" "test1" {
	name = "%[4]s"
	limit = 5
	%[3]s
}

resource "prefect_global_concurrency_limit" "test2" {
	name = "%[5]s"
	limit = 10
	%[3]s
}

resource "prefect_deployment" "%[6]s" {
	name = "%[6]s"
	flow_id = prefect_flow.%[2]s.id
	global_concurrency_limit_id = prefect_global_concurrency_limit.test2.id
	%[3]s
}
`, workspace.Resource, flowName, workspace.IDArg, gcl1Name, gcl2Name, deploymentName)

	cfgRemove := fmt.Sprintf(`
%[1]s

resource "prefect_flow" "%[2]s" {
	name = "%[2]s"
	%[3]s
}

resource "prefect_global_concurrency_limit" "test1" {
	name = "%[4]s"
	limit = 5
	%[3]s
}

resource "prefect_global_concurrency_limit" "test2" {
	name = "%[5]s"
	limit = 10
	%[3]s
}

resource "prefect_deployment" "%[6]s" {
	name = "%[6]s"
	flow_id = prefect_flow.%[2]s.id
	%[3]s
}
`, workspace.Resource, flowName, workspace.IDArg, gcl1Name, gcl2Name, deploymentName)

	deploymentResourceName := fmt.Sprintf("prefect_deployment.%s", deploymentName)

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutils.TestAccProtoV6ProviderFactories,
		PreCheck:                 func() { testutils.AccTestPreCheck(t) },
		Steps: []resource.TestStep{
			{
				// Check creation with global_concurrency_limit_id
				Config: cfgCreate,
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNotNull(deploymentResourceName, "global_concurrency_limit_id"),
				},
			},
			{
				// Check update to different global_concurrency_limit_id
				Config: cfgUpdate,
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNotNull(deploymentResourceName, "global_concurrency_limit_id"),
				},
			},
			{
				Config: cfgRemove,
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNull(deploymentResourceName, "global_concurrency_limit_id"),
					testutils.ExpectKnownValueNotNull("prefect_global_concurrency_limit.test2", "id"),
				},
			},
		},
	})
}

// TestAccResource_deployment_job_variables_update tests updating job_variables
// with nested env values, which was causing 409 Conflict errors.
// See: https://github.com/PrefectHQ/terraform-provider-prefect/issues/618
//
//nolint:paralleltest // we use the resource.ParallelTest helper instead
func TestAccResource_deployment_job_variables_update(t *testing.T) {
	workspace := testutils.NewEphemeralWorkspace()
	deploymentName := testutils.NewRandomPrefixedString()
	flowName := testutils.NewRandomPrefixedString()
	workPoolName := testutils.NewRandomPrefixedString()
	deploymentResourceName := fmt.Sprintf("prefect_deployment.%s", deploymentName)

	// Initial job_variables with env block (matching issue #618 scenario)
	jobVariablesCreate := `{"image": "example.registry.com/example-repo/example-image:v1", "env": {"ENV_VAR_1": "value1", "ENV_VAR_2": "value2"}}`
	expectedJobVariablesCreate := testutils.NormalizedValueForJSON(t, jobVariablesCreate)

	// Updated job_variables - changing env values (this was causing 409 errors)
	jobVariablesUpdate := `{"image": "example.registry.com/example-repo/example-image:v2", "env": {"ENV_VAR_1": "updated1", "ENV_VAR_2": "updated2", "ENV_VAR_3": "new_value"}}`
	expectedJobVariablesUpdate := testutils.NormalizedValueForJSON(t, jobVariablesUpdate)

	// Minimal config function for this focused test
	makeConfig := func(jobVars string) string {
		return fmt.Sprintf(`
%[1]s

resource "prefect_work_pool" "%[2]s" {
  name   = "%[2]s"
  type   = "kubernetes"
  paused = false
  %[3]s
}

resource "prefect_flow" "%[4]s" {
  name = "%[4]s"
  %[3]s
}

resource "prefect_deployment" "%[5]s" {
  name           = "%[5]s"
  flow_id        = prefect_flow.%[4]s.id
  work_pool_name = "%[2]s"
  job_variables  = jsonencode(%[6]s)
  %[3]s
  depends_on = [prefect_flow.%[4]s, prefect_work_pool.%[2]s]
}
`, workspace.Resource, workPoolName, workspace.IDArg, flowName, deploymentName, jobVars)
	}

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutils.TestAccProtoV6ProviderFactories,
		PreCheck:                 func() { testutils.AccTestPreCheck(t) },
		Steps: []resource.TestStep{
			{
				// Create deployment with initial job_variables
				Config: makeConfig(jobVariablesCreate),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValue(deploymentResourceName, "job_variables", expectedJobVariablesCreate),
				},
			},
			{
				// Update only job_variables - this was causing 409 Conflict errors
				Config: makeConfig(jobVariablesUpdate),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValue(deploymentResourceName, "job_variables", expectedJobVariablesUpdate),
				},
			},
		},
	})
}

//nolint:paralleltest // we use the resource.ParallelTest helper instead
func TestAccResource_deployment(t *testing.T) {
	workspace := testutils.NewEphemeralWorkspace()
	deploymentName := testutils.NewRandomPrefixedString()
	flowName := testutils.NewRandomPrefixedString()

	parameterOpenAPISchema := `{"type": "object", "properties": {"some-parameter": {"type": "string"}}}`
	expectedParameterOpenAPISchema := testutils.NormalizedValueForJSON(t, parameterOpenAPISchema)

	parameterOpenAPISchemaUpdate := `{"type": "object", "properties": {"some-parameter": {"type": "string"}, "some-other-parameter": {"type": "string"}}}`
	expectedParameterOpenAPISchemaUpdate := testutils.NormalizedValueForJSON(t, parameterOpenAPISchemaUpdate)

	cfgCreate := deploymentConfig{
		DeploymentName:         deploymentName,
		FlowName:               flowName,
		DeploymentResourceName: fmt.Sprintf("prefect_deployment.%s", deploymentName),
		Workspace:              workspace.Resource,
		WorkspaceIDArg:         workspace.IDArg,

		ConcurrencyLimit:       1,
		CollisionStrategy:      "ENQUEUE",
		Description:            "My deployment description",
		EnforceParameterSchema: true,
		Entrypoint:             "hello_world.py:hello_world",
		JobVariables:           `{"env":{"some-key":"some-value"}}`,
		Parameters:             "some-value1",
		Path:                   "some-path",
		Paused:                 false,
		PullSteps: []api.PullStep{
			{
				PullStepSetWorkingDirectory: &api.PullStepSetWorkingDirectory{
					Directory: new("/some/directory"),
				},
			},
		},
		Tags:                   []string{"test1", "test2"},
		Version:                "v1.1.1",
		WorkPoolName:           "some-pool",
		WorkQueueName:          "default",
		ParameterOpenAPISchema: parameterOpenAPISchema,
		StorageDocumentName:    testutils.NewRandomPrefixedString(),
	}

	cfgUpdate := deploymentConfig{
		// Keep some values from cfgCreate so we refer to the same resources for the update.
		DeploymentName:         cfgCreate.DeploymentName,
		FlowName:               cfgCreate.FlowName,
		DeploymentResourceName: cfgCreate.DeploymentResourceName,
		Workspace:              cfgCreate.Workspace,
		WorkspaceIDArg:         cfgCreate.WorkspaceIDArg,
		WorkPoolName:           cfgCreate.WorkPoolName,

		// Configure new values to test the update.
		ConcurrencyLimit:       2,
		CollisionStrategy:      "CANCEL_NEW",
		Description:            "My deployment description v2",
		EnforceParameterSchema: false,
		Entrypoint:             "hello_world.py:hello_world2",
		JobVariables:           `{"env":{"some-key":"some-value2"}}`,
		ParameterOpenAPISchema: parameterOpenAPISchemaUpdate,
		Parameters:             "some-value2",
		Path:                   "some-path2",
		Paused:                 true,
		Version:                "v1.1.2",
		WorkQueueName:          "default",

		// Changing the tags results in a "404 Deployment not found" error.
		// Will avoid testing this until a solution is found.
		//
		// Tags: []string{"test1", "test3"}
		Tags: cfgCreate.Tags,

		// PullSteps are updateable in-place.
		PullSteps: []api.PullStep{
			{
				PullStepSetWorkingDirectory: &api.PullStepSetWorkingDirectory{
					Directory: new("/some/other/directory"),
				},
			},
			{
				PullStepGitClone: &api.PullStepGitClone{
					Repository:        new("https://github.com/prefecthq/prefect"),
					Branch:            new("main"),
					AccessToken:       new("123abc"),
					IncludeSubmodules: new(true),
				},
			},
			{
				PullStepRunShellScript: &api.PullStepRunShellScript{
					Script:        new("echo hello"),
					Directory:     new("/some/script/directory"),
					StreamOutput:  new(true),
					ExpandEnvVars: new(true),
					Env: map[string]string{
						"NAME": "world",
					},
				},
			},
			{
				PullStepPipInstallRequirements: &api.PullStepPipInstallRequirements{
					Directory:        new("/some/script/directory"),
					RequirementsFile: new("requirements.txt"),
					StreamOutput:     new(false),
				},
			},
			{
				PullStepPullFromAzureBlobStorage: &api.PullStepPullFromAzure{
					Container: new("my-container"),
					Folder:    new("my-folder"),
					PullStepCommon: api.PullStepCommon{
						Credentials: new("azure-credentials"),
						Requires:    new("prefect-azure[blob_storage]"),
					},
				},
			},
			{
				PullStepPullFromS3: &api.PullStepPullFrom{
					Bucket: new("some-bucket"),
					Folder: new("some-folder"),
					PullStepCommon: api.PullStepCommon{
						Credentials: new("some-credentials"),
						Requires:    new("prefect-aws>=0.3.4"),
					},
				},
			},
		},

		StorageDocumentName: cfgCreate.StorageDocumentName,
	}

	var (
		deployment   api.Deployment
		deploymentID string
	)

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutils.TestAccProtoV6ProviderFactories,
		PreCheck:                 func() { testutils.AccTestPreCheck(t) },
		Steps: []resource.TestStep{
			{
				// Check creation + existence of the deployment resource
				Config: fixtureAccDeployment(cfgCreate),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDeploymentExists(cfgCreate.DeploymentResourceName, &deployment),
					testAccCheckDeploymentValues(&deployment, expectedDeploymentValues{
						name:        cfgCreate.DeploymentName,
						description: cfgCreate.Description,
						pullSteps:   cfgCreate.PullSteps,
					}),
					testAccCaptureResourceID(cfgCreate.DeploymentResourceName, &deploymentID),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNumber(cfgCreate.DeploymentResourceName, "concurrency_limit", cfgCreate.ConcurrencyLimit),
					testutils.ExpectKnownValueMap(cfgCreate.DeploymentResourceName, "concurrency_options", map[string]string{
						"collision_strategy": cfgCreate.CollisionStrategy,
					}),
					testutils.ExpectKnownValueBool(cfgCreate.DeploymentResourceName, "enforce_parameter_schema", cfgCreate.EnforceParameterSchema),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "entrypoint", cfgCreate.Entrypoint),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "job_variables", cfgCreate.JobVariables),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "parameters", `{"some-parameter":"some-value1"}`),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "parameter_openapi_schema", expectedParameterOpenAPISchema),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "path", cfgCreate.Path),
					testutils.ExpectKnownValueBool(cfgCreate.DeploymentResourceName, "paused", cfgCreate.Paused),
					testutils.ExpectKnownValueSet(cfgCreate.DeploymentResourceName, "tags", cfgCreate.Tags),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "version", cfgCreate.Version),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "work_pool_name", cfgCreate.WorkPoolName),
					testutils.ExpectKnownValue(cfgCreate.DeploymentResourceName, "work_queue_name", cfgCreate.WorkQueueName),
					testutils.ExpectKnownValueNotNull(cfgCreate.DeploymentResourceName, "storage_document_id"),
				},
			},
			{
				// Check update of existing deployment resource
				Config: fixtureAccDeployment(cfgUpdate),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDeploymentExists(cfgUpdate.DeploymentResourceName, &deployment),
					testAccCheckDeploymentValues(&deployment, expectedDeploymentValues{
						name:        cfgUpdate.DeploymentName,
						description: cfgUpdate.Description,
						pullSteps:   cfgUpdate.PullSteps,
					}),
					testAccCheckResourceIDUnchanged(cfgUpdate.DeploymentResourceName, &deploymentID),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNumber(cfgUpdate.DeploymentResourceName, "concurrency_limit", cfgUpdate.ConcurrencyLimit),
					testutils.ExpectKnownValueMap(cfgUpdate.DeploymentResourceName, "concurrency_options", map[string]string{
						"collision_strategy": cfgUpdate.CollisionStrategy,
					}),
					testutils.ExpectKnownValueBool(cfgUpdate.DeploymentResourceName, "enforce_parameter_schema", cfgUpdate.EnforceParameterSchema),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "entrypoint", cfgUpdate.Entrypoint),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "job_variables", cfgUpdate.JobVariables),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "parameters", `{"some-parameter":"some-value2"}`),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "parameter_openapi_schema", expectedParameterOpenAPISchemaUpdate),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "path", cfgUpdate.Path),
					testutils.ExpectKnownValueBool(cfgUpdate.DeploymentResourceName, "paused", cfgUpdate.Paused),
					testutils.ExpectKnownValueSet(cfgUpdate.DeploymentResourceName, "tags", cfgUpdate.Tags),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "version", cfgUpdate.Version),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "work_pool_name", cfgUpdate.WorkPoolName),
					testutils.ExpectKnownValue(cfgUpdate.DeploymentResourceName, "work_queue_name", cfgUpdate.WorkQueueName),
					testutils.ExpectKnownValueNotNull(cfgUpdate.DeploymentResourceName, "storage_document_id"),
				},
			},
			{
				// Import State checks - import by ID (default)
				ImportState:       true,
				ImportStateIdFunc: testutils.GetResourceWorkspaceImportStateID(cfgCreate.DeploymentResourceName),
				ResourceName:      cfgCreate.DeploymentResourceName,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccResource_deployment_empty_parameter_openapi_schema tests that creating
// a deployment with parameter_openapi_schema = jsonencode({}) does not cause a
// taint loop. The server may populate this field with a richer schema, and the
// provider should accept that without raising "inconsistent result after apply."
// See: https://github.com/PrefectHQ/terraform-provider-prefect/issues/650
//
//nolint:paralleltest // we use the resource.ParallelTest helper instead
func TestAccResource_deployment_empty_parameter_openapi_schema(t *testing.T) {
	workspace := testutils.NewEphemeralWorkspace()
	deploymentName := testutils.NewRandomPrefixedString()
	flowName := testutils.NewRandomPrefixedString()
	deploymentResourceName := fmt.Sprintf("prefect_deployment.%s", deploymentName)

	makeConfig := func(parameterOpenAPISchema string) string {
		return fmt.Sprintf(`
%[1]s

resource "prefect_flow" "%[2]s" {
  name = "%[2]s"
  %[3]s
}

resource "prefect_deployment" "%[4]s" {
  name     = "%[4]s"
  flow_id  = prefect_flow.%[2]s.id
  %[5]s
  %[3]s
  depends_on = [prefect_flow.%[2]s]
}
`, workspace.Resource, flowName, workspace.IDArg, deploymentName, parameterOpenAPISchema)
	}

	// Step 1: Create with explicit empty object (the problematic case from #650).
	// Step 2: Re-apply the same config. If the taint loop bug exists, this step
	// would fail with "inconsistent result after apply."
	// Step 3: Update to an explicit non-empty schema and verify it sticks.
	explicitSchema := `{"type":"object","properties":{"name":{"type":"string"}}}`
	expectedExplicitSchema := testutils.NormalizedValueForJSON(t, explicitSchema)

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutils.TestAccProtoV6ProviderFactories,
		PreCheck:                 func() { testutils.AccTestPreCheck(t) },
		Steps: []resource.TestStep{
			{
				// Create with parameter_openapi_schema = jsonencode({})
				Config: makeConfig(`parameter_openapi_schema = jsonencode({})`),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValue(deploymentResourceName, "parameter_openapi_schema", "{}"),
				},
			},
			{
				// Re-apply the same config — should be a no-op, not a taint.
				Config: makeConfig(`parameter_openapi_schema = jsonencode({})`),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValue(deploymentResourceName, "parameter_openapi_schema", "{}"),
				},
			},
			{
				// Update to an explicit non-empty schema.
				Config: makeConfig(fmt.Sprintf(`parameter_openapi_schema = jsonencode(%s)`, explicitSchema)),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValue(deploymentResourceName, "parameter_openapi_schema", expectedExplicitSchema),
				},
			},
		},
	})
}

// TestAccResource_deployment_omitted_parameter_openapi_schema tests that
// omitting parameter_openapi_schema entirely works without a taint loop.
//
//nolint:paralleltest // we use the resource.ParallelTest helper instead
func TestAccResource_deployment_omitted_parameter_openapi_schema(t *testing.T) {
	workspace := testutils.NewEphemeralWorkspace()
	deploymentName := testutils.NewRandomPrefixedString()
	flowName := testutils.NewRandomPrefixedString()
	deploymentResourceName := fmt.Sprintf("prefect_deployment.%s", deploymentName)

	config := fmt.Sprintf(`
%[1]s

resource "prefect_flow" "%[2]s" {
  name = "%[2]s"
  %[3]s
}

resource "prefect_deployment" "%[4]s" {
  name     = "%[4]s"
  flow_id  = prefect_flow.%[2]s.id
  %[3]s
  depends_on = [prefect_flow.%[2]s]
}
`, workspace.Resource, flowName, workspace.IDArg, deploymentName)

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutils.TestAccProtoV6ProviderFactories,
		PreCheck:                 func() { testutils.AccTestPreCheck(t) },
		Steps: []resource.TestStep{
			{
				// Create without parameter_openapi_schema at all.
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNotNull(deploymentResourceName, "parameter_openapi_schema"),
				},
			},
			{
				// Re-apply — should be a no-op.
				Config: config,
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNotNull(deploymentResourceName, "parameter_openapi_schema"),
				},
			},
		},
	})
}

// TestAccResource_deployment_remove_concurrency_limit tests that a
// concurrency_limit (and concurrency_options) added to a deployment can later
// be removed from configuration. Previously, removing them produced a
// "Provider produced inconsistent result after apply (.concurrency_limit)"
// error and left the limit in place server-side, because the update payload
// omitted the field instead of sending an explicit null.
//
//nolint:paralleltest // we use the resource.ParallelTest helper instead
func TestAccResource_deployment_remove_concurrency_limit(t *testing.T) {
	workspace := testutils.NewEphemeralWorkspace()
	deploymentName := testutils.NewRandomPrefixedString()
	flowName := testutils.NewRandomPrefixedString()
	deploymentResourceName := fmt.Sprintf("prefect_deployment.%s", deploymentName)

	// Config with a concurrency_limit and concurrency_options set.
	configWithConcurrency := fmt.Sprintf(`
%[1]s

resource "prefect_flow" "%[2]s" {
  name = "%[2]s"
  %[3]s
}

resource "prefect_deployment" "%[4]s" {
  name              = "%[4]s"
  flow_id           = prefect_flow.%[2]s.id
  entrypoint        = "hello_world.py:hello_world"
  concurrency_limit = 1
  concurrency_options = {
    collision_strategy = "ENQUEUE"
  }
  %[3]s
}
`, workspace.Resource, flowName, workspace.IDArg, deploymentName)

	// Same deployment, with concurrency_limit and concurrency_options removed.
	configWithoutConcurrency := fmt.Sprintf(`
%[1]s

resource "prefect_flow" "%[2]s" {
  name = "%[2]s"
  %[3]s
}

resource "prefect_deployment" "%[4]s" {
  name       = "%[4]s"
  flow_id    = prefect_flow.%[2]s.id
  entrypoint = "hello_world.py:hello_world"
  %[3]s
}
`, workspace.Resource, flowName, workspace.IDArg, deploymentName)

	var deployment api.Deployment

	resource.ParallelTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testutils.TestAccProtoV6ProviderFactories,
		PreCheck:                 func() { testutils.AccTestPreCheck(t) },
		Steps: []resource.TestStep{
			{
				// Create with a concurrency limit.
				Config: configWithConcurrency,
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNumber(deploymentResourceName, "concurrency_limit", 1),
					testutils.ExpectKnownValueMap(deploymentResourceName, "concurrency_options", map[string]string{
						"collision_strategy": "ENQUEUE",
					}),
				},
			},
			{
				// Remove the concurrency limit and options. This previously
				// failed with an inconsistent-result error.
				Config: configWithoutConcurrency,
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccCheckDeploymentExists(deploymentResourceName, &deployment),
					testAccCheckDeploymentConcurrencyLimitCleared(&deployment),
				),
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNull(deploymentResourceName, "concurrency_limit"),
					testutils.ExpectKnownValueNull(deploymentResourceName, "concurrency_options"),
				},
			},
			{
				// Re-apply the same config to confirm there is no perpetual diff.
				Config: configWithoutConcurrency,
				ConfigStateChecks: []statecheck.StateCheck{
					testutils.ExpectKnownValueNull(deploymentResourceName, "concurrency_limit"),
					testutils.ExpectKnownValueNull(deploymentResourceName, "concurrency_options"),
				},
			},
		},
	})
}

// testAccCheckDeploymentConcurrencyLimitCleared verifies that the deployment no
// longer has a concurrency limit set server-side.
func testAccCheckDeploymentConcurrencyLimitCleared(deployment *api.Deployment) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if deployment.GlobalConcurrencyLimit != nil {
			return fmt.Errorf(
				"expected deployment concurrency limit to be cleared, got limit %d",
				deployment.GlobalConcurrencyLimit.Limit,
			)
		}

		return nil
	}
}

// testAccCheckDeploymentExists is a Custom Check Function that
// verifies that the API object was created correctly.
func testAccCheckDeploymentExists(deploymentResourceName string, deployment *api.Deployment) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		// Get the deployment resource we just created from the state
		deploymentID, err := testutils.GetResourceIDFromState(s, deploymentResourceName)
		if err != nil {
			return fmt.Errorf("error fetching deployment ID: %w", err)
		}

		var workspaceID uuid.UUID

		if !testutils.TestContextOSS() {
			// Get the workspace resource we just created from the state
			workspaceID, err = testutils.GetResourceIDFromState(s, testutils.WorkspaceResourceName)
			if err != nil {
				return fmt.Errorf("error fetching workspace ID: %w", err)
			}
		}

		// Initialize the client with the associated workspaceID
		// NOTE: the accountID is inherited by the one set in the test environment
		c, _ := testutils.NewTestClient()
		deploymentsClient, _ := c.Deployments(uuid.Nil, workspaceID)

		fetchedDeployment, err := deploymentsClient.Get(context.Background(), deploymentID)
		if err != nil {
			return fmt.Errorf("error fetching deployment: %w", err)
		}

		// Assign the fetched deployment to the passed pointer
		// so we can use it in the next test assertion
		*deployment = *fetchedDeployment

		return nil
	}
}

type expectedDeploymentValues struct {
	name        string
	description string
	pullSteps   []api.PullStep
}

// testAccCheckDeploymentValues is a Custom Check Function that
// verifies that the API object matches the expected values.
func testAccCheckDeploymentValues(fetchedDeployment *api.Deployment, expectedValues expectedDeploymentValues) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		if fetchedDeployment.Name != expectedValues.name {
			return fmt.Errorf("Expected deployment name to be %s, got %s", expectedValues.name, fetchedDeployment.Name)
		}
		if fetchedDeployment.Description != expectedValues.description {
			return fmt.Errorf("Expected deployment description to be %s, got %s", expectedValues.description, fetchedDeployment.Description)
		}

		if !reflect.DeepEqual(fetchedDeployment.PullSteps, expectedValues.pullSteps) {
			return fmt.Errorf("Expected pull steps to be: \n%v\n got \n%v", expectedValues.pullSteps, fetchedDeployment.PullSteps)
		}

		return nil
	}
}

func testAccCaptureResourceID(resourceName string, resourceID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %q not found in state", resourceName)
		}

		*resourceID = resourceState.Primary.ID
		if *resourceID == "" {
			return fmt.Errorf("resource %q ID is empty", resourceName)
		}

		return nil
	}
}

func testAccCheckResourceIDUnchanged(resourceName string, expectedID *string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		resourceState, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("resource %q not found in state", resourceName)
		}

		if *expectedID == "" {
			return fmt.Errorf("expected resource ID is empty for %q", resourceName)
		}

		if resourceState.Primary.ID != *expectedID {
			return fmt.Errorf(
				"expected resource %q to keep ID %q, got %q",
				resourceName,
				*expectedID,
				resourceState.Primary.ID,
			)
		}

		return nil
	}
}

// TestAccResource_deployment_clear_collections tests that removing collection
// attributes from the configuration clears them in Prefect, rather than
// failing with "inconsistent result after apply."
//
//nolint:paralleltest // we use the resource.ParallelTest helper instead
func TestAccResource_deployment_clear_collections(t *testing.T) {
	workspace := testutils.NewEphemeralWorkspace()

	attributes := map[string]struct {
		config string
		check  statecheck.StateCheck
	}{
		"job_variables": {
			config: `job_variables = jsonencode({ "env" : { "some-key" : "some-value" } })`,
			check:  testutils.ExpectKnownValue("prefect_deployment.test", "job_variables", "{}"),
		},
		"parameters": {
			config: `parameters = jsonencode({ "some-parameter" : "some-value" })`,
			check:  testutils.ExpectKnownValue("prefect_deployment.test", "parameters", "{}"),
		},
		"pull_steps": {
			config: `pull_steps = [{ type = "set_working_directory", directory = "/some/directory" }]`,
			check:  testutils.ExpectKnownValueListSize("prefect_deployment.test", "pull_steps", 0),
		},
		"tags": {
			config: `tags = ["test1", "test2"]`,
			check:  testutils.ExpectKnownValueSet("prefect_deployment.test", "tags", []string{}),
		},
	}

	for name, attribute := range attributes {
		t.Run(name, func(t *testing.T) {
			randomName := testutils.NewRandomPrefixedString()
			makeConfig := func(attributeConfig string) string {
				return fmt.Sprintf(`
%[1]s

resource "prefect_flow" "test" {
  name = "%[2]s"
  %[3]s
}

resource "prefect_deployment" "test" {
  name    = "%[2]s"
  flow_id = prefect_flow.test.id
  %[4]s
  %[3]s
}
`, workspace.Resource, randomName, workspace.IDArg, attributeConfig)
			}

			resource.ParallelTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testutils.TestAccProtoV6ProviderFactories,
				PreCheck:                 func() { testutils.AccTestPreCheck(t) },
				Steps: []resource.TestStep{
					{
						Config: makeConfig(attribute.config),
					},
					{
						// The framework also verifies that the plan is empty after apply.
						Config:            makeConfig(""),
						ConfigStateChecks: []statecheck.StateCheck{attribute.check},
					},
				},
			})
		})
	}
}
