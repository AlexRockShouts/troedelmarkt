package router

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"troedelmarkt/backend/internal/addresses"
	"troedelmarkt/backend/internal/admin"
	"troedelmarkt/backend/internal/agents"
	"troedelmarkt/backend/internal/auth"
	"troedelmarkt/backend/internal/config"
	"troedelmarkt/backend/internal/items"
	"troedelmarkt/backend/internal/negotiations"
	"troedelmarkt/backend/internal/notifications"
	"troedelmarkt/backend/internal/profiles"
	"troedelmarkt/backend/internal/transactions"
	"troedelmarkt/backend/pkg/deepl"
	"troedelmarkt/backend/pkg/sendcloud"
	stripepkg "troedelmarkt/backend/pkg/stripe"
	"troedelmarkt/backend/pkg/swisspost"
	"troedelmarkt/backend/pkg/xai"
)

func New(
	cfg *config.Config,
	pool *pgxpool.Pool,
	agentSvc *agents.Service,
	xaiClient xai.Clienter,
	deeplClient deepl.Translator,
	stripeClient stripepkg.Payer,
	sendcloudClient sendcloud.Shipper,
	swisspostClient swisspost.Producter,
) http.Handler {
	authRepo := auth.NewRepository(pool)
	authSvc := auth.NewService(authRepo, cfg.JWTSecret)
	authHandler := auth.NewHandler(authSvc)

	adminRepo := admin.NewRepository(pool)
	adminHandler := admin.NewHandler(adminRepo)

	itemsRepo := items.NewRepository(pool)
	itemsSvc := items.NewService(itemsRepo, xaiClient, deeplClient, agentSvc, cfg.UploadsDir)
	itemsHandler := items.NewHandler(itemsSvc)

	negRepo := negotiations.NewRepository(pool)
	negHandler := negotiations.NewHandler(negRepo, agentSvc)

	notifRepo := notifications.NewRepository(pool)
	notifHandler := notifications.NewHandler(notifRepo)

	txRepo := transactions.NewRepository(pool)
	txHandler := transactions.NewHandler(txRepo, authRepo, stripeClient, sendcloudClient, swisspostClient, cfg.StripeWebhookSecret)

	addrRepo := addresses.NewRepository(pool)
	addrSvc := addresses.NewService(addrRepo)
	addrHandler := addresses.NewHandler(addrSvc)

	profileHandler := profiles.NewHandler(authRepo, stripeClient)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(slogLogger)
	r.Use(slogRecoverer)
	r.Use(corsMiddleware(cfg.FrontendURL))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Serve uploaded item images
	fs := http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadsDir)))
	r.Handle("/uploads/*", fs)

	r.Route("/api/v1", func(r chi.Router) {
		// ── Public ──────────────────────────────────────────────────────────
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		// Stripe webhook receives raw body — no auth, no JSON middleware
		r.Post("/webhooks/stripe", txHandler.StripeWebhook)

		// Public search
		r.Get("/search", itemsHandler.Search)
		r.Get("/items/{id}", itemsHandler.GetByID)

		// ── Authenticated ────────────────────────────────────────────────────
		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware(cfg.JWTSecret))

			r.Post("/auth/logout", authHandler.Logout)
			r.Get("/me", authHandler.Me)
			r.Put("/me", authHandler.UpdateProfile)
			r.Post("/me/avatar", authHandler.UploadAvatar)

			// Items (seller)
			r.Get("/items", itemsHandler.ListMine)
			r.Post("/items", itemsHandler.Create)
			r.Put("/items/{id}", itemsHandler.Update)
			r.Post("/items/{id}/images", itemsHandler.UploadImage)
			r.Post("/items/{id}/analyze", itemsHandler.Analyze)
			r.Post("/items/{id}/refine", itemsHandler.Refine)
			r.Post("/items/{id}/publish", itemsHandler.Publish)
			r.Post("/items/{id}/cancel", itemsHandler.Cancel)
			r.Get("/items/{id}/agent", itemsHandler.GetAgentConfig)
			r.Put("/items/{id}/agent", itemsHandler.UpdateAgentConfig)

			// Buyer agent preferences
			r.Get("/preferences", negHandler.ListPreferences)
			r.Post("/preferences", negHandler.CreatePreference)
			r.Put("/preferences/{id}", negHandler.UpdatePreference)
			r.Post("/preferences/refine", negHandler.RefinePreferences)
			r.Delete("/preferences/{id}", negHandler.DeletePreference)

			// Negotiations
			r.Get("/negotiations", negHandler.ListMine)
			r.Get("/negotiations/{id}", negHandler.GetByID)
			r.Post("/negotiations/{id}/respond", negHandler.Respond)

			// Transactions
			r.Get("/transactions", txHandler.ListMine)
			r.Get("/transactions/{id}", txHandler.GetByID)
			r.Post("/transactions/{id}/pay", txHandler.Pay)
			r.Post("/transactions/{id}/ship", txHandler.Ship)

			// Notifications
			r.Get("/notifications", notifHandler.List)
			r.Put("/notifications/{id}/read", notifHandler.MarkRead)
			r.Put("/notifications/read-all", notifHandler.MarkAllRead)

			// Shipping
			r.Get("/shipping/methods", txHandler.ShippingMethods)

			// Addresses
			r.Route("/addresses", func(r chi.Router) {
				r.Use(auth.Middleware(cfg.JWTSecret)) // already in group
				r.Get("/", addrHandler.List)
				r.Post("/", addrHandler.Create)
				r.Route("/{id}", func(r chi.Router) {
					r.Get("/", addrHandler.Get)
					r.Put("/", addrHandler.Update)
					r.Delete("/", addrHandler.Delete)
					r.Put("/default-shipping", addrHandler.SetDefaultShipping)
				})
			})

			// Profile
			r.Get("/profile/setup-intent", profileHandler.SetupIntent)
		})

		// ── Admin ────────────────────────────────────────────────────────────
		r.Group(func(r chi.Router) {
			r.Use(auth.Middleware(cfg.JWTSecret))
			r.Use(auth.AdminOnly)

			r.Get("/admin/dashboard", adminHandler.Dashboard)
			r.Get("/admin/transactions", adminHandler.ListTransactions)
			r.Put("/admin/transactions/{id}/resolve", adminHandler.ResolveTransaction)
			r.Get("/admin/users", adminHandler.ListUsers)
			r.Put("/admin/users/{id}/deactivate", adminHandler.DeactivateUser)
			r.Get("/admin/audit-log", adminHandler.AuditLog)
		})
	})

	return r
}

// slogLogger logs HTTP requests using slog (JSON-structured, level INFO).
func slogLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		status := ww.Status()
		level := slog.LevelInfo
		if status >= 500 {
			level = slog.LevelError
		} else if status >= 400 {
			level = slog.LevelWarn
		}
		slog.LogAttrs(r.Context(), level, "http",
			slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.String("query", r.URL.RawQuery),
			slog.Int("status", status),
			slog.Int("bytes", ww.BytesWritten()),
			slog.Duration("duration", time.Since(start)),
			slog.String("remote", r.RemoteAddr),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)
	})
}

// slogRecoverer recovers from panics, logs them with slog, and returns 500.
func slogRecoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rvr := recover(); rvr != nil {
				slog.Error("panic recovered",
					slog.String("request_id", middleware.GetReqID(r.Context())),
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.Any("panic", rvr),
				)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func corsMiddleware(frontendURL string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", frontendURL)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
