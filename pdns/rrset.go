package pdns

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

type RRSetClient struct{ client *Client }
type RRSet struct {
	Name, Type, ChangeType string
	TTL                    int64
	Records                []Record
	Comments               []Comment
}

type Record struct {
	Content    string `json:"content"`
	Disabled   bool   `json:"disabled"`
	ModifiedAt int64  `json:"-"`
}

type Comment struct {
	Content    string `json:"content"`
	Account    string `json:"account"`
	ModifiedAt int64  `json:"modified_at,omitempty"`
}

func sameMembers[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	counts := make(map[T]int, len(a))
	for _, v := range a {
		counts[v]++
	}
	for _, v := range b {
		counts[v]--
		if counts[v] < 0 {
			return false
		}
	}
	return true
}

// Equal compares unordered members, ignoring timestamps and preserving RDATA verbatim.
func (s RRSet) Equal(other RRSet) bool {
	if !strings.EqualFold(s.Name, other.Name) || !strings.EqualFold(s.Type, other.Type) || s.TTL != other.TTL {
		return false
	}
	for _, v := range []*RRSet{&s, &other} {
		v.Records = append([]Record(nil), v.Records...)
		for i := range v.Records {
			v.Records[i].ModifiedAt = 0
		}
		v.Comments = append([]Comment(nil), v.Comments...)
		for i := range v.Comments {
			v.Comments[i].ModifiedAt = 0
		}
	}
	return sameMembers(s.Records, other.Records) && sameMembers(s.Comments, other.Comments)
}

type change struct {
	Name       string     `json:"name"`
	Type       string     `json:"type"`
	ChangeType string     `json:"changetype"`
	TTL        *int64     `json:"ttl,omitempty"`
	Records    []Record   `json:"records,omitempty"`
	Comments   *[]Comment `json:"comments,omitempty"`
}

var recordType = regexp.MustCompile("^[A-Za-z][A-Za-z0-9-]*$")

func (r *RRSetClient) patch(ctx context.Context, id string, ch change) (*Response, error) {
	if !validID(id) {
		return nil, errZoneID
	}
	if !absolute(ch.Name) || !recordType.MatchString(ch.Type) {
		return nil, errors.New("invalid RRset owner or type")
	}
	ch.Type = strings.ToUpper(ch.Type)
	return r.client.do(ctx, "PATCH", r.client.zonePath(id), map[string][]change{"rrsets": {ch}}, nil, 204)
}

// Replace replaces all records at this owner and type. Nil comments preserve existing comments.
func (r *RRSetClient) Replace(ctx context.Context, id string, set RRSet) (*Response, error) {
	if len(set.Records) == 0 || set.TTL < 0 || set.TTL > 2147483647 {
		return nil, errors.New("expected records and a valid TTL")
	}
	ch := change{Name: set.Name, Type: set.Type, ChangeType: "REPLACE", TTL: &set.TTL, Records: set.Records}
	if set.Comments != nil {
		ch.Comments = &set.Comments
	}
	return r.patch(ctx, id, ch)
}

// Delete removes the complete RRset including its comments.
func (r *RRSetClient) Delete(ctx context.Context, id, name, recordType string) (*Response, error) {
	return r.patch(ctx, id, change{Name: name, Type: recordType, ChangeType: "DELETE"})
}

// Extend adds one record on servers supporting EXTEND.
func (r *RRSetClient) Extend(ctx context.Context, id, name, typ string, ttl int64, record Record) (*Response, error) {
	if ttl < 0 || ttl > 2147483647 || record.Content == "" {
		return nil, errInput
	}
	return r.patch(ctx, id, change{Name: name, Type: typ, ChangeType: "EXTEND", TTL: &ttl, Records: []Record{record}})
}

// Prune removes one record on servers supporting PRUNE.
func (r *RRSetClient) Prune(ctx context.Context, id, name, typ string, record Record) (*Response, error) {
	if record.Content == "" {
		return nil, errInput
	}
	return r.patch(ctx, id, change{Name: name, Type: typ, ChangeType: "PRUNE", Records: []Record{record}})
}
