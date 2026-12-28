// Command generate builds api/openapi.json from Neon's OpenAPI specification, copied into api/, and the recordings in
// api/interactions.json, and generates the library in pkg/neon from it. go generate runs it.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/MarkRosemaker/cassette"
	"github.com/MarkRosemaker/openapi"
	codegen "github.com/MarkRosemaker/openapi-codegen"
	compress "github.com/MarkRosemaker/openapi-compress"
	enrich "github.com/MarkRosemaker/openapi-enrich"
	flatten "github.com/MarkRosemaker/openapi-flatten"
)

const (
	originalPath     = "api/openapi-v2_original.json"
	specPath         = "api/openapi.json"
	interactionsPath = "api/interactions.json"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	if err := fetchUpstream(ctx); err != nil {
		return fmt.Errorf("fetching upstream: %w", err)
	}

	doc, err := loadUpgraded()
	if err != nil {
		return err
	}

	if err := describeParameters(doc); err != nil {
		return err
	}

	if err := doc.Validate(); err != nil {
		return fmt.Errorf("upgraded %s: %w", originalPath, err)
	}

	ias, err := cassette.InteractionsReadFile(interactionsPath)
	if err != nil {
		return err
	}

	if err := applyPasses(doc, ias); err != nil {
		return err
	}

	if err := doc.ValidateStrict(); err != nil {
		return fmt.Errorf("generated specification: %w", err)
	}

	if err := doc.WriteToFile(specPath); err != nil {
		return err
	}

	if err := codegen.Generate(codegen.Config{
		Spec:         doc,
		PackageName:  "neon",
		ImportPath:   "github.com/go-api-libs/neon/pkg/neon",
		OutputDir:    "pkg/neon",
		Debug:        true,
		Types:        true,
		Client:       true,
		ClientTest:   true,
		Fake:         true,
		Interactions: ias,
	}); err != nil {
		return fmt.Errorf("generating the library: %w", err)
	}

	return nil
}

// applyPasses runs the passes the openapi-* commands would, in the order a specification goes through them, then
// sorts as they do.
func applyPasses(doc *openapi.Document, ias cassette.Interactions) error {
	flattenDoc := func(d *openapi.Document) error { return flatten.Document(d, flatten.Config{MarkOrigin: true}) }

	for _, pass := range []struct {
		name string
		run  func(*openapi.Document) error
	}{
		{"enrich", func(d *openapi.Document) error { return enrich.Enrich(d, ias) }},
		{"flatten", flattenDoc},
		{"compress", func(d *openapi.Document) error { return compress.Document(d, compress.Config{}) }},
		{"flatten again", flattenDoc},
	} {
		if err := pass.run(doc); err != nil {
			return fmt.Errorf("%s: %w", pass.name, err)
		}
	}

	for _, path := range doc.Paths {
		for _, op := range path.Operations {
			op.Responses.Sort()
		}
	}

	doc.Components.SortMaps()

	return nil
}

// loadUpgraded reads upstream's specification, upgraded to OpenAPI 3.1.
func loadUpgraded() (*openapi.Document, error) {
	b, err := os.ReadFile(originalPath)
	if err != nil {
		return nil, err
	}

	tree, err := parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", originalPath, err)
	}

	if err := upgrade(tree); err != nil {
		return nil, err
	}

	if b, err = tree.marshal(); err != nil {
		return nil, err
	}

	doc, err := openapi.LoadFromDataJSON(b)
	if err != nil {
		return nil, fmt.Errorf("upgraded %s: %w", originalPath, err)
	}

	return doc, nil
}
