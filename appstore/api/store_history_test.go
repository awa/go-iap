package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGetTransactionHistoryReusesFilters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("revision") == "" {
			fmt.Fprint(w, `{"hasMore":true,"revision":"next"}`)
			return
		}
		fmt.Fprint(w, `{"hasMore":false,"revision":"last"}`)
	}))
	t.Cleanup(srv.Close)
	cli := NewStoreClient(&StoreConfig{KeyContent: testPrivateKeyPEM(t), KeyID: "test", HostDebug: srv.URL})
	query := url.Values{"productId": {"product1"}}
	for _, id := range []string{"100", "200"} {
		pages, err := cli.GetTransactionHistory(context.Background(), id, &query)
		if err != nil || len(pages) != 2 {
			t.Fatalf("history for %s: got %d pages, err = %v; want 2 pages", id, len(pages), err)
		}
	}
}
