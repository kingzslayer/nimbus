package utils

import (
	"golang.org/x/oauth2"

	"nimbus.ai/services/finance/internal/model/db"
)

func Token(account *db.MailAccount) *oauth2.Token {
	token := &oauth2.Token{
		AccessToken:  account.AccessToken,
		RefreshToken: account.RefreshToken,
		TokenType:    "Bearer",
	}
	if account.TokenExpiry != nil {
		token.Expiry = *account.TokenExpiry
	}
	return token
}

func ApplyToken(account *db.MailAccount, token *oauth2.Token) bool {
	changed := false

	if token.AccessToken != "" && token.AccessToken != account.AccessToken {
		account.AccessToken = token.AccessToken
		changed = true
	}
	if token.RefreshToken != "" && token.RefreshToken != account.RefreshToken {
		account.RefreshToken = token.RefreshToken
		changed = true
	}
	if !token.Expiry.IsZero() && (account.TokenExpiry == nil || !token.Expiry.Equal(*account.TokenExpiry)) {
		expiry := token.Expiry.UTC()
		account.TokenExpiry = &expiry
		changed = true
	}

	return changed
}
