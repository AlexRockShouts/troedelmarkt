// Command seed creates an admin user and a fixed roster of buyer/seller
// test accounts, then writes the plaintext credentials to test-accounts.txt
// (gitignored). Idempotent: re-running updates passwords for existing emails.
// Also creates sample buyer agents and seller items.
//
// Usage: go run ./cmd/seed
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"troedelmarkt/backend/internal/config"
)

type seedUser struct {
	Email      string
	FirstName  string
	LastName   string
	Salutation string
	Lang       string
	Role       string
	Kind       string
}

const adminEmail = "alexrockshouts@gmail.com"

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		fail("connect db", err)
	}
	defer pool.Close()

	users := []seedUser{
		{Email: adminEmail, FirstName: "Alex", LastName: "Admin", Salutation: "Mr", Lang: "de", Role: "admin", Kind: "admin"},

		{Email: "buyer1@troedeltest.ch", FirstName: "Anna", LastName: "Müller", Salutation: "Mrs", Lang: "de", Role: "user", Kind: "buyer"},
		{Email: "buyer2@troedeltest.ch", FirstName: "Marc", LastName: "Dubois", Salutation: "Mr", Lang: "fr", Role: "user", Kind: "buyer"},
		{Email: "buyer3@troedeltest.ch", FirstName: "Giulia", LastName: "Rossi", Salutation: "Ms", Lang: "it", Role: "user", Kind: "buyer"},
		{Email: "buyer4@troedeltest.ch", FirstName: "Oliver", LastName: "Smith", Salutation: "Mr", Lang: "en", Role: "user", Kind: "buyer"},
		{Email: "buyer5@troedeltest.ch", FirstName: "Sara", LastName: "Keller", Salutation: "Ms", Lang: "de", Role: "user", Kind: "buyer"},

		{Email: "seller1@troedeltest.ch", FirstName: "Hans", LastName: "Weber", Salutation: "Mr", Lang: "de", Role: "user", Kind: "seller"},
		{Email: "seller2@troedeltest.ch", FirstName: "Claire", LastName: "Martin", Salutation: "Mrs", Lang: "fr", Role: "user", Kind: "seller"},
		{Email: "seller3@troedeltest.ch", FirstName: "Luca", LastName: "Bianchi", Salutation: "Mr", Lang: "it", Role: "user", Kind: "seller"},
		{Email: "seller4@troedeltest.ch", FirstName: "Emma", LastName: "Johnson", Salutation: "Ms", Lang: "en", Role: "user", Kind: "seller"},
		{Email: "seller5@troedeltest.ch", FirstName: "Felix", LastName: "Schmid", Salutation: "Mr", Lang: "de", Role: "user", Kind: "seller"},
	}

	creds := make([]string, 0, len(users))
	creds = append(creds, "# curiositytrove — test accounts")
	creds = append(creds, "# Generated: "+time.Now().Format(time.RFC3339))
	creds = append(creds, "# DO NOT COMMIT. This file is in .gitignore.")
	creds = append(creds, "")

	bucketed := map[string][]string{"admin": nil, "buyer": nil, "seller": nil}
	userIDs := make(map[string]string) // email → UUID

	for _, u := range users {
		password, err := randomPassword(16)
		if err != nil {
			fail("generate password", err)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			fail("hash password", err)
		}

		id, err := upsertUser(ctx, pool, u, string(hash))
		if err != nil {
			fail("upsert "+u.Email, err)
		}
		userIDs[u.Email] = id
		slog.Info("upserted user", "email", u.Email, "role", u.Role, "kind", u.Kind)

		line := fmt.Sprintf("%-32s  %s   (%s %s, %s)", u.Email, password, u.FirstName, u.LastName, u.Lang)
		bucketed[u.Kind] = append(bucketed[u.Kind], line)
	}

	// ── Buyer agents ──────────────────────────────────────────────────────
	buyerPrefs := []struct {
		Email      string
		Categories []string
		Keywords   []string
		MaxPrice   float64
		Strategy   string
		Rounds     int
		Auto       bool
	}{
		{Email: "buyer1@troedeltest.ch", Categories: []string{"Furniture", "Home"}, Keywords: []string{"vintage", "holz", "antik", "design"}, MaxPrice: 500, Strategy: "bargain", Rounds: 5, Auto: true},
		{Email: "buyer2@troedeltest.ch", Categories: []string{"Electronics"}, Keywords: []string{"apple", "macbook", "iphone", "samsung"}, MaxPrice: 800, Strategy: "fair", Rounds: 3, Auto: true},
		{Email: "buyer3@troedeltest.ch", Categories: []string{"Clothing", "Jewelry"}, Keywords: []string{"designer", "vintage", "handtasche", "gucci"}, MaxPrice: 300, Strategy: "quick", Rounds: 3, Auto: true},
		{Email: "buyer4@troedeltest.ch", Categories: []string{"Sports", "Vehicles"}, Keywords: []string{"bike", "mountainbike", "ski", "hiking"}, MaxPrice: 1200, Strategy: "fair", Rounds: 5, Auto: false},
		{Email: "buyer5@troedeltest.ch", Categories: []string{"Books", "Art"}, Keywords: []string{"erstausgabe", "signiert", "kunst", "fotografie"}, MaxPrice: 200, Strategy: "bargain", Rounds: 4, Auto: true},
	}

	// Clean existing test buyer prefs
	for _, bp := range buyerPrefs {
		pool.Exec(ctx, `DELETE FROM buyer_preferences WHERE buyer_id = $1`, userIDs[bp.Email])
	}

	for _, bp := range buyerPrefs {
		buyerID := userIDs[bp.Email]
		if buyerID == "" {
			continue
		}
		catsJSON, _ := json.Marshal(bp.Categories)
		kwJSON, _ := json.Marshal(bp.Keywords)
		_, err := pool.Exec(ctx, `
			INSERT INTO buyer_preferences (buyer_id, categories, keywords, max_price, auto_negotiate, max_negotiation_rounds, strategy, is_active)
			VALUES ($1, $2::jsonb, $3::jsonb, NULLIF($4,0), $5, $6, $7, true)
			ON CONFLICT DO NOTHING
		`, buyerID, catsJSON, kwJSON, bp.MaxPrice, bp.Auto, bp.Rounds, bp.Strategy)
		if err != nil {
			slog.Warn("skip buyer pref", "email", bp.Email, "err", err)
		} else {
			slog.Info("created buyer agent", "email", bp.Email, "categories", strings.Join(bp.Categories, ", "))
		}
	}

	// ── Seller items ───────────────────────────────────────────────────────
	sellerItems := []struct {
		Email       string
		Title       string
		Description string
		Category    string
		Subcategory string
		Condition   string
		Price       float64
		MinPrice    float64
		AITags      []string
	}{
		{Email: "seller1@troedeltest.ch", Title: "Antiker Holztisch Eiche massiv", Description: "Wunderschöner antiker Esstisch aus massiver Eiche. Ca. 80 Jahre alt, guter Zustand mit leichten Gebrauchsspuren. Masse: 180x90x75 cm. Perfekt fürs Landhaus oder die moderne Loft-Wohnung.", Category: "Furniture", Subcategory: "Tisch", Condition: "good", Price: 450, MinPrice: 350, AITags: []string{"antik", "eiche", "esstisch", "massivholz", "vintage", "landhaus", "80er"}},
		{Email: "seller1@troedeltest.ch", Title: "Vintage Stehlampe 60er Jahre", Description: "Original 60er Jahre Stehlampe mit verstellbarem Arm. Messingfuss, neuer Lampenschirm in creme. Funktioniert einwandfrei.", Category: "Home", Subcategory: "Lampe", Condition: "good", Price: 120, MinPrice: 90, AITags: []string{"vintage", "stehlampe", "messing", "60er", "design", "retro"}},
		{Email: "seller2@troedeltest.ch", Title: "MacBook Pro 14 M2 Pro 2023", Description: "MacBook Pro 14 pouces avec puce M2 Pro, 16 Go RAM, 512 Go SSD. Acheté en mars 2023, encore sous garantie Apple jusqu'en mars 2025. État comme neuf, toujours utilisé avec coque de protection. Vendu avec chargeur d'origine et boîte.", Category: "Electronics", Subcategory: "Laptop", Condition: "like_new", Price: 1800, MinPrice: 1500, AITags: []string{"apple", "macbook", "m2", "laptop", "2023", "garantie"}},
		{Email: "seller2@troedeltest.ch", Title: "iPhone 13 Pro 256 Go Bleu Alpin", Description: "iPhone 13 Pro en excellent état. 256 Go, couleur bleu alpin. Batterie à 89%. Livré avec câble et boîte d'origine. Coque et protection écran incluses.", Category: "Electronics", Subcategory: "Smartphone", Condition: "good", Price: 550, MinPrice: 450, AITags: []string{"iphone", "apple", "smartphone", "256gb", "13pro", "alpin"}},
		{Email: "seller3@troedeltest.ch", Title: "Borsa Gucci Marmont piccola", Description: "Borsa Gucci Marmont in pelle martellata nera. Piccola taglia, perfetta per sera o giorno. Acquisto 2022 a Milano, usata 3 volte. Con sacchetto antipolvere e scatola originale.", Category: "Clothing", Subcategory: "Borsa", Condition: "like_new", Price: 900, MinPrice: 750, AITags: []string{"gucci", "designer", "handtasche", "leder", "marmont", "italien"}},
		{Email: "seller3@troedeltest.ch", Title: "Collana d'oro 18 carati con perla", Description: "Collana in oro bianco 18 carati con perla dei Mari del Sud. Certificato di autenticità. Lunghezza 45 cm. Perfetta come regalo.", Category: "Jewelry", Subcategory: "Collana", Condition: "good", Price: 650, MinPrice: 500, AITags: []string{"gold", "perle", "collana", "18k", "schmuck", "zertifiziert"}},
		{Email: "seller4@troedeltest.ch", Title: "Mountain Bike Scott Scale 940", Description: "Scott Scale 940 hardtail mountain bike, size L. 29 inch wheels, Shimano Deore 12-speed, RockShox fork. Bought 2022, regularly serviced. Minor scratches on frame from normal trail use. Perfect for XC and trail riding. Includes pedals.", Category: "Sports", Subcategory: "Mountainbike", Condition: "good", Price: 1200, MinPrice: 950, AITags: []string{"mountainbike", "scott", "29zoll", "shimano", "hardtail", "bike"}},
		{Email: "seller4@troedeltest.ch", Title: "Ski Set Atomic Vantage 86 C", Description: "Atomic Vantage 86 C skis with atomic bindings. Length 175 cm, used 2 seasons (~20 days). Good condition, freshly waxed. Great all-mountain ski for intermediate to advanced skiers. Includes ski bag.", Category: "Sports", Subcategory: "Ski", Condition: "good", Price: 350, MinPrice: 250, AITags: []string{"ski", "atomic", "allmountain", "winter", "175cm", "bindung"}},
		{Email: "seller5@troedeltest.ch", Title: "Erstausgabe 'Der Zauberberg' Thomas Mann", Description: "Seltene Erstausgabe von Thomas Manns 'Der Zauberberg' aus dem Jahr 1924. Guter Zustand, leichte Altersspuren am Einband. Alle Seiten intakt. Mit originalem Schutzumschlag.", Category: "Books", Subcategory: "Erstausgabe", Condition: "fair", Price: 2500, MinPrice: 2000, AITags: []string{"erstausgabe", "thomasmann", "zauberberg", "1924", "sammler", "literatur"}},
		{Email: "seller5@troedeltest.ch", Title: "Ölgemälde Alpenlandschaft signiert", Description: "Wunderschönes Ölgemälde einer Schweizer Alpenlandschaft mit Matterhorn im Hintergrund. Signiert vom Künstler H. Brunner (1940er). Gerahmt in originalem Goldrahmen. Masse: 60x80 cm.", Category: "Art", Subcategory: "Gemälde", Condition: "good", Price: 380, MinPrice: 300, AITags: []string{"ölgemälde", "alpen", "matterhorn", "signiert", "brunner", "1940", "kunst"}},
	}

	// Clean existing test seller items
	for _, si := range sellerItems {
		pool.Exec(ctx, `DELETE FROM items WHERE seller_id = $1`, userIDs[si.Email])
	}

	for _, si := range sellerItems {
		sellerID := userIDs[si.Email]
		if sellerID == "" {
			continue
		}
		tagsJSON, _ := json.Marshal(si.AITags)
		var itemID string
		err := pool.QueryRow(ctx, `
			INSERT INTO items (seller_id, title, description, category, subcategory, condition, asking_price, min_acceptable_price, currency, status, rarity_score, ai_tags)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'CHF', 'draft', $9, $10::jsonb)
			RETURNING id
		`, sellerID, si.Title, si.Description, si.Category, si.Subcategory, si.Condition, si.Price, si.MinPrice, 0.5, tagsJSON).Scan(&itemID)
		if err != nil {
			slog.Warn("skip seller item", "email", si.Email, "title", si.Title, "err", err)
			continue
		}
		slog.Info("created item", "email", si.Email, "title", si.Title, "id", itemID)

		// Publish item (set active) and trigger buyer agent matching
		_, _ = pool.Exec(ctx, `UPDATE items SET status = 'active' WHERE id = $1`, itemID)
		matchBuyerAgents(ctx, pool, itemID)
	}

	// ── Write credentials file ──────────────────────────────────────────────
	creds = append(creds, "## Admin")
	creds = append(creds, bucketed["admin"]...)
	creds = append(creds, "")
	creds = append(creds, "## Buyers (5)")
	creds = append(creds, bucketed["buyer"]...)
	creds = append(creds, "")
	creds = append(creds, "## Sellers (5)")
	creds = append(creds, bucketed["seller"]...)
	creds = append(creds, "")

	out := strings.Join(creds, "\n")
	if err := os.WriteFile("test-accounts.txt", []byte(out), 0600); err != nil {
		fail("write file", err)
	}

	fmt.Println("\n✓ Created", len(users), "users with profiles in de/fr/it/en")
	fmt.Println("✓ Created buyer agents for all 5 buyers")
	fmt.Println("✓ Created 10 items for sellers (2 each, published with agent matching)")
	fmt.Println("✓ Credentials written to ./test-accounts.txt (mode 0600)")
}

func upsertUser(ctx context.Context, pool *pgxpool.Pool, u seedUser, hash string) (string, error) {
	var id string
	err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, first_name, last_name, salutation, preferred_lang, role)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (email) DO UPDATE
		SET password_hash  = EXCLUDED.password_hash,
		    first_name     = EXCLUDED.first_name,
		    last_name      = EXCLUDED.last_name,
		    salutation      = EXCLUDED.salutation,
		    preferred_lang = EXCLUDED.preferred_lang,
		    role           = EXCLUDED.role,
		    is_active      = true,
		    updated_at     = NOW()
		RETURNING id
	`, u.Email, hash, u.FirstName, u.LastName, u.Salutation, u.Lang, u.Role).Scan(&id)
	if err != nil && err != pgx.ErrNoRows {
		return "", err
	}
	return id, nil
}

func randomPassword(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return strings.TrimRight(base64.URLEncoding.EncodeToString(b), "="), nil
}

func matchBuyerAgents(ctx context.Context, pool *pgxpool.Pool, itemID string) {
	var sellerID string
	var title, description, category string
	var askingPrice float64
	err := pool.QueryRow(ctx, `
		SELECT seller_id, title, COALESCE(description, ''), category, asking_price
		FROM items WHERE id = $1
	`, itemID).Scan(&sellerID, &title, &description, &category, &askingPrice)
	if err != nil {
		return
	}

	rows, err := pool.Query(ctx, `
		SELECT bp.id, bp.buyer_id, COALESCE(bp.max_price, $5 * 1.5), bp.auto_negotiate, bp.max_negotiation_rounds, bp.strategy
		FROM buyer_preferences bp
		WHERE bp.is_active = true
		  AND bp.buyer_id != $1
		  AND (
		    bp.categories @> jsonb_build_array($2::text)
		    OR EXISTS (
		      SELECT 1 FROM jsonb_array_elements_text(
		        CASE WHEN jsonb_typeof(bp.keywords) = 'array' THEN bp.keywords ELSE '[]'::jsonb END
		      ) k
		      WHERE EXISTS (
		        SELECT 1 FROM items i2 WHERE i2.id = $6 AND i2.ai_tags ? k
		      )
		    )
		    OR EXISTS (
		      SELECT 1 FROM jsonb_array_elements_text(
		        CASE WHEN jsonb_typeof(bp.keywords) = 'array' THEN bp.keywords ELSE '[]'::jsonb END
		      ) k
		      WHERE $3 ILIKE '%' || k || '%'
		         OR $4 ILIKE '%' || k || '%'
		         OR EXISTS (
		           SELECT 1 FROM item_translations it
		           WHERE it.item_id = $6
		             AND (it.title ILIKE '%' || k || '%' OR it.description ILIKE '%' || k || '%')
		         )
		    )
		  )
		  AND (bp.max_price IS NULL OR bp.max_price >= $5 * 0.65)
	`, sellerID, category, title, description, askingPrice, itemID)
	if err != nil {
		return
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var prefID, buyerID string
		var maxPrice float64
		var autoNeg bool
		var maxRounds int
		var strategy string
		if err := rows.Scan(&prefID, &buyerID, &maxPrice, &autoNeg, &maxRounds, &strategy); err != nil {
			continue
		}
		count++

		// Send notification
		notifData, _ := json.Marshal(map[string]string{"item_id": itemID})
		pool.Exec(ctx, `INSERT INTO notifications (user_id, type, title, message, data) VALUES ($1, $2, $3, $4, $5)`,
			buyerID, "new_item_match", "New match: "+title,
			fmt.Sprintf("An item matching your preferences is available for CHF %.2f", askingPrice), notifData)

		// Auto-create negotiation
		if autoNeg {
			offer := askingPrice * 0.8 // simple initial offer at 80%
			if maxPrice > 0 && offer > maxPrice*0.9 {
				offer = maxPrice * 0.9
			}
			var negID string
			err := pool.QueryRow(ctx, `
				INSERT INTO negotiations (item_id, buyer_id, seller_id, status, current_price, max_rounds, round, next_action_at)
				VALUES ($1, $2, $3, 'active', $4, $5, 1, NOW() + INTERVAL '10 seconds')
				RETURNING id
			`, itemID, buyerID, sellerID, offer, maxRounds).Scan(&negID)
			if err == nil {
				pool.Exec(ctx, `INSERT INTO negotiation_messages (negotiation_id, sender_type, message, proposed_price)
					VALUES ($1, 'buyer_agent', $2, $3)`,
					negID, fmt.Sprintf("Hi! I'm interested in this item and would like to offer CHF %.2f.", offer), offer)
				slog.Info("auto-negotiation started", "item", title, "buyer", buyerID, "offer", fmt.Sprintf("%.2f", offer))
			}
		}
	}
	if count > 0 {
		slog.Info("buyer agents matched", "item", title, "matches", count)
	}
}

func fail(msg string, err error) {
	slog.Error(msg, "error", err)
	os.Exit(1)
}
