package pdns

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/contentways/pdns-go/pdns/schema"
)

type StatisticsClient struct{ client *Client }
type StatisticsOpts struct {
	Statistic    string
	IncludeRings *bool
}

type Statistic struct {
	Name, Type, Value string
	Size              int64
	Items             []StatisticValue
}

type StatisticValue struct{ Name, Value string }

// List accepts scalar, map and ring values from the statistics endpoint.
func (c *StatisticsClient) List(ctx context.Context, o StatisticsOpts) ([]Statistic, *Response, error) {
	q := url.Values{}
	if o.Statistic != "" {
		q.Set("statistic", o.Statistic)
	}
	if o.IncludeRings != nil {
		q.Set("includerings", strconv.FormatBool(*o.IncludeRings))
	}
	var raw []struct {
		Name, Type string
		Size       json.Number
		Value      json.RawMessage
	}
	r, e := c.client.do(ctx, "GET", c.client.serverPath()+"/statistics"+query(q), nil, &raw, 200)
	if e != nil {
		return nil, r, e
	}
	if raw == nil {
		return nil, r, ErrInvalidResponse
	}
	out := make([]Statistic, len(raw))
	for i, v := range raw {
		x := Statistic{Name: v.Name, Type: v.Type}
		if v.Size != "" {
			size, err := v.Size.Int64()
			if err != nil {
				return nil, r, ErrInvalidResponse
			}
			x.Size = size
		}
		if len(v.Value) == 0 || string(v.Value) == "null" {
			return nil, r, ErrInvalidResponse
		}
		if v.Value[0] == '[' {
			var items []schema.SimpleStatisticItem
			if json.Unmarshal(v.Value, &items) != nil {
				return nil, r, ErrInvalidResponse
			}
			x.Items = make([]StatisticValue, len(items))
			for j, item := range items {
				x.Items[j] = StatisticValue{item.Name, item.Value}
			}
		} else if json.Unmarshal(v.Value, &x.Value) != nil {
			return nil, r, ErrInvalidResponse
		}
		out[i] = x
	}
	return out, r, nil
}
