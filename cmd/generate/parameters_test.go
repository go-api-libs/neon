package main

import (
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func loadDoc(t *testing.T, paths string) *openapi.Document {
	t.Helper()

	doc, err := openapi.LoadFromDataJSON([]byte(`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":` + paths + `}`))
	if err != nil {
		t.Fatal(err)
	}

	return doc
}

// every entry of parameterDescriptions, undescribed, on one path.
func allUndescribed() string {
	var params []string
	for name := range parameterDescriptions {
		params = append(params, `{"name":"`+name+`","in":"query","schema":{"type":"string"}}`)
	}

	return `{"/x":{"get":{"parameters":[` + strings.Join(params, ",") +
		`,{"name":"other","in":"query","description":"Kept.","schema":{"type":"string"}}],"responses":{"204":{"description":"ok"}}}}}`
}

func TestDescribeParameters(t *testing.T) {
	doc := loadDoc(t, allUndescribed())
	if err := describeParameters(doc); err != nil {
		t.Fatal(err)
	}

	for _, ref := range doc.Paths["/x"].Get.Parameters {
		p := ref.Value

		want, ok := parameterDescriptions[p.Name]
		if !ok {
			want = "Kept."
		}

		if p.Description != want {
			t.Errorf("%s: got %q, want %q", p.Name, p.Description, want)
		}
	}
}

func TestDescribeParameters_Undescribed(t *testing.T) {
	doc := loadDoc(t, `{"/x":{"parameters":[{"name":"unknown","in":"query","schema":{"type":"string"}}]}}`)
	if err := describeParameters(doc); err == nil || !strings.Contains(err.Error(), `"unknown"`) {
		t.Fatalf("got %v, want an error naming the parameter", err)
	}
}

func TestDescribeParameters_Stale(t *testing.T) {
	doc := loadDoc(t, `{}`)
	if err := describeParameters(doc); err == nil || !strings.Contains(err.Error(), "remove it") {
		t.Fatalf("got %v, want an error naming the stale entry", err)
	}
}
