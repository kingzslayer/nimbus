package utils

import (
	"context"
	"encoding/base64"
	"regexp"
	"strings"
	"time"

	"go.uber.org/zap"
	"google.golang.org/api/gmail/v1"

	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/db"
)

var reEmailOrDomain = regexp.MustCompile(`^(?:[^@\s]+@)?[a-z0-9](?:[a-z0-9-]*[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]*[a-z0-9])?)+$`)

func MessageBody(ctx context.Context, part *gmail.MessagePart) string {
	if part == nil {
		logger.Warn(ctx, "gmail message part is nil")
		return ""
	}

	if strings.HasPrefix(part.MimeType, "text/html") {
		return decodePart(ctx, part)
	}

	var plain string
	for _, child := range part.Parts {
		if body := MessageBody(ctx, child); body != "" {
			if strings.HasPrefix(child.MimeType, "text/html") || strings.HasPrefix(child.MimeType, "multipart/") {
				return body
			}
			if plain == "" {
				plain = body
			}
		}
	}
	if plain != "" {
		return plain
	}

	if strings.HasPrefix(part.MimeType, "text/plain") {
		return decodePart(ctx, part)
	}

	logger.Warn(ctx, "gmail message part carried no readable body", zap.String("mime_type", part.MimeType))
	return ""
}

func GmailSearch(ctx context.Context, senders []db.MailSender, from, to *time.Time) string {
	addresses := make([]string, 0, len(senders))
	for _, sender := range senders {
		if sender.Enabled && sender.Address != "" {
			addresses = append(addresses, sender.Address)
		}
	}
	if len(addresses) == 0 {
		logger.Warn(ctx, "gmail search built with no sender addresses")
		return ""
	}

	search := "from:(" + strings.Join(addresses, " OR ") + ")"
	if from != nil {
		search += " after:" + from.Format("2006/01/02")
	}
	if to != nil {
		search += " before:" + to.AddDate(0, 0, 1).Format("2006/01/02")
	}
	return search
}

func ParserFor(senders []db.MailSender, from string) string {
	from = strings.ToLower(strings.TrimSpace(from))

	for _, sender := range senders {
		if sender.Address == from {
			return sender.ParserKey
		}
	}

	for _, sender := range senders {
		if strings.Contains(sender.Address, "@") {
			continue
		}
		if strings.HasSuffix(from, "@"+sender.Address) || strings.HasSuffix(from, "."+sender.Address) {
			return sender.ParserKey
		}
	}

	return ""
}

func SenderAddress(ctx context.Context, raw string) (string, error) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if !reEmailOrDomain.MatchString(value) {
		logger.Warn(ctx, "sender address is neither an email nor a domain", zap.String("address", raw))
		return "", errs.SenderAddressInvalid
	}
	return value, nil
}

func MessageHeader(headers []*gmail.MessagePartHeader, name string) string {
	for _, header := range headers {
		if strings.EqualFold(header.Name, name) {
			return header.Value
		}
	}
	return ""
}

func decodePart(ctx context.Context, part *gmail.MessagePart) string {
	if part.Body == nil || part.Body.Data == "" {
		logger.Warn(ctx, "gmail message part has no data", zap.String("mime_type", part.MimeType))
		return ""
	}
	decoded, err := base64.URLEncoding.DecodeString(part.Body.Data)
	if err != nil {
		decoded, err = base64.RawURLEncoding.DecodeString(part.Body.Data)
	}
	if err != nil {
		logger.Error(ctx, "decode gmail message part failed",
			zap.String("mime_type", part.MimeType),
			zap.Error(err),
		)
		return ""
	}
	return string(decoded)
}
