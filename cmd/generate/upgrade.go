package main

import (
	"errors"
	"regexp"
)

// upgrade turns what upstream's OpenAPI 3.0 specification says the way 3.0 says it into what 3.1, which the openapi
// library reads, says instead, by rules, in place.
func upgrade(doc *node) error {
	doc.set("openapi", quoted("3.1.0"))

	if err := bearerOnly(doc); err != nil {
		return err
	}

	return doc.walk(func(obj *node) error {
		nullableRef(obj)
		nullable(obj)
		exclusiveBounds(obj)
		goPattern(obj)
		intFormat(obj)
		obj.del("minProperties") // the openapi library does not read it yet; no Go type holds it either

		return nil
	})
}

// nullableRef turns 3.0's way to make a reference nullable, a "nullable" schema whose allOf is the reference alone,
// its type repeated beside it, into 3.1's: the reference or null. Where it is not nullable, the reference itself.
func nullableRef(obj *node) {
	all := obj.get("allOf")
	if all == nil || len(all.items) != 1 || all.items[0].get("$ref") == nil {
		return
	}

	ref := all.items[0]
	isNullable, _ := obj.get("nullable").isBool()

	obj.del("type")
	obj.del("nullable")
	obj.del("allOf")

	if !isNullable {
		obj.set("$ref", ref.get("$ref"))
		return
	}

	null := &node{kind: '{', members: []member{{"type", quoted("null")}}}
	obj.set("anyOf", &node{kind: '[', items: []*node{ref, null}})
}

// nullable turns 3.0's "nullable": true into 3.1's "null" among the types.
func nullable(obj *node) {
	v, ok := obj.get("nullable").isBool()
	if !ok {
		return
	}

	obj.del("nullable")

	if !v {
		return
	}

	if t, ok := obj.get("type").str(); ok {
		obj.set("type", &node{kind: '[', items: []*node{quoted(t), quoted("null")}})
	}
}

// exclusiveBounds turns 3.0's boolean "exclusiveMinimum" and "exclusiveMaximum", which make "minimum" and "maximum"
// exclusive, into 3.1's, which are the bounds themselves.
func exclusiveBounds(obj *node) {
	for _, b := range [...]struct{ exclusive, bound string }{
		{"exclusiveMinimum", "minimum"},
		{"exclusiveMaximum", "maximum"},
	} {
		v, ok := obj.get(b.exclusive).isBool()
		if !ok {
			continue
		}

		obj.del(b.exclusive)

		if bound := obj.get(b.bound); v && bound != nil {
			obj.set(b.exclusive, bound)
			obj.del(b.bound)
		}
	}
}

// goPattern drops a pattern Go's regexp package cannot compile, such as one repeating a group more than a thousand
// times in all: the library could not check a value against it.
func goPattern(obj *node) {
	p, ok := obj.get("pattern").str()
	if !ok {
		return
	}

	if _, err := regexp.Compile(p); err != nil {
		obj.del("pattern")
	}
}

// intFormat drops the format "int", which OpenAPI does not define, from an integer: without a format it is a Go int,
// which is what upstream means by it.
func intFormat(obj *node) {
	if f, _ := obj.get("format").str(); f == "int" {
		obj.del("format")
	}
}

// bearerScheme is the security scheme of Neon's API keys, the one way to call the API the library offers: the others
// are the console's session cookies and Vercel Marketplace tokens, which no user of the library holds.
const bearerScheme = "BearerAuth"

// bearerOnly keeps bearerScheme alone, required by every operation, and names the variable the client reads the key
// from NEON_API_KEY, as Neon's documentation does.
func bearerOnly(doc *node) error {
	schemes := doc.get("components").get("securitySchemes")

	bearer := schemes.get(bearerScheme)
	if bearer == nil {
		return errors.New("components.securitySchemes: no " + bearerScheme + ": update bearerScheme")
	}

	bearer.set("name", quoted("NEON_API_KEY"))
	schemes.members = []member{{bearerScheme, bearer}}

	doc.set("security", &node{kind: '[', items: []*node{{
		kind: '{', members: []member{{bearerScheme, &node{kind: '['}}},
	}}})

	return nil
}
