package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Kor1n3110/banditlab/internal/sim"
	"github.com/Kor1n3110/banditlab/internal/store"
)

func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

const good = `{"scenario":"shift","steps":5,"epsilon":0.1,"seed":0}`

func TestReportsSurviveRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reports.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	h := New(db)
	var ids []string
	for range 2 {
		res := request(h, "POST", "/api/experiments", good)
		var created struct {
			ID  string
			URL string `json:"report_url"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &created); err != nil || res.Code != 201 || created.ID == "" || created.URL != "/experiments/"+created.ID {
			t.Fatal(res.Code, res.Body.String())
		}
		ids = append(ids, created.ID)
	}
	if ids[0] == ids[1] {
		t.Fatal("duplicate id")
	}
	get := func(h http.Handler, id string) store.Report {
		res := request(h, "GET", "/api/experiments/"+id, "")
		var report store.Report
		if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &report) != nil {
			t.Fatal(res.Code, res.Body.String())
		}
		return report
	}
	a, b := get(h, ids[0]), get(h, ids[1])
	if a.ModelVersion != sim.Version || a.CreatedAt.IsZero() || a.CreatedAt.Location().String() != "UTC" || a.Runs != 100 || a.ChangeStep == nil || *a.ChangeStep != 3 || !reflect.DeepEqual(a.Result, b.Result) {
		t.Fatal(a, b)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h = New(db)
	if !reflect.DeepEqual(a, get(h, ids[0])) {
		t.Fatal("report changed on restart")
	}
	html := request(h, "GET", "/experiments/"+ids[0], "")
	if html.Code != 200 || !strings.Contains(html.Body.String(), "Данные смоделированы") || !strings.Contains(html.Body.String(), ids[0]) {
		t.Fatal(html.Code)
	}
	for _, p := range []string{"/experiments/missing", "/api/experiments/missing"} {
		if res := request(h, "GET", p, ""); res.Code != 404 {
			t.Fatal(p, res.Code)
		}
	}
}

func TestInvalidRequestsNeverInsert(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inputs.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := New(db)
	for _, bad := range []string{
		strings.Replace(good, "\"steps\":5", "\"steps\":1", 1), strings.Replace(good, "0.1", "1.1", 1),
		strings.Replace(good, "shift", "unknown", 1), strings.Replace(good, ",\"seed\":0", "", 1), "{",
		good + " null", strings.Replace(good, "\"seed\":0", "\"seed\":null", 1),
	} {
		res := request(h, "POST", "/api/experiments", bad)
		if res.Code != 400 || !strings.Contains(res.Body.String(), "\"invalid_input\"") {
			t.Fatal(bad, res.Code, res.Body.String())
		}
	}
	raw, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	var count int
	if err := raw.QueryRow("SELECT count(*) FROM experiments").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

type broken struct{}

func (broken) Save(context.Context, sim.Params, sim.Result) (string, error) {
	return "", errors.New("write failure")
}

func (broken) Get(context.Context, string) (store.Report, error) {
	return store.Report{}, sql.ErrNoRows
}

func TestSaveFailureHasNoReportURL(t *testing.T) {
	res := request(New(broken{}), "POST", "/api/experiments", good)
	if res.Code != 500 || res.Header().Get("Location") != "" || strings.Contains(res.Body.String(), "report_url") {
		t.Fatal(res.Code, res.Body.String())
	}
}

func TestReadArchivedVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "archive.db")
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	_, err = raw.Exec(`INSERT INTO experiments VALUES('archive','2023-01-01T10:00:00Z','v0','stable',2,0,42,'{"runs":100,"change_step":null,"strategies":{"alternating":{"mean_curve":[3,4],"mean_final":4,"worst5_mean":-3},"epsilon_greedy":{"mean_curve":[3,4],"mean_final":4,"worst5_mean":-3}}}')`)
	if err != nil {
		t.Fatal(err)
	}
	h := New(db)
	res := request(h, "GET", "/api/experiments/archive", "")
	if res.Code != 200 || !strings.Contains(res.Body.String(), "\"mean_final\":4") || !strings.Contains(res.Body.String(), "\"model_version\":\"v0\"") {
		t.Fatal(res.Code, res.Body.String())
	}
	html := request(h, "GET", "/experiments/archive", "")
	if html.Code != 200 || strings.Contains(html.Body.String(), `id="repeat"`) {
		t.Fatal(html.Code)
	}
	r := httptest.NewRequest("POST", "/api/experiments", strings.NewReader(good))
	r.Header.Set("X-Model-Version", "v0")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 409 {
		t.Fatal(w.Code)
	}
}
