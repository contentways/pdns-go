package pdns

import (
	"context"
	"errors"
	"net/url"

	"github.com/contentways/pdns-go/pdns/schema"
)

type Server struct{ ID, Type, DaemonType, Version, URL, ConfigURL, ZonesURL string }
type ServerClient struct{ client *Client }

func (s *ServerClient) List(ctx context.Context) ([]Server, *Response, error) {
	var raw []schema.Server
	r, e := s.client.do(ctx, "GET", "/servers", nil, &raw, 200)
	if e != nil {
		return nil, r, e
	}
	if raw == nil {
		return nil, r, ErrInvalidResponse
	}
	out := make([]Server, len(raw))
	for i, v := range raw {
		if v.ID == "" {
			return nil, r, ErrInvalidResponse
		}
		out[i] = ServerFromSchema(v)
	}
	return out, r, nil
}

func (s *ServerClient) GetByID(ctx context.Context, id string) (*Server, *Response, error) {
	if !validID(id) {
		return nil, nil, errors.New("invalid server ID")
	}
	var raw schema.Server
	r, e := s.client.do(ctx, "GET", "/servers/"+url.PathEscape(id), nil, &raw, 200)
	if e != nil {
		return nil, r, e
	}
	if raw.ID == "" {
		return nil, r, ErrInvalidResponse
	}
	result := ServerFromSchema(raw)
	return &result, r, nil
}
