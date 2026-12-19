package transport

import (
	"go-bid/internal/application"
	"go-bid/internal/memory"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	h := Routes(application.Service{Repo: memory.New(), ID: func() string { return "x" }, Now: func() time.Time { return time.Unix(1, 0) }})
	for _, tc := range []struct {
		path   string
		body   string
		status int
	}{
		{"/auctions", `{}`, 400},
		{"/auctions", `{"seller":"s","title":"Book","minimum_cents":1500,"deadline":"2030-01-01T00:00:00Z"}`, 201},
		{"/auctions/x/bids", `{"bidder":"s","cents":2000}`, 403},
		{"/auctions/x/bids", `{"bidder":"b","cents":2000}`, 204},
		{"/auctions/x/bids", `{"bidder":"c","cents":1500}`, 409},
		{"/auctions/x", "", 200},
		{"/auctions/missing", "", 404},
	} {
		method := "POST"
		if tc.body == "" {
			method = "GET"
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, tc.path, strings.NewReader(tc.body)))
		if w.Code != tc.status {
			t.Fatal(tc, w.Code, w.Body)
		}
		if tc.status == 200 && !strings.Contains(w.Body.String(), `"cents":2000`) {
			t.Fatal(w.Body)
		}
	}
}
