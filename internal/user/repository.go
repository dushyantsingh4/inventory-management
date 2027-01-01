package user

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"inventory-management/internal/role"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInvalidInvitation = errors.New("invalid invitation")
	ErrUserExists        = errors.New("user already exists")
)

type Repository struct {
	db *gorm.DB
}

type invitationResult struct {
	Role role.UserRole
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (repo *Repository) EmailExists(ctx context.Context, email string) (bool, error) {
	count, err := gorm.G[User](repo.db).Where("email = ?", email).Count(ctx, "*")

	return count > 0, err
}

func (repo *Repository) FindUserByEmail(ctx context.Context, email string) (User, error) {
	// user, err := repo.db.WithContext(ctx).Where("email = ?", email).Take(&user).Error
	user, err := gorm.G[User](repo.db).Where("email = ?", email).First(ctx)
	return user, err
}

func (repo *Repository) Register(
	ctx context.Context,
	user *User,
	invitationCode string,
) error {

	hash := sha256.Sum256([]byte(invitationCode))
	codeHash := hex.EncodeToString(hash[:])

	newUser := *user
	err := repo.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var invitation invitationResult
		result := tx.Model(&invitation).
			Table("invitations").
			Where("code_hash = ?", codeHash).
			Where("email = ?", newUser.Email).
			Where("used_at IS NULL").
			Where("expires_at > NOW()").
			Clauses(clause.Returning{
				Columns: []clause.Column{
					{Name: "role"},
				},
			}).
			Update("used_at", gorm.Expr("NOW()"))

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return ErrInvalidInvitation
		}

		newUser.Role = invitation.Role

		result = tx.
			Select("Username", "Email", "PasswordHash", "Role").
			Clauses(clause.OnConflict{
				DoNothing: true,
			}).
			Create(&newUser)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return ErrUserExists
		}

		return nil
	})

	if err != nil {
		return err
	}

	*user = newUser

	return nil
}
