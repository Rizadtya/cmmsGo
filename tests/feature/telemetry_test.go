package feature_test

import (
	"bufio"
	"os"
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// telemetryTraced swaps the OTLP exporter for an in-memory one so the test
// can read every span as it ends. go.opentelemetry.io/otel/sdk is already in
// go.mod through go.laravel.com, so this adds no dependency.
func telemetryTraced(exporter *tracetest.InMemoryExporter) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.TracerProvider = sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	})
}

func telemetryNamed(spans tracetest.SpanStubs, name string) []tracetest.SpanStub {
	var found []tracetest.SpanStub
	for _, span := range spans {
		if span.Name == name {
			found = append(found, span)
		}
	}
	return found
}

func telemetryAttrKeys(span tracetest.SpanStub) []string {
	keys := make([]string, 0, len(span.Attributes))
	for _, kv := range span.Attributes {
		keys = append(keys, string(kv.Key))
	}
	slices.Sort(keys)
	return keys
}

func telemetryAttr(span tracetest.SpanStub, key string) (attribute.Value, bool) {
	for _, kv := range span.Attributes {
		if string(kv.Key) == key {
			return kv.Value, true
		}
	}
	return attribute.Value{}, false
}

func telemetryAssertNoPersonalData(t *testing.T, span tracetest.SpanStub, user models.User) {
	t.Helper()
	for _, kv := range span.Attributes {
		value := kv.Value.Emit()
		if strings.Contains(value, user.Email) || strings.Contains(value, user.Name) ||
			strings.Contains(string(kv.Key), "email") || strings.Contains(string(kv.Key), "name") {
			t.Errorf("span %q carries personal data in %s=%q", span.Name, kv.Key, value)
		}
	}
}

func telemetryServerSpans(spans tracetest.SpanStubs) int {
	count := 0
	for _, span := range spans {
		if span.SpanKind == trace.SpanKindServer {
			count++
		}
	}
	return count
}

// telemetryIsDescendant reports whether child sits beneath ancestor in the
// same trace, following parent links through the exported spans.
func telemetryIsDescendant(spans tracetest.SpanStubs, child, ancestor tracetest.SpanStub) bool {
	byID := map[string]tracetest.SpanStub{}
	for _, span := range spans {
		byID[span.SpanContext.SpanID().String()] = span
	}
	current := child
	for current.Parent.IsValid() {
		if current.Parent.SpanID() == ancestor.SpanContext.SpanID() {
			return current.Parent.TraceID() == ancestor.SpanContext.TraceID()
		}
		next, ok := byID[current.Parent.SpanID().String()]
		if !ok {
			return false
		}
		current = next
	}
	return false
}

// telemetryAssertResponses checks the statuses both a traced and an untraced
// application must return, so the middleware never changes a response.
func telemetryAssertResponses(client *laraveltest.Client, user *models.User) {
	client.Get("/login").AssertOK()
	client.Get("/dashboard").AssertRedirect("/login").AssertGuest()

	signedIn := client.ActingAs(user)
	signedIn.Get("/dashboard").AssertOK()
	signedIn.Get("/login").AssertRedirect("/dashboard")
	signedIn.Post("/locations", locForm("Gedung Telemetri", "TEL-1", "building", 0)).AssertRedirect("/locations")
}

func TestTelemetryDisabledSDKKeepsResponsesUnchanged(t *testing.T) {
	// tests.New sets OTEL_SDK_DISABLED=true, so no tracer exists and the
	// middleware and RecordActivity must run without one.
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))

	telemetryAssertResponses(client, &admin)

	client.AssertDatabaseCount("activity_logs", 1)
}

func TestTelemetryRecordsUserSpansWithoutPersonalData(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	client := tests.New(t, telemetryTraced(exporter))
	admin := client.Create(factories.User.State(factories.AsAdmin))

	t.Run("guest requests open no cmms.request span", func(t *testing.T) {
		exporter.Reset()
		client.Get("/login").AssertOK()
		client.Get("/dashboard").AssertRedirect("/login")

		spans := exporter.GetSpans()
		if len(spans) == 0 {
			t.Fatal("no spans were exported; the in-memory tracer is not active")
		}
		if got := telemetryNamed(spans, "cmms.request"); len(got) != 0 {
			t.Errorf("guest requests produced %d cmms.request spans, want 0", len(got))
		}
	})

	t.Run("responses match the untraced application", func(t *testing.T) {
		exporter.Reset()
		telemetryAssertResponses(client, &admin)
	})

	t.Run("cmms.request carries only user id and role", func(t *testing.T) {
		exporter.Reset()
		client.ActingAs(&admin).Get("/dashboard").AssertOK()

		requests := telemetryNamed(exporter.GetSpans(), "cmms.request")
		if len(requests) != 1 {
			t.Fatalf("got %d cmms.request spans for one request, want 1", len(requests))
		}
		span := requests[0]
		if keys := telemetryAttrKeys(span); !slices.Equal(keys, []string{"user.id", "user.role"}) {
			t.Errorf("cmms.request attributes are %v, want [user.id user.role]", keys)
		}
		if id, _ := telemetryAttr(span, "user.id"); id.AsInt64() != admin.ID {
			t.Errorf("user.id is %v, want %d", id.Emit(), admin.ID)
		}
		if role, _ := telemetryAttr(span, "user.role"); role.AsString() != "admin" {
			t.Errorf("user.role is %q, want admin", role.Emit())
		}
		telemetryAssertNoPersonalData(t, span, admin)
	})

	t.Run("activity.record is a child of cmms.request", func(t *testing.T) {
		exporter.Reset()
		client.ActingAs(&admin).
			Post("/locations", locForm("Gedung Jejak", "TEL-2", "building", 0)).
			AssertRedirect("/locations")
		stored, err := model.Query[models.Location]().WhereEq("code", "TEL-2").First(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		spans := exporter.GetSpans()
		requests := telemetryNamed(spans, "cmms.request")
		records := telemetryNamed(spans, "activity.record")
		if len(records) != 1 {
			t.Fatalf("got %d activity.record spans, want 1", len(records))
		}
		record := records[0]
		// One authenticated action can span more than one HTTP request, so
		// expect one cmms.request per server span and exactly one parent.
		if servers := telemetryServerSpans(spans); len(requests) != servers {
			t.Errorf("got %d cmms.request spans for %d authenticated requests, want one each", len(requests), servers)
		}
		var parents []tracetest.SpanStub
		for _, request := range requests {
			if telemetryIsDescendant(spans, record, request) {
				parents = append(parents, request)
			}
		}
		if len(parents) != 1 {
			t.Fatalf("activity.record sits beneath %d cmms.request spans, want 1", len(parents))
		}
		request := parents[0]

		want := []string{"activity.action", "activity.entity_id", "activity.entity_type"}
		if keys := telemetryAttrKeys(record); !slices.Equal(keys, want) {
			t.Errorf("activity.record attributes are %v, want %v", keys, want)
		}
		if action, _ := telemetryAttr(record, "activity.action"); action.AsString() != "created" {
			t.Errorf("activity.action is %q, want created", action.Emit())
		}
		if entity, _ := telemetryAttr(record, "activity.entity_type"); entity.AsString() != "location" {
			t.Errorf("activity.entity_type is %q, want location", entity.Emit())
		}
		if id, _ := telemetryAttr(record, "activity.entity_id"); id.AsInt64() != stored.ID {
			t.Errorf("activity.entity_id is %v, want %d", id.Emit(), stored.ID)
		}
		telemetryAssertNoPersonalData(t, record, admin)
		telemetryAssertNoPersonalData(t, request, admin)
	})
}

func TestTelemetryEnvExampleDocumentsOTELSettingsAsComments(t *testing.T) {
	file, err := os.Open("../../.env.example")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	want := map[string]bool{
		"OTEL_SERVICE_NAME=":           false,
		"OTEL_EXPORTER_OTLP_ENDPOINT=": false,
		"OTEL_TRACES_SAMPLER=":         false,
	}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		for key := range want {
			if strings.HasPrefix(line, key) {
				t.Errorf(".env.example enables %q; it must stay commented out", line)
			}
			if strings.HasPrefix(line, "#") && strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(line, "#")), key) {
				want[key] = true
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	for key, found := range want {
		if !found {
			t.Errorf(".env.example has no commented %s line", strings.TrimSuffix(key, "="))
		}
	}
}
