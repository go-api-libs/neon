package main

import (
	"strings"
	"testing"
)

// upgraded is the specification upgrade makes of in, written compactly.
func upgraded(t *testing.T, in string) string {
	t.Helper()

	doc, err := parse([]byte(in))
	if err != nil {
		t.Fatal(err)
	}

	if err := upgrade(doc); err != nil {
		t.Fatal(err)
	}

	b, err := doc.marshal()
	if err != nil {
		t.Fatal(err)
	}

	return strings.TrimSuffix(string(b), "\n")
}

const (
	schemes = `"components":{"securitySchemes":{"CookieAuth":{"type":"apiKey","in":"cookie","name":"zenith"},` +
		`"BearerAuth":{"type":"http","scheme":"bearer"}}}`
	upgradedHead = `{"openapi":"3.1.0",` +
		`"components":{"securitySchemes":{"BearerAuth":{"type":"http","scheme":"bearer","name":"NEON_API_KEY"}}},` +
		`"security":[{"BearerAuth":[]}]`
)

func TestUpgrade(t *testing.T) {
	for _, tc := range []struct{ name, in, want string }{
		{"bearer only", `{"openapi":"3.0.3",` + schemes + `,"security":[{"BearerAuth":[]},{"CookieAuth":[]}]}`, upgradedHead + `}`},
		{"nullable", `"a":{"type":"string","nullable":true},"b":{"type":"string","nullable":false}`, `"a":{"type":["string","null"]},"b":{"type":"string"}`},
		{
			"exclusive bounds",
			`"a":{"minimum":1,"exclusiveMinimum":true,"maximum":9,"exclusiveMaximum":false}`,
			`"a":{"maximum":9,"exclusiveMinimum":1}`,
		},
		{"pattern Go cannot compile", `"a":{"pattern":"^(a{1,60}(,a{1,60}){0,99})?$"},"b":{"pattern":"^a{1,60}$"}`, `"a":{},"b":{"pattern":"^a{1,60}$"}`},
		{"int format", `"a":{"type":"integer","format":"int"},"b":{"type":"integer","format":"int64"}`, `"a":{"type":"integer"},"b":{"type":"integer","format":"int64"}`},
		{
			"nullable reference",
			`"a":{"type":"string","allOf":[{"$ref":"#/x"}],"nullable":true,"description":"d"},"b":{"allOf":[{"$ref":"#/x"}],"type":"object"},` +
				`"c":{"allOf":[{"$ref":"#/x"},{"$ref":"#/y"}]}`,
			`"a":{"description":"d","anyOf":[{"$ref":"#/x"},{"type":"null"}]},"b":{"$ref":"#/x"},"c":{"allOf":[{"$ref":"#/x"},{"$ref":"#/y"}]}`,
		},
		{"minProperties", `"a":{"type":"object","minProperties":1}`, `"a":{"type":"object"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, want := tc.in, tc.want
			if !strings.HasPrefix(in, `{`) {
				in = `{"openapi":"3.0.3",` + schemes + `,"security":[],` + in + `}`
				want = upgradedHead + `,` + want + `}`
			}

			if got := upgraded(t, in); got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

func TestUpgrade_NoBearerScheme(t *testing.T) {
	doc, err := parse([]byte(`{"components":{"securitySchemes":{"CookieAuth":{"type":"apiKey"}}}}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := upgrade(doc); err == nil || !strings.Contains(err.Error(), bearerScheme) {
		t.Fatalf("got %v, want an error naming %s", err, bearerScheme)
	}
}
