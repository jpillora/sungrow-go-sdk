package sungrow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestLegacyProtocol(t *testing.T) {
	const password = `m"<&test`
	const largePlantID = "9007199254740993"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected a JSON POST, got %s %s", r.Method, r.Header.Get("Content-Type"))
		}
		var body map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		want := map[string]any{"appkey": "test-app", "lang": "", "sys_code": "900", "token": "", "user_id": "", "valid_flag": ""}
		var response string
		switch r.URL.Path {
		case "/v1/userService/login":
			want["user_account"] = "test-user"
			want["user_password"] = password
			response = `{"result_code":"1","result_data":{"token":"test-token","user_id":"42"}}`
		case "/v1/powerStationService/getPsList":
			want["lang"], want["sys_code"], want["valid_flag"] = "_en_US", "200", "1,3"
			want["token"], want["user_id"] = "test-token", "42"
			response = `{"result_code":1,"result_data":{"pageList":[{"ps_id":"11"}]}}`
		case "/v1/devService/getDeviceList":
			want["lang"], want["sys_code"], want["valid_flag"] = "_en_US", "200", "1,3"
			want["token"], want["user_id"], want["ps_id"] = "test-token", "42", "11"
			response = `{"result_code":"1","result_data":{"pageList":[]}}`
		case "/v1/devService/queryDeviceList":
			want["lang"], want["sys_code"], want["valid_flag"] = "_en_US", "200", "1,3"
			want["token"], want["user_id"], want["ps_id"] = "test-token", "42", "11"
			response = `{"result_code":"E00003","result_msg":"er_token_login_invalid"}`
			if body["ps_id"] != "11" {
				want["ps_id"] = json.Number(largePlantID)
				response = `{"result_code":"1","result_data":{"pageList":[{"is_developer":"1","point_data":[{"point_id":13003,"value":"--"},{"point_id":"p13004","value":12.5}]}],"rowCount":"1"}}`
			}
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if !reflect.DeepEqual(body, want) {
			t.Errorf("%s request = %#v, want %#v", r.URL.Path, body, want)
		}
		fmt.Fprint(w, response)
	}))
	defer server.Close()

	ctx := context.Background()
	client, err := Login(ctx, Config{
		Host: server.URL, AppKey: "test-app", Username: "test-user",
		Password: password, HTTPClient: server.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	plants, err := client.Plants(ctx)
	if err != nil || string(plants) != `{"pageList":[{"ps_id":"11"}]}` {
		t.Fatalf("Plants() = %s, %v", plants, err)
	}
	params := map[string]any{"ps_id": "11", "token": "caller-token"}
	devices, err := client.Call(ctx, AppServiceGetDeviceList, params)
	if err != nil || string(devices) != `{"pageList":[]}` {
		t.Fatalf("Call(AppServiceGetDeviceList) = %s, %v", devices, err)
	}
	if params["token"] != "caller-token" {
		t.Fatal("Call modified the caller's parameters")
	}
	deviceData, err := client.AppServiceQueryDeviceList(ctx, AppServiceQueryDeviceListInput{PsId: largePlantID})
	if err != nil || deviceData.RowCount != "1" || len(deviceData.PageList) != 1 {
		t.Fatalf("typed device list = %#v, %v", deviceData, err)
	}
	device := deviceData.PageList[0]
	if !device.IsDeveloper || len(device.PointData) != 2 ||
		device.PointData[0].PointId != "13003" || device.PointData[0].Value != "--" ||
		device.PointData[1].PointId != "p13004" || device.PointData[1].Value != "12.5" {
		t.Fatalf("typed device points = %#v", device.PointData)
	}
	if _, err := client.Devices(ctx, "11"); !errors.Is(err, ErrSessionExpired) {
		t.Fatalf("Devices() error = %v, want ErrSessionExpired", err)
	}
}

func TestLoginRejectsRedirect(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/userService/login" {
			t.Error("login followed a redirect")
			return
		}
		http.Redirect(w, r, "/redirected", http.StatusTemporaryRedirect)
	}))
	defer server.Close()

	_, err := Login(context.Background(), Config{
		Host: server.URL, Username: "test-user", Password: "test-password",
		HTTPClient: server.Client(),
	})
	if err == nil || !strings.Contains(err.Error(), "HTTP 307") {
		t.Fatalf("Login() error = %v, want HTTP 307", err)
	}
}
