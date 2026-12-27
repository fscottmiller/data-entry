package main

import (
	"data-entry-app/db"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type apiResponse struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// setup points HOME at a temp dir so each test gets a fresh database.
func setup(t *testing.T) *fiber.App {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	database, err := db.InitDB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	return newApp()
}

func do(t *testing.T, app *fiber.App, method, path, body string, mutate ...func(*http.Request)) (int, []byte) {
	t.Helper()
	req := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(body))
	req.RequestURI = "" // send an origin-form request line with a Host header, like a browser
	req.Header.Set("Content-Type", "application/json")
	for _, m := range mutate {
		m(req)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func data[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var r apiResponse
	var v T
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatalf("bad response %s: %v", raw, err)
	}
	if err := json.Unmarshal(r.Data, &v); err != nil {
		t.Fatalf("bad data %s: %v", r.Data, err)
	}
	return v
}

func jsonBody(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

const taskSchema = `{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`

func createSchema(t *testing.T, app *fiber.App) string {
	t.Helper()
	code, raw := do(t, app, "POST", "/api/schemas", jsonBody(map[string]string{"name": "Task", "schema": taskSchema}))
	if code != fiber.StatusCreated {
		t.Fatalf("create schema: %d %s", code, raw)
	}
	return data[struct{ ID string }](t, raw).ID
}

func createObject(t *testing.T, app *fiber.App, schemaID, name string) (int, string) {
	t.Helper()
	code, raw := do(t, app, "POST", "/api/objects", jsonBody(map[string]string{
		"schema_id": schemaID,
		"data":      jsonBody(map[string]string{"name": name}),
	}))
	if code != fiber.StatusCreated {
		return code, ""
	}
	return code, data[struct{ ID string }](t, raw).ID
}

func count(t *testing.T, app *fiber.App, path string) int {
	t.Helper()
	code, raw := do(t, app, "GET", path, "")
	if code != fiber.StatusOK {
		t.Fatalf("GET %s: %d %s", path, code, raw)
	}
	return len(data[[]json.RawMessage](t, raw))
}

func TestRejectsCrossSiteAndForeignHostRequests(t *testing.T) {
	app := setup(t)
	body := jsonBody(map[string]string{"name": "X", "schema": "{}"})

	if code, _ := do(t, app, "POST", "/api/schemas", body, func(r *http.Request) {
		r.Header.Set("Origin", "http://evil.example")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}); code != fiber.StatusForbidden {
		t.Errorf("cross-origin POST: got %d, want 403", code)
	}
	if code, _ := do(t, app, "GET", "/api/export", "", func(r *http.Request) {
		r.Host = "attacker.example:8080" // DNS rebinding
	}); code != fiber.StatusForbidden {
		t.Errorf("foreign Host: got %d, want 403", code)
	}
	if code, _ := do(t, app, "POST", "/api/schemas", body, func(r *http.Request) {
		r.Header.Set("Origin", "http://localhost:5173")
	}); code != fiber.StatusCreated {
		t.Errorf("dev frontend origin: got %d, want 201", code)
	}
	if count(t, app, "/api/schemas") != 1 {
		t.Error("expected exactly one schema")
	}
}

func TestDBFileImportEndpointRemoved(t *testing.T) {
	app := setup(t)
	if code, _ := do(t, app, "POST", "/api/import/db", "garbage"); code != fiber.StatusNotFound {
		t.Errorf("got %d, want 404", code)
	}
}

func TestConcurrentWritesSucceed(t *testing.T) {
	app := setup(t)
	schemaID := createSchema(t, app)

	const n = 100
	codes := make(chan int, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			code, _ := createObject(t, app, schemaID, fmt.Sprint(i))
			codes <- code
		}()
	}
	wg.Wait()
	close(codes)
	for code := range codes {
		if code != fiber.StatusCreated {
			t.Errorf("concurrent create returned %d", code)
		}
	}
	if got := count(t, app, "/api/objects"); got != n {
		t.Errorf("objects = %d, want %d", got, n)
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	app := setup(t)
	schemaID := createSchema(t, app)
	_, keepID := createObject(t, app, schemaID, "keep")
	_, gone := createObject(t, app, schemaID, "gone")

	_, backup := do(t, app, "GET", "/api/export", "")
	if code, raw := do(t, app, "DELETE", "/api/objects/"+gone, ""); code != fiber.StatusOK {
		t.Fatalf("delete: %d %s", code, raw)
	}

	// Re-importing a backup that contains a since-deleted object must not fail.
	if code, raw := do(t, app, "POST", "/api/import", string(backup)); code != fiber.StatusOK {
		t.Fatalf("re-import: %d %s", code, raw)
	}

	// The documented backup (`curl /api/export > backup.json`) restores into an empty database.
	app = setup(t)
	if code, raw := do(t, app, "POST", "/api/import", string(backup)); code != fiber.StatusOK {
		t.Fatalf("restore: %d %s", code, raw)
	}
	if s, o := count(t, app, "/api/schemas"), count(t, app, "/api/objects"); s != 1 || o != 2 {
		t.Errorf("restored schemas=%d objects=%d, want 1 and 2", s, o)
	}
	if code, _ := do(t, app, "GET", "/api/objects/"+keepID, ""); code != fiber.StatusOK {
		t.Errorf("restored object not readable: %d", code)
	}
}

func TestImportRejectsInvalidRowsAtomically(t *testing.T) {
	app := setup(t)
	schemaID := createSchema(t, app)

	for _, payload := range []string{
		`{"objects":[{"id":"o1","schema_id":"missing","data":"{}"}]}`,
		`{"objects":[{"id":"o1","schema_id":"` + schemaID + `","data":"not json"}]}`,
		`{"schemas":[{"id":"s2","name":"","schema":"{}"}]}`,
		`{"schemas":[{"id":"s2","name":"Ok","schema":"{}"}],"objects":[{"id":"","schema_id":"s2","data":"{}"}]}`,
	} {
		if code, raw := do(t, app, "POST", "/api/import", payload); code != fiber.StatusBadRequest {
			t.Errorf("import %s: got %d %s, want 400", payload, code, raw)
		}
	}
	if s, o := count(t, app, "/api/schemas"), count(t, app, "/api/objects"); s != 1 || o != 0 {
		t.Errorf("schemas=%d objects=%d after rejected imports, want 1 and 0", s, o)
	}
}

func TestSchemaMustCompile(t *testing.T) {
	app := setup(t)
	for _, schema := range []string{`{"type":5}`, `{"$ref":"file:///etc/passwd"}`, `not json`} {
		if code, raw := do(t, app, "POST", "/api/schemas", jsonBody(map[string]string{"name": "S", "schema": schema})); code != fiber.StatusBadRequest {
			t.Errorf("schema %s: got %d %s, want 400", schema, code, raw)
		}
	}
	if code, _ := do(t, app, "POST", "/api/schemas", jsonBody(map[string]string{"name": "", "schema": "{}"})); code != fiber.StatusBadRequest {
		t.Errorf("empty name: got %d, want 400", code)
	}
}

func TestUpdateMissingReturns404(t *testing.T) {
	app := setup(t)
	schemaID := createSchema(t, app)

	obj := jsonBody(map[string]string{"schema_id": schemaID, "data": `{"name":"x"}`})
	if code, _ := do(t, app, "PUT", "/api/objects/missing", obj); code != fiber.StatusNotFound {
		t.Errorf("PUT missing object: got %d, want 404", code)
	}
	if code, _ := do(t, app, "PUT", "/api/schemas/missing", jsonBody(map[string]string{"name": "Z", "schema": "{}"})); code != fiber.StatusNotFound {
		t.Errorf("PUT missing schema: got %d, want 404", code)
	}
}
