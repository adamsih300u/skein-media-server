package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/adamsih300u/skein/internal/httpserver"
	"github.com/adamsih300u/skein/internal/roles"
	"github.com/adamsih300u/skein/internal/services"
)

func TestHandlerByRole(t *testing.T) {
	cases := []struct {
		target string
		path   string
		want   int
	}{
		{"all", "/healthz", http.StatusOK},
		{"all", "/api/v1/system/info", http.StatusOK},
		{"all", "/System/Info/Public", http.StatusOK},
		{"all", "/", http.StatusFound},
		{"transcode", "/healthz", http.StatusOK},
		{"transcode", "/api/v1/system/info", http.StatusNotFound},
	}
	for _, tc := range cases {
		set, err := roles.Parse(tc.target)
		if err != nil {
			t.Fatal(err)
		}
		h := newHandler(services.Services{Info: httpserver.ServerInfo{ID: "0123456789abcdef0123456789abcdef", Name: "t", Roles: set}})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("target=%s %s: status %d, want %d", tc.target, tc.path, rec.Code, tc.want)
		}
	}
}
