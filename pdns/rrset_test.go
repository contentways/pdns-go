package pdns

import (
	"io"
	"net/http"
	"testing"
)

func TestRRSetWrites(t *testing.T) {
	for i, body := range []string{
		`{"rrsets":[{"name":"*.example.","type":"AAAA","changetype":"REPLACE","ttl":0,"records":[{"content":"2001:db8::1","disabled":false},{"content":"2001:db8::2","disabled":true}]}]}`,
		`{"rrsets":[{"name":"example.","type":"MX","changetype":"DELETE"}]}`,
	} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			if r.Method != "PATCH" || r.URL.Path != "/dns/api/v1/servers/localhost/zones/example." || string(b) != body {
				t.Errorf("unexpected patch %s", b)
			}
			w.WriteHeader(204)
		})
		var err error
		if i == 0 {
			_, err = c.RRSet.Replace(t.Context(), "example.", RRSet{Name: "*.example.", Type: "aaaa", Records: []Record{{Content: "2001:db8::1"}, {Content: "2001:db8::2", Disabled: true}}})
		} else {
			_, err = c.RRSet.Delete(t.Context(), "example.", "example.", "MX")
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestInvalidInputs(t *testing.T) {
	c := fixture(t, func(http.ResponseWriter, *http.Request) { t.Error("unexpected write") })
	for _, o := range []ZoneCreateOpts{{Name: "example.", Kind: "Slave"}, {Name: "example.", Kind: "Native"}, {Name: "relative", Kind: "Master", Nameservers: []string{"ns."}}} {
		if _, _, e := c.Zone.Create(t.Context(), o); e == nil {
			t.Fatal(o)
		}
	}
	if _, e := c.RRSet.Replace(t.Context(), "id", RRSet{Name: "example.", Type: "TXT"}); e == nil {
		t.Fatal("empty replacement")
	}
	if _, e := c.RRSet.Delete(t.Context(), "id", "example", "A"); e == nil {
		t.Fatal("relative owner")
	}
	if _, e := c.RRSet.Delete(t.Context(), "id", "example.", ""); e == nil {
		t.Fatal("missing type")
	}
}

func TestEqual(t *testing.T) {
	a := RRSet{Name: "Example.", Type: "TXT", Records: []Record{{Content: `"Hi"`, ModifiedAt: 2}, {Content: `"x"`}}}
	b := RRSet{Name: "example.", Type: "txt", Records: []Record{{Content: `"x"`}, {Content: `"Hi"`}}}
	if !a.Equal(b) || a.Records[0].ModifiedAt != 2 {
		t.Fatal("order or mutation")
	}
	for _, s := range []string{`"hi"`, "Hi", `"x"`} {
		b.Records[1].Content = s
		if a.Equal(b) {
			t.Fatal(s)
		}
	}
	a = RRSet{Name: "example.", Type: "MX", Records: []Record{{Content: "10 mx.example."}}}
	b = RRSet{Name: "example.", Type: "MX", Records: []Record{{Content: "20 mx.example."}}}
	if a.Equal(b) {
		t.Fatal("MX priority ignored")
	}
}
