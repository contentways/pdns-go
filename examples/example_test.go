package examples_test

import (
	"context"
	"fmt"
	"os"

	"github.com/contentways/pdns-go/pdns"
)

func Example_newClient() {
	c, err := pdns.NewClient(
		pdns.WithBaseURL(os.Getenv("PDNS_URL")),
		pdns.WithAPIKey(os.Getenv("PDNS_API_KEY")),
		pdns.WithServerID(os.Getenv("PDNS_SERVER_ID")),
	)
	if err != nil {
		panic(err)
	}
	zones, _, err := c.Zone.List(context.Background(), pdns.ZoneListOpts{})
	if err != nil {
		panic(err)
	}
	for _, z := range zones {
		fmt.Println(z.ID, z.Name, z.Kind)
	}
}

// A consumer can depend on only the method it needs.
type inventory interface {
	List(context.Context, pdns.ZoneListOpts) ([]pdns.Zone, *pdns.Response, error)
}

var _ inventory = (*pdns.ZoneClient)(nil)

type fakeInventory struct{}

func (fakeInventory) List(context.Context, pdns.ZoneListOpts) ([]pdns.Zone, *pdns.Response, error) {
	return []pdns.Zone{{ID: "opaque-id", Name: "example."}}, nil, nil
}

func Example_zoneList() {
	printNames := func(client inventory) {
		zones, _, err := client.List(context.Background(), pdns.ZoneListOpts{})
		if err != nil {
			panic(err)
		}
		for _, z := range zones {
			fmt.Println(z.Name)
		}
	}
	printNames(fakeInventory{})
	// Output: example.
}
