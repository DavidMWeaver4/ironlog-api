package main

import (
	"os"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

type openAPISpec struct {
	Security []map[string][]string           `yaml:"security"`
	Paths    map[string]map[string]yaml.Node `yaml:"paths"`
}

type openAPIOperation struct {
	Security *[]map[string][]string `yaml:"security"`
}

var openAPIMethods = map[string]struct{}{
	"get": {}, "post": {}, "put": {}, "patch": {}, "delete": {}, "head": {}, "options": {},
}

func TestOpenAPIRouteParity(t *testing.T) {
	spec := loadOpenAPISpec(t)

	documented := make(map[string]bool)

	for path, item := range spec.Paths {
		for method, node := range item {
			method = strings.ToLower(method)
			if _, ok := openAPIMethods[method]; !ok {
				continue
			}

			var op openAPIOperation
			if err := node.Decode(&op); err != nil {
				t.Fatalf("decode %s %s: %v", strings.ToUpper(method), path, err)
			}

			key := strings.ToUpper(method) + " " + path
			documented[key] = requiresBearer(operationSecurity(op, spec.Security))
		}
	}

	registered := make(map[string]bool)
	for _, rt := range (&apiConfig{}).routes() {
		registered[rt.method+" "+rt.pattern] = rt.public
	}

	for _, key := range sortedKeys(registered) {
		public := registered[key]

		requiresAuth, ok := documented[key]
		if !ok {
			t.Errorf("route %q is registered but missing from docs/openapi.yaml", key)
			continue
		}

		if public == requiresAuth {
			t.Errorf("route %q: server public=%t but spec requiresAuth=%t", key, public, requiresAuth)
		}
	}

	for _, key := range sortedKeys(documented) {
		if _, ok := registered[key]; !ok {
			t.Errorf("operation %q is documented but not registered in routes.go", key)
		}
	}
}

func loadOpenAPISpec(t *testing.T) openAPISpec {
	t.Helper()

	raw, err := os.ReadFile("../../docs/openapi.yaml")
	if err != nil {
		t.Fatalf("read docs/openapi.yaml: %v", err)
	}

	var spec openAPISpec
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse docs/openapi.yaml: %v", err)
	}
	if len(spec.Paths) == 0 {
		t.Fatal("docs/openapi.yaml defines no paths")
	}
	if len(spec.Security) == 0 {
		t.Fatal("docs/openapi.yaml must declare a top-level bearerAuth security requirement")
	}

	return spec
}

func operationSecurity(op openAPIOperation, global []map[string][]string) []map[string][]string {
	if op.Security != nil {
		return *op.Security
	}
	return global
}

func requiresBearer(requirements []map[string][]string) bool {
	for _, requirement := range requirements {
		if _, ok := requirement["bearerAuth"]; ok {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
