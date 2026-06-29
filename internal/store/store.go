package store

import (
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Chunk struct {
	Source     string // stable id, e.g. "file.go:120" or "paper.pdf:3"
	SourceType string // repo | memory | pack | published_pdf | transcript_distilled
	Trust      string // high | med | low
	Text       string
	Vector     []float64 // nil until embedded
}

type DB struct{ sql *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS chunks (
  source      TEXT PRIMARY KEY,
  source_type TEXT NOT NULL,
  trust       TEXT NOT NULL,
  text        TEXT NOT NULL,
  vector      BLOB
);`

// encodeVec packs a vector as little-endian float32 (4 bytes/dim) — ~4x smaller
// than JSON float64 on disk and faster to decode, which matters as the corpus grows.
func encodeVec(v []float64) []byte {
	b := make([]byte, len(v)*4)
	for i, f := range v {
		binary.LittleEndian.PutUint32(b[i*4:], math.Float32bits(float32(f)))
	}
	return b
}

// decodeVec reads a float32 blob back to []float64. Falls back to legacy JSON for
// indices written before the binary format.
func decodeVec(b []byte) []float64 {
	if len(b) == 0 {
		return nil
	}
	if b[0] == '[' { // legacy JSON float64
		var v []float64
		_ = json.Unmarshal(b, &v)
		return v
	}
	n := len(b) / 4
	v := make([]float64, n)
	for i := 0; i < n; i++ {
		v[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[i*4:])))
	}
	return v
}

// Open opens (creating dirs+file as needed) the SQLite index at path.
func Open(path string) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqldb, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := sqldb.Exec(schema); err != nil {
		sqldb.Close()
		return nil, err
	}
	return &DB{sql: sqldb}, nil
}

func (d *DB) Close() error { return d.sql.Close() }

// Upsert inserts or replaces a chunk keyed by Source. On conflict the vector is
// preserved (only text/meta update); a new row stores the vector if present.
func (d *DB) Upsert(c Chunk) error {
	var vec any
	if c.Vector != nil {
		vec = encodeVec(c.Vector)
	}
	_, err := d.sql.Exec(
		`INSERT INTO chunks(source,source_type,trust,text,vector) VALUES(?,?,?,?,?)
		 ON CONFLICT(source) DO UPDATE SET source_type=excluded.source_type, trust=excluded.trust, text=excluded.text`,
		c.Source, c.SourceType, c.Trust, c.Text, vec)
	return err
}

// SetVector stores the embedding for an existing chunk.
func (d *DB) SetVector(source string, v []float64) error {
	_, err := d.sql.Exec(`UPDATE chunks SET vector=? WHERE source=?`, encodeVec(v), source)
	return err
}

// All returns every chunk (vectors decoded when present).
func (d *DB) All() ([]Chunk, error) {
	rows, err := d.sql.Query(`SELECT source,source_type,trust,text,vector FROM chunks`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Chunk
	for rows.Next() {
		var c Chunk
		var vec []byte
		if err := rows.Scan(&c.Source, &c.SourceType, &c.Trust, &c.Text, &vec); err != nil {
			return nil, err
		}
		if len(vec) > 0 {
			c.Vector = decodeVec(vec)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
