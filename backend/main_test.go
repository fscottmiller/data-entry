package main

import (
	"data-entry-app/db"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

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

func TestEmbeddedFrontend(t *testing.T) {
	index, err := frontendFS.ReadFile("dist/frontend/index.html")
	if err != nil {
		t.Skip("build the frontend to test the embedded production files")
	}
	app := newApp()
	for _, path := range []string{"/", "/objects/example"} {
		code, raw := do(t, app, "GET", path, "")
		if code != fiber.StatusOK || string(raw) != string(index) || !strings.Contains(string(raw), "<html") {
			t.Fatalf("GET %s: expected the embedded HTML, got %d %s", path, code, raw)
		}
	}
	code, raw := do(t, app, "GET", "/vite.svg", "")
	if code != fiber.StatusOK || !strings.Contains(string(raw), "<svg") {
		t.Errorf("GET /vite.svg: expected an embedded SVG, got %d %s", code, raw)
	}
	assets, err := fs.Glob(frontendFS, "dist/frontend/assets/*.js")
	if err != nil || len(assets) == 0 {
		t.Fatalf("expected embedded JavaScript assets, got %v: %v", assets, err)
	}
	asset, err := frontendFS.ReadFile(assets[0])
	if err != nil {
		t.Fatal(err)
	}
	assetPath := strings.TrimPrefix(assets[0], "dist/frontend")
	if code, raw := do(t, app, "GET", assetPath, ""); code != fiber.StatusOK || string(raw) != string(asset) {
		t.Errorf("GET %s: expected the embedded asset, got status %d", assetPath, code)
	}
	for _, method := range []string{"GET", "HEAD"} {
		if code, raw := do(t, app, method, "/assets/missing.js", ""); code != fiber.StatusNotFound || string(raw) == string(index) {
			t.Errorf("%s /assets/missing.js: expected 404 without index.html, got %d", method, code)
		}
	}
	for _, path := range []string{"/api", "/api/unknown", "/API/unknown"} {
		code, raw := do(t, app, "GET", path, "")
		var response apiResponse
		if code != fiber.StatusNotFound || json.Unmarshal(raw, &response) != nil ||
			response.Error == nil || response.Error.Code != "NOT_FOUND" {
			t.Errorf("GET %s: expected JSON 404, got %d %s", path, code, raw)
		}
	}
}

func TestEmbeddedFrontendOrigins(t *testing.T) {
	app := setup(t)
	for _, host := range []string{"localhost:8080", "127.0.0.1:8080"} {
		body := jsonBody(map[string]string{"name": host, "schema": taskSchema})
		code, raw := do(t, app, "POST", "/api/schemas", body, func(r *http.Request) {
			r.Host = host
			r.Header.Set("Origin", "http://"+host)
		})
		if code != fiber.StatusCreated {
			t.Errorf("same-origin POST to %s: got %d %s, want 201", host, code, raw)
		}
	}
	code, _ := do(t, app, "POST", "/api/schemas", "{}", func(r *http.Request) {
		r.Header.Set("Origin", "http://127.0.0.1:8080")
	})
	if code != fiber.StatusForbidden {
		t.Errorf("mismatched loopback origin: got %d, want 403", code)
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

func TestConcurrentUpdatesIncrementVersions(t *testing.T) {
	app := setup(t)
	schemaID := createSchema(t, app)
	code, objectID := createObject(t, app, schemaID, "initial")
	if code != fiber.StatusCreated {
		t.Fatalf("create object: got %d, want 201", code)
	}

	for _, tc := range []struct {
		path string
		body func(int) string
	}{
		{"/api/schemas/" + schemaID, func(i int) string {
			return jsonBody(map[string]string{"name": fmt.Sprint(i), "schema": taskSchema})
		}},
		{"/api/objects/" + objectID, func(i int) string {
			return jsonBody(map[string]string{"schema_id": schemaID, "data": jsonBody(map[string]string{"name": fmt.Sprint(i)})})
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			type record struct{ Version int }
			const n = 32
			start := make(chan struct{})
			versions := make(chan int, n)
			var wg sync.WaitGroup
			for i := range n {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start
					code, raw := do(t, app, "PUT", tc.path, tc.body(i))
					if code != fiber.StatusOK {
						t.Errorf("update: got %d %s, want 200", code, raw)
						return
					}
					versions <- data[record](t, raw).Version
				}()
			}
			close(start)
			wg.Wait()
			close(versions)

			counts := make(map[int]int)
			for version := range versions {
				counts[version]++
			}
			for version := 2; version <= n+1; version++ {
				if count := counts[version]; count != 1 {
					t.Errorf("version %d returned %d times, want 1", version, count)
				}
			}
			code, raw := do(t, app, "GET", tc.path, "")
			if code != fiber.StatusOK {
				t.Fatalf("read after updates: got %d %s, want 200", code, raw)
			}
			if version := data[record](t, raw).Version; version != n+1 {
				t.Errorf("stored version = %d, want %d", version, n+1)
			}
		})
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

func TestImportStoresTimestampsInUTC(t *testing.T) {
	app := setup(t)
	payload := `{
		"schemas": [{"id":"s","name":"Imported","schema":"{}","created_at":"2025-01-02T03:04:05-05:00","updated_at":"2025-01-02T03:04:05-05:00"}],
		"objects": [{"id":"o","schema_id":"s","data":"{}","created_at":"2025-01-02T03:04:05-05:00","deleted_at":"2025-01-02T03:04:05-05:00"}]
	}`
	if code, raw := do(t, app, "POST", "/api/import", payload); code != fiber.StatusOK {
		t.Fatalf("import: got %d %s, want 200", code, raw)
	}

	var sc, su, oc, ou, od time.Time
	err := db.DB.QueryRow(`
		SELECT s.created_at, s.updated_at, o.created_at, o.updated_at, o.deleted_at
		FROM objects o JOIN schemas s ON s.id = o.schema_id
		WHERE o.id = ?
	`, "o").Scan(&sc, &su, &oc, &ou, &od)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2025, 1, 2, 8, 4, 5, 0, time.UTC)
	for _, got := range []time.Time{sc, su, oc, od} {
		if got != want {
			t.Errorf("imported timestamp = %v, want %v", got, want)
		}
	}
	if ou.IsZero() || ou.Location() != time.UTC {
		t.Errorf("default update timestamp = %v, want non-zero UTC", ou)
	}
	if code, raw := do(t, app, "PUT", "/api/objects/o", `{"schema_id":"s","data":"{}"}`); code != fiber.StatusNotFound {
		t.Errorf("update deleted object: got %d %s, want 404", code, raw)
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

func TestDeleteSchemaWithSoftDeletedObject(t *testing.T) {
	app := setup(t)
	schemaID := createSchema(t, app)
	code, objectID := createObject(t, app, schemaID, "first")
	if code != fiber.StatusCreated {
		t.Fatalf("create object: got %d, want 201", code)
	}
	assertConflict := func() {
		t.Helper()
		code, raw := do(t, app, "DELETE", "/api/schemas/"+schemaID, "")
		var response apiResponse
		if code != fiber.StatusConflict || json.Unmarshal(raw, &response) != nil ||
			response.Error == nil || response.Error.Code != "CONFLICT" ||
			response.Error.Message != "Cannot delete schema because objects still use it" {
			t.Fatalf("delete referenced schema: expected clean JSON 409, got %d %s", code, raw)
		}
	}
	assertConflict()
	if code, raw := do(t, app, "DELETE", "/api/objects/"+objectID, ""); code != fiber.StatusOK {
		t.Fatalf("delete object: %d %s", code, raw)
	}
	if count(t, app, "/api/schemas/"+schemaID+"/objects") != 0 {
		t.Fatal("expected no active objects")
	}
	assertConflict()
	var kept int
	err := db.DB.QueryRow(`
		SELECT count(*) FROM objects o JOIN schemas s ON o.schema_id = s.id
		WHERE o.id = ? AND s.id = ? AND o.deleted_at IS NOT NULL
	`, objectID, schemaID).Scan(&kept)
	if err != nil || kept != 1 {
		t.Fatalf("expected the soft-deleted object and its schema to remain, got %d: %v", kept, err)
	}
}

func TestDeleteUnusedSchema(t *testing.T) {
	app := setup(t)
	path := "/api/schemas/" + createSchema(t, app)
	if code, raw := do(t, app, "DELETE", path, ""); code != fiber.StatusOK {
		t.Fatalf("delete unused schema: got %d %s, want 200", code, raw)
	}
	if code, raw := do(t, app, "DELETE", path, ""); code != fiber.StatusNotFound {
		t.Fatalf("delete missing schema: got %d %s, want 404", code, raw)
	}
}

func TestDuplicateSchemaNameReturnsConflict(t *testing.T) {
	app := setup(t)
	firstID := createSchema(t, app)
	other := jsonBody(map[string]string{"name": "Other", "schema": taskSchema})
	code, raw := do(t, app, "POST", "/api/schemas", other)
	if code != fiber.StatusCreated {
		t.Fatalf("create schema: %d %s", code, raw)
	}
	secondID := data[struct{ ID string }](t, raw).ID
	duplicate := jsonBody(map[string]string{"name": "Task", "schema": taskSchema})
	for _, req := range []struct{ method, path string }{
		{"POST", "/api/schemas"},
		{"PUT", "/api/schemas/" + secondID},
	} {
		code, raw := do(t, app, req.method, req.path, duplicate)
		var response apiResponse
		if code != fiber.StatusConflict || json.Unmarshal(raw, &response) != nil ||
			response.Error == nil || response.Error.Code != "CONFLICT" {
			t.Errorf("%s %s: expected JSON 409, got %d %s", req.method, req.path, code, raw)
		}
	}
	if count(t, app, "/api/schemas") != 2 {
		t.Error("expected exactly two schemas after conflicts")
	}
	if code, raw := do(t, app, "PUT", "/api/schemas/"+firstID, duplicate); code != fiber.StatusOK {
		t.Errorf("update without renaming: got %d %s, want 200", code, raw)
	}
}
