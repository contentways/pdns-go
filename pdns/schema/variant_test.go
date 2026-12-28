package schema

import (
	"encoding/json"
	"testing"
)

func TestSearchDiscriminator(t *testing.T) {
	var rows SearchResults
	if err := json.Unmarshal([]byte(`[{"object_type":"zone","name":"example."},{"object_type":"record","type":"A","ttl":60},{"object_type":"comment","type":"TXT","content":"hello"},{"object_type":"future"}]`), &rows); err != nil {
		t.Fatal(err)
	}
	for i, r := range rows {
		v, known := r.Variant()
		switch i {
		case 0:
			if !known || v.(SearchResultZone).Name != "example." {
				t.Fatal(v)
			}
		case 1:
			if !known || v.(SearchResultRecord).TTL != 60 {
				t.Fatal(v)
			}
		case 2:
			if !known || v.(SearchResultComment).Type != "TXT" {
				t.Fatal(v)
			}
		case 3:
			if known || v != nil {
				t.Fatal(v)
			}
		}
	}
}
