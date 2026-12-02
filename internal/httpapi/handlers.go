package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"

	"github.com/Kor1n3110/banditlab/internal/sim"
	"github.com/Kor1n3110/banditlab/internal/store"
	"github.com/Kor1n3110/banditlab/web"
)

type repository interface {
	Save(context.Context, sim.Params, sim.Result) (string, error)
	Get(context.Context, string) (store.Report, error)
}

type server struct {
	db  repository
	tpl *template.Template
}

type view struct {
	Report  *store.Report
	Version string
	Error   string
}

func New(db repository) http.Handler {
	s := server{db: db, tpl: template.Must(template.ParseFS(web.Files, "templates/experiment.html"))}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServer(http.FS(web.Files)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { s.page(w, 200, view{Version: sim.Version}) })
	mux.HandleFunc("POST /api/experiments", s.create)
	mux.HandleFunc("GET /api/experiments/{id}", func(w http.ResponseWriter, r *http.Request) { s.read(w, r, false) })
	mux.HandleFunc("GET /experiments/{id}", func(w http.ResponseWriter, r *http.Request) { s.read(w, r, true) })
	return mux
}

func (s server) page(w http.ResponseWriter, status int, v view) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := s.tpl.ExecuteTemplate(w, "experiment.html", v); err != nil {
		log.Printf("render experiment: %v", err)
	}
}

func send(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write response: %v", err)
	}
}

func problem(w http.ResponseWriter, status int, code, message string) {
	send(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func (s server) create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Scenario *string  `json:"scenario"`
		Steps    *int     `json:"steps"`
		Epsilon  *float64 `json:"epsilon"`
		Seed     *int     `json:"seed"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || dec.Decode(new(any)) != io.EOF {
		problem(w, 400, "invalid_input", "Проверьте формат JSON и названия полей")
		return
	}
	if in.Scenario == nil || in.Steps == nil || in.Epsilon == nil || in.Seed == nil {
		problem(w, 400, "invalid_input", "Укажите scenario, steps, epsilon и seed")
		return
	}
	if version := r.Header.Get("X-Model-Version"); version != "" && version != sim.Version {
		problem(w, 409, "model_unavailable", "Эта версия модели недоступна для повтора")
		return
	}
	p := sim.Params{Scenario: *in.Scenario, Steps: *in.Steps, Epsilon: *in.Epsilon, Seed: *in.Seed}
	result, err := sim.Experiment(p)
	if err != nil {
		problem(w, 400, "invalid_input", err.Error())
		return
	}
	id, err := s.db.Save(r.Context(), p, result)
	if err != nil {
		log.Printf("save experiment: %v", err)
		problem(w, 500, "save_failed", "Не удалось сохранить отчёт")
		return
	}
	path := "/experiments/" + id
	w.Header().Set("Location", path)
	send(w, 201, map[string]string{"id": id, "report_url": path})
}

func (s server) read(w http.ResponseWriter, r *http.Request, html bool) {
	report, err := s.db.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		status, code, message := 500, "read_failed", "Не удалось открыть отчёт"
		if errors.Is(err, sql.ErrNoRows) {
			status, code, message = 404, "not_found", "Отчёт не найден"
		} else {
			log.Printf("read experiment: %v", err)
		}
		if html {
			s.page(w, status, view{Error: message, Version: sim.Version})
		} else {
			problem(w, status, code, message)
		}
		return
	}
	if html {
		s.page(w, 200, view{Report: &report, Version: sim.Version})
		return
	}
	send(w, 200, report)
}
