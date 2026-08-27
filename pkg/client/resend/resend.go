package resend

import (
	"context"
	"errors"

	resendsdk "github.com/resend/resend-go/v2"
)

var ErrAPIKeyRequired = errors.New("resend: api key is required")

type Client struct {
	api  *resendsdk.Client
	from string
}

func NewClient(c *ResendConfig) (*Client, error) {
	if c.APIKey() == "" {
		return nil, ErrAPIKeyRequired
	}
	return &Client{api: resendsdk.NewClient(c.APIKey()), from: c.From()}, nil
}

func (c *Client) Send(ctx context.Context, to, subject, html string) error {
	_, err := c.api.Emails.SendWithContext(ctx, &resendsdk.SendEmailRequest{
		From:    c.from,
		To:      []string{to},
		Subject: subject,
		Html:    html,
	})
	return err
}
