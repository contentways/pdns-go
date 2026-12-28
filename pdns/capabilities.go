package pdns

import "context"

// Capabilities describes observed read support. Nil means untested.
// A successful read does not guarantee write support or permission.
type Capabilities struct {
	Views, Networks        bool
	RecordCount, LastCheck *bool
}

// DetectCapabilities probes the two collection endpoints without writing.
// An optional existing zone ID enables a zone query. No key material is fetched.
func (c *Client) DetectCapabilities(ctx context.Context, zoneID string) (Capabilities, error) {
	var caps Capabilities
	if zoneID != "" && !validID(zoneID) {
		return caps, errZoneID
	}
	_, _, err := c.View.List(ctx)
	if err != nil && !IsNotFound(err) {
		return caps, err
	}
	caps.Views = err == nil
	_, _, err = c.Network.List(ctx)
	if err != nil && !IsNotFound(err) {
		return caps, err
	}
	caps.Networks = err == nil
	if zoneID != "" {
		z, _, e := c.Zone.GetByID(ctx, zoneID, ZoneGetOpts{RecordCount: new(true), RRSets: new(false)})
		if e != nil {
			return caps, e
		}
		caps.RecordCount = new(z.RecordCount != nil)
		caps.LastCheck = new(z.LastCheck != nil)
	}
	return caps, nil
}
