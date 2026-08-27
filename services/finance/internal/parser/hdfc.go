package parser

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.uber.org/zap"

	"nimbus.ai/pkg/email"
	"nimbus.ai/pkg/logger"
	"nimbus.ai/services/finance/internal/errs"
	"nimbus.ai/services/finance/internal/model/enum"
	"nimbus.ai/services/finance/internal/utils"
)

const (
	ParserKeyHDFC = "hdfc"
	currencyINR   = "INR"
)

var (
	reAccountAlert = regexp.MustCompile(`(?i)Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+has been successfully\s+(credited|debited)\s+(?:to|from)\s+your HDFC Bank account ending(?:\s+in)?\s+(\d{3,6})`)
	reAccountUPI   = regexp.MustCompile(`(?i)Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+is\s+(debited|credited)\s+(?:from|to)\s+your account ending\s+(\d{3,6})\s+towards VPA\s+(\S+)\s*\((.+?)\)\s+on\s+(\d{1,2}-\d{1,2}-\d{2,4})`)
	reCreditCard   = regexp.MustCompile(`(?i)Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+has been\s+(debited|credited)\s+(?:from|to)\s+your HDFC Bank Credit Card ending\s+(\d{3,6})\s+towards\s+(.+?)\s+on\s+(\d{1,2}\s+\w+,\s+\d{4})\s+at\s+(\d{1,2}:\d{2}:\d{2})`)
	reDebitCard    = regexp.MustCompile(`(?i)HDFC Bank Debit Card ending with\s+(\d{3,6})\s+for\s+Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+at\s+(.+?)\s+on\s+(\d{1,2}-\d{1,2}-\d{2,4})\s+(\d{1,2}:\d{2}:\d{2})`)

	reDebitCardAlt = regexp.MustCompile(`(?i)Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+is\s+debited\s+from\s+your HDFC Bank Debit Card ending\s+(\d{3,6})\s+at\s+(.+?)\s+on\s+(\d{1,2}\s+\w+,\s+\d{4})\s+at\s+(\d{1,2}:\d{2}:\d{2})`)
	reCardReversal = regexp.MustCompile(`(?i)transaction reversal of\s+Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+has been initiated to your HDFC Bank Credit Card ending\s+(\d{3,6})\s+From Merchant:\s*(.+?)\s+Date\s*(?:&amp;|&)?\s*Time:\s*(\d{1,2}\s+\w+,\s+\d{4})\s+at\s+(\d{1,2}:\d{2}:\d{2})`)
	reTransfer     = regexp.MustCompile(`(?i)initiated a\s+\w+\s+transaction of\s+Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+from your HDFC Bank A/c\s+(?:XX)?(\d{3,6})\s+for a transfer to payee\s+(.+?)\s+using`)
	reATM          = regexp.MustCompile(`(?i)HDFC Bank Debit Card ending\s+(\d{3,6})\s+for ATM withdrawal for\s+Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+in\s+.+?\s+at\s+(.+?)\s+on\s+(\d{1,2}-\d{1,2}-\d{2,4})\s+(\d{1,2}:\d{2}:\d{2})`)
	reUPIAccount   = regexp.MustCompile(`(?i)Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+has been\s+(debited|credited)\s+from account\s+(\d{3,6})\s+to account\s+(\S+?)\s+on\s+(\d{1,2}-\d{1,2}-\d{2,4})`)

	reNACH = regexp.MustCompile(`(?i)Rs\.?\s*([\d,]+(?:\.\d{1,2})?)\s+has been\s+(debited|credited)\s+from HDFC Bank Account Number\s+X*(\d{3,6})\s+towards\s+(.+?)\s+with UMRN\s+([A-Za-z0-9]+)\s+on\s+(\d{1,2}-\w{3}-\d{4})`)

	reIgnorableSubject = regexp.MustCompile(`(?i)email statement|credit card statement|combined email statement|amortization schedule|loan summary|interest certificate|green banking score|deepfake|scheduled downtime|non-maintenance charges|update your saved|it.s not hdfc bank|fraud alert|security alert|awareness`)

	reIgnorable = regexp.MustCompile(`(?i)Forex Markup Fee|Recent International Transaction Alert|successfully added a payee|accepted the terms and conditions|RTGS transfer has been completed`)

	reAlertDate  = regexp.MustCompile(`(?i)Date:\s*(\d{1,2}-\d{1,2}-\d{2,4})`)
	reAlertParty = regexp.MustCompile(`(?i)(?:Sender|Receiver|Payee|Beneficiary):\s*([^()]+?)\s*\(VPA:\s*([^)]+)\)`)
	reUPIRef     = regexp.MustCompile(`(?i)UPI\s+(?:transaction\s+)?reference\s+(?:no\.?|number)\s*(?:is)?\s*:?\s*([A-Za-z0-9]+)`)
)

type hdfcParser struct {
	loc *time.Location
}

func NewHDFC(loc *time.Location) Parser {
	if loc == nil {
		loc = time.UTC
	}
	return &hdfcParser{loc: loc}
}

func (p *hdfcParser) Key() string { return ParserKeyHDFC }

func (p *hdfcParser) Parse(ctx context.Context, msg Message) (*Result, error) {
	text := email.PlainText(msg.Body)
	if text == "" {
		logger.Warn(ctx, "hdfc alert has an empty body",
			zap.String("gmail_message_id", msg.GmailMessageID),
			zap.String("subject", msg.Subject),
		)
		return nil, errs.ParserNoMatch
	}

	if reIgnorableSubject.MatchString(msg.Subject) || reIgnorable.MatchString(text) {
		logger.Info(ctx, "hdfc alert is informational, not a transaction",
			zap.String("gmail_message_id", msg.GmailMessageID),
			zap.String("subject", msg.Subject),
		)
		return nil, errs.ParserIgnored
	}

	if m := reCardReversal.FindStringSubmatch(text); m != nil {
		return p.card(ctx, msg, enum.MethodCreditCard, "credited", m[1], m[2], m[3], m[4], m[5])
	}
	if m := reCreditCard.FindStringSubmatch(text); m != nil {
		return p.card(ctx, msg, enum.MethodCreditCard, m[2], m[1], m[3], m[4], m[5], m[6])
	}
	if m := reDebitCard.FindStringSubmatch(text); m != nil {
		return p.card(ctx, msg, enum.MethodDebitCard, "debited", m[2], m[1], m[3], m[4], m[5])
	}
	if m := reDebitCardAlt.FindStringSubmatch(text); m != nil {
		return p.card(ctx, msg, enum.MethodDebitCard, "debited", m[1], m[2], m[3], m[4], m[5])
	}
	if m := reAccountUPI.FindStringSubmatch(text); m != nil {
		return p.upi(ctx, msg, text, m)
	}
	if m := reAccountAlert.FindStringSubmatch(text); m != nil {
		return p.account(ctx, msg, text, m)
	}
	if m := reNACH.FindStringSubmatch(text); m != nil {
		return p.nach(ctx, msg, m)
	}
	if m := reATM.FindStringSubmatch(text); m != nil {
		return p.card(ctx, msg, enum.MethodDebitCard, "debited", m[2], m[1], m[3], m[4], m[5])
	}
	if m := reUPIAccount.FindStringSubmatch(text); m != nil {
		return p.upiAccount(ctx, msg, text, m)
	}
	if m := reTransfer.FindStringSubmatch(text); m != nil {
		return p.transfer(ctx, msg, text, m)
	}

	logger.Warn(ctx, "hdfc alert matched no rule",
		zap.String("gmail_message_id", msg.GmailMessageID),
		zap.String("subject", msg.Subject),
	)
	return nil, errs.ParserNoMatch
}

func (p *hdfcParser) card(
	ctx context.Context,
	msg Message,
	method enum.Method,
	direction, amount, cardHint, merchant, date, clock string,
) (*Result, error) {
	minor, err := utils.AmountMinor(ctx, amount)
	if err != nil {
		return nil, err
	}

	occurred, err := utils.When(ctx, date, clock, p.loc, msg.InternalDate)
	if err != nil {
		return nil, err
	}

	flow, err := utils.Direction(ctx, direction)
	if err != nil {
		return nil, err
	}

	merchant = strings.Trim(strings.TrimSpace(merchant), ".,-")
	if merchant == "" {
		logger.Warn(ctx, "hdfc card alert has no merchant",
			zap.String("gmail_message_id", msg.GmailMessageID),
		)
	}

	return &Result{
		Direction:    flow,
		AmountMinor:  minor,
		Currency:     currencyINR,
		OccurredAt:   occurred,
		Counterparty: merchant,
		AccountHint:  cardHint,
		Method:       method,
		NeedsReview:  merchant == "",
	}, nil
}

func (p *hdfcParser) upi(ctx context.Context, msg Message, text string, m []string) (*Result, error) {
	minor, err := utils.AmountMinor(ctx, m[1])
	if err != nil {
		return nil, err
	}

	occurred, err := utils.When(ctx, m[6], "", p.loc, msg.InternalDate)
	if err != nil {
		return nil, err
	}

	flow, err := utils.Direction(ctx, m[2])
	if err != nil {
		return nil, err
	}

	reference := utils.FirstGroup(reUPIRef, text)
	if reference == "" {
		logger.Warn(ctx, "hdfc upi alert has no reference number",
			zap.String("gmail_message_id", msg.GmailMessageID),
		)
	}

	return &Result{
		Direction:    flow,
		AmountMinor:  minor,
		Currency:     currencyINR,
		OccurredAt:   occurred,
		Counterparty: strings.Trim(strings.TrimSpace(m[5]), ".,-"),
		CounterVPA:   strings.TrimSpace(m[4]),
		AccountHint:  m[3],
		Method:       enum.MethodUPI,
		ReferenceNo:  reference,
		NeedsReview:  reference == "",
	}, nil
}

func (p *hdfcParser) account(ctx context.Context, msg Message, text string, m []string) (*Result, error) {
	minor, err := utils.AmountMinor(ctx, m[1])
	if err != nil {
		return nil, err
	}

	occurred := msg.InternalDate.In(p.loc)
	if date := utils.FirstGroup(reAlertDate, text); date != "" {
		occurred, err = utils.When(ctx, date, "", p.loc, msg.InternalDate)
		if err != nil {
			return nil, err
		}
	} else {
		logger.Warn(ctx, "hdfc account alert has no date line, using delivery time",
			zap.String("gmail_message_id", msg.GmailMessageID),
		)
	}

	var counterparty, vpa string
	if party := reAlertParty.FindStringSubmatch(text); party != nil {
		counterparty = strings.Trim(strings.TrimSpace(party[1]), ".,-")
		vpa = strings.TrimSpace(party[2])
	} else {
		logger.Warn(ctx, "hdfc account alert has no counterparty",
			zap.String("gmail_message_id", msg.GmailMessageID),
		)
	}

	flow, err := utils.Direction(ctx, m[2])
	if err != nil {
		return nil, err
	}

	reference := utils.FirstGroup(reUPIRef, text)
	method := enum.MethodOther
	if reference != "" || vpa != "" {
		method = enum.MethodUPI
	}

	return &Result{
		Direction:    flow,
		AmountMinor:  minor,
		Currency:     currencyINR,
		OccurredAt:   occurred,
		Counterparty: counterparty,
		CounterVPA:   vpa,
		AccountHint:  m[3],
		Method:       method,
		ReferenceNo:  reference,
		NeedsReview:  counterparty == "" && reference == "",
	}, nil
}

func (p *hdfcParser) transfer(ctx context.Context, msg Message, text string, m []string) (*Result, error) {
	minor, err := utils.AmountMinor(ctx, m[1])
	if err != nil {
		return nil, err
	}

	return &Result{
		Direction:    enum.DirectionDebit,
		AmountMinor:  minor,
		Currency:     currencyINR,
		OccurredAt:   msg.InternalDate.In(p.loc),
		Counterparty: strings.Trim(strings.TrimSpace(m[3]), ".,-"),
		AccountHint:  m[2],
		Method:       enum.MethodNetBanking,
	}, nil
}

func (p *hdfcParser) upiAccount(ctx context.Context, msg Message, text string, m []string) (*Result, error) {
	minor, err := utils.AmountMinor(ctx, m[1])
	if err != nil {
		return nil, err
	}

	occurred, err := utils.When(ctx, m[5], "", p.loc, msg.InternalDate)
	if err != nil {
		return nil, err
	}

	flow, err := utils.Direction(ctx, m[2])
	if err != nil {
		return nil, err
	}

	reference := utils.FirstGroup(reUPIRef, text)
	if reference == "" {
		logger.Warn(ctx, "hdfc upi transfer has no reference number",
			zap.String("gmail_message_id", msg.GmailMessageID),
		)
	}

	return &Result{
		Direction:    flow,
		AmountMinor:  minor,
		Currency:     currencyINR,
		OccurredAt:   occurred,
		Counterparty: "Account " + strings.TrimSpace(m[4]),
		AccountHint:  m[3],
		Method:       enum.MethodUPI,
		ReferenceNo:  reference,
		NeedsReview:  true,
	}, nil
}

func (p *hdfcParser) nach(ctx context.Context, msg Message, m []string) (*Result, error) {
	minor, err := utils.AmountMinor(ctx, m[1])
	if err != nil {
		return nil, err
	}

	flow, err := utils.Direction(ctx, m[2])
	if err != nil {
		return nil, err
	}

	occurred, err := utils.When(ctx, m[6], "", p.loc, msg.InternalDate)
	if err != nil {
		return nil, err
	}

	payee, _, _ := strings.Cut(m[4], "/")
	payee = strings.Trim(strings.TrimSpace(payee), ".,-")
	if payee == "" {
		logger.Warn(ctx, "hdfc nach alert has no payee",
			zap.String("gmail_message_id", msg.GmailMessageID),
		)
	}

	return &Result{
		Direction:    flow,
		AmountMinor:  minor,
		Currency:     currencyINR,
		OccurredAt:   occurred,
		Counterparty: payee,
		AccountHint:  m[3],
		Method:       enum.MethodNACH,
		ReferenceNo:  m[5],
		NeedsReview:  payee == "",
	}, nil
}
