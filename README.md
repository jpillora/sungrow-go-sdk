# Sungrow Go SDK

A Go client for the legacy iSolarCloud API. It provides typed plant, device, and telemetry calls alongside a catalog of 987 routes.

## Install

```sh
go get github.com/jpillora/sungrow-go-sdk/pkg/sungrow
```

## Use the SDK

Set `GOSUNGROW_USER` and `GOSUNGROW_PASSWORD` in the environment for this example. The SDK uses a built-in Android application key. Set `Config.AppKey` to override it.

With an empty `Config.Host`, IPFlare looks up the Cloudflare point of presence for the connection. The SDK picks the closest iSolarCloud gateway among Sydney, Frankfurt, Hangzhou, and Hong Kong. It falls back to the Australian gateway when the lookup fails or times out. Set `Config.Host` to choose a specific gateway. [IPFlare](https://github.com/jpillora/ipflare)

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/jpillora/sungrow-go-sdk/pkg/sungrow"
)

func main() {
    ctx := context.Background()
    client, err := sungrow.Login(ctx, sungrow.Config{
        Username: os.Getenv("GOSUNGROW_USER"),
        Password: os.Getenv("GOSUNGROW_PASSWORD"),
    })
    if err != nil {
        log.Fatal(err)
    }

    plants, err := client.AppServiceGetPsList(ctx)
    if err != nil {
        log.Fatal(err)
    }
    for _, plant := range plants.PageList {
        devices, err := client.AppServiceGetDeviceList(ctx, sungrow.AppServiceGetDeviceListInput{
            PsId: plant.PsId,
        })
        if err != nil {
            log.Fatal(err)
        }
        fmt.Printf("%s has %d devices\n", plant.PsName, len(devices.PageList))
    }
}
```

The typed methods decode `result_data` into Go structs. `Client.Call` accepts an endpoint constant and a map of JSON fields for direct access to the gateway response. Use `errors.Is(err, sungrow.ErrSessionExpired)` to detect when to sign in again.

## Authentication

The legacy login sends the account, original password, and application key as JSON over HTTPS to `/v1/userService/login`. TLS encrypts the connection. The SDK keeps the returned token and user ID in memory and sends them with subsequent calls. Sungrow also publishes a separately credentialed developer API. [Sungrow Developer Portal](https://developer-api.isolarcloud.com/)

## Command line

`GOSUNGROW_HOST` and `GOSUNGROW_APPKEY` override the CLI defaults.
The CLI prints the gateway's JSON with its original units. In `devices` output,
read each `point_data` entry's `value` together with its `unit`. For example,
466 W of active power is 0.466 kW. Daily yield is energy measured in kWh.

```sh
go run ./cmd/gosungrow plants
go run ./cmd/gosungrow devices PLANT_ID
go run ./cmd/gosungrow detail PLANT_ID
```

## Generate endpoint code

Edit `pkg/sungrow/api.txt`, then run `go generate ./...`. Each `endpoint` line gives a Go name, route, and optional input and output types. Declare fields in `struct` blocks as indented `GoField GoType json_name` lines. The generator writes the routes, models, and typed methods to `pkg/sungrow/endpoints_gen.go`. [API catalog](pkg/sungrow/api.txt)

## License

Licensed under GNU GPL version 2. The legacy routes and models derive from MickMake’s GoSungrow v3.0.7. [License](LICENSE) · [GoSungrow](https://github.com/MickMake/GoSungrow/tree/v3.0.7)
