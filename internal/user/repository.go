package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidInvitation = errors.New("invalid invitation")
	ErrUserExists        = errors.New("user already exists")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func (repo *Repository) EmailExists(ctx context.Context, email string) (bool, error) {
	var exists bool

	query := `SELECT EXISTS (
			SELECT 1 FROM users WHERE email = $1
		)
	`

	err := repo.db.QueryRow(ctx, query, email).Scan(&exists)

	return exists, err
}

func (repo *Repository) FindUserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	query := `SELECT * FROM users WHERE email = $1`

	err := repo.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	return user, err
}

func (repo *Repository) Register(
	ctx context.Context,
	user *User,
	invitationCode string,
) error {

	tx, err := repo.db.Begin(ctx)

	if err != nil {
		return err
	}

	defer tx.Rollback(context.Background())

	hash := sha256.Sum256([]byte(invitationCode))
	codeHash := hex.EncodeToString(hash[:])

	// Validate and consume invitation
	err = tx.QueryRow(ctx, `
		UPDATE invitations
		SET used_at = NOW()
		WHERE code_hash = $1
		AND email = $2
		AND used_at IS NULL
		AND expires_at > NOW()
		RETURNING role
	`, codeHash, user.Email).Scan(&user.Role)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidInvitation
	}

	if err != nil {
		return err
	}

	// Create user
	err = tx.QueryRow(ctx, `
		INSERT INTO users (
			username,
			email,
			password_hash,
			role
		)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING
		RETURNING id
	`,
		user.Username,
		user.Email,
		user.PasswordHash,
		user.Role,
	).Scan(&user.ID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserExists
	}

	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
