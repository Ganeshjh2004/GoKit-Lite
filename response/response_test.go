package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSuccess(t *testing.T) {
	resp := Success("hello")

	if !resp.Success {
		t.Errorf("expected success=true")
	}

	if resp.Message != "success" {
		t.Errorf("expected success message")
	}

	if resp.Data != "hello" {
		t.Errorf("unexpected data")
	}
}

func TestError(t *testing.T) {
	resp := Error("not found")

	if resp.Success {
		t.Errorf("expected success=false")
	}

	if resp.Message != "not found" {
		t.Errorf("unexpected message")
	}
}

func TestWriteJSON(t *testing.T) {
	rr := httptest.NewRecorder()
	resp := Success("testdata")
	WriteJSON(rr, http.StatusCreated, resp)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}
	if rr.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected application/json content type")
	}

	var parsed Response
	if err := json.NewDecoder(rr.Body).Decode(&parsed); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !parsed.Success || parsed.Data != "testdata" {
		t.Errorf("unexpected response body: %+v", parsed)
	}
}

func TestWriteSuccess(t *testing.T) {
	rr := httptest.NewRecorder()
	WriteSuccess(rr, "testdata")

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var parsed Response
	if err := json.NewDecoder(rr.Body).Decode(&parsed); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !parsed.Success || parsed.Data != "testdata" {
		t.Errorf("unexpected response body: %+v", parsed)
	}
}

func TestWriteError(t *testing.T) {
	rr := httptest.NewRecorder()
	WriteError(rr, "not found", http.StatusNotFound)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rr.Code)
	}

	var parsed Response
	if err := json.NewDecoder(rr.Body).Decode(&parsed); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if parsed.Success || parsed.Message != "not found" {
		t.Errorf("unexpected response body: %+v", parsed)
	}
}
