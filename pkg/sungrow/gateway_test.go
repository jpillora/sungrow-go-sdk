package sungrow

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jpillora/ipflare/loc"
)

func TestClosestGateway(t *testing.T) {
	for _, test := range []struct {
		location loc.Loc
		host     string
	}{
		{loc.Loc{Lat: -41.2924, Lon: 174.7787}, DefaultHost},     // Wellington
		{loc.Loc{Lat: 51.5074, Lon: -0.1278}, europeHost},        // London
		{loc.Loc{Lat: 35.6762, Lon: 139.6503}, chinaHost},        // Tokyo
		{loc.Loc{Lat: 1.3521, Lon: 103.8198}, internationalHost}, // Singapore
	} {
		if host := closestGateway(test.location); host != test.host {
			t.Errorf("closestGateway(%+v) = %q, want %q", test.location, host, test.host)
		}
	}
}

func TestLoginGatewayDefaults(t *testing.T) {
	ok := func(body string) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	}
	for _, test := range []struct {
		name, colo, override, want string
	}{
		{name: "nearest", colo: "FRA", want: europeHost},
		{name: "fallback", colo: "unknown", want: DefaultHost},
		{name: "override", colo: "FRA", override: chinaHost, want: chinaHost},
	} {
		t.Run(test.name, func(t *testing.T) {
			defaultClient := http.DefaultClient
			t.Cleanup(func() { http.DefaultClient = defaultClient })
			traced := false
			http.DefaultClient = &http.Client{Transport: gatewayTestTransport(func(request *http.Request) (*http.Response, error) {
				traced = true
				if request.URL.Host != "cloudflare.com" || request.URL.Path != "/cdn-cgi/trace" {
					t.Errorf("unexpected IPFlare request to %s", request.URL)
				}
				return ok("ip=192.0.2.1\ncolo=" + test.colo + "\n")
			})}
			loginClient := &http.Client{Transport: gatewayTestTransport(func(request *http.Request) (*http.Response, error) {
				if got := request.URL.String(); got != test.want+string(AppServiceLogin) {
					t.Errorf("login URL = %s, want %s%s", got, test.want, AppServiceLogin)
				}
				return ok(`{"result_code":"1","result_data":{"token":"test-token","user_id":"42"}}`)
			})}
			client, err := Login(context.Background(), Config{
				Host: test.override, Username: "test-user", Password: "test-password",
				HTTPClient: loginClient,
			})
			if err != nil {
				t.Fatal(err)
			}
			if client.appKey != defaultAppKey {
				t.Error("login did not use the built-in application key")
			}
			if traced != (test.override == "") {
				t.Errorf("IPFlare called = %t, want %t", traced, test.override == "")
			}
		})
	}
}

type gatewayTestTransport func(*http.Request) (*http.Response, error)

func (transport gatewayTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}
