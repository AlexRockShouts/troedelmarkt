package agents

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

const workerInterval = 10 * time.Second

// StartWorker runs a background loop that processes all pending negotiation steps.
// It returns when ctx is cancelled.
func (s *Service) StartWorker(ctx context.Context) {
	slog.Info("agent worker starting", "interval", workerInterval)
	ticker := time.NewTicker(workerInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			slog.Info("agent worker stopping")
			return
		case <-ticker.C:
			if err := s.processPendingNegotiations(ctx); err != nil {
				slog.Error("agent worker error", "error", err)
			}
		}
	}
}

func (s *Service) processPendingNegotiations(ctx context.Context) error {
	rows, err := s.db.Query(ctx, `
		SELECT id FROM negotiations
		WHERE status = 'active'
		  AND next_action_at <= NOW()
		ORDER BY next_action_at ASC
		LIMIT 50
	`)
	if err != nil {
		return err
	}

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()

	for _, id := range ids {
		if err := s.ProcessNegotiation(ctx, id); err != nil {
			slog.Error("process negotiation", "id", id, "error", err)
			_, _ = s.db.Exec(ctx, `
				UPDATE negotiations SET next_action_at = NOW() + INTERVAL '5 minutes' WHERE id = $1
			`, id)
		}
	}

	if len(ids) > 0 {
		slog.Info("agent worker processed negotiations", "count", len(ids))
	}
	return nil
}
