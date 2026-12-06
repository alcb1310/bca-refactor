package database

import (
	"context"

	"github.com/alcb1310/bca-refactor/internal/modules/users"
	"github.com/google/uuid"
)

func (db *Service) ListUsers(ctx context.Context) ([]users.User, error) {
	usrs := []users.User{}

	sql := "select id, name, email from \"user\" order by name"
	rows, err := db.DB.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		u := users.User{}
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}

		usrs = append(usrs, u)
	}

	return usrs, nil
}

func (db *Service) UserByID(ctx context.Context, id uuid.UUID) (users.User, error) {
	u := users.User{}
	sql := "select id, name, email from \"user\" where id = $1"
	err := db.DB.QueryRow(sql, id).Scan(&u.ID, &u.Name, &u.Email)
	if err != nil {
		return users.User{}, err
	}

	return u, nil

}

func (db *Service) CreateUser(ctx context.Context, payload users.UserCreate) (users.User, error) {
	user := users.User{}
	return user, nil
}

func (db *Service) UpdateUser(ctx context.Context, id uuid.UUID, payload users.User) (users.User, error) {
	user := users.User{}
	return user, nil
}

func (db *Service) DeleteUser(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (db *Service) ChangePassword(ctx context.Context, id uuid.UUID, payload string) error {
	return nil
}
