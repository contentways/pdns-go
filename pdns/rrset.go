package pdns

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

type RRSetClient struct{ client *Client }
type RRSet struct {
	WriteUnchanged         *bool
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
	WriteUnchanged *bool      `json:"write_unchanged,omitempty"`
	Name           string     `json:"name"`
	Type           string     `json:"type"`
	ChangeType     string     `json:"changetype"`
	TTL            *int64     `json:"ttl,omitempty"`
	Records        []Record   `json:"records,omitempty"`
	Comments       *[]Comment `json:"comments,omitempty"`
}

var recordType = regexp.MustCompile("^[A-Za-z][A-Za-z0-9-]*$")

func (r *RRSetClient) patch(ctx context.Context, id string, ch change, opts RRSetChangeOpts) (*Response, error) {
	if !validID(id) {
		return nil, errZoneID
	}
	if !absolute(ch.Name) || !recordType.MatchString(ch.Type) {
		return nil, errors.New("invalid RRset owner or type")
	}
	ch.Type = strings.ToUpper(ch.Type)
	if opts.WriteUnchanged != nil && ch.ChangeType != "PRUNE" && ch.ChangeType != "EXTEND" {
		return nil, errInput
	}
	ch.WriteUnchanged = opts.WriteUnchanged
	body := struct {
		Sets    []change `json:"rrsets"`
		Relaxed *bool    `json:"relaxed_content_parsing,omitempty"`
	}{[]change{ch}, opts.RelaxedContentParsing}
	return r.client.do(ctx, "PATCH", r.client.zonePath(id), body, nil, 204)
}

// Replace replaces all records at this owner and type. Nil comments preserve existing comments.
func (r *RRSetClient) Replace(ctx context.Context, id string, set RRSet) (*Response, error) {
	return r.ReplaceWithOptions(ctx, id, set, RRSetChangeOpts{})
}

// Delete removes the complete RRset including its comments.
func (r *RRSetClient) Delete(ctx context.Context, id, name, recordType string) (*Response, error) {
	return r.patch(ctx, id, change{Name: name, Type: recordType, ChangeType: "DELETE"}, RRSetChangeOpts{})
}

// Extend adds one record on servers supporting EXTEND.
func (r *RRSetClient) Extend(ctx context.Context, id, name, typ string, ttl int64, record Record) (*Response, error) {
	return r.ExtendWithOptions(ctx, id, name, typ, ttl, record, RRSetChangeOpts{})
}

// Prune removes one record on servers supporting PRUNE.
func (r *RRSetClient) Prune(ctx context.Context, id, name, typ string, record Record) (*Response, error) {
	return r.PruneWithOptions(ctx, id, name, typ, record, RRSetChangeOpts{})
}
