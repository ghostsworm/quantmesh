package paper

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

const (
	fileSuffix             = ".putpaper.sqlite"
	applicationID          = 0x50555450 // PUTP
	schemaVersion          = 1
	boundSchemaVersion     = 2 // same tables; older builds must not open a bound ledger
	portfolioSchemaVersion = 3 // prevents older readers from dropping option state
	sqliteBusyMS           = "5000"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// Ledger is a single-group, isolated SQLite simulation database.
type Ledger struct {
	db      *sql.DB
	binding *policyBinding
}

// Receipt records the original event outcome. Replay does not apply it again.
type Receipt struct {
	EventID      string    `json:"event_id"`
	Result       string    `json:"result"`
	At           time.Time `json:"at"`
	InventorySat int64     `json:"inventory_sat"`
	PendingSat   int64     `json:"pending_sat"`
	AvailableSat int64     `json:"available_sat"`
	Holds        []string  `json:"holds,omitempty"`
	Replayed     bool      `json:"replayed,omitempty"`
}

// Open opens an explicitly named simulation database. A seed is required to
// create a fresh file. An existing file is never reinitialized or migrated.
func Open(ctx context.Context, path, groupID string, seed *Seed) (*Ledger, error) {
	return openLedger(ctx, path, groupID, seed, nil)
}

func openLedger(ctx context.Context, path, groupID string, seed *Seed, binding *policyBinding) (*Ledger, error) {
	if !strings.HasSuffix(path, fileSuffix) || !identifier.MatchString(groupID) {
		return nil, errors.New("paper ledger requires a .putpaper.sqlite path and a group ID")
	}
	version := schemaVersion
	if binding != nil {
		version = boundSchemaVersion
		if binding.portfolio {
			version = portfolioSchemaVersion
		}
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve paper ledger path: %w", err)
	}
	info, err := os.Lstat(absolute)
	created := errors.Is(err, fs.ErrNotExist)
	if !created {
		if err != nil {
			return nil, fmt.Errorf("inspect paper ledger: %w", err)
		}
		if !info.Mode().IsRegular() {
			return nil, errors.New("paper ledger must be a regular file, not a symbolic link")
		}
		if err := checkFileHeader(absolute, info, version); err != nil {
			return nil, err
		}
	}
	var initial state
	if seed != nil {
		if seed.GroupID != groupID {
			return nil, fmt.Errorf("paper seed group mismatch: %w", ErrConflict)
		}
		initial, err = newState(*seed)
		if err != nil {
			return nil, err
		}
		if binding != nil {
			initial.PolicyFingerprint = binding.fingerprint
		}
		if binding != nil && binding.portfolio {
			if seed.Protection != nil || seed.PutWalletMicros == nil || *seed.PutWalletMicros < 0 || *seed.PutWalletMicros > maxMoney {
				return nil, errors.New("portfolio seed requires a simulated USDC wallet and must not inject protection")
			}
			initial.PutPortfolio = newPutPortfolio(*seed.PutWalletMicros, initial.At, binding.group.Risk)
		} else if seed.PutWalletMicros != nil {
			return nil, errors.New("Put wallet requires portfolio mode")
		}
	}
	if created {
		if seed == nil {
			return nil, errors.New("a new paper ledger requires a seed")
		}
		file, err := os.OpenFile(absolute, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return nil, fmt.Errorf("create paper ledger: %w", err)
		}
		if err := file.Close(); err != nil {
			return nil, fmt.Errorf("close new paper ledger file: %w", err)
		}
	}
	uri := url.URL{Scheme: "file", Path: filepath.ToSlash(absolute)}
	uri.RawQuery = url.Values{"mode": {"rw"}, "_busy_timeout": {sqliteBusyMS}, "_txlock": {"immediate"}}.Encode()
	db, err := sql.Open("sqlite3", uri.String())
	if err != nil {
		return nil, fmt.Errorf("open paper SQLite driver: %w", err)
	}
	db.SetMaxOpenConns(1)
	ledger := &Ledger{db: db, binding: binding}
	if created {
		err = ledger.initialize(ctx, initial, version)
	} else {
		err = ledger.verify(ctx, groupID, seed, initial, version)
	}
	if err != nil {
		if closeErr := ledger.Close(); closeErr != nil {
			return nil, errors.Join(err, closeErr)
		}
		return nil, err
	}
	return ledger, nil
}

// Verify the SQLite header read-only before opening SQLite. Even a read
// query on a foreign database can otherwise run hot-journal recovery.
func checkFileHeader(path string, expected fs.FileInfo, version int) error {
	const versionOffset, appOffset, headerBytes = 60, 68, 72
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read paper file header: %w", err)
	}
	defer file.Close()
	actual, err := file.Stat()
	if err != nil {
		return fmt.Errorf("verify paper file type: %w", err)
	}
	if !os.SameFile(expected, actual) {
		return errors.New("paper ledger identity changed during open")
	}
	var header [headerBytes]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return fmt.Errorf("read paper file header: %w", err)
	}
	const sqliteMagic = "SQLite format 3\x00"
	if string(header[:len(sqliteMagic)]) != sqliteMagic || binary.BigEndian.Uint32(header[appOffset:]) != applicationID {
		return errors.New("refusing a non-paper database")
	}
	actualVersion := binary.BigEndian.Uint32(header[versionOffset:])
	if actualVersion != uint32(version) {
		if actualVersion == portfolioSchemaVersion || version == portfolioSchemaVersion {
			return fmt.Errorf("paper portfolio mode must match the existing ledger: %w", ErrConflict)
		}
		if actualVersion == boundSchemaVersion {
			return fmt.Errorf("paper ledger requires its protection group configuration: %w", ErrConflict)
		}
		if actualVersion == schemaVersion {
			return fmt.Errorf("an existing unbound paper ledger cannot acquire a protection group: %w", ErrConflict)
		}
		return errors.New("unsupported paper schema")
	}
	return nil
}

func (l *Ledger) initialize(ctx context.Context, initial state, version int) error {
	ddl, err := schemaFiles.ReadFile("schema/001.up.sql")
	if err != nil {
		return fmt.Errorf("read paper schema: %w", err)
	}
	data, digest, err := canonical(initial)
	if err != nil {
		return err
	}
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("lock new paper ledger: %w", err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, string(ddl)); err != nil {
		return fmt.Errorf("create paper schema: %w", err)
	}
	if _, err = tx.ExecContext(ctx, fmt.Sprintf("PRAGMA application_id = %d; PRAGMA user_version = %d", applicationID, version)); err != nil {
		return fmt.Errorf("identify paper schema: %w", err)
	}
	at := initial.At.Format(time.RFC3339Nano)
	if _, err = tx.ExecContext(ctx, `INSERT INTO paper_group (id,group_id,seed_digest,state_json,created_at,updated_at) VALUES (1,?,?,?,?,?)`, initial.GroupID, digest, data, at, at); err != nil {
		return fmt.Errorf("save paper seed: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit paper schema and seed: %w", err)
	}
	return nil
}

func (l *Ledger) verify(ctx context.Context, groupID string, seed *Seed, initial state, expectedVersion int) error {
	var app, version int
	if err := l.db.QueryRowContext(ctx, "PRAGMA application_id").Scan(&app); err != nil {
		return fmt.Errorf("identify existing paper file: %w", err)
	}
	if err := l.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read paper schema version: %w", err)
	}
	if app != applicationID || version != expectedVersion {
		return errors.New("refusing a non-paper database or unsupported paper schema")
	}
	var actual, seedDigest string
	if err := l.db.QueryRowContext(ctx, `SELECT group_id, seed_digest FROM paper_group WHERE id = 1`).Scan(&actual, &seedDigest); err != nil {
		return fmt.Errorf("load paper identity: %w", err)
	}
	if actual != groupID {
		return fmt.Errorf("wrong paper group: %w", ErrConflict)
	}
	if seed != nil {
		_, digest, err := canonical(initial)
		if err != nil {
			return err
		}
		if digest != seedDigest {
			return fmt.Errorf("paper initialization already has a different seed: %w", ErrConflict)
		}
	}
	_, err := l.readBoundState(l.db.QueryRowContext(ctx, `SELECT state_json FROM paper_group WHERE id = 1`))
	return err
}

// Close releases only this simulation connection.
func (l *Ledger) Close() error { return l.db.Close() }

// Snapshot reads the durable simulation state at its last accepted event time.
func (l *Ledger) Snapshot(ctx context.Context) (Snapshot, error) {
	s, err := l.readBoundState(l.db.QueryRowContext(ctx, `SELECT state_json FROM paper_group WHERE id = 1`))
	if err != nil {
		return Snapshot{}, err
	}
	return s.view(s.At), nil
}

// Apply serializes capacity check, reservation / fill / cancellation, and receipt
// in one write transaction. Concurrent ledger connections use BEGIN IMMEDIATE.
func (l *Ledger) Apply(ctx context.Context, e Event) (Receipt, error) {
	if err := checkEvent(e); err != nil {
		return Receipt{}, err
	}
	e.At = e.At.UTC()
	if e.Protection != nil {
		p := *e.Protection
		p.Deadline = p.Deadline.UTC()
		e.Protection = &p
	}
	_, fingerprint, err := canonical(e)
	if err != nil {
		return Receipt{}, err
	}
	tx, err := l.db.BeginTx(ctx, nil)
	if err != nil {
		return Receipt{}, fmt.Errorf("lock paper admission transaction: %w", err)
	}
	defer tx.Rollback()
	s, err := l.readBoundState(tx.QueryRowContext(ctx, `SELECT state_json FROM paper_group WHERE id = 1`))
	if err != nil {
		return Receipt{}, err
	}
	var existing, raw string
	err = tx.QueryRowContext(ctx, `SELECT event_digest, receipt_json FROM paper_events WHERE event_id = ?`, e.ID).Scan(&existing, &raw)
	switch {
	case err == nil:
		if existing != fingerprint {
			return Receipt{}, fmt.Errorf("paper event ID already used with different facts: %w", ErrConflict)
		}
		var receipt Receipt
		if err := json.Unmarshal([]byte(raw), &receipt); err != nil {
			return Receipt{}, fmt.Errorf("decode stored paper receipt: %w", err)
		}
		receipt.Replayed = true
		return receipt, nil
	case !errors.Is(err, sql.ErrNoRows):
		return Receipt{}, fmt.Errorf("read paper event receipt: %w", err)
	}
	var result string
	if e.Kind == putTransition {
		if l.binding == nil || !l.binding.portfolio || e.At.Before(s.At) {
			return Receipt{}, fmt.Errorf("Put event requires a portfolio ledger and monotonic time: %w", ErrConflict)
		}
		result, err = s.applyPut(e, l.binding.group)
	} else {
		result, err = s.apply(e)
	}
	if err != nil {
		return Receipt{}, err
	}
	s.At = e.At
	if s.PutPortfolio != nil {
		s.queueUnprotectedGridCancels(e.At)
	}
	v := s.view(e.At)
	receipt := Receipt{EventID: e.ID, Result: result, At: e.At, InventorySat: v.InventorySat, PendingSat: v.PendingSat, AvailableSat: v.AvailableSat, Holds: v.Holds}
	stateJSON, err := json.Marshal(s)
	if err != nil {
		return Receipt{}, fmt.Errorf("encode paper ledger: %w", err)
	}
	receiptJSON, err := json.Marshal(receipt)
	if err != nil {
		return Receipt{}, fmt.Errorf("encode paper receipt: %w", err)
	}
	stamp := e.At.Format(time.RFC3339Nano)
	if _, err = tx.ExecContext(ctx, `UPDATE paper_group SET state_json = ?, updated_at = ? WHERE id = 1`, stateJSON, stamp); err != nil {
		return Receipt{}, fmt.Errorf("persist paper group transition: %w", err)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO paper_events (event_id,event_digest,receipt_json,created_at,updated_at) VALUES (?,?,?,?,?)`, e.ID, fingerprint, receiptJSON, stamp, stamp); err != nil {
		return Receipt{}, fmt.Errorf("persist paper receipt: %w", err)
	}
	if err = tx.Commit(); err != nil {
		return Receipt{}, fmt.Errorf("commit paper event: %w", err)
	}
	return receipt, nil
}

func (l *Ledger) readBoundState(row *sql.Row) (state, error) {
	var raw []byte
	if err := row.Scan(&raw); err != nil {
		return state{}, fmt.Errorf("load paper group state: %w", err)
	}
	var s state
	if err := json.Unmarshal(raw, &s); err != nil {
		return state{}, fmt.Errorf("decode paper group state: %w", err)
	}
	if s.Inventory == nil || s.Orders == nil || s.Holds == nil || !identifier.MatchString(s.GroupID) || s.At.IsZero() ||
		s.MinimumCoveragePPM <= 0 || s.MinimumCoveragePPM > ratioScale || s.MaxExposureSat <= 0 || s.MaxExposureSat > maxSat ||
		(s.Protection != nil && !validProtection(*s.Protection)) {
		return state{}, errors.New("paper group state is incomplete or invalid")
	}
	if err := l.binding.verify(s); err != nil {
		return state{}, err
	}
	return s, nil
}

func canonical(value any) ([]byte, string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, "", fmt.Errorf("encode paper fact: %w", err)
	}
	hash := sha256.Sum256(data)
	return data, hex.EncodeToString(hash[:]), nil
}
