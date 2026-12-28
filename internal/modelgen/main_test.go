package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestCommittedModels(t *testing.T) {
	b, err := os.ReadFile("../../api/authoritative.json")
	if err != nil {
		t.Fatal(err)
	}
	got := generate(b)
	want, err := os.ReadFile("../../pdns/schema/zz_models.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("generated models out of date")
	}
	for _, fragment := range []string{"type Zone2 struct", "RelaxedContentParsing", "type ZoneWithoutRRSets struct", "func (v SearchResult) Variant()", "type Networks struct"} {
		if !bytes.Contains(got, []byte(fragment)) {
			t.Error(fragment)
		}
	}
}

func TestRejectInvalidCompositions(t *testing.T) {
	for _, spec := range []string{
		`{"A":{"allOf":[{"$ref":"#/components/schemas/A"}]}}`,
		`{"A":{"allOf":[{"$ref":"#/components/schemas/Missing"}]}}`,
		`{"A":{"allOf":[{"properties":{"x":{"type":"integer"}}},{"properties":{"x":{"type":"string"}}}]}}`,
		`{"A":{"oneOf":[{"$ref":"#/components/schemas/B"}]},"B":{}}`,
		`{"A":{"oneOf":[{"$ref":"#/components/schemas/B"}],"discriminator":{"propertyName":"type","mapping":{"a":"#/components/schemas/C"}}},"B":{}}`,
	} {
		t.Run(spec, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("accepted invalid composition")
				}
			}()
			generate([]byte(strings.Replace(`{"openapi":"3.1.0","components":{"schemas":SCHEMAS}}`, "SCHEMAS", spec, 1)))
		})
	}
}
