package feature

import (
	"net/http"
	"testing"

	"app/tests"
)

func TestMaintenanceGenerationCronRequiresConfiguredBearerSecret(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/cron/pm-generate").AssertUnauthorized()
	client.WithHeader("Authorization", "Bearer wrong").GetJSON("/api/cron/pm-generate").AssertUnauthorized()
	client.WithHeader("Authorization", "Bearer test-cron-secret").GetJSON("/api/cron/pm-generate").
		AssertStatus(http.StatusOK).
		AssertJSON(map[string]int{"generated": 0, "deactivated": 0, "failed": 0})
}
