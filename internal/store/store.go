package store

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"time"

	"shuntie/internal/cliputil"

	_ "modernc.org/sqlite"
)

type Item struct {
	ID        int64  `json:"id"`
	Kind      string `json:"kind"`
	Hash      string `json:"hash"`
	Text      string `json:"text,omitempty"`
	Preview   string `json:"preview"`
	Image     []byte `json:"-"`
	Thumb     []byte `json:"-"`
	Mime      string `json:"mime,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	Pinned    bool   `json:"pinned"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type Store struct {
	db *sql.DB
	mu sync.Mutex
}

func Open(path string) (*Store, error) {
	dsn := "file:" + sqlitePath(path) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func sqlitePath(path string) string {
	// modernc wants forward slashes; keep drive letters intact.
	return strings.ReplaceAll(path, `\`, `/`)
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS items (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  kind TEXT NOT NULL,
  hash TEXT NOT NULL UNIQUE,
  text TEXT,
  preview TEXT,
  image BLOB,
  thumb BLOB,
  mime TEXT,
  width INTEGER,
  height INTEGER,
  pinned INTEGER NOT NULL DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_items_list ON items(pinned DESC, updated_at DESC);
`)
	return err
}

func (s *Store) AddText(text string, limit int) (Item, error) {
	text = strings.TrimRight(text, "\x00")
	if strings.TrimSpace(text) == "" {
		return Item{}, fmt.Errorf("empty text")
	}
	preview := cliputil.PreviewText(text, cliputil.DefaultPreviewRunes)
	hash := cliputil.HashText(text)
	return s.upsert(Item{
		Kind:    cliputil.KindText,
		Hash:    hash,
		Text:    text,
		Preview: preview,
	}, limit)
}

func (s *Store) AddImage(png []byte, width, height int, thumb []byte, limit int) (Item, error) {
	if len(png) == 0 {
		return Item{}, fmt.Errorf("empty image")
	}
	hash := cliputil.HashBytes(cliputil.KindImage, png)
	preview := "图片"
	if width > 0 && height > 0 {
		preview = fmt.Sprintf("图片 · %d×%d", width, height)
	}
	return s.upsert(Item{
		Kind:    cliputil.KindImage,
		Hash:    hash,
		Preview: preview,
		Image:   png,
		Thumb:   thumb,
		Mime:    "image/png",
		Width:   width,
		Height:  height,
	}, limit)
}

func (s *Store) upsert(it Item, limit int) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UnixMilli()
	var existing Item
	err := s.db.QueryRow(`SELECT id, kind, hash, IFNULL(text,''), IFNULL(preview,''), IFNULL(mime,''), IFNULL(width,0), IFNULL(height,0), pinned, created_at, updated_at FROM items WHERE hash = ?`, it.Hash).
		Scan(&existing.ID, &existing.Kind, &existing.Hash, &existing.Text, &existing.Preview, &existing.Mime, &existing.Width, &existing.Height, boolScan(&existing.Pinned), &existing.CreatedAt, &existing.UpdatedAt)
	if err == nil {
		_, err = s.db.Exec(`UPDATE items SET updated_at = ? WHERE id = ?`, now, existing.ID)
		if err != nil {
			return Item{}, err
		}
		existing.UpdatedAt = now
		return existing, nil
	}
	if err != sql.ErrNoRows {
		return Item{}, err
	}
	it.CreatedAt = now
	it.UpdatedAt = now
	res, err := s.db.Exec(`INSERT INTO items(kind, hash, text, preview, image, thumb, mime, width, height, pinned, created_at, updated_at)
VALUES(?,?,?,?,?,?,?,?,?,0,?,?)`, it.Kind, it.Hash, nilIfEmpty(it.Text), it.Preview, it.Image, it.Thumb, nilIfEmpty(it.Mime), it.Width, it.Height, now, now)
	if err != nil {
		return Item{}, err
	}
	it.ID, err = res.LastInsertId()
	if err != nil {
		return Item{}, err
	}
	if err := s.trimLocked(limit); err != nil {
		return Item{}, err
	}
	return it, nil
}

func (s *Store) List(query string, limit int) ([]Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if limit <= 0 {
		limit = 1000
	}
	q := strings.TrimSpace(query)
	var rows *sql.Rows
	var err error
	if q == "" {
		rows, err = s.db.Query(`SELECT id, kind, hash, IFNULL(text,''), IFNULL(preview,''), thumb, IFNULL(mime,''), IFNULL(width,0), IFNULL(height,0), pinned, created_at, updated_at
FROM items ORDER BY pinned DESC, updated_at DESC, id DESC LIMIT ?`, limit)
	} else {
		pat := "%" + cliputil.LikeEscape(q) + "%"
		rows, err = s.db.Query(`SELECT id, kind, hash, IFNULL(text,''), IFNULL(preview,''), thumb, IFNULL(mime,''), IFNULL(width,0), IFNULL(height,0), pinned, created_at, updated_at
FROM items
WHERE preview LIKE ? ESCAPE '\' OR IFNULL(text,'') LIKE ? ESCAPE '\'
ORDER BY pinned DESC, updated_at DESC, id DESC LIMIT ?`, pat, pat, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var it Item
		var thumb []byte
		if err := rows.Scan(&it.ID, &it.Kind, &it.Hash, &it.Text, &it.Preview, &thumb, &it.Mime, &it.Width, &it.Height, boolScan(&it.Pinned), &it.CreatedAt, &it.UpdatedAt); err != nil {
			return nil, err
		}
		it.Thumb = thumb
		if it.Kind == cliputil.KindText && len(it.Text) > 4000 {
			// Keep list payload light; paste uses Get().
			it.Text = it.Text[:4000]
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *Store) Get(id int64) (Item, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var it Item
	err := s.db.QueryRow(`SELECT id, kind, hash, IFNULL(text,''), IFNULL(preview,''), image, thumb, IFNULL(mime,''), IFNULL(width,0), IFNULL(height,0), pinned, created_at, updated_at
FROM items WHERE id = ?`, id).Scan(&it.ID, &it.Kind, &it.Hash, &it.Text, &it.Preview, &it.Image, &it.Thumb, &it.Mime, &it.Width, &it.Height, boolScan(&it.Pinned), &it.CreatedAt, &it.UpdatedAt)
	if err != nil {
		return Item{}, err
	}
	return it, nil
}

func (s *Store) Pin(id int64, pinned bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.Exec(`UPDATE items SET pinned = ? WHERE id = ?`, boolInt(pinned), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

func (s *Store) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM items WHERE id = ?`, id)
	return err
}

func (s *Store) ClearUnpinned() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := s.db.Exec(`DELETE FROM items WHERE pinned = 0`)
	return err
}

func (s *Store) Count() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&n)
	return n, err
}

func (s *Store) Trim(limit int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.trimLocked(limit)
}

func (s *Store) trimLocked(limit int) error {
	if limit <= 0 {
		return nil
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&n); err != nil {
		return err
	}
	if n <= limit {
		return nil
	}
	_, err := s.db.Exec(`DELETE FROM items WHERE id IN (
		SELECT id FROM items WHERE pinned = 0 ORDER BY updated_at ASC, id ASC LIMIT ?
	)`, n-limit)
	return err
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

type boolScanner struct{ dst *bool }

func boolScan(dst *bool) boolScanner { return boolScanner{dst: dst} }

func (b boolScanner) Scan(src any) error {
	switch v := src.(type) {
	case int64:
		*b.dst = v != 0
	case bool:
		*b.dst = v
	case nil:
		*b.dst = false
	default:
		return fmt.Errorf("cannot scan %T into bool", src)
	}
	return nil
}
