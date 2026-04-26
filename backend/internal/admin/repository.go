package admin

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DashboardStats struct {
	TotalTransactions  int     `json:"total_transactions"`
	CompletedThisMonth int     `json:"completed_this_month"`
	TotalVolumeCHF     float64 `json:"total_volume_chf"`
	PlatformFeesCHF    float64 `json:"platform_fees_chf"`
	ActiveNegotiations int     `json:"active_negotiations"`
	OpenDisputes       int     `json:"open_disputes"`
	RegisteredUsers    int     `json:"registered_users"`
}

type TransactionRow struct {
	ID          uuid.UUID `json:"id"`
	ItemTitle   string    `json:"item_title"`
	BuyerEmail  string    `json:"buyer_email"`
	SellerEmail string    `json:"seller_email"`
	FinalPrice  float64   `json:"final_price"`
	PlatformFee float64   `json:"platform_fee"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type UserRow struct {
	ID               uuid.UUID `json:"id"`
	Email            string    `json:"email"`
	FirstName        string    `json:"first_name"`
	LastName         string    `json:"last_name"`
	Role             string    `json:"role"`
	IsActive         bool      `json:"is_active"`
	TransactionCount int       `json:"transaction_count"`
	CreatedAt        time.Time `json:"created_at"`
}

type AuditEntry struct {
	ID         uuid.UUID      `json:"id"`
	EntityType string         `json:"entity_type"`
	EntityID   uuid.UUID      `json:"entity_id"`
	Action     string         `json:"action"`
	ActorType  string         `json:"actor_type"`
	ActorEmail string         `json:"actor_email"`
	Details    map[string]any `json:"details"`
	CreatedAt  time.Time      `json:"created_at"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Dashboard(ctx context.Context) (*DashboardStats, error) {
	var s DashboardStats
	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(*)                                                       AS total,
			COUNT(*) FILTER (WHERE created_at >= date_trunc('month', NOW())
			                    AND status = 'completed')                  AS this_month,
			COALESCE(SUM(final_price)   FILTER (WHERE status = 'completed'), 0) AS volume,
			COALESCE(SUM(platform_fee)  FILTER (WHERE status = 'completed'), 0) AS fees,
			COUNT(*) FILTER (WHERE status = 'disputed')                    AS disputes
		FROM transactions
	`).Scan(&s.TotalTransactions, &s.CompletedThisMonth, &s.TotalVolumeCHF, &s.PlatformFeesCHF, &s.OpenDisputes)
	if err != nil {
		return nil, fmt.Errorf("dashboard stats: %w", err)
	}

	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM negotiations WHERE status = 'active'`).
		Scan(&s.ActiveNegotiations); err != nil {
		return nil, fmt.Errorf("active negotiations: %w", err)
	}

	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).
		Scan(&s.RegisteredUsers); err != nil {
		return nil, fmt.Errorf("user count: %w", err)
	}

	return &s, nil
}

func (r *Repository) Transactions(ctx context.Context, status string, limit, offset int) ([]TransactionRow, error) {
	query := `
		SELECT t.id, i.title, b.email, s.email, t.final_price, t.platform_fee, t.status, t.created_at
		FROM transactions t
		JOIN items i ON i.id = t.item_id
		JOIN users b ON b.id = t.buyer_id
		JOIN users s ON s.id = t.seller_id
	`
	args := []any{limit, offset}
	if status != "" {
		query += " WHERE t.status = $3"
		args = append(args, status)
	}
	query += " ORDER BY t.created_at DESC LIMIT $1 OFFSET $2"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	var out []TransactionRow
	for rows.Next() {
		var t TransactionRow
		if err := rows.Scan(&t.ID, &t.ItemTitle, &t.BuyerEmail, &t.SellerEmail,
			&t.FinalPrice, &t.PlatformFee, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

func (r *Repository) ResolveTransaction(ctx context.Context, id uuid.UUID, newStatus, note string, adminID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE transactions SET status=$1, notes=COALESCE(NULLIF($2,''), notes), updated_at=NOW()
		WHERE id=$3
	`, newStatus, note, id)
	if err != nil {
		return fmt.Errorf("resolve transaction: %w", err)
	}
	return r.audit(ctx, "transaction", id, adminID, "status_changed_by_admin", "admin",
		map[string]any{"new_status": newStatus, "note": note})
}

func (r *Repository) Users(ctx context.Context, search string, limit, offset int) ([]UserRow, error) {
	query := `
		SELECT u.id, u.email, u.first_name, u.last_name, u.role, u.is_active,
		       COUNT(t.id) AS tx_count, u.created_at
		FROM users u
		LEFT JOIN transactions t ON t.buyer_id = u.id OR t.seller_id = u.id
	`
	args := []any{limit, offset}
	if search != "" {
		query += " WHERE u.email ILIKE $3 OR u.first_name ILIKE $3 OR u.last_name ILIKE $3"
		args = append(args, "%"+search+"%")
	}
	query += " GROUP BY u.id ORDER BY u.created_at DESC LIMIT $1 OFFSET $2"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var out []UserRow
	for rows.Next() {
		var u UserRow
		if err := rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName,
			&u.Role, &u.IsActive, &u.TransactionCount, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

func (r *Repository) DeactivateUser(ctx context.Context, userID, adminID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET is_active=false, updated_at=NOW() WHERE id=$1`, userID)
	if err != nil {
		return err
	}
	return r.audit(ctx, "user", userID, adminID, "deactivated_by_admin", "admin", nil)
}

func (r *Repository) AuditLog(ctx context.Context, entityType string, limit, offset int) ([]AuditEntry, error) {
	query := `
		SELECT al.id, al.entity_type, al.entity_id, al.action, al.actor_type,
		       COALESCE(u.email, ''), COALESCE(al.details, '{}'), al.created_at
		FROM audit_log al
		LEFT JOIN users u ON u.id = al.actor_id
	`
	args := []any{limit, offset}
	if entityType != "" {
		query += " WHERE al.entity_type = $3"
		args = append(args, entityType)
	}
	query += " ORDER BY al.created_at DESC LIMIT $1 OFFSET $2"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit log: %w", err)
	}
	defer rows.Close()

	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.EntityType, &e.EntityID, &e.Action,
			&e.ActorType, &e.ActorEmail, &e.Details, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

func (r *Repository) audit(ctx context.Context, entityType string, entityID, actorID uuid.UUID, action, actorType string, details map[string]any) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO audit_log (entity_type, entity_id, action, actor_id, actor_type, details)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, entityType, entityID, action, actorID, actorType, details)
	return err
}
