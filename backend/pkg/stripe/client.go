package stripe

import (
	"github.com/stripe/stripe-go/v79"
	"github.com/stripe/stripe-go/v79/client"
	"github.com/stripe/stripe-go/v79/webhook"
)

type Client struct {
	sc *client.API
}

type Payer interface {
	CreateCustomer(email, name string) (*stripe.Customer, error)
	CreatePaymentIntent(amountRappen int64, currency, customerID, description string) (*stripe.PaymentIntent, error)
	ConfirmPaymentIntent(id string) (*stripe.PaymentIntent, error)
	CreateTransfer(amountRappen int64, currency, destinationAccountID, sourceChargeID string) (*stripe.Transfer, error)
	ParseWebhookEvent(payload []byte, sigHeader, secret string) (stripe.Event, error)
	CreateSetupIntent(customerID string) (*stripe.SetupIntent, error)
}

func New(secretKey string) *Client {
	sc := &client.API{}
	sc.Init(secretKey, nil)
	return &Client{sc: sc}
}

func (c *Client) CreateCustomer(email, name string) (*stripe.Customer, error) {
	return c.sc.Customers.New(&stripe.CustomerParams{
		Email: stripe.String(email),
		Name:  stripe.String(name),
	})
}

// CreatePaymentIntent creates a payment intent. Amount is in the smallest currency unit (Rappen for CHF).
func (c *Client) CreatePaymentIntent(amountRappen int64, currency, customerID, description string) (*stripe.PaymentIntent, error) {
	return c.sc.PaymentIntents.New(&stripe.PaymentIntentParams{
		Amount:      stripe.Int64(amountRappen),
		Currency:    stripe.String(currency),
		Customer:    stripe.String(customerID),
		Description: stripe.String(description),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	})
}

func (c *Client) ConfirmPaymentIntent(id string) (*stripe.PaymentIntent, error) {
	return c.sc.PaymentIntents.Confirm(id, nil)
}

// CreateTransfer sends seller payout after platform fee deduction.
func (c *Client) CreateTransfer(amountRappen int64, currency, destinationAccountID, sourceChargeID string) (*stripe.Transfer, error) {
	return c.sc.Transfers.New(&stripe.TransferParams{
		Amount:            stripe.Int64(amountRappen),
		Currency:          stripe.String(currency),
		Destination:       stripe.String(destinationAccountID),
		SourceTransaction: stripe.String(sourceChargeID),
	})
}

func (c *Client) ParseWebhookEvent(payload []byte, sigHeader, secret string) (stripe.Event, error) {
	return webhook.ConstructEvent(payload, sigHeader, secret)
}

func (c *Client) CreateSetupIntent(customerID string) (*stripe.SetupIntent, error) {
	return c.sc.SetupIntents.New(&stripe.SetupIntentParams{
		Customer: stripe.String(customerID),
	})
}
