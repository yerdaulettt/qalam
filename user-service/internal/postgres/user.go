package postgres

import (
	"context"
	"errors"

	"user-service/internal/user"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type userRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *userRepo {
	return &userRepo{db: db}
}

func (r *userRepo) GetUsernameStatus(ctx context.Context, username string) (bool, error) {
	var id int

	err := r.db.QueryRow(ctx, "select id from users where username = $1", username).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return true, nil
		}

		return false, err
	}

	if id != 0 {
		return false, nil
	}

	return true, nil
}

func (r *userRepo) GetUser(ctx context.Context, username string) (user.UserVerify, error) {
	var u user.UserVerify

	err := r.db.QueryRow(ctx, "select id, role, hash from users where username = $1", username).Scan(&u.Id, &u.Role, &u.Hash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.UserVerify{}, user.ErrNotFound
		}

		return user.UserVerify{}, err
	}

	return u, nil
}

func (r *userRepo) GetMyProfile(ctx context.Context, userId int) (user.User, error) {
	query := "select id, name, username, role from users where id = $1"
	var u user.User

	err := r.db.QueryRow(ctx, query, userId).Scan(&u.Id, &u.Name, &u.Username, &u.Role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return user.User{}, user.ErrNotFound
		}

		return user.User{}, err
	}

	return u, nil
}

func (r *userRepo) UpdateMyProfile(ctx context.Context, u user.UserUpdate, eventType string, event user.UserEvent) error {
	t, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer t.Rollback(ctx)

	columns := []string{}
	params := []any{}

	if u.Name != "" {
		columns = append(columns, "name")
		params = append(params, u.Name)
	}

	if u.Username != "" {
		columns = append(columns, "username")
		params = append(params, u.Username)
	}

	if u.Password != "" {
		columns = append(columns, "hash")
		params = append(params, u.Password)
	}

	q := updateHelper("users", columns)
	params = append(params, u.Id)

	_, err = t.Exec(ctx, q, params...)
	if err != nil {
		if err, ok := err.(*pgconn.PgError); ok && err.Code == "23505" {
			return user.ErrUsername
		}

		return err
	}

	_, err = t.Exec(ctx, "insert into outbox (event_type, event) values ($1, $2)", eventType, event)
	if err != nil {
		return err
	}

	err = t.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (r *userRepo) Register(ctx context.Context, event string, newUser user.RegisterReq) (user.User, error) {
	t, err := r.db.Begin(ctx)
	if err != nil {
		return user.User{}, err
	}
	defer t.Rollback(ctx)

	query := "insert into users (name, username, role, hash) values ($1, $2, $3, $4) returning id, name, username, role"
	var u user.User

	err = t.QueryRow(ctx, query, newUser.Name, newUser.Username, newUser.Role, newUser.Password).Scan(&u.Id, &u.Name, &u.Username, &u.Role)
	if err != nil {
		return user.User{}, err
	}

	_, err = t.Exec(ctx, "insert into outbox (event_type, event) values ($1, $2)", event, user.UserEvent{UserId: u.Id, Username: u.Username})
	if err != nil {
		return user.User{}, err
	}

	err = t.Commit(ctx)
	if err != nil {
		return user.User{}, err
	}

	return u, nil
}

func (r *userRepo) DeleteMyProfile(ctx context.Context, userId int, eventType string, event user.UserDeleted) error {
	t, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer t.Rollback(ctx)

	_, err = t.Exec(ctx, "delete from users where id = $1", userId)
	if err != nil {
		return err
	}

	_, err = t.Exec(ctx, "insert into outbox (event_type, event) values ($1, $2)", eventType, event)
	if err != nil {
		return err
	}

	err = t.Commit(ctx)
	if err != nil {
		return err
	}

	return nil
}
