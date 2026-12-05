package database

import "github.com/jackc/pgx/v5/pgxpool"

type Handle struct{ Pool *pgxpool.Pool }
