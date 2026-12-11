package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"

	"github.com/jpillora/sungrow-go-sdk/pkg/sungrow"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	const usage = "usage: gosungrow plants | devices PLANT_ID | detail PLANT_ID"
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(usage)
		return nil
	}
	switch {
	case len(args) == 1 && args[0] == "plants":
	case len(args) == 2 && (args[0] == "devices" || args[0] == "detail"):
	default:
		return errors.New(usage)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client, err := sungrow.Login(ctx, sungrow.CloudConfig{
		Host:     os.Getenv("GOSUNGROW_HOST"),
		AppKey:   os.Getenv("GOSUNGROW_APPKEY"),
		Username: os.Getenv("GOSUNGROW_USER"),
		Password: os.Getenv("GOSUNGROW_PASSWORD"),
	})
	if err != nil {
		return err
	}

	var data json.RawMessage
	switch args[0] {
	case "plants":
		data, err = client.Plants(ctx)
	case "devices":
		data, err = client.Devices(ctx, args[1])
	case "detail":
		data, err = client.PlantDetail(ctx, args[1])
	}
	if err != nil {
		return err
	}
	output := json.NewEncoder(os.Stdout)
	output.SetIndent("", "  ")
	return output.Encode(data)
}
