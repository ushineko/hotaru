package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/ushineko/hotaru/internal/api"
	"github.com/ushineko/hotaru/internal/cooler"
	"github.com/ushineko/hotaru/internal/cooler/coolertest"
	"github.com/ushineko/hotaru/internal/service"
)

// reset asks the route and returns the status and the body.
func reset(t *testing.T, svc *service.Service, name string) (int, *httptest.ResponseRecorder) {
	t.Helper()
	rec := httptest.NewRecorder()
	api.Handler(svc).ServeHTTP(rec, httptest.NewRequestWithContext(
		t.Context(), http.MethodPost, "/"+api.Version+"/devices/"+name+"/reset", nil))
	return rec.Code, rec
}

// A cooler that is reset and found again is a 200 that says it is back
// (spec 088, R1.2).
func TestAResetCoolerThatComesBackIsBack(t *testing.T) {
	svc := service.New(nil)
	dev := coolertest.NewResettable()
	dev.OnReset = func() { go svc.SetCooler(cooler.New(coolertest.NewResettable())) }
	svc.SetCooler(cooler.New(dev))

	code, rec := reset(t, svc, "fake%20cooler")

	require.Equal(t, http.StatusOK, code, rec.Body.String())
	var out api.ResetResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&out))
	assert.Equal(t, "fake cooler", out.Device)
	assert.True(t, out.Back)
	assert.Equal(t, "fake cooler is back (0.0 s).", out.Words())
}

// A cooler hotaru cannot reset is a 409, and an unknown name a 404 (R1.3).
func TestAResetThatCannotBeDoneSaysWhy(t *testing.T) {
	svc := service.New(nil)
	svc.SetCooler(fakeCooler{})

	code, rec := reset(t, svc, "fake%20cooler")
	assert.Equal(t, http.StatusConflict, code, rec.Body.String())

	code, rec = reset(t, svc, "nothing")
	assert.Equal(t, http.StatusNotFound, code, rec.Body.String())
}

// The answer for a cooler still being looked for says so rather than failing.
func TestTheWordsForACoolerNotBackYet(t *testing.T) {
	out := api.ResetResponse{Device: "NZXT Kraken Elite V2", Back: false, TookMS: 15000}
	assert.Equal(t, "NZXT Kraken Elite V2 was reset and has not come back yet; hotaru is still looking for it.", out.Words())
	out = api.ResetResponse{Device: "NZXT Kraken Elite V2", Back: true, TookMS: 1040}
	assert.Equal(t, "NZXT Kraken Elite V2 is back (1.0 s).", out.Words())
}
