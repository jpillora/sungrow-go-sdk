// Package sungrow reads Sungrow devices through iSolarCloud or local Modbus.
package sungrow

//go:generate go run ../../internal/genendpoints

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultHost is the Australian iSolarCloud gateway and the discovery fallback.
const DefaultHost = "https://augateway.isolarcloud.com"

// Android application key from https://github.com/MickMake/GoSungrow/pull/108.
const defaultAppKey = "ANDROIDE13EC118BD7892FE7AB5A3F20"

// ErrSessionExpired indicates that iSolarCloud requires a fresh login.
var ErrSessionExpired = errors.New("iSolarCloud session expired")

// CloudConfig contains the login parameters. An empty Host selects the nearest
// gateway with IPFlare. An empty AppKey uses the built-in legacy key.
type CloudConfig struct {
	Host       string
	AppKey     string
	Username   string
	Password   string
	HTTPClient *http.Client
}

// Config is an alias for CloudConfig for compatibility with existing callers.
type Config = CloudConfig

// Client holds an authenticated session and supports concurrent calls.
type Client struct {
	host   *url.URL
	http   *http.Client
	appKey string
	token  string
	userID string
}

// Login exchanges the username and password for a session token over HTTPS.
func Login(ctx context.Context, config CloudConfig) (*Client, error) {
	if config.Username == "" || config.Password == "" {
		return nil, errors.New("iSolarCloud username and password are required")
	}
	if config.Host == "" {
		config.Host = discoverGateway(ctx)
	}
	if config.AppKey == "" {
		config.AppKey = defaultAppKey
	}
	host, err := url.Parse(config.Host)
	if err != nil || host.Scheme != "https" || host.Hostname() == "" || host.User != nil ||
		host.RawQuery != "" || host.ForceQuery || host.Fragment != "" {
		return nil, errors.New("iSolarCloud host must be an HTTPS URL without credentials, query, or fragment")
	}

	httpClient := http.Client{Timeout: 15 * time.Second}
	if config.HTTPClient != nil {
		httpClient = *config.HTTPClient
	}
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	client := &Client{host: host, http: &httpClient, appKey: config.AppKey}
	data, err := client.requireResult(ctx, AppServiceLogin, map[string]any{
		"user_account":  config.Username,
		"user_password": config.Password,
	})
	if err != nil {
		return nil, fmt.Errorf("login at %s: %w", host.Host, err)
	}
	var session struct {
		Token  string      `json:"token"`
		UserID json.Number `json:"user_id"`
	}
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, errors.New("iSolarCloud returned invalid session data")
	}
	if session.Token == "" || session.UserID == "" {
		return nil, errors.New("iSolarCloud login response is missing the token or user ID")
	}
	client.token = session.Token
	client.userID = session.UserID.String()
	return client, nil
}

// Plants returns the plant list in the gateway's result_data format.
func (c *Client) Plants(ctx context.Context) (json.RawMessage, error) {
	return c.requireResult(ctx, AppServiceGetPsList, nil)
}

// Devices returns the devices and their data for a plant.
func (c *Client) Devices(ctx context.Context, plantID string) (json.RawMessage, error) {
	return c.readPlant(ctx, AppServiceQueryDeviceList, plantID)
}

// PlantDetail returns a plant's details and current readings.
func (c *Client) PlantDetail(ctx context.Context, plantID string) (json.RawMessage, error) {
	return c.readPlant(ctx, AppServiceGetPsDetail, plantID)
}

func (c *Client) readPlant(ctx context.Context, endpoint Endpoint, plantID string) (json.RawMessage, error) {
	if strings.TrimSpace(plantID) == "" {
		return nil, errors.New("iSolarCloud plant ID is required")
	}
	return c.requireResult(ctx, endpoint, map[string]any{"ps_id": plantID})
}

func (c *Client) requireResult(ctx context.Context, endpoint Endpoint, params map[string]any) (json.RawMessage, error) {
	data, err := c.Call(ctx, endpoint, params)
	if err == nil && data == nil {
		return nil, fmt.Errorf("iSolarCloud %s: missing result_data", endpoint)
	}
	return data, err
}

func callTyped[Output any](ctx context.Context, client *Client, endpoint Endpoint, input any) (Output, error) {
	var result Output
	var params map[string]any
	if input != nil {
		body, err := json.Marshal(input)
		if err != nil {
			return result, fmt.Errorf("iSolarCloud %s: encode input: %w", endpoint, err)
		}
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.UseNumber()
		if err := decoder.Decode(&params); err != nil {
			return result, fmt.Errorf("iSolarCloud %s: decode input: %w", endpoint, err)
		}
	}
	data, err := client.Call(ctx, endpoint, params)
	if err != nil || data == nil {
		return result, err
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("iSolarCloud %s: decode output: %w", endpoint, err)
	}
	return result, nil
}

// Endpoint is a JSON POST path on the legacy iSolarCloud gateway.
type Endpoint string

// Call posts params to an endpoint and returns its result_data, when supplied.
// The client sets the common session fields. Use Login to establish a session.
func (c *Client) Call(ctx context.Context, endpoint Endpoint, params map[string]any) (json.RawMessage, error) {
	if c == nil || c.host == nil {
		return nil, errors.New("iSolarCloud client must be created with Login")
	}
	route := string(endpoint)
	if !strings.HasPrefix(route, "/") || strings.HasPrefix(route, "//") || strings.ContainsAny(route, "?#") {
		return nil, errors.New("iSolarCloud endpoint must be a path on the configured gateway")
	}
	payload := make(map[string]any, len(params)+6)
	for key, value := range params {
		payload[key] = value
	}
	payload["appkey"] = c.appKey
	payload["lang"] = ""
	payload["sys_code"] = "900"
	payload["token"] = ""
	payload["user_id"] = ""
	payload["valid_flag"] = ""
	if endpoint != AppServiceLogin {
		payload["lang"] = "_en_US"
		payload["sys_code"] = "200"
		payload["token"] = c.token
		payload["user_id"] = c.userID
		payload["valid_flag"] = "1,3"
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("iSolarCloud %s: encode request: %w", endpoint, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.host.JoinPath(route).String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("iSolarCloud %s: %w", endpoint, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusUnauthorized && endpoint != AppServiceLogin {
		return nil, fmt.Errorf("iSolarCloud %s: HTTP 401: %w", endpoint, ErrSessionExpired)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("iSolarCloud %s: HTTP %s", endpoint, response.Status)
	}

	var result struct {
		Code    json.RawMessage `json:"result_code"`
		Message string          `json:"result_msg"`
		Data    json.RawMessage `json:"result_data"`
	}
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("iSolarCloud %s: decode response: %w", endpoint, err)
	}
	var code string
	if err := json.Unmarshal(result.Code, &code); err != nil {
		code = string(result.Code)
	}
	if result.Message == "er_token_login_invalid" || code == "E00003" {
		return nil, fmt.Errorf("iSolarCloud %s: %w", endpoint, ErrSessionExpired)
	}
	if code != "1" {
		return nil, fmt.Errorf("iSolarCloud %s: result code %q", endpoint, code)
	}
	return result.Data, nil
}
