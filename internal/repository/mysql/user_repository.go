package mysql

import (
	"database/sql"
	"tasky-api/internal/model"
	"tasky-api/internal/repository"
	"github.com/jmoiron/sqlx"
)

type userRepository struct {
	db *sqlx.DB
}

// NewUserRepository creates a new MySQL user repository
func NewUserRepository(db *sqlx.DB) repository.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *model.User) error {
	query := `INSERT INTO users (email, password_hash, created_at, updated_at) 
	          VALUES (?, ?, NOW(), NOW())`

	result, err := r.db.Exec(query, user.Email, user.Password)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	user.ID = uint(id)
	return nil
}

func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	query := `SELECT id, email, password_hash, created_at, updated_at 
	          FROM users WHERE email = ?`

	user := &model.User{}
	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *userRepository) FindByID(id uint) (*model.User, error) {
	query := `SELECT id, email, password_hash, created_at, updated_at 
	          FROM users WHERE id = ?`

	user := &model.User{}
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, repository.ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
