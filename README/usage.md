To install the library, use the following command:

```shell
go get github.com/go-api-libs/neon/pkg/neon
```

The client reads the API key from `NEON_API_KEY`, or takes it with `neon.WithBearer`.
[Create a key](https://neon.com/docs/manage/api-keys) in the Neon Console.

Most calls that change a project start operations, such as creating a branch or starting its compute, and a project
takes the next change only once they end. Example 3 waits for them.

### Example 1: List Projects

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/neon/pkg/neon"
)

func main() {
	c, err := neon.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	orgs, err := c.GetCurrentUserOrganizations(ctx)
	if err != nil {
		panic(err)
	}

	for _, org := range orgs.Organizations {
		projects, err := c.ListProjects(ctx, &neon.ListProjectsParams{OrgID: org.ID})
		if err != nil {
			panic(err)
		}

		for _, p := range projects.Projects {
			fmt.Println(org.Name, p.ID, p.Name, p.RegionID)
		}
	}
}
```

### Example 2: Create a Project and Connect to It

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/neon/pkg/neon"
)

func main() {
	c, err := neon.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	created, err := c.CreateProject(ctx, neon.ProjectCreateRequest{Project: neon.ProjectCreateRequestProject{
		Name:  "my-app",
		OrgID: "org-...", // from GetCurrentUserOrganizations
		Branch: &neon.ProjectCreateRequestProjectBranch{
			Name: "main", RoleName: "owner", DatabaseName: "app",
		},
	}})
	if err != nil {
		panic(err)
	}

	fmt.Println("project", created.Project.ID, "branch", created.Branch.ID)

	for _, uri := range created.ConnectionURIs {
		fmt.Println(uri.ConnectionURI) // postgresql://owner:…@ep-….neon.tech/app?sslmode=require
	}
}
```

### Example 3: Branch, Then Wait for the Operations

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/go-api-libs/neon/pkg/neon"
)

func main() {
	c, err := neon.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	projectID := "summer-scene-12345678"

	branch, err := c.CreateProjectBranch(ctx, projectID, &neon.CreateProjectBranch{
		BranchCreateRequest: neon.BranchCreateRequest{
			Branch:    &neon.BranchCreateRequestBranch{Name: "dev"},
			Endpoints: neon.BranchCreateRequestEndpointOptionses{{Type: neon.EndpointTypeReadWrite}},
		},
	})
	if err != nil {
		panic(err)
	}

	for _, op := range branch.Operations {
		for op.Status != neon.OperationStatusFinished {
			if op.Status == neon.OperationStatusFailed || op.Status == neon.OperationStatusError {
				panic(op.Err)
			}

			time.Sleep(time.Second)

			got, err := c.GetProjectOperation(ctx, projectID, op.ID)
			if err != nil {
				panic(err)
			}

			op = got.Operation
		}
	}

	fmt.Println("branch", branch.Branch.ID, "is ready at", branch.Endpoints[0].Host)
}
```

### Example 4: Roles, Databases and a Connection String

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/neon/pkg/neon"
)

func main() {
	c, err := neon.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	projectID, branchID := "summer-scene-12345678", "br-...-12345678"

	// each starts operations: wait for them, as in example 3, before the next change
	if _, err := c.CreateProjectBranchRole(ctx, projectID, branchID, neon.RoleCreateRequest{
		Role: neon.RoleCreateRequestRole{Name: "reader"},
	}); err != nil {
		panic(err)
	}

	if _, err := c.CreateProjectBranchDatabase(ctx, projectID, branchID, neon.DatabaseCreateRequest{
		Database: neon.DatabaseCreateRequestDatabase{Name: "reports", OwnerName: "reader"},
	}); err != nil {
		panic(err)
	}

	uri, err := c.GetConnectionURI(ctx, projectID, neon.GetConnectionURIParams{
		BranchID: branchID, DatabaseName: "reports", RoleName: "reader", Pooled: new(true),
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(uri.URI)
}
```

### Example 5: Errors

An error the API answers is a `*neon.GeneralError`, with Neon's code and message:

```go
package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-api-libs/neon/pkg/neon"
)

func main() {
	c, err := neon.NewClient()
	if err != nil {
		panic(err)
	}

	_, err = c.GetProject(context.Background(), "no-such-project")

	var apiErr *neon.GeneralError
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Code, apiErr.Message)
	}
}
```

The other operations of the API, such as endpoints, snapshots, Neon Auth and organizations, follow the same pattern:
see the [Go reference](https://pkg.go.dev/github.com/go-api-libs/neon/pkg/neon).
