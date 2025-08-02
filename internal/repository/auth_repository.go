package repository

import (
	"context"
	"database/sql"
	"errors"
	"github.com/boysitorus/e-commerce-grpc/internal/entity"
	"time"
)

type IAuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*entity.User, error)
	InsertUser(ctx context.Context, user *entity.User) error
	UpdatePassword(ctx context.Context, userId string, hashedNewPassword string, updatedBy string) error
}

type authRepository struct {
	db *sql.DB
}

func (ar *authRepository) UpdatePassword(ctx context.Context, userId string, hashedNewPassword string, updatedBy string) error {
	query := "UPDATE \"user\" SET password = $1, updated_at = $2, updated_by = $3 WHERE id = $4"

	_, err := ar.db.ExecContext(ctx, query, hashedNewPassword, time.Now(), updatedBy, userId)

	if err != nil {
		return err
	}

	return nil
}

func (ar *authRepository) InsertUser(ctx context.Context, user *entity.User) error {
	_, err := ar.db.ExecContext(
		ctx,
		"INSERT INTO \"user\" (id, full_name, email, password, role_code, created_at, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7) ",
		user.Id,
		user.FullName,
		user.Email,
		user.Password,
		user.RoleCode,
		user.CreatedAt,
		user.CreatedBy)

	if err != nil {
		return err
	}
	return nil
}

func (ar *authRepository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := "SELECT id, email, password, full_name, role_code FROM \"user\" where email = $1 AND is_deleted IS false"
	row := ar.db.QueryRowContext(ctx, query, email)
	if row.Err() != nil {
		return nil, row.Err()
	}
	var user entity.User
	err := row.Scan(
		&user.Id,
		&user.Email,
		&user.Password,
		&user.FullName,
		&user.RoleCode,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func NewAuthRepository(db *sql.DB) IAuthRepository {
	return &authRepository{
		db: db,
	}
}
