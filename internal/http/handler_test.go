package apphttp_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aleksandarbrajkovic/order-pack-calculator/internal/config"
	apphttp "github.com/aleksandarbrajkovic/order-pack-calculator/internal/http"
)

func TestIndexServesEmbeddedFrontend(t *testing.T) {
	t.Parallel()

	handler := newTestHandler(t, []int{250, 500, 1000, 2000, 5000})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	body := recorder.Body.String()
	expectedFragments := []string{
		`<div id="root"></div>`,
		`/static/app/assets/app.css`,
		`/static/app/assets/app.js`,
	}

	for _, fragment := range expectedFragments {
		if !strings.Contains(body, fragment) {
			t.Fatalf("expected index response to contain %q", fragment)
		}
	}
}

func TestPackSizesCanBeUpdatedAndReadBack(t *testing.T) {
	t.Parallel()

	handler := newTestHandler(t, []int{250, 500, 1000, 2000, 5000})

	updateRequest := httptest.NewRequest(http.MethodPut, "/api/pack-sizes", bytes.NewBufferString(`{"pack_sizes":[23,31,53]}`))
	updateRequest.Header.Set("Content-Type", "application/json")
	updateRecorder := httptest.NewRecorder()

	handler.ServeHTTP(updateRecorder, updateRequest)

	if updateRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", updateRecorder.Code)
	}

	getRecorder := httptest.NewRecorder()
	getRequest := httptest.NewRequest(http.MethodGet, "/api/pack-sizes", nil)
	handler.ServeHTTP(getRecorder, getRequest)

	if getRecorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", getRecorder.Code)
	}

	var payload struct {
		PackSizes []int `json:"pack_sizes"`
	}

	if err := json.Unmarshal(getRecorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	expected := []int{23, 31, 53}
	for index, size := range expected {
		if payload.PackSizes[index] != size {
			t.Fatalf("expected packSizes[%d] to be %d, got %d", index, size, payload.PackSizes[index])
		}
	}
}

func TestCalculateEndpointUsesCurrentPackSizes(t *testing.T) {
	t.Parallel()

	handler := newTestHandler(t, []int{23, 31, 53})

	request := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(`{"amount":500000}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", recorder.Code)
	}

	var payload struct {
		PackSizes []int `json:"pack_sizes"`
		Result    struct {
			TotalItems int `json:"total_items"`
			TotalPacks int `json:"total_packs"`
			Breakdown  []struct {
				Size     int `json:"size"`
				Quantity int `json:"quantity"`
			} `json:"breakdown"`
		} `json:"result"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if payload.Result.TotalItems != 500000 {
		t.Fatalf("expected total items 500000, got %d", payload.Result.TotalItems)
	}

	if payload.Result.TotalPacks != 9438 {
		t.Fatalf("expected total packs 9438, got %d", payload.Result.TotalPacks)
	}

	expected := map[int]int{
		53: 9429,
		31: 7,
		23: 2,
	}

	if len(payload.Result.Breakdown) != len(expected) {
		t.Fatalf("expected %d breakdown rows, got %d", len(expected), len(payload.Result.Breakdown))
	}

	for _, row := range payload.Result.Breakdown {
		if expected[row.Size] != row.Quantity {
			t.Fatalf("unexpected quantity for size %d: got %d want %d", row.Size, row.Quantity, expected[row.Size])
		}
	}
}

func TestCalculateEndpointRejectsBadJSON(t *testing.T) {
	t.Parallel()

	handler := newTestHandler(t, []int{250, 500})

	request := httptest.NewRequest(http.MethodPost, "/api/calculate", bytes.NewBufferString(`{"amount":"bad"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", recorder.Code)
	}
}

func newTestHandler(t *testing.T, packSizes []int) http.Handler {
	t.Helper()

	store, err := config.NewPackStore(packSizes)
	if err != nil {
		t.Fatalf("NewPackStore returned error: %v", err)
	}

	server, err := apphttp.NewServer(store)
	if err != nil {
		t.Fatalf("NewServer returned error: %v", err)
	}

	return server.Routes()
}
