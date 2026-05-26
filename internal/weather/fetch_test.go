package weather

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchAndUnmarshalRetriesTransientHTTPStatus(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		if requestCount == 1 {
			http.Error(w, "bad gateway", http.StatusBadGateway)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer server.Close()

	var got struct {
		OK bool `json:"ok"`
	}

	got, err := fetchAndUnmarshal[struct {
		OK bool `json:"ok"`
	}](server.URL)
	if err != nil {
		t.Fatalf("fetchAndUnmarshal returned error: %v", err)
	}

	if !got.OK {
		t.Fatal("decoded response OK = false, want true")
	}

	if requestCount != 2 {
		t.Fatalf("request count = %d, want 2", requestCount)
	}
}

func TestFetchAndUnmarshalDoesNotRetryClientError(t *testing.T) {
	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer server.Close()

	_, err := fetchAndUnmarshal[struct{}](server.URL)
	if err == nil {
		t.Fatal("fetchAndUnmarshal returned nil error, want error")
	}

	if requestCount != 1 {
		t.Fatalf("request count = %d, want 1", requestCount)
	}
}
