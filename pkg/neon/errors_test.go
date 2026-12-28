package neon

import "testing"

func TestErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{&GeneralError{Code: "PROJECT_NOT_FOUND", Message: "not found"}, "PROJECT_NOT_FOUND: not found"},
		{&GeneralError{Message: "not found"}, "not found"},
		{&BranchAiGatewayNotEnabled{Code: "A", Message: "m"}, "A: m"},
		{&BranchStorageNotEnabled{Code: "B", Message: "m"}, "B: m"},
		{&ProjectBranchLogsInvalidQuery{Code: "C", Message: "m"}, "C: m"},
		{&ProjectBranchLogsNotAvailable{Code: "D", Message: "m"}, "D: m"},
		{
			&AcceptProjectTransferRequestSatisfiesPlanError{Reasons: AcceptProjectTransferRequestSatisfiesPlanErrorReasons{
				{Code: "X", Message: "x"}, {Code: "Y", Message: "y"},
			}},
			"plan not satisfied: X: x; Y: y",
		},
		{
			&LimitsUnsatisfiedResponse{Limits: LimitsUnsatisfiedResponseLimits{
				{Name: "projects_count", Expected: "1", Actual: "2"}, {Name: "project_region", Expected: "a", Actual: "b"},
			}},
			"limits unsatisfied: projects_count: expected 1, actual 2; project_region: expected a, actual b",
		},
		{
			&ProjectsWithIntegrationResponse{Projects: ProjectsWithIntegrationResponseProjects{
				{ID: "p-1", Integration: "vercel"}, {ID: "p-2", Integration: "github"},
			}},
			"projects with integration: p-1 (vercel), p-2 (github)",
		},
	} {
		if got := tc.err.Error(); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
