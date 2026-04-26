// Package swisspost integrates Swiss Post's Product API (https://vsc.apis.post.ch/product/v1).
// It returns available domestic shipping products (PRIORITY, ECONOMY, registered, etc.)
// and their prices for a given sender/recipient ZIP and parcel weight.
//
// Use this for CH → CH shipments. For international shipments, fall back to Sendcloud.
package swisspost

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const defaultBaseURL = "https://vsc.apis.post.ch/product/v1"

type Producter interface {
	GetProducts(ctx context.Context, q ProductQuery) ([]Product, error)
}

type ProductQuery struct {
	FromZIP     string // sender postal code (e.g. "8000")
	ToZIP       string // recipient postal code (e.g. "3000")
	WeightGrams int    // parcel weight in grams
	FromCountry string // ISO 3166-1 alpha-2, defaults to "CH"
	ToCountry   string // ISO 3166-1 alpha-2, defaults to "CH"
}

type Product struct {
	Code         string  `json:"code"`          // e.g. "PRI", "ECO"
	Name         string  `json:"name"`          // human-readable name
	Description  string  `json:"description"`   // optional details
	PriceCHF     float64 `json:"price_chf"`     // price in CHF
	DeliveryDays int     `json:"delivery_days"` // estimated delivery time
}

type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

func New(apiKey string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: defaultBaseURL,
		http:    &http.Client{Timeout: 10 * time.Second},
	}
}

// rawProductResponse mirrors the Swiss Post Product API response.
// The exact schema isn't fully public; this best-effort mapping covers the common fields.
// If the upstream JSON differs, adjust the tags here without touching callers.
type rawProductResponse struct {
	Products []rawProduct `json:"products"`
	Items    []rawProduct `json:"items"`
}

type rawProduct struct {
	Code         string  `json:"code"`
	ProductCode  string  `json:"productCode"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        float64 `json:"price"`
	PriceCHF     float64 `json:"priceCHF"`
	DeliveryDays int     `json:"deliveryDays"`
	LeadTime     int     `json:"leadTime"`
}

func (c *Client) GetProducts(ctx context.Context, q ProductQuery) ([]Product, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("swisspost: API key not configured")
	}
	if q.FromCountry == "" {
		q.FromCountry = "CH"
	}
	if q.ToCountry == "" {
		q.ToCountry = "CH"
	}

	v := url.Values{}
	v.Set("originZip", q.FromZIP)
	v.Set("destinationZip", q.ToZIP)
	v.Set("originCountry", q.FromCountry)
	v.Set("destinationCountry", q.ToCountry)
	if q.WeightGrams > 0 {
		v.Set("weight", strconv.Itoa(q.WeightGrams))
	}

	endpoint := c.baseURL + "/products?" + v.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.Header.Set("Ocp-Apim-Subscription-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call swiss post: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("swiss post HTTP %d: %s", resp.StatusCode, string(body))
	}

	var raw rawProductResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse swiss post response: %w", err)
	}

	source := raw.Products
	if len(source) == 0 {
		source = raw.Items
	}

	out := make([]Product, 0, len(source))
	for _, p := range source {
		code := p.Code
		if code == "" {
			code = p.ProductCode
		}
		price := p.PriceCHF
		if price == 0 {
			price = p.Price
		}
		days := p.DeliveryDays
		if days == 0 {
			days = p.LeadTime
		}
		out = append(out, Product{
			Code:         code,
			Name:         p.Name,
			Description:  p.Description,
			PriceCHF:     price,
			DeliveryDays: days,
		})
	}
	return out, nil
}
