package pdns

import (
	"context"
	"errors"
)

// RRSetChangeOpts preserves omission and explicit false values in PATCH requests.
type RRSetChangeOpts struct{ RelaxedContentParsing, WriteUnchanged *bool }

func (r *RRSetClient) ReplaceWithOptions(ctx context.Context, id string, set RRSet, opts RRSetChangeOpts) (*Response, error) {
	if set.WriteUnchanged != nil {
		return nil, errInput
	}
	if len(set.Records) == 0 || set.TTL < 0 || set.TTL > 2147483647 {
		return nil, errors.New("expected records and a valid TTL")
	}
	ch := change{Name: set.Name, Type: set.Type, ChangeType: "REPLACE", TTL: &set.TTL, Records: set.Records}
	if set.Comments != nil {
		ch.Comments = &set.Comments
	}
	return r.patch(ctx, id, ch, opts)
}

func (r *RRSetClient) ExtendWithOptions(ctx context.Context, id, name, typ string, ttl int64, record Record, opts RRSetChangeOpts) (*Response, error) {
	if ttl < 0 || ttl > 2147483647 || record.Content == "" {
		return nil, errInput
	}
	return r.patch(ctx, id, change{Name: name, Type: typ, ChangeType: "EXTEND", TTL: &ttl, Records: []Record{record}}, opts)
}

func (r *RRSetClient) PruneWithOptions(ctx context.Context, id, name, typ string, record Record, opts RRSetChangeOpts) (*Response, error) {
	if record.Content == "" {
		return nil, errInput
	}
	// PowerDNS 5.2 requires the TTL field even though PRUNE preserves the set TTL.
	return r.patch(ctx, id, change{Name: name, Type: typ, ChangeType: "PRUNE", TTL: new(int64(0)), Records: []Record{record}}, opts)
}
