package sendcloud

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const baseURL = "https://panel.sendcloud.sc/api/v2"

type Client struct {
	publicKey string
	secretKey string
	http      *http.Client
}

type Shipper interface {
	CreateParcel(ctx context.Context, p CreateParcelRequest) (*Parcel, error)
	GetShippingMethods(ctx context.Context, fromCountry, toCountry string) ([]ShippingMethod, error)
}

type CreateParcelRequest struct {
	Name         string `json:"name"`
	CompanyName  string `json:"company_name,omitempty"`
	Address      string `json:"address"`
	City         string `json:"city"`
	PostalCode   string `json:"postal_code"`
	Country      string `json:"country"` // ISO 3166-1 alpha-2
	Email        string `json:"email"`
	Telephone    string `json:"telephone,omitempty"`
	Weight       string `json:"weight"`   // in kg, e.g. "0.500"
	ShipmentID   int    `json:"shipment"` // Sendcloud shipping method ID
	OrderNumber  string `json:"order_number"`
	RequestLabel bool   `json:"request_label"`
}

type Parcel struct {
	ID             int    `json:"id"`
	TrackingNumber string `json:"tracking_number"`
	TrackingURL    string `json:"tracking_url"`
	LabelURL       string `json:"label"`
	Status         struct {
		ID      int    `json:"id"`
		Message string `json:"message"`
	} `json:"status"`
}

type ShippingMethod struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Carrier   string  `json:"carrier"`
	MinWeight string  `json:"min_weight"`
	MaxWeight string  `json:"max_weight"`
	Price     float64 `json:"price"`
}

func New(publicKey, secretKey string) *Client {
	return &Client{publicKey: publicKey, secretKey: secretKey, http: &http.Client{}}
}

func (c *Client) CreateParcel(ctx context.Context, p CreateParcelRequest) (*Parcel, error) {
	body, err := json.Marshal(map[string]any{"parcel": p})
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/parcels", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.SetBasicAuth(c.publicKey, c.secretKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("sendcloud %d: %s", resp.StatusCode, string(b))
	}

	var result struct {
		Parcel Parcel `json:"parcel"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return &result.Parcel, nil
}

func (c *Client) GetShippingMethods(ctx context.Context, fromCountry, toCountry string) ([]ShippingMethod, error) {
	url := fmt.Sprintf("%s/shipping_methods?from_country=%s&to_country=%s", baseURL, fromCountry, toCountry)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("new request: %w", err)
	}
	req.SetBasicAuth(c.publicKey, c.secretKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	var result struct {
		ShippingMethods []ShippingMethod `json:"shipping_methods"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return result.ShippingMethods, nil
}
