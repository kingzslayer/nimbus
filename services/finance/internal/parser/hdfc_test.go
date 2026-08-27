package parser

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/enum"
)

var ist = time.FixedZone("IST", 5*60*60+30*60)

func TestHDFCParsesFixture(t *testing.T) {
	body, err := os.ReadFile(filepath.Join("testdata", "hdfc-upi-credit.html"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	delivered := time.Date(2026, 8, 21, 16, 27, 5, 0, ist)
	result, err := NewHDFC(ist).Parse(context.Background(), Message{
		GmailMessageID: "fixture",
		Subject:        "View: Account update for your HDFC Bank A/c",
		From:           "alerts@hdfcbank.bank.in",
		Body:           string(body),
		InternalDate:   delivered,
	})
	if err != nil {
		t.Fatalf("parse fixture: %v", err)
	}

	if result.Direction != enum.DirectionCredit {
		t.Errorf("direction = %q, want credit", result.Direction)
	}
	if result.AmountMinor != 40000 {
		t.Errorf("amount_minor = %d, want 40000", result.AmountMinor)
	}
	if result.Method != enum.MethodUPI {
		t.Errorf("method = %q, want upi", result.Method)
	}
	if result.AccountHint != "0000" {
		t.Errorf("account_hint = %q, want 0000", result.AccountHint)
	}
	if result.Counterparty != "TESTSENDER" {
		t.Errorf("counterparty = %q, want TESTSENDER", result.Counterparty)
	}
	if result.CounterVPA != "testsender14599-1@okicici" {
		t.Errorf("counter_vpa = %q, want testsender14599-1@okicici", result.CounterVPA)
	}
	if result.ReferenceNo != "623363512114" {
		t.Errorf("reference_no = %q, want 623363512114", result.ReferenceNo)
	}
	if !result.OccurredAt.Equal(delivered) {
		t.Errorf("occurred_at = %s, want %s", result.OccurredAt, delivered)
	}
	if result.NeedsReview {
		t.Error("needs_review = true, want false")
	}
}

func TestHDFCRules(t *testing.T) {
	cases := []struct {
		name         string
		body         string
		delivered    time.Time
		direction    enum.Direction
		amountMinor  int64
		method       enum.Method
		accountHint  string
		counterparty string
		counterVPA   string
		referenceNo  string
		occurredAt   time.Time
	}{
		{
			name:         "upi debit from savings",
			body:         "Dear Customer, Greetings from HDFC Bank! Rs.1000.00 is debited from your account ending 0000 towards VPA testsender14599-2@okicici (TESTSENDER) on 21-08-26. UPI transaction reference no.: 128262800625.",
			delivered:    time.Date(2026, 8, 21, 12, 32, 57, 0, ist),
			direction:    enum.DirectionDebit,
			amountMinor:  100000,
			method:       enum.MethodUPI,
			accountHint:  "0000",
			counterparty: "TESTSENDER",
			counterVPA:   "testsender14599-2@okicici",
			referenceNo:  "128262800625",
			occurredAt:   time.Date(2026, 8, 21, 12, 32, 57, 0, ist),
		},
		{
			name:         "credit card spend",
			body:         "We would like to inform you that <b>Rs. 297.28</b> has been debited from your HDFC Bank Credit Card ending <b>1111</b> towards <b>ZOMATO LTD</b> on <b>20 Aug, 2026 at 15:16:24</b>.",
			delivered:    time.Date(2026, 8, 20, 15, 16, 30, 0, ist),
			direction:    enum.DirectionDebit,
			amountMinor:  29728,
			method:       enum.MethodCreditCard,
			accountHint:  "1111",
			counterparty: "ZOMATO LTD",
			occurredAt:   time.Date(2026, 8, 20, 15, 16, 24, 0, ist),
		},
		{
			name:         "credit card spend at amazon",
			body:         "We would like to inform you that <b>Rs. 319.00</b> has been debited from your HDFC Bank Credit Card ending <b>1111</b> towards <b>AMAZON</b> on <b>17 Aug, 2026 at 17:47:29</b>.",
			delivered:    time.Date(2026, 8, 17, 17, 47, 42, 0, ist),
			direction:    enum.DirectionDebit,
			amountMinor:  31900,
			method:       enum.MethodCreditCard,
			accountHint:  "1111",
			counterparty: "AMAZON",
			occurredAt:   time.Date(2026, 8, 17, 17, 47, 29, 0, ist),
		},
		{
			name:         "debit card spend",
			body:         "Dear Cardholder, <br> <br>Thank you for using HDFC Bank Debit Card ending with 2222 for Rs. 2.00 at AMAZON WEB SERVICES on 17-08-2026 23:04:51. <br>",
			delivered:    time.Date(2026, 8, 17, 23, 4, 56, 0, ist),
			direction:    enum.DirectionDebit,
			amountMinor:  200,
			method:       enum.MethodDebitCard,
			accountHint:  "2222",
			counterparty: "AMAZON WEB SERVICES",
			occurredAt:   time.Date(2026, 8, 17, 23, 4, 51, 0, ist),
		},
	}

	hdfc := NewHDFC(ist)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := hdfc.Parse(context.Background(), Message{
				GmailMessageID: tc.name,
				From:           "alerts@hdfcbank.bank.in",
				Body:           tc.body,
				InternalDate:   tc.delivered,
			})
			if err != nil {
				t.Fatalf("parse: %v", err)
			}

			if result.Direction != tc.direction {
				t.Errorf("direction = %q, want %q", result.Direction, tc.direction)
			}
			if result.AmountMinor != tc.amountMinor {
				t.Errorf("amount_minor = %d, want %d", result.AmountMinor, tc.amountMinor)
			}
			if result.Method != tc.method {
				t.Errorf("method = %q, want %q", result.Method, tc.method)
			}
			if result.AccountHint != tc.accountHint {
				t.Errorf("account_hint = %q, want %q", result.AccountHint, tc.accountHint)
			}
			if result.Counterparty != tc.counterparty {
				t.Errorf("counterparty = %q, want %q", result.Counterparty, tc.counterparty)
			}
			if result.CounterVPA != tc.counterVPA {
				t.Errorf("counter_vpa = %q, want %q", result.CounterVPA, tc.counterVPA)
			}
			if result.ReferenceNo != tc.referenceNo {
				t.Errorf("reference_no = %q, want %q", result.ReferenceNo, tc.referenceNo)
			}
			if !result.OccurredAt.Equal(tc.occurredAt) {
				t.Errorf("occurred_at = %s, want %s", result.OccurredAt, tc.occurredAt)
			}
			if result.Currency != currencyINR {
				t.Errorf("currency = %q, want %q", result.Currency, currencyINR)
			}
		})
	}
}

func TestHDFCRejectsUnrelatedMail(t *testing.T) {
	_, err := NewHDFC(ist).Parse(context.Background(), Message{
		GmailMessageID: "statement",
		Subject:        "Your HDFC Bank account statement is ready",
		From:           "alerts@hdfcbank.bank.in",
		Body:           "<p>Dear Customer, your account statement for August 2026 is now available on NetBanking.</p>",
		InternalDate:   time.Date(2026, 8, 21, 9, 0, 0, 0, ist),
	})
	if !errors.Is(err, errs.ParserNoMatch) {
		t.Fatalf("err = %v, want ParserNoMatch", err)
	}
}
