// This file is written by hand, not by the generator.

package neon

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/MarkRosemaker/cassette"
	"github.com/go-api-libs/api/apitest"
)

// sandboxName names the project TestRecord makes, works in and deletes, touching nothing else in the account.
const sandboxName = "go-api-libs-record"

func TestRecord(t *testing.T) {
	// skips unless run by itself, as make record runs it; then wants the key
	recordings, cli := apitest.Recording(t, "NEON_API_KEY")

	// masks the file the run records into, before it takes api/interactions.json's place
	t.Cleanup(func() { maskAccount(t, recordings) })

	c, err := NewClient(WithRecording, WithDebugFile(recordings), WithHTTPClient(cli))
	if err != nil {
		t.Fatal(err)
	}

	ctx := t.Context()

	if _, err := c.GetCurrentUserInfo(ctx); err != nil {
		t.Errorf("GetCurrentUserInfo: %v", err)
	}

	orgs, err := c.GetCurrentUserOrganizations(ctx)
	if err != nil {
		t.Fatalf("GetCurrentUserOrganizations: %v", err)
	}

	if len(orgs.Organizations) == 0 {
		t.Fatal("no organization to make the sandbox in")
	}

	orgID := orgs.Organizations[0].ID

	if _, err := c.GetActiveRegions(ctx, &GetActiveRegionsParams{OrgID: orgID}); err != nil {
		t.Errorf("GetActiveRegions: %v", err)
	}

	if _, err := c.ListAPIKeys(ctx); err != nil {
		t.Errorf("ListAPIKeys: %v", err)
	}

	if _, err := c.ListProjects(ctx, &ListProjectsParams{OrgID: orgID, Search: sandboxName}); err != nil {
		t.Errorf("ListProjects: %v", err)
	}

	// an unknown project, so that the error the API answers is recorded
	if _, err := c.GetProject(ctx, "no-such-project-0000"); err == nil {
		t.Error("GetProject of an unknown project: no error")
	}

	created, err := c.CreateProject(ctx, ProjectCreateRequest{Project: ProjectCreateRequestProject{
		Name:  sandboxName,
		OrgID: orgID,
		Branch: &ProjectCreateRequestProjectBranch{
			Name: "main", RoleName: "owner", DatabaseName: "app",
		},
	}})
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}

	projectID := created.Project.ID
	mainID := created.Branch.ID

	t.Cleanup(func() {
		// t.Context is done by now
		if _, err := c.DeleteProject(context.Background(), projectID); err != nil { //nolint:usetesting // see above
			t.Errorf("DeleteProject: %v", err)
		}
	})

	wait := func() {
		t.Helper()

		for range 120 {
			ops, err := c.ListProjectOperations(ctx, projectID, nil)
			if err != nil {
				t.Fatalf("ListProjectOperations: %v", err)
			}

			if done(ops.Operations) {
				return
			}

			time.Sleep(time.Second)
		}

		t.Fatal("operations still running after two minutes")
	}

	wait()

	if _, err := c.GetProject(ctx, projectID); err != nil {
		t.Errorf("GetProject: %v", err)
	}

	if _, err := c.UpdateProject(ctx, projectID, ProjectUpdateRequest{Project: ProjectUpdateRequestProject{
		Name: sandboxName + "-renamed",
	}}); err != nil {
		t.Errorf("UpdateProject: %v", err)
	}

	wait()

	if _, err := c.CountProjectBranches(ctx, projectID, nil); err != nil {
		t.Errorf("CountProjectBranches: %v", err)
	}

	branch, err := c.CreateProjectBranch(ctx, projectID, &CreateProjectBranch{
		Branch:    &BranchCreateRequestBranch{Name: "dev", ParentID: mainID},
		Endpoints: BranchCreateRequestEndpointOptionses{{Type: EndpointTypeReadWrite}},
	})
	if err != nil {
		t.Fatalf("CreateProjectBranch: %v", err)
	}

	devID := branch.Branch.ID

	wait()

	if _, err := c.ListProjectBranches(ctx, projectID, nil); err != nil {
		t.Errorf("ListProjectBranches: %v", err)
	}

	if _, err := c.GetProjectBranch(ctx, projectID, devID); err != nil {
		t.Errorf("GetProjectBranch: %v", err)
	}

	if _, err := c.UpdateProjectBranch(ctx, projectID, devID, BranchUpdateRequest{Branch: BranchUpdateRequestBranch{
		Name: "dev-renamed",
	}}); err != nil {
		t.Errorf("UpdateProjectBranch: %v", err)
	}

	wait()

	// roles
	if _, err := c.CreateProjectBranchRole(ctx, projectID, devID, RoleCreateRequest{Role: RoleCreateRequestRole{
		Name: "reader",
	}}); err != nil {
		t.Fatalf("CreateProjectBranchRole: %v", err)
	}

	wait()

	if _, err := c.ListProjectBranchRoles(ctx, projectID, devID); err != nil {
		t.Errorf("ListProjectBranchRoles: %v", err)
	}

	if _, err := c.GetProjectBranchRole(ctx, projectID, devID, "reader"); err != nil {
		t.Errorf("GetProjectBranchRole: %v", err)
	}

	if _, err := c.ResetProjectBranchRolePassword(ctx, projectID, devID, "reader"); err != nil {
		t.Errorf("ResetProjectBranchRolePassword: %v", err)
	}

	wait()

	if _, err := c.GetProjectBranchRolePassword(ctx, projectID, devID, "reader"); err != nil {
		t.Errorf("GetProjectBranchRolePassword: %v", err)
	}

	// databases
	if _, err := c.CreateProjectBranchDatabase(ctx, projectID, devID, DatabaseCreateRequest{
		Database: DatabaseCreateRequestDatabase{Name: "reports", OwnerName: "reader"},
	}); err != nil {
		t.Fatalf("CreateProjectBranchDatabase: %v", err)
	}

	wait()

	if _, err := c.ListProjectBranchDatabases(ctx, projectID, devID); err != nil {
		t.Errorf("ListProjectBranchDatabases: %v", err)
	}

	if _, err := c.GetProjectBranchDatabase(ctx, projectID, devID, "reports"); err != nil {
		t.Errorf("GetProjectBranchDatabase: %v", err)
	}

	if _, err := c.UpdateProjectBranchDatabase(ctx, projectID, devID, "reports", DatabaseUpdateRequest{
		Database: DatabaseUpdateRequestDatabase{OwnerName: "owner"},
	}); err != nil {
		t.Errorf("UpdateProjectBranchDatabase: %v", err)
	}

	wait()

	// endpoints
	endpoints, err := c.ListProjectBranchEndpoints(ctx, projectID, devID)
	if err != nil {
		t.Fatalf("ListProjectBranchEndpoints: %v", err)
	}

	if len(endpoints.Endpoints) == 0 {
		t.Fatal("the branch has no endpoint")
	}

	endpointID := endpoints.Endpoints[0].ID

	if _, err := c.ListProjectEndpoints(ctx, projectID); err != nil {
		t.Errorf("ListProjectEndpoints: %v", err)
	}

	if _, err := c.GetProjectEndpoint(ctx, projectID, endpointID); err != nil {
		t.Errorf("GetProjectEndpoint: %v", err)
	}

	if _, err := c.GetConnectionURI(ctx, projectID, GetConnectionURIParams{
		BranchID: devID, DatabaseName: "reports", RoleName: "owner", Pooled: true,
	}); err != nil {
		t.Errorf("GetConnectionURI: %v", err)
	}

	if _, err := c.SuspendProjectEndpoint(ctx, projectID, endpointID); err != nil {
		t.Errorf("SuspendProjectEndpoint: %v", err)
	}

	wait()

	ops, err := c.ListProjectOperations(ctx, projectID, &ListProjectOperationsParams{Limit: 5})
	if err != nil {
		t.Fatalf("ListProjectOperations: %v", err)
	}

	if len(ops.Operations) > 0 {
		if _, err := c.GetProjectOperation(ctx, projectID, ops.Operations[0].ID); err != nil {
			t.Errorf("GetProjectOperation: %v", err)
		}
	}

	// tidy up the branch's contents, then the branch: the project goes last, in the cleanup
	if _, err := c.DeleteProjectBranchDatabase(ctx, projectID, devID, "reports"); err != nil {
		t.Errorf("DeleteProjectBranchDatabase: %v", err)
	}

	wait()

	if _, err := c.DeleteProjectBranchRole(ctx, projectID, devID, "reader"); err != nil {
		t.Errorf("DeleteProjectBranchRole: %v", err)
	}

	wait()

	if _, err := c.DeleteProjectBranch(ctx, projectID, devID); err != nil {
		t.Errorf("DeleteProjectBranch: %v", err)
	}

	wait()
}

// done reports whether every operation has come to an end.
func done(ops Operations) bool {
	for _, op := range ops {
		switch op.Status {
		case OperationStatusFinished, OperationStatusFailed, OperationStatusError,
			OperationStatusCancelled, OperationStatusSkipped:
		default:
			return false
		}
	}

	return true
}

// accountKeys are the members of the answers about the account whose values name its owner.
var accountKeys = map[string]bool{
	"id": true, "email": true, "login": true, "image": true,
	"name": true, "last_name": true, "handle": true,
}

// maskAccount masks what names the account's owner in the file the run recorded into: the values the answers about
// the account give, wherever they occur, such as the organization's ID in a path, and members that name the owner or
// carry a credential, such as the address a key was last used from or a connection string's password.
func maskAccount(t *testing.T, path string) {
	t.Helper()

	ias, err := cassette.InteractionsReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var values []string

	for _, ia := range ias {
		if ia.Request.Method != http.MethodGet {
			continue
		}

		switch strings.TrimPrefix(ia.Request.URL.Path, "/api/v2") {
		case "/users/me", "/users/me/organizations", "/api_keys":
		default:
			continue
		}

		var v any
		if err := json.Unmarshal(ia.Response.Body, &v); err != nil {
			continue // an error the API answered
		}

		values = collect(values, v)
	}

	opts := []cassette.MaskOption{
		cassette.MaskKeys("email", "login", "image", "last_name", "last_used_from_addr", "connection_uri", "uri"),
		cassette.MaskValues(values...),
	}

	for _, ia := range ias {
		ia.Mask(opts...)
	}

	if err := ias.WriteFile(path); err != nil {
		t.Fatal(err)
	}
}

// collect adds the strings v holds under accountKeys to values, but for those too short to mask safely, which
// would mask the same letters in every other answer.
func collect(values []string, v any) []string {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if s, ok := x.(string); ok && accountKeys[k] && len(s) >= 4 && !cassette.IsMasked(s) {
				values = append(values, s)
				continue
			}

			values = collect(values, x)
		}
	case []any:
		for _, x := range v {
			values = collect(values, x)
		}
	}

	return values
}
