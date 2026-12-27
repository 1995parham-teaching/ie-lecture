package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedirect(t *testing.T) {
	store := NewStore()
	store.Add("godoc", "https://go.dev/doc")

	rec := httptest.NewRecorder()
	newMux(store).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/godoc", nil))

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}
	if link, _ := store.Visit("godoc"); link.Hits != 2 {
		t.Fatalf("hits = %d, want 2", link.Hits)
	}
}
