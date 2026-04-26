package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"troedelmarkt/backend/internal/config"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("connect", slog.String("error", err.Error()))
		return
	}
	defer pool.Close()

	var count int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE is_active = true`).Scan(&count)
	if err != nil {
		fmt.Println("Query error:", err)
		return
	}
	fmt.Printf("Active users count: %d\n", count)

	fmt.Println("\nUsers:")
	rows, err := pool.Query(ctx, `SELECT id, email, first_name, last_name, role, preferred_lang FROM users WHERE is_active = true ORDER BY email`)
	if err != nil {
		fmt.Println("Query list error:", err)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var id, email, first, last, role, lang string
		err := rows.Scan(&id, &email, &first, &last, &role, &lang)
		if err != nil {
			fmt.Println("Scan error:", err)
			continue
		}
		fmt.Printf("- %s (%s %s, %s, %s)\n", email, first, last, lang, role)
	}
}
