package restapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

func TestPublicHealthAndVersion(t *testing.T) {
	app := fiber.New()
	info := buildInfo{Service: "pipevid-backend", Version: "test", Commit: "abcdef", BuiltAt: "2026-12-04T00:00:00Z"}
	registerPublicRoutes(app, info)

	health, err := app.Test(httptest.NewRequest(http.MethodGet, "/healthz", nil))
	require.NoError(t, err)
	t.Cleanup(func() { _ = health.Body.Close() })
	require.Equal(t, http.StatusOK, health.StatusCode)

	version, err := app.Test(httptest.NewRequest(http.MethodGet, "/version", nil))
	require.NoError(t, err)
	t.Cleanup(func() { _ = version.Body.Close() })
	require.Equal(t, http.StatusOK, version.StatusCode)
	var body buildInfo
	require.NoError(t, json.NewDecoder(version.Body).Decode(&body))
	require.Equal(t, info, body)
}
