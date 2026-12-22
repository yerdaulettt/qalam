package postgres

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, dbUrl string) (*pgxpool.Pool, error) {
	db, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		return nil, err
	}

	err = db.Ping(ctx)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func updateHelper(table string, columns []string) string {
	var b strings.Builder

	if len(columns) == 1 {
		fmt.Fprintf(&b, "update %s set %s = $1 where id = $2", table, columns[0])
		return b.String()
	}

	fmt.Fprintf(&b, "update %s set (%s) = (", table, strings.Join(columns, ", "))

	b.WriteString("$1")
	for i := range columns[1:] {
		b.WriteString(", $")
		b.WriteString(strconv.Itoa(i + 2))
	}

	fmt.Fprintf(&b, ") where id = $%d", len(columns)+1)

	return b.String()
}
