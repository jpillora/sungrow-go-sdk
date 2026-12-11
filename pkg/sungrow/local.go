package sungrow

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strings"
	"time"
)

// LocalConfig contains the connection parameters for Sungrow encrypted Modbus.
type LocalConfig struct {
	Address string        // Host or host:port. The default port is 502.
	UnitID  uint8         // Modbus unit ID. Zero selects the default of 1.
	Timeout time.Duration // Connect and per-request timeout. Zero selects five seconds.
}

// TCPAddress returns the address with an explicit port, defaulting to 502.
func (config LocalConfig) TCPAddress() (string, error) {
	address := config.Address
	if host, port, err := net.SplitHostPort(address); err == nil && host != "" && port != "" {
		return address, nil
	}
	if address != "" && !strings.ContainsAny(address, ":[]/ \t\r\n") {
		return net.JoinHostPort(address, "502"), nil
	}
	host := address
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if ip, err := netip.ParseAddr(host); err == nil && ip.Is6() {
		return net.JoinHostPort(host, "502"), nil
	}
	return "", errors.New("local Sungrow address must be a host or host:port")
}

// LocalClient reads input registers over an encrypted Sungrow Modbus connection.
// Close it when finished. Connect again after a transport error.
type LocalClient struct {
	conn    net.Conn
	cipher  cipher.Block
	unitID  uint8
	timeout time.Duration
	busy    chan struct{}
}

// ConnectLocal negotiates encryption and opens a read-only Modbus client.
// The context controls connection setup. Each read takes its own context.
func ConnectLocal(ctx context.Context, config LocalConfig) (*LocalClient, error) {
	address, err := config.TCPAddress()
	if err != nil {
		return nil, err
	}
	if config.Timeout < 0 {
		return nil, errors.New("local Sungrow timeout must be nonnegative")
	}
	if config.Timeout == 0 {
		config.Timeout = 5 * time.Second
	}
	if config.UnitID == 0 {
		config.UnitID = 1
	}
	ctx, cancel := context.WithTimeout(ctx, config.Timeout)
	defer cancel()
	block, err := negotiateLocalCipher(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("negotiate Sungrow Modbus at %s: %w", address, err)
	}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, fmt.Errorf("connect Sungrow Modbus: %w", err)
	}
	return &LocalClient{
		conn: conn, cipher: block, unitID: config.UnitID, timeout: config.Timeout,
		busy: make(chan struct{}, 1),
	}, nil
}

// Close closes the connection and interrupts pending reads.
func (c *LocalClient) Close() error {
	return c.conn.Close()
}

// LocalTelemetry contains the current output and today's energy yield for a
// Sungrow grid-connected string inverter such as the SG8K-D.
type LocalTelemetry struct {
	ActivePowerWatts uint32
	DailyYieldKWh    float64
}

// ReadTelemetry reads current active power and today's energy yield.
func (c *LocalClient) ReadTelemetry(ctx context.Context) (LocalTelemetry, error) {
	daily, err := c.ReadInputRegisters(ctx, 5002, 1) // Sungrow register 5003.
	if err != nil {
		return LocalTelemetry{}, fmt.Errorf("read Sungrow daily yield: %w", err)
	}
	power, err := c.ReadInputRegisters(ctx, 5030, 2) // Sungrow registers 5031 and 5032.
	if err != nil {
		return LocalTelemetry{}, fmt.Errorf("read Sungrow active power: %w", err)
	}
	watts := uint32(power[0]) | uint32(power[1])<<16
	if daily[0] == 0xffff || watts == 0xffffffff {
		return LocalTelemetry{}, errors.New("Sungrow telemetry is unavailable")
	}
	return LocalTelemetry{ActivePowerWatts: watts, DailyYieldKWh: float64(daily[0]) / 10}, nil
}

// ReadInputRegisters reads up to 123 registers with Modbus function 4. Address
// is the zero-based wire address, one less than Sungrow's published register.
func (c *LocalClient) ReadInputRegisters(ctx context.Context, address, count uint16) ([]uint16, error) {
	// The encrypted transport uses one byte for the response length.
	if count == 0 || count > 123 || uint32(address)+uint32(count) > 1<<16 {
		return nil, errors.New("invalid Sungrow Modbus register range")
	}
	select {
	case c.busy <- struct{}{}:
		defer func() { <-c.busy }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	request := [16]byte{0x68, 0x68, 0, 0, 0, 6, c.unitID, 4, 0, 0, 0, 0, 0xff, 0xff, 0xff, 0xff}
	binary.BigEndian.PutUint16(request[8:10], address)
	binary.BigEndian.PutUint16(request[10:12], count)
	packet := [20]byte{1, 0, 12, 4}
	c.cipher.Encrypt(packet[4:], request[:])
	var reply []byte
	err := exchangeLocal(ctx, c.conn, packet[:], func() error {
		var err error
		reply, err = c.readReply()
		return err
	})
	if err != nil {
		c.conn.Close() // A partial exchange leaves the stream out of sync.
		return nil, fmt.Errorf("read Sungrow Modbus registers: %w", err)
	}
	if !bytes.Equal(reply[:4], []byte{0x68, 0x68, 0, 0}) ||
		int(binary.BigEndian.Uint16(reply[4:6])) != len(reply)-6 || reply[6] != c.unitID {
		return nil, errors.New("invalid Sungrow Modbus response header")
	}
	if reply[7] == 0x84 && len(reply) == 9 {
		return nil, fmt.Errorf("Sungrow Modbus exception 0x%02x", reply[8])
	}
	if reply[7] != 4 || int(reply[8]) != int(count)*2 || len(reply) != 9+int(count)*2 {
		return nil, errors.New("invalid Sungrow Modbus register response")
	}
	registers := make([]uint16, count)
	for i := range registers {
		registers[i] = binary.BigEndian.Uint16(reply[9+2*i:])
	}
	return registers, nil
}

func (c *LocalClient) readReply() ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(c.conn, header[:]); err != nil {
		return nil, err
	}
	size, padding := int(header[2]), int(header[3])
	if header[0] != 1 || header[1] != 0 || size < 9 || padding > aes.BlockSize || (size+padding)%aes.BlockSize != 0 {
		return nil, errors.New("invalid Sungrow encrypted frame header")
	}
	packet := make([]byte, size+padding)
	if _, err := io.ReadFull(c.conn, packet); err != nil {
		return nil, err
	}
	for i := 0; i < len(packet); i += aes.BlockSize {
		block := packet[i : i+aes.BlockSize]
		c.cipher.Decrypt(block, block)
	}
	return packet[:size], nil
}

func negotiateLocalCipher(ctx context.Context, address string) (cipher.Block, error) {
	// Device unit 247, input register 2792, eight registers of key material.
	request := []byte{0x68, 0x68, 0, 0, 0, 6, 247, 4, 0x0a, 0xe7, 0, 8}
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	var reply [25]byte
	if err := exchangeLocal(ctx, conn, request, func() error {
		_, err := io.ReadFull(conn, reply[:])
		return err
	}); err != nil {
		return nil, err
	}
	if !bytes.Equal(reply[:9], []byte{0x68, 0x68, 0, 0, 0, 19, 247, 4, 16}) {
		return nil, errors.New("invalid Sungrow key response")
	}
	key := reply[9:]
	if bytes.Equal(key, make([]byte, aes.BlockSize)) || bytes.Equal(key, bytes.Repeat([]byte{0xff}, aes.BlockSize)) {
		return nil, errors.New("device did not offer Sungrow Modbus encryption")
	}
	// Fixed protocol key documented by rpvelloso/Sungrow-Modbus.
	const protocolKey = "Grow#0*2Sun68CbE"
	for i := range key {
		key[i] ^= protocolKey[i]
	}
	return aes.NewCipher(key)
}

// Both callers supply a context with a deadline. The watcher also interrupts
// socket I/O when the caller cancels before that deadline.
func exchangeLocal(ctx context.Context, conn net.Conn, request []byte, read func() error) error {
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		select {
		case <-ctx.Done():
			conn.SetDeadline(time.Now())
		case <-done:
		}
	}()
	defer func() {
		close(done)
		<-stopped
	}()
	_, err := conn.Write(request)
	if err == nil {
		err = read()
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}
