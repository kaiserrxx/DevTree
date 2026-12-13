package tests

import (
	"context"
	"fmt"
	"strings"
	"time"

	"devtree/internal/app"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Минимальный набор данных для проверки обработчиков без запуска PostgreSQL.
// Подмена не проверяет SQL, транзакции и ограничения таблиц.
type memoryDB struct {
	users    map[int64]*testUser
	sessions map[string]int64
	progress map[string]map[string]string
	writes   int
}
type testUser struct {
	name, email, track string
	salt, hash         []byte
}

func newMemoryDB() *memoryDB {
	return &memoryDB{users: make(map[int64]*testUser), sessions: make(map[string]int64), progress: make(map[string]map[string]string)}
}

type memoryTx struct {
	pgx.Tx
	db *memoryDB
}

func (db *memoryDB) Begin(context.Context) (pgx.Tx, error) { return memoryTx{db: db}, nil }
func (tx memoryTx) Commit(context.Context) error           { return nil }
func (tx memoryTx) Rollback(context.Context) error         { return nil }
func (tx memoryTx) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	if !strings.Contains(sql, "INSERT INTO public.users") {
		return errorRow(sql)
	}
	email := args[1].(string)
	for _, u := range tx.db.users {
		if u.email == email {
			return missingRow
		}
	}
	id := int64(len(tx.db.users) + 1)
	tx.db.users[id] = &testUser{name: args[0].(string), email: email, salt: args[2].([]byte), hash: args[3].([]byte)}
	return scanRow(func(out ...any) error { *out[0].(*int64) = id; return nil })
}
func (tx memoryTx) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	switch {
	case strings.Contains(sql, "DELETE FROM public.user_sessions WHERE expires_at"):
		return pgconn.NewCommandTag("DELETE 0"), nil
	case strings.Contains(sql, "INSERT INTO public.user_sessions"):
		tx.db.sessions[string(args[0].([]byte))] = args[1].(int64)
		return pgconn.NewCommandTag("INSERT 0 1"), nil
	default:
		return pgconn.CommandTag{}, fmt.Errorf("неожиданная операция %s", sql)
	}
}

type scanRow func(...any) error

func (s scanRow) Scan(out ...any) error { return s(out...) }

var missingRow = scanRow(func(...any) error { return pgx.ErrNoRows })

func errorRow(sql string) pgx.Row {
	return scanRow(func(...any) error { return fmt.Errorf("неожиданный запрос %s", sql) })
}

func (db *memoryDB) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	return scanRow(func(out ...any) error {
		switch {
		case strings.Contains(sql, "FROM public.user_sessions"):
			id, ok := db.sessions[string(args[0].([]byte))]
			if !ok {
				return pgx.ErrNoRows
			}
			*out[0].(*int64) = id
		case strings.Contains(sql, "password_salt"):
			for id, u := range db.users {
				if u.email == args[0] {
					*out[0].(*int64) = id
					*out[1].(*[]byte) = u.salt
					*out[2].(*[]byte) = u.hash
					return nil
				}
			}
			return pgx.ErrNoRows
		case strings.Contains(sql, "SELECT learning_track"):
			*out[0].(*string) = db.users[args[0].(int64)].track
		case strings.Contains(sql, "SELECT name, email"):
			u := db.users[args[0].(int64)]
			*out[0].(*string) = u.name
			*out[1].(*string) = u.email
		default:
			return fmt.Errorf("неожиданный запрос %s", sql)
		}
		return nil
	})
}

var smallCatalog = []struct {
	code, name string
	before     []string
}{
	{"terminal", "Терминал и Linux", nil},
	{"go", "Go", []string{"terminal"}},
	{"deploy", "Деплой", []string{"go"}},
	{"python", "Основы Python", []string{"terminal"}},
	{"python-backend", "Python Backend", []string{"python"}},
}

func (db *memoryDB) Exec(_ context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	switch {
	case strings.Contains(sql, "DELETE FROM public.user_sessions"):
		delete(db.sessions, string(args[0].([]byte)))
	case strings.Contains(sql, "UPDATE public.users SET learning_track"):
		db.users[args[1].(int64)].track = args[0].(string)
	case strings.Contains(sql, "INSERT INTO public.skill_progress"):
		db.writes++
		profile, code, status := args[0].(string), args[1].(string), args[2].(string)
		for _, skill := range smallCatalog {
			if skill.code == code {
				if db.progress[profile] == nil {
					db.progress[profile] = make(map[string]string)
				}
				db.progress[profile][code] = status
				return pgconn.NewCommandTag("INSERT 0 1"), nil
			}
		}
		return pgconn.NewCommandTag("INSERT 0 0"), nil
	default:
		return pgconn.CommandTag{}, fmt.Errorf("неожиданная запись %s", sql)
	}
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

type catalogRows struct {
	pgx.Rows
	index  int
	status map[string]string
}

func (db *memoryDB) Query(_ context.Context, sql string, args ...any) (pgx.Rows, error) {
	if !strings.Contains(sql, "FROM public.skills") {
		return nil, fmt.Errorf("неожиданный запрос %s", sql)
	}
	return &catalogRows{status: db.progress[args[0].(string)]}, nil
}
func (r *catalogRows) Next() bool { r.index++; return r.index <= len(smallCatalog) }
func (r *catalogRows) Close()     {}
func (r *catalogRows) Err() error { return nil }
func (r *catalogRows) Scan(out ...any) error {
	s := smallCatalog[r.index-1]
	status := r.status[s.code]
	if status == "" {
		status = "not_started"
	}
	*out[0].(*string) = s.code
	*out[1].(*string) = s.name
	*out[2].(*string) = ""
	*out[3].(*string) = status
	*out[4].(**time.Time) = nil
	*out[5].(*[]string) = s.before
	return nil
}

var _ app.Database = (*memoryDB)(nil)
