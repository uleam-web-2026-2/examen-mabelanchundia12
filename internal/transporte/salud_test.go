package transporte

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSaludResponde200(t *testing.T) {
	w := httptest.NewRecorder()
	Salud(w, httptest.NewRequest(http.MethodGet, "/salud", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"estado":"ok"`) {
		t.Errorf("llegó %d %s", w.Code, w.Body.String())
	}
}
