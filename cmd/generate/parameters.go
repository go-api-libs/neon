package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/MarkRosemaker/openapi"
)

// parameterDescriptions says what a parameter upstream leaves undescribed is, by its name: the generated
// specification must pass ValidateStrict, which wants every parameter described. Each is worded as upstream words
// the parameter of that name where it does describe it, or as the operation's own description explains it.
var parameterDescriptions = map[string]string{
	"project_id":    "The Neon project ID.",
	"member_id":     "The Neon organization member ID.",
	"permission_id": "The ID of the project permission.",
	// PUT /projects/{project_id}/members/{member_id}/role: "Self-demotion requires confirm_self_demotion=true."
	"confirm_self_demotion": "Whether to go on where the member demotes themselves, which requires it.",
	// DELETE /projects/{project_id}/members/{member_id}/role: "Self-DELETE requires confirm_self_lockout=true when
	// effective manage access would be lost."
	"confirm_self_lockout": "Whether to go on where members remove their own grant and would lose manage access, which requires it.",
}

// describeParameters gives each parameter upstream leaves undescribed its description from parameterDescriptions,
// and fails where one has none there, or where an entry describes no parameter at all.
func describeParameters(doc *openapi.Document) error {
	used := map[string]bool{}

	describe := func(where string, params openapi.ParameterList) error {
		for _, ref := range params {
			p := ref.Value
			if ref.Ref != nil || p.Description != "" {
				continue
			}

			d, ok := parameterDescriptions[p.Name]
			if !ok {
				return fmt.Errorf("%s: parameter %q has no description: add it to parameterDescriptions", where, p.Name)
			}

			p.Description, used[p.Name] = d, true
		}

		return nil
	}

	for path, pi := range doc.Paths.ByIndex() {
		if err := describe(string(path), pi.Parameters); err != nil {
			return err
		}

		for method, op := range pi.Operations {
			if err := describe(method+" "+string(path), op.Parameters); err != nil {
				return err
			}
		}
	}

	for _, name := range slices.Sorted(maps.Keys(parameterDescriptions)) {
		if !used[name] {
			return fmt.Errorf("parameterDescriptions: %q describes no parameter upstream leaves undescribed: remove it", name)
		}
	}

	return nil
}
