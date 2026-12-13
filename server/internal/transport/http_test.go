package transport

import (
	"net/http/httptest"
	"testing"

	"github.com/Pavio6/JM_music/server/internal/app"
)

func TestSiteBoundaryBeforeDatabaseAccess(t *testing.T) {
	for _, tc := range []struct {
		admin        bool
		method, path string
		status       int
	}{
		{false, "POST", "/admin/sessions", 403}, {false, "GET", "/admin/songs", 403}, {false, "POST", "/uploads", 403}, {true, "POST", "/sessions", 403}, {false, "GET", "/me", 401}, {true, "GET", "/me", 401}, {false, "PUT", "/me/queue", 403},
	} {
		rr := httptest.NewRecorder()
		Router(app.Resources{}, tc.admin).ServeHTTP(rr, httptest.NewRequest(tc.method, "/api/v1"+tc.path, nil))
		if rr.Code != tc.status {
			t.Errorf("%s %s: %d", tc.method, tc.path, rr.Code)
		}
	}
}
