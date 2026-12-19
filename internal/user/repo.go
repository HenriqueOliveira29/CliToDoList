package user

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	db *pgxpool.Pool
}

func NewRepo(db *pgxpool.Pool) *Repo {
	return &Repo{db: db}
}

func (r *Repo) GetCredentialsByEmail(ctx context.Context, email string) (*Credentials, error) {
	const q = `SELECT u.id, u.password_hash,,COALESCE(array_agg(r.name) FILTER (WHERE r.name IS NOT NULL), '{}') FROM users u 
		LEFT JOIN user_roles ur on ur.user_id = u.id
		LEFT JOIN roles r on r.id = ur.role_id
		WHERE u.email = $1
		GROUP BY u.id`

	var c Credentials
	err := r.db.QueryRowContext(ctx, q, strings.ToLower(email)).
		Scan(&c.UserID, &c.PasswordHash, pq.Array(&c.Roles))

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &c, nil
}
