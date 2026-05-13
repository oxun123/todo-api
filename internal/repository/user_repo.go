package repository

import (
	"context"
	"fmt"
	"time"
	"todo-api/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUser(pool *pgxpool.Pool, user *models.User) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO users(email, password)
		VALUES($1, $2)
		RETURNING id, email, password, created_at, updated_at
	`
	err := pool.QueryRow(ctx, query, user.Email, user.Password).Scan(
		&user.Id,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func GetAllUser(pool *pgxpool.Pool) ([]*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, email, password, created_at, updated_at
		FROM users
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}

	var users []*models.User
	for rows.Next() {
		user := models.User{}
		err = rows.Scan(
			&user.Id,
			&user.Email,
			&user.Password,
			&user.CreatedAt,
			&user.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, &user)
	}

	return users, nil
}

func GetUserByEmail(pool *pgxpool.Pool, email string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, email, password, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	user := models.User{}

	err := pool.QueryRow(ctx, query, email).Scan(
		&user.Id,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func UpdateUser(pool *pgxpool.Pool, user *models.User) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		UPDATE users
		SET email = $1, password = $2, updated_at = current_timestamp
		WHERE id = $3
		RETURNING id, email, password, created_at, updated_at
	`

	err := pool.QueryRow(ctx, query, user.Email, user.Password, user.Id).Scan(
		&user.Id,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func DeleteUser(pool *pgxpool.Pool, email string) (error, int) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		DELETE FROM users
		WHERE email = $1
		RETURNING id, email, password, created_at, updated_at
	`

	commandTag, err := pool.Exec(ctx, query, email)
	if err != nil {
		return err, 1
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("User with email %s not found", email), 2
	}

	return nil, 0
}
