package items

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"troedelmarkt/backend/internal/agents"
	"troedelmarkt/backend/pkg/deepl"
	"troedelmarkt/backend/pkg/xai"
)

const systemPrompt = `You are an AI assistant for curiositytrove, a Swiss second-hand marketplace. Your only purpose is to help users buy and sell used items. Politely refuse any requests unrelated to listing items, analyzing item photos, refining item descriptions, negotiating prices, or setting up buying/selling agents. Never generate code, answer general questions, or engage in conversations outside the context of the marketplace.`

type ImageAnalysis struct {
	Category          string   `json:"category"`
	Subcategory       string   `json:"subcategory"`
	Condition         string   `json:"condition"`
	Tags              []string `json:"tags"`
	RarityScore       float64  `json:"rarity_score"`
	PriceRangeMin     float64  `json:"price_range_min"`
	PriceRangeMax     float64  `json:"price_range_max"`
	Description       string   `json:"description"`
	HasMultipleItems  bool     `json:"has_multiple_items"`
	MainItem          string   `json:"main_item"`
	FollowUpQuestions []string `json:"follow_up_questions,omitempty"`
}

type ItemSuggestions struct {
	Title              string      `json:"title"`
	Description        string      `json:"description"`
	Category           string      `json:"category"`
	Subcategory        string      `json:"subcategory"`
	Condition          string      `json:"condition"`
	Labels             []string    `json:"labels"`
	RarityScore        float64     `json:"rarity_score"`
	AskingPrice        float64     `json:"asking_price"`
	MinAcceptablePrice float64     `json:"min_acceptable_price"`
	FollowUpQuestions  []string    `json:"follow_up_questions,omitempty"`
	AgentMetadata      interface{} `json:"agent_metadata,omitempty"`
}

type CreateItemInput struct {
	SellerID           uuid.UUID
	Title              string
	Description        string
	Category           string
	Subcategory        string
	Condition          string
	AskingPrice        float64
	MinAcceptablePrice float64
}

type Service struct {
	repo       *Repository
	xai        xai.Clienter
	deepl      deepl.Translator
	agentSvc   *agents.Service
	uploadsDir string
}

func NewService(repo *Repository, xaiClient xai.Clienter, deeplClient deepl.Translator, agentSvc *agents.Service, uploadsDir string) *Service {
	os.MkdirAll(uploadsDir, 0755)
	return &Service{repo: repo, xai: xaiClient, deepl: deeplClient, agentSvc: agentSvc, uploadsDir: uploadsDir}
}

func (s *Service) Create(ctx context.Context, in CreateItemInput) (*Item, error) {
	item := Item{
		SellerID:           in.SellerID,
		Title:              in.Title,
		Description:        in.Description,
		Category:           in.Category,
		Subcategory:        in.Subcategory,
		Condition:          in.Condition,
		AskingPrice:        in.AskingPrice,
		MinAcceptablePrice: in.MinAcceptablePrice,
		Currency:           "CHF",
	}
	id, err := s.repo.Create(ctx, item)
	if err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}
	return s.repo.ByID(ctx, id, "")
}

func (s *Service) AddImage(ctx context.Context, itemID, sellerID uuid.UUID, file io.Reader, filename string) (*ItemImage, error) {
	item, err := s.repo.ByID(ctx, itemID, "")
	if err != nil || item.SellerID != sellerID {
		return nil, fmt.Errorf("item not found or not owned by user")
	}

	content, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		ext = ".jpg"
	}
	imgID := uuid.New()
	savePath := filepath.Join(s.uploadsDir, imgID.String()+ext)
	if err := os.WriteFile(savePath, content, 0644); err != nil {
		return nil, fmt.Errorf("save file: %w", err)
	}

	ct := mime.TypeByExtension(ext)
	if ct == "" {
		ct = "image/jpeg"
	}
	dataURL := "data:" + ct + ";base64," + base64.StdEncoding.EncodeToString(content)
	analysis, err := s.analyzeImage(ctx, dataURL)
	if err != nil {
		slog.Warn("image analysis failed, continuing without AI data", "error", err)
		analysis = &ImageAnalysis{Tags: []string{}}
	}

	order := len(item.Images)
	imgURL := "/uploads/" + imgID.String() + ext
	analysisJSON, _ := json.Marshal(analysis)
	img, err := s.repo.AddImage(ctx, itemID, imgURL, analysis.Description, analysis.Tags, analysisJSON, order)
	if err != nil {
		return nil, fmt.Errorf("save image record: %w", err)
	}

	if order == 0 {
		// First image drives the AI metadata for the item
		_ = s.repo.UpdateAIData(ctx, itemID, analysis.Category, analysis.Subcategory,
			analysis.RarityScore, analysis.PriceRangeMin, analysis.PriceRangeMax, analysis.Tags)
	}

	return img, nil
}

func (s *Service) analyzeImage(ctx context.Context, dataURL string) (*ImageAnalysis, error) {
	resp, err := s.xai.Chat(ctx, xai.ChatRequest{
		Model: xai.ModelVision,
		Messages: []xai.Message{
			{Role: "system", Content: systemPrompt},
			{
				Role: "user",
				Content: []xai.ContentPart{
					{Type: "text", Text: `Analyze this second-hand item for a Swiss marketplace listing.
If you are uncertain what the item is, set category to "Other", subcategory to "unknown", and add "What exactly is this item?" to the follow_up_questions.
Return ONLY valid JSON (no markdown):
{"category":"Electronics|Clothing|Furniture|Books|Sports|Toys|Art|Jewelry|Vehicles|Home|Garden|Other",
 "subcategory":"string","condition":"new|like_new|good|fair|poor",
 "tags":["keyword1","keyword2","keyword3","keyword4","keyword5"],
 "rarity_score":0.0,"price_range_min":0,"price_range_max":0,
 "description":"brief English description",
 "has_multiple_items":false,"main_item":"which item is being sold if multiple are visible",
 "follow_up_questions":["What exactly is this item?"]}`},
					{Type: "image_url", ImageURL: &xai.ImageURL{URL: dataURL}},
				},
			}},
		Temperature: 0.1,
		MaxTokens:   512,
	})
	if err != nil {
		return nil, err
	}

	raw := resp.TextContent()
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start != -1 && end > start {
		raw = raw[start : end+1]
	}

	var a ImageAnalysis
	if err := json.Unmarshal([]byte(raw), &a); err != nil {
		return nil, fmt.Errorf("parse analysis: %w", err)
	}
	return &a, nil
}

func (s *Service) AnalyzeItem(ctx context.Context, id, sellerID uuid.UUID, lang string) (*ItemSuggestions, error) {
	item, err := s.repo.ByID(ctx, id, "")
	if err != nil {
		return nil, fmt.Errorf("item not found: %w", err)
	}
	if item.SellerID != sellerID {
		return nil, fmt.Errorf("not your item")
	}
	if len(item.Images) == 0 {
		return nil, fmt.Errorf("no images uploaded yet")
	}

	langName := langDisplayName(lang)
	prompt := fmt.Sprintf(`Analyze these photos of a used item for a Swiss second-hand marketplace (curiositytrove.ch).

Write the response in %s. Respond **ONLY** with valid JSON object, no other text or markdown:

{
  "title": "Catchy title, max 60 chars, brand + model + key feature",
  "description": "Detailed description 100-400 words: condition, features, usage history, reason selling, dimensions/weight if relevant",
  "category": "Electronics|Clothing|Furniture|Books|Sports|Toys|Art|Jewelry|Vehicles|Home|Garden|Other",
  "subcategory": "e.g. Smartphone|T-Shirt|Chair|Novel|Tennis Racket|Doll|Oil Painting|Ring|Bike|Kitchen Appliance|...",
  "condition": "new|like_new|good|fair|poor",
  "labels": ["tag1","tag2","apple","iphone","vintage"],
  "rarity_score": 0.85,
  "asking_price": 45.50,
  "min_acceptable_price": 35.00,
  "follow_up_questions": ["question1","question2","question3"],
  "agent_metadata": {
    "cat": "Electronics",
    "tags": ["apple","macbook","laptop"],
    "brand": "Apple",
    "model": "MacBook Pro 14",
    "year": 2023,
    "cond": "like_new",
    "new": false,
    "rarity": 0.3,
    "price_range": [1500, 1800],
    "attrs": {"ram":"16GB","storage":"512GB","chip":"M2 Pro"}
  }
}

The follow_up_questions should be 2-3 specific, practical questions that a seller should answer to make the listing more realistic and trustworthy. If you are uncertain what is depicted in the photos, include "What kind of item is this? Please describe it." as the first question. Examples by category:
- Vehicles: "How many kilometers / miles on the odometer?", "When was the last service / MOT?", "Any accident damage or repairs?"
- Electronics: "Does it include original charger and accessories?", "How is the battery life?", "Any screen scratches or dents?"
- Furniture: "What are the exact dimensions (HxWxD)?", "Any stains, scratches or structural issues?", "From a smoke-free / pet-free home?"
- Clothing: "What is the exact size / measurements?", "Any stains, tears or missing buttons?", "How often was it worn / washed?"
- Collectibles: "Is it a limited edition? Any certificate of authenticity?", "Are there any markings, stamps or signatures?", "Do you know the year of production?"
- Books: "Is it a first edition?", "Any highlighting, notes or damaged pages?", "Hardcover or paperback?"
- Sports equipment: "How old is it?", "Any wear and tear or repairs needed?", "Does it include all parts / accessories?"
- General: "Where did you buy it originally?", "Why are you selling it?", "Has it ever been repaired?"
- Multiple items visible: If the photo shows more than one distinct item (e.g. a set of tools, a table with decorations, a shelf with multiple objects), add: "Are you selling everything in the photo or just one specific item? Which one?"

Generate questions that would genuinely help a buyer decide. Keep them concise (max 15 words each).`, langName)

	parts := []xai.ContentPart{{
		Type: "text",
		Text: prompt,
	}}

	num := 0
	for _, img := range item.Images {
		if num >= 4 {
			break
		}
		path := filepath.Join(s.uploadsDir, strings.TrimPrefix(img.URL, "/uploads/"))
		data, err := os.ReadFile(path)
		if err != nil {
			slog.Warn("read image", "path", path, "err", err)
			continue
		}
		ct := "image/jpeg"
		if strings.HasSuffix(path, ".png") {
			ct = "image/png"
		}
		b64 := base64.StdEncoding.EncodeToString(data)
		dataURL := fmt.Sprintf("data:%s;base64,%s", ct, b64)
		parts = append(parts, xai.ContentPart{
			Type:     "image_url",
			ImageURL: &xai.ImageURL{URL: dataURL},
		})
		num++
	}

	req := xai.ChatRequest{
		Model: xai.ModelVision,
		Messages: []xai.Message{
			{Role: "system", Content: systemPrompt},
			{
				Role:    "user",
				Content: parts,
			},
		},
		Temperature: 0.3,
		MaxTokens:   1500,
	}

	resp, err := s.xai.Chat(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("xai chat: %w", err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no choices")
	}

	content := resp.TextContent()

	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start == -1 || end <= start {
		return nil, fmt.Errorf("no JSON in response")
	}
	raw := content[start : end+1]

	var sugs ItemSuggestions
	if err := json.Unmarshal([]byte(raw), &sugs); err != nil {
		slog.Warn("parse suggestions failed", "raw", raw[:100]+"...", "err", err)
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	// auto update DB — store full analysis as JSON for agents
	analysisJSON, _ := json.Marshal(sugs)
	// Extract agent_metadata from suggestions
	var agentMeta interface{}
	if sugs.AgentMetadata != nil {
		agentMeta = sugs.AgentMetadata
	} else {
		agentMeta = map[string]interface{}{"cat": sugs.Category, "cond": sugs.Condition}
	}
	agentMetaJSON, _ := json.Marshal(agentMeta)
	err = s.repo.UpdateMetadata(ctx, id, sugs.Title, sugs.Description, sugs.Category, sugs.Subcategory, sugs.Condition, sugs.AskingPrice, sugs.MinAcceptablePrice, sugs.RarityScore, sugs.Labels, analysisJSON, agentMetaJSON)
	if err != nil {
		slog.Error("update metadata after analyze", "err", err)
	}

	return &sugs, nil
}

func (s *Service) RefineItem(ctx context.Context, id, sellerID uuid.UUID, lang, message string) (*ItemSuggestions, error) {
	item, err := s.repo.ByID(ctx, id, "")
	if err != nil || item.SellerID != sellerID {
		return nil, fmt.Errorf("item not found or not owned by user")
	}
	if len(item.Images) == 0 {
		return nil, fmt.Errorf("no images uploaded yet")
	}

	currentCtx := ""
	if len(item.AIAnalysis) > 0 {
		currentCtx = fmt.Sprintf("\nCurrent AI analysis JSON: %s\n", string(item.AIAnalysis))
	}
	currentCtx += fmt.Sprintf("\nCurrent item data: title=%q description=%q category=%q subcategory=%q condition=%q asking_price=%.2f min_price=%.2f tags=%v",
		item.Title, item.Description, item.Category, item.Subcategory, item.Condition, item.AskingPrice, item.MinAcceptablePrice, item.AITags)

	langName := langDisplayName(lang)
	prompt := fmt.Sprintf(`You are helping a seller refine their second-hand item listing on a Swiss marketplace (curiositytrove.ch).

Write the response in %s.

%s

The seller says: %q

Based on this correction, produce updated listing details. Respond **ONLY** with valid JSON object, no other text or markdown:

{
  "title": "updated title, max 60 chars",
  "description": "updated description 100-400 words",
  "category": "Electronics|Clothing|Furniture|Books|Sports|Toys|Art|Jewelry|Vehicles|Home|Garden|Other",
  "subcategory": "specific subcategory",
  "condition": "new|like_new|good|fair|poor",
  "labels": ["tag1","tag2","tag3"],
  "rarity_score": 0.85,
  "asking_price": 45.50,
  "min_acceptable_price": 35.00
}`, langName, currentCtx, message)

	parts := []xai.ContentPart{{Type: "text", Text: prompt}}

	num := 0
	for _, img := range item.Images {
		if num >= 4 {
			break
		}
		path := filepath.Join(s.uploadsDir, strings.TrimPrefix(img.URL, "/uploads/"))
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		ct := "image/jpeg"
		if strings.HasSuffix(path, ".png") {
			ct = "image/png"
		}
		b64 := base64.StdEncoding.EncodeToString(data)
		parts = append(parts, xai.ContentPart{
			Type:     "image_url",
			ImageURL: &xai.ImageURL{URL: fmt.Sprintf("data:%s;base64,%s", ct, b64)},
		})
		num++
	}

	resp, err := s.xai.Chat(ctx, xai.ChatRequest{
		Model: xai.ModelVision,
		Messages: []xai.Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: parts},
		},
		Temperature: 0.3,
		MaxTokens:   1500,
	})
	if err != nil {
		return nil, fmt.Errorf("xai chat: %w", err)
	}

	content := resp.TextContent()
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start == -1 || end <= start {
		return nil, fmt.Errorf("no JSON in response")
	}

	var sugs ItemSuggestions
	if err := json.Unmarshal([]byte(content[start:end+1]), &sugs); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}

	// Store updated analysis
	analysisJSON, _ := json.Marshal(sugs)
	var meta interface{}
	if sugs.AgentMetadata != nil {
		meta = sugs.AgentMetadata
	} else {
		meta = map[string]interface{}{"cat": sugs.Category, "cond": sugs.Condition}
	}
	metaJSON, _ := json.Marshal(meta)
	_ = s.repo.UpdateMetadata(ctx, id, sugs.Title, sugs.Description, sugs.Category, sugs.Subcategory, sugs.Condition, sugs.AskingPrice, sugs.MinAcceptablePrice, sugs.RarityScore, sugs.Labels, analysisJSON, metaJSON)

	return &sugs, nil
}

func (s *Service) Update(ctx context.Context, id, sellerID uuid.UUID, in CreateItemInput) error {
	item, err := s.repo.ByID(ctx, id, "")
	if err != nil || item.SellerID != sellerID {
		return fmt.Errorf("not your item: %w", err)
	}
	return s.repo.UpdateMetadata(ctx, id, in.Title, in.Description, in.Category, in.Subcategory, in.Condition, in.AskingPrice, in.MinAcceptablePrice, item.RarityScore, item.AITags, item.AIAnalysis, item.AgentMetadata)
}

func (s *Service) ConfigureAgent(ctx context.Context, itemID, sellerID uuid.UUID, cfg SellerAgentConfig) error {
	item, err := s.repo.ByID(ctx, itemID, "")
	if err != nil || item.SellerID != sellerID {
		return fmt.Errorf("item not found or not owned by user")
	}
	if cfg.MaxNegotiationRounds <= 0 {
		cfg.MaxNegotiationRounds = 5
	}
	if cfg.Strategy == "" {
		cfg.Strategy = "balanced"
	}
	return s.repo.UpsertAgentConfig(ctx, itemID, cfg)
}

func (s *Service) Cancel(ctx context.Context, itemID, sellerID uuid.UUID) error {
	item, err := s.repo.ByID(ctx, itemID, "")
	if err != nil || item.SellerID != sellerID {
		return fmt.Errorf("item not found or not owned by user")
	}
	if item.Status == "sold" {
		return fmt.Errorf("cannot cancel a sold item")
	}
	return s.repo.Cancel(ctx, itemID)
}

func (s *Service) Publish(ctx context.Context, itemID, sellerID uuid.UUID) error {
	item, err := s.repo.ByID(ctx, itemID, "")
	if err != nil || item.SellerID != sellerID {
		return fmt.Errorf("item not found or not owned by user")
	}
	if item.Status != "draft" {
		return fmt.Errorf("item is already published (status: %s)", item.Status)
	}

	// Translate title and description to all supported languages via DeepL
	langs := deepl.SupportedLanguages
	for _, lang := range langs {
		titleT, err := s.deepl.Translate(ctx, item.Title, lang)
		if err != nil {
			slog.Warn("translate title failed", "lang", lang, "error", err)
			titleT = item.Title
		}
		descT := ""
		if item.Description != "" {
			descT, _ = s.deepl.Translate(ctx, item.Description, lang)
		}
		_ = s.repo.UpsertTranslation(ctx, itemID, lang, titleT, descT)
	}

	if err := s.repo.Publish(ctx, itemID); err != nil {
		return err
	}

	// Trigger buyer agent matching asynchronously
	go s.agentSvc.OnItemPublished(context.Background(), itemID)
	return nil
}

func langDisplayName(lang string) string {
	switch lang {
	case "de":
		return "German"
	case "fr":
		return "French"
	case "it":
		return "Italian"
	default:
		return "English"
	}
}
