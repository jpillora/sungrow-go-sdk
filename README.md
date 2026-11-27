# Sungrow Go SDK

A standard-library Go client for the legacy iSolarCloud API. It provides typed plant, device, and telemetry calls alongside a catalog of 987 routes.

## Install

```sh
go get github.com/jpillora/sungrow-go-sdk/pkg/sungrow
```

## Use the SDK

Set `GOSUNGROW_USER` and `GOSUNGROW_PASSWORD` in the environment for this example. `GOSUNGROW_HOST` and `GOSUNGROW_APPKEY` can override the Australian gateway and the legacy application key.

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
        Host:     os.Getenv("GOSUNGROW_HOST"),
        AppKey:   os.Getenv("GOSUNGROW_APPKEY"),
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

```sh
go run ./cmd/gosungrow plants
go run ./cmd/gosungrow devices PLANT_ID
go run ./cmd/gosungrow detail PLANT_ID
```

## Generate endpoint code

Edit `pkg/sungrow/api.txt`, then run `go generate ./...`. Each `endpoint` line gives a Go name, route, and optional input and output types. Declare fields in `struct` blocks as indented `GoField GoType json_name` lines. The generator writes the routes, models, and typed methods to `pkg/sungrow/endpoints_gen.go`. [API catalog](pkg/sungrow/api.txt)

## License

Licensed under GNU GPL version 2. The legacy routes and models derive from MickMake’s GoSungrow v3.0.7. [License](LICENSE) · [GoSungrow](https://github.com/MickMake/GoSungrow/tree/v3.0.7)
