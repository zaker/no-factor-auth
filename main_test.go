package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestRoutes(t *testing.T) {
	e := echo.New()
	setup(e)

	for _, tt := range []struct {
		path string
		want int
	}{
		{"/common/.well-known/openid-configuration", http.StatusOK},
		{"/common/discovery/keys", http.StatusOK},
		{"/common/oauth2/authorize", http.StatusFound},
		{"/common/oauth2/token", http.StatusBadRequest},
	} {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
