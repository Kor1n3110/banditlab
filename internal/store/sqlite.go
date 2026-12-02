package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"time"

	"github.com/Kor1n3110/banditlab/internal/sim"
	"github.com/Kor1n3110/banditlab/migrations"
	_ "github.com/mattn/go-sqlite3"
)

type Report struct {
	ID           string    `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	ModelVersion string    `json:"model_version"`
	sim.Params
	sim.Result
}

type Store struct{ db *sql.DB }

func Open(path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uri := url.URL{Scheme: "file", Path: abs, RawQuery: "_busy_timeout=5000&_journal_mode=WAL"}
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(migrations.Initial); err != nil {
		db.Close()
		return nil, fmt.Errorf("open experiments: %w", err)
	}
	return &Store{db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) Save(ctx context.Context, p sim.Params, result sim.Result) (string, error) {
	var key [16]byte
	if _, err := rand.Read(key[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(key[:])
	data, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO experiments(id, created_at, model_version, scenario, steps, epsilon, seed, result_json) VALUES(?,?,?,?,?,?,?,?)`, id, time.Now().UTC().Format(time.RFC3339Nano), sim.Version, p.Scenario, p.Steps, p.Epsilon, p.Seed, string(data))
	if err != nil {
		return "", err
	}
	return id, nil
}

func (s *Store) Get(ctx context.Context, id string) (Report, error) {
	var r Report
	var stamp string
	var result []byte
	err := s.db.QueryRowContext(ctx, `SELECT id, created_at, model_version, scenario, steps, epsilon, seed, result_json FROM experiments WHERE id=?`, id).Scan(&r.ID, &stamp, &r.ModelVersion, &r.Scenario, &r.Steps, &r.Epsilon, &r.Seed, &result)
	if err != nil {
		return Report{}, err
	}
	r.CreatedAt, err = time.Parse(time.RFC3339Nano, stamp)
	if err != nil {
		return Report{}, err
	}
	err = json.Unmarshal(result, &r.Result)
	return r, err
}
