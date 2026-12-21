package postgres

import (
	"context"

	"user-service/internal/user"

	"github.com/jackc/pgx/v5/pgxpool"
)

type adminRepo struct {
	db *pgxpool.Pool
}

func NewAdminRepo(db *pgxpool.Pool) *adminRepo {
	return &adminRepo{db: db}
}

func (r *adminRepo) GetUsers(ctx context.Context, cursor, limit int) ([]user.User, error) {
	q := "select id, name, username, role from users where id >= $1 limit $2"

	rows, err := r.db.Query(ctx, q, cursor, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []user.User
	for rows.Next() {
		var u user.User

		err = rows.Scan(&u.Id, &u.Name, &u.Username, &u.Role)
		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}

func (r *adminRepo) DeleteUser(ctx context.Context, id int) error {
	res, err := r.db.Exec(ctx, "delete from users where id = $1", id)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return user.ErrNotFound
	}

	return nil
}
