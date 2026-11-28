package sungrow

import (
	"context"
	"sync"
	"time"

	"github.com/jpillora/ipflare"
	"github.com/jpillora/ipflare/loc"
)

const (
	chinaHost         = "https://gateway.isolarcloud.com"
	europeHost        = "https://gateway.isolarcloud.eu"
	internationalHost = "https://gateway.isolarcloud.com.hk"
)

var gateways = [...]struct {
	host     string
	location loc.Loc
}{
	{DefaultHost, loc.Loc{Lat: -33.8688, Lon: 151.2093}},      // Sydney
	{europeHost, loc.Loc{Lat: 50.1109, Lon: 8.6821}},          // Frankfurt
	{chinaHost, loc.Loc{Lat: 30.2936, Lon: 120.1614}},         // Hangzhou
	{internationalHost, loc.Loc{Lat: 22.2783, Lon: 114.1747}}, // Hong Kong
}

func closestGateway(location loc.Loc) string {
	closest := gateways[0]
	distance := location.Distance(closest.location)
	for _, gateway := range gateways[1:] {
		if next := location.Distance(gateway.location); next < distance {
			closest, distance = gateway, next
		}
	}
	return closest.host
}

type gatewayLookup struct {
	done chan struct{}
	host string
}

var discovery struct {
	sync.Mutex
	pending *gatewayLookup
}

func discoverGateway(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if ctx.Err() != nil {
		return DefaultHost
	}

	// Share the IPFlare request while each login waits on its own deadline.
	discovery.Lock()
	lookup := discovery.pending
	if lookup == nil {
		lookup = &gatewayLookup{done: make(chan struct{})}
		discovery.pending = lookup
		go func() {
			location, err := ipflare.Loc()
			lookup.host = DefaultHost
			if err == nil {
				lookup.host = closestGateway(location)
			}
			discovery.Lock()
			discovery.pending = nil
			close(lookup.done)
			discovery.Unlock()
		}()
	}
	discovery.Unlock()

	select {
	case <-lookup.done:
		return lookup.host
	case <-ctx.Done():
		return DefaultHost
	}
}
