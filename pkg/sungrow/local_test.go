package sungrow

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"testing"
	"time"
)

func TestLocalTCPAddress(t *testing.T) {
	for _, test := range []struct{ address, want string }{
		{"inverter.local", "inverter.local:502"},
		{"192.0.2.1", "192.0.2.1:502"},
		{"192.0.2.1:1502", "192.0.2.1:1502"},
		{"2001:db8::1", "[2001:db8::1]:502"},
		{"[fe80::1%eth0]", "[fe80::1%eth0]:502"},
		{"[2001:db8::1]:1502", "[2001:db8::1]:1502"},
		{"", ""},
		{":502", ""},
		{"inverter.local:", ""},
		{"[2001:db8::1", ""},
	} {
		address, err := (LocalConfig{Address: test.address}).TCPAddress()
		if address != test.want || (err != nil) != (test.want == "") {
			t.Errorf("TCPAddress(%q) = %q, %v, want %q", test.address, address, err, test.want)
		}
	}
}

func TestLocalTelemetry(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	// Fixed wire packets cover the key exchange, encrypted function 4 requests,
	// and the low-word-first encoding of the active power response.
	serve := func(exchanges [][2]string) error {
		conn, err := listener.Accept()
		if err != nil {
			return err
		}
		defer conn.Close()
		if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return err
		}
		for _, exchange := range exchanges {
			want, _ := hex.DecodeString(exchange[0])
			request := make([]byte, len(want))
			if _, err := io.ReadFull(conn, request); err != nil {
				return err
			}
			if !bytes.Equal(request, want) {
				return fmt.Errorf("request = %x, want %x", request, want)
			}
			reply, _ := hex.DecodeString(exchange[1])
			if _, err := conn.Write(reply[:2]); err != nil {
				return err
			}
			if _, err := conn.Write(reply[2:]); err != nil {
				return err
			}
		}
		return nil
	}
	server := make(chan error, 1)
	go func() {
		if err := serve([][2]string{{
			"686800000006f7040ae70008",
			"686800000013f704100102030405060708090a0b0c0d0e0f10",
		}}); err != nil {
			server <- err
			return
		}
		server <- serve([][2]string{
			{"01000c04bbd25e5e5a5f2c6f82cbc64f324f07b3", "01000b052262389676558f81bd63b03427042093"},
			{"01000c0433611d9d52f453028292f47ead90ac78", "01000d03bfeaec1a4644b8a618aeb34883b78db8"},
		})
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := ConnectLocal(ctx, LocalConfig{Address: listener.Addr().String()})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	got, err := client.ReadTelemetry(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := (LocalTelemetry{ActivePowerWatts: 70196, DailyYieldKWh: 53.2}); got != want {
		t.Errorf("ReadTelemetry() = %+v, want %+v", got, want)
	}
	if err := <-server; err != nil {
		t.Fatal(err)
	}
}
