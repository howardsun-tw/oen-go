package oen

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CurrencyTWD is the only currency Oen documents.
const CurrencyTWD = "TWD"

// Amount is a whole-currency amount, never a minor unit: Oen's amount fields
// are New Taiwan dollars.
type Amount int64

func (a Amount) String() string { return strconv.FormatInt(int64(a), 10) }

// Valid reports whether the amount can be charged.
func (a Amount) Valid() bool { return a > 0 }

// PaymentMethod is Oen's payment method slug.
type PaymentMethod string

const (
	MethodCard    PaymentMethod = "card"
	MethodATM     PaymentMethod = "atm"
	MethodCVS     PaymentMethod = "cvs"
	MethodLinePay PaymentMethod = "linePay"
	// MethodApplePay only appears on transactions and webhooks. Oen shows
	// Apple Pay on the hosted page whenever card payment is on, so it is not
	// a value for [CheckoutRequest.AllowedPaymentMethods].
	MethodApplePay PaymentMethod = "applePay"
)

// Action tells a one-off transaction apart from one instalment of a
// subscription.
type Action string

const (
	ActionOneTime      Action = "onetime"
	ActionSubscription Action = "subscription"
)

// TransactionStatus is Oen's documented transaction state.
type TransactionStatus string

const (
	StatusInitiated          TransactionStatus = "initiated"          // payment intent created (已建立付款意向)
	StatusCharging           TransactionStatus = "charging"           // payment in progress (付款中)
	StatusCharged            TransactionStatus = "charged"            // paid (已付款)
	StatusFailed             TransactionStatus = "failed"             // payment failed (付款失敗)
	StatusClaimed            TransactionStatus = "claimed"            // paid out to the merchant (已撥款)
	StatusRefunded           TransactionStatus = "refunded"           // refunded (已退款)
	StatusRefundedPostPayout TransactionStatus = "refundedPostPayout" // refunded after payout (撥款後退款)

	// StatusAuthorized is a high-value payment the issuer approved and Oen
	// has not captured yet (已授權). Oen reviews it first, so it is pending,
	// not paid.
	StatusAuthorized TransactionStatus = "authorized"
	// StatusCancelled is a CVS payment code cancelled before it was paid
	// (已取消). No money moved.
	StatusCancelled TransactionStatus = "cancelled"
	// StatusRefunding is a paid CVS or ATM payment whose refund is waiting
	// for the transfer (退款中). The money is neither kept nor returned yet,
	// so it answers false to IsPaid and to IsRefunded.
	StatusRefunding TransactionStatus = "refunding"
)

// Known reports whether the status is one this SDK version documents. An
// unknown status answers false to every other question here, so new provider
// states can never be mistaken for a settled outcome.
func (s TransactionStatus) Known() bool {
	switch s {
	case StatusInitiated, StatusCharging, StatusCharged, StatusFailed,
		StatusClaimed, StatusRefunded, StatusRefundedPostPayout,
		StatusAuthorized, StatusCancelled, StatusRefunding:
		return true
	default:
		return false
	}
}

// IsPending reports a transaction that has not reached an outcome yet.
func (s TransactionStatus) IsPending() bool {
	return s == StatusInitiated || s == StatusCharging || s == StatusAuthorized
}

// IsPaid reports a transaction whose money moved and stayed.
func (s TransactionStatus) IsPaid() bool {
	return s == StatusCharged || s == StatusClaimed
}

// IsFailed reports a transaction that did not take the money.
func (s TransactionStatus) IsFailed() bool {
	return s == StatusFailed || s == StatusCancelled
}

// IsRefunded reports a transaction that took the money and gave it back.
func (s TransactionStatus) IsRefunded() bool {
	return s == StatusRefunded || s == StatusRefundedPostPayout
}

// SubscriptionStatus is Oen's documented subscription state.
type SubscriptionStatus string

const (
	SubscriptionInitiated      SubscriptionStatus = "initiated"      // created, checkout not completed (已建立，尚未完成結帳)
	SubscriptionProcessing     SubscriptionStatus = "processing"     // checkout in progress, such as 3D verification (結帳中)
	SubscriptionScheduled      SubscriptionStatus = "scheduled"      // card bound, first charge is in the future (等待首期扣款)
	SubscriptionOngoing        SubscriptionStatus = "ongoing"        // in progress (進行中)
	SubscriptionRetryScheduled SubscriptionStatus = "retryScheduled" // a charge failed and a retry is planned (待重扣)
	SubscriptionError          SubscriptionStatus = "error"          // a charge failed for good; later periods are not charged (異常)
	SubscriptionCancelled      SubscriptionStatus = "cancelled"      // cancelled, or past its end date (已取消)
	SubscriptionDone           SubscriptionStatus = "done"           // every period charged (已結束)

	// SubscriptionTrialing and SubscriptionTerminated appear only on a
	// subscription created through Oen's Subscription API: one in its trial
	// period (試用中), which Oen charges when the trial ends, and one that
	// was terminated (已終止).
	SubscriptionTrialing   SubscriptionStatus = "trialing"
	SubscriptionTerminated SubscriptionStatus = "terminated"

	// SubscriptionWaiting is "not started yet" (尚未開始) in Oen's Postman
	// reference. The current reference lists scheduled in its place, and the
	// testing environment answered scheduled for a subscription whose first
	// charge was in the future (2026-11-10). It stays in case Oen still sends
	// it.
	SubscriptionWaiting SubscriptionStatus = "waiting"
)

// Known reports whether the status is one this SDK version documents.
func (s SubscriptionStatus) Known() bool {
	switch s {
	case SubscriptionInitiated, SubscriptionProcessing, SubscriptionScheduled, SubscriptionOngoing,
		SubscriptionRetryScheduled, SubscriptionError, SubscriptionCancelled, SubscriptionDone,
		SubscriptionTrialing, SubscriptionTerminated, SubscriptionWaiting:
		return true
	default:
		return false
	}
}

// IsActive reports a subscription Oen will still charge: one waiting for its
// first charge or in its trial, one in progress, and one whose failed charge
// will be retried. An initiated or processing subscription is not active,
// because Oen charges nothing until the consumer completes checkout.
func (s SubscriptionStatus) IsActive() bool {
	switch s {
	case SubscriptionScheduled, SubscriptionOngoing, SubscriptionRetryScheduled,
		SubscriptionTrialing, SubscriptionWaiting:
		return true
	default:
		return false
	}
}

// LineItem is one entry of Oen's productDetails. Oen requires the line items
// to add up to the request amount.
type LineItem struct {
	ProductionCode string // product code (商品編號)
	Description    string // product description (商品描述)
	Quantity       int    // quantity (數量)
	Unit           string // unit (單位)
	UnitPrice      Amount // unit price (單價)
}

// Customer carries the optional consumer fields. Oen requires Name and Email
// when it issues the invoice on the merchant's behalf.
type Customer struct {
	ID    string // userId
	Name  string // userName
	Email string // userEmail
}

// InvoiceInfo describes how Oen should issue the invoice for a token charge
// or a one-time hosted checkout.
type InvoiceInfo struct {
	InvoiceType     string // cloud | company
	CarrierType     string // 3J0002 | CQ0001 | ""
	CarrierID       string
	BuyerIdentifier string // business tax ID (統一編號)
	BuyerName       string
	Email           string
}

// RemitInfo is the bank account Oen refunds to. Oen requires it when the
// original transaction was paid at a convenience store.
type RemitInfo struct {
	BankCode    string
	BankName    string
	BranchCode  string
	BranchName  string
	Account     string
	AccountName string
}

// PaymentInfo is Oen's paymentInfo field. Its shape depends on the payment
// method, and card numbers are reduced to their last four digits before they
// leave the SDK.
type PaymentInfo struct {
	Method    PaymentMethod
	CardLast4 string
	CardType  string
	CardName  string

	BankCode string
	BankName string
	Account  string

	CVSName string
	// Code is the CVS payment code: code on a webhook, cvsCode on a
	// transaction.
	Code string

	ExpiredAt *time.Time

	// Text holds the value as sent when Oen used a bare string: the card's
	// last four digits on webhooks, or LINE Pay's own transaction reference.
	Text string
}

// Transaction is Oen's transaction resource.
type Transaction struct {
	// ID is the transaction HID, the P-prefixed identifier refunds take.
	ID string
	// TransactionID is Oen's other identifier for the same transaction.
	TransactionID string

	Action Action
	Status TransactionStatus

	Amount       Amount
	Fee          Amount
	RefundAmount Amount
	// Currency is empty on resources: Oen does not return it.
	Currency string

	AuthCode string
	OrderID  string
	Customer Customer
	Note     string
	// Reason is Oen's failure or cancellation reason.
	Reason string

	PaymentInfo PaymentInfo

	CreatedAt  time.Time
	PaidAt     *time.Time
	RefundedAt *time.Time

	PayoutID string
	PayoutAt *time.Time

	SubscriptionID string
	Period         int

	// RedactedPayload is the provider resource with secrets removed and card
	// numbers reduced. It is safe to log or store.
	RedactedPayload json.RawMessage
}

// Subscription is Oen's subscription resource.
type Subscription struct {
	ID     string
	Status SubscriptionStatus
	Amount Amount
	// HasAmount distinguishes an omitted amount from zero. The documented
	// cancellation response omits amount; query responses must include it.
	HasAmount bool

	Period          int
	NumberOfPeriods int

	StartedAt    time.Time
	CreatedAt    time.Time
	NextChargeAt *time.Time
	CancelledAt  *time.Time

	Customer Customer
	OrderID  string
	Reason   string
	Note     string

	RedactedPayload json.RawMessage
}

type wireProductDetail struct {
	ProductionCode string `json:"productionCode"`
	Description    string `json:"description"`
	Quantity       int    `json:"quantity"`
	Unit           string `json:"unit"`
	UnitPrice      int64  `json:"unitPrice"`
}

func wireLineItems(items []LineItem) []wireProductDetail {
	if items == nil {
		return nil
	}
	details := make([]wireProductDetail, len(items))
	for i, item := range items {
		details[i] = wireProductDetail{
			ProductionCode: item.ProductionCode,
			Description:    item.Description,
			Quantity:       item.Quantity,
			Unit:           item.Unit,
			UnitPrice:      int64(item.UnitPrice),
		}
	}
	return details
}

type wireInvoiceInfo struct {
	InvoiceType     string `json:"invoiceType,omitempty"`
	CarrierType     string `json:"carrierType,omitempty"`
	CarrierID       string `json:"carrierId,omitempty"`
	BuyerIdentifier string `json:"buyerIdentifier,omitempty"`
	BuyerName       string `json:"buyerName,omitempty"`
	Email           string `json:"email,omitempty"`
}

type wireRemitInfo struct {
	BankCode    string `json:"bankCode,omitempty"`
	BankName    string `json:"bankName,omitempty"`
	BranchCode  string `json:"branchCode,omitempty"`
	BranchName  string `json:"branchName,omitempty"`
	Account     string `json:"account,omitempty"`
	AccountName string `json:"accountName,omitempty"`
}

type wireTransaction struct {
	ID             json.RawMessage `json:"id"`
	TransactionID  json.RawMessage `json:"transactionId"`
	TransactionHID json.RawMessage `json:"transactionHid"`
	Action         json.RawMessage `json:"action"`
	Status         json.RawMessage `json:"status"`
	Amount         json.RawMessage `json:"amount"`
	Fee            json.RawMessage `json:"fee"`
	RefundAmount   json.RawMessage `json:"refundAmount"`
	Currency       json.RawMessage `json:"currency"`
	AuthCode       json.RawMessage `json:"authCode"`
	OrderID        json.RawMessage `json:"orderId"`
	UserID         json.RawMessage `json:"userId"`
	UserName       json.RawMessage `json:"userName"`
	UserEmail      json.RawMessage `json:"userEmail"`
	Note           json.RawMessage `json:"note"`
	Reason         json.RawMessage `json:"reason"`
	PaymentInfo    json.RawMessage `json:"paymentInfo"`
	PaymentMethod  json.RawMessage `json:"paymentMethod"`
	CreatedAt      json.RawMessage `json:"createdAt"`
	PaidAt         json.RawMessage `json:"paidAt"`
	RefundedAt     json.RawMessage `json:"refundedAt"`
	PayoutID       json.RawMessage `json:"payoutId"`
	PayoutAt       json.RawMessage `json:"payoutAt"`
	SubscriptionID json.RawMessage `json:"subscriptionId"`
	Period         json.RawMessage `json:"period"`
}

func decodeTransaction(resource json.RawMessage, loc *time.Location) (Transaction, error) {
	clean, err := SanitizeJSON(resource)
	if err != nil {
		return Transaction{}, fmt.Errorf("sanitize transaction: %w", err)
	}
	var wire wireTransaction
	if err := decodeExact(clean, &wire); err != nil {
		return Transaction{}, fmt.Errorf("decode transaction: %w", err)
	}
	id := firstNonEmpty(rawString(wire.ID), rawString(wire.TransactionHID))
	if id == "" {
		return Transaction{}, fmt.Errorf("transaction is missing id")
	}
	amount, err := parseAmount(wire.Amount)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction amount: %w", err)
	}
	fee, err := parseOptionalAmount(wire.Fee)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction fee: %w", err)
	}
	refundAmount, err := parseOptionalAmount(wire.RefundAmount)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction refundAmount: %w", err)
	}
	info, err := decodePaymentInfo(wire.PaymentInfo, loc)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction paymentInfo: %w", err)
	}
	// The documented paymentMethod outranks the guess decodePaymentInfo makes
	// from card fields, which cannot tell Apple Pay from a card.
	if method := rawString(wire.PaymentMethod); method != "" {
		info.Method = PaymentMethod(method)
	}
	period, err := parseOptionalInt(wire.Period)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction period: %w", err)
	}
	createdAt, err := parseTime(wire.CreatedAt, loc)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction createdAt: %w", err)
	}
	paidAt, err := optionalTime(wire.PaidAt, loc)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction paidAt: %w", err)
	}
	refundedAt, err := optionalTime(wire.RefundedAt, loc)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction refundedAt: %w", err)
	}
	payoutAt, err := optionalTime(wire.PayoutAt, loc)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction payoutAt: %w", err)
	}
	return Transaction{
		ID:            id,
		TransactionID: rawString(wire.TransactionID),
		Action:        Action(rawString(wire.Action)),
		Status:        TransactionStatus(rawString(wire.Status)),
		Amount:        amount,
		Fee:           fee,
		RefundAmount:  refundAmount,
		Currency:      rawString(wire.Currency),
		AuthCode:      rawString(wire.AuthCode),
		OrderID:       rawString(wire.OrderID),
		Customer: Customer{
			ID:    rawString(wire.UserID),
			Name:  rawString(wire.UserName),
			Email: rawString(wire.UserEmail),
		},
		Note:            rawString(wire.Note),
		Reason:          rawString(wire.Reason),
		PaymentInfo:     info,
		CreatedAt:       createdAt,
		PaidAt:          paidAt,
		RefundedAt:      refundedAt,
		PayoutID:        rawString(wire.PayoutID),
		PayoutAt:        payoutAt,
		SubscriptionID:  rawString(wire.SubscriptionID),
		Period:          period,
		RedactedPayload: clean,
	}, nil
}

type wireSubscription struct {
	ID              json.RawMessage `json:"id"`
	Status          json.RawMessage `json:"status"`
	Amount          json.RawMessage `json:"amount"`
	Period          json.RawMessage `json:"period"`
	NumberOfPeriods json.RawMessage `json:"numberOfPeriods"`
	StartedAt       json.RawMessage `json:"startedAt"`
	CreatedAt       json.RawMessage `json:"createdAt"`
	NextChargeAt    json.RawMessage `json:"nextChargeAt"`
	CancelledAt     json.RawMessage `json:"cancelledAt"`
	UserID          json.RawMessage `json:"userId"`
	UserName        json.RawMessage `json:"userName"`
	OrderID         json.RawMessage `json:"orderId"`
	Reason          json.RawMessage `json:"reason"`
	Note            json.RawMessage `json:"note"`
}

func decodeSubscription(resource json.RawMessage, loc *time.Location, requireAmount bool) (Subscription, error) {
	clean, err := SanitizeJSON(resource)
	if err != nil {
		return Subscription{}, fmt.Errorf("sanitize subscription: %w", err)
	}
	var wire wireSubscription
	if err := decodeExact(clean, &wire); err != nil {
		return Subscription{}, fmt.Errorf("decode subscription: %w", err)
	}
	id := rawString(wire.ID)
	if id == "" {
		return Subscription{}, fmt.Errorf("subscription is missing id")
	}
	hasAmount := !isNullRaw(wire.Amount)
	if requireAmount && !hasAmount {
		return Subscription{}, fmt.Errorf("subscription amount: amount is missing")
	}
	amount, err := parseOptionalAmount(wire.Amount)
	if err != nil {
		return Subscription{}, fmt.Errorf("subscription amount: %w", err)
	}
	period, err := parseOptionalInt(wire.Period)
	if err != nil {
		return Subscription{}, fmt.Errorf("subscription period: %w", err)
	}
	numberOfPeriods, err := parseOptionalInt(wire.NumberOfPeriods)
	if err != nil {
		return Subscription{}, fmt.Errorf("subscription numberOfPeriods: %w", err)
	}
	startedAt, err := parseTime(wire.StartedAt, loc)
	if err != nil {
		return Subscription{}, fmt.Errorf("subscription startedAt: %w", err)
	}
	createdAt, err := parseTime(wire.CreatedAt, loc)
	if err != nil {
		return Subscription{}, fmt.Errorf("subscription createdAt: %w", err)
	}
	nextChargeAt, err := optionalTime(wire.NextChargeAt, loc)
	if err != nil {
		return Subscription{}, fmt.Errorf("subscription nextChargeAt: %w", err)
	}
	cancelledAt, err := optionalTime(wire.CancelledAt, loc)
	if err != nil {
		return Subscription{}, fmt.Errorf("subscription cancelledAt: %w", err)
	}
	return Subscription{
		ID:              id,
		Status:          SubscriptionStatus(rawString(wire.Status)),
		Amount:          amount,
		HasAmount:       hasAmount,
		Period:          period,
		NumberOfPeriods: numberOfPeriods,
		StartedAt:       startedAt,
		CreatedAt:       createdAt,
		NextChargeAt:    nextChargeAt,
		CancelledAt:     cancelledAt,
		Customer: Customer{
			ID:   rawString(wire.UserID),
			Name: rawString(wire.UserName),
		},
		OrderID:         rawString(wire.OrderID),
		Reason:          rawString(wire.Reason),
		Note:            rawString(wire.Note),
		RedactedPayload: clean,
	}, nil
}

type wirePaymentInfo struct {
	Method   json.RawMessage `json:"method"`
	CardNum  json.RawMessage `json:"cardNum"`
	CardType json.RawMessage `json:"cardType"`
	CardName json.RawMessage `json:"cardName"`

	BankCode json.RawMessage `json:"bankCode"`
	BankName json.RawMessage `json:"bankName"`
	Account  json.RawMessage `json:"account"`

	CVSName json.RawMessage `json:"cvsName"`
	// Oen names the CVS payment code "code" on a webhook and "cvsCode" on a
	// transaction.
	Code    json.RawMessage `json:"code"`
	CVSCode json.RawMessage `json:"cvsCode"`

	ExpiredAt json.RawMessage `json:"expiredAt"`
}

// decodePaymentInfo reads Oen's paymentInfo field. An absent value is an
// empty PaymentInfo; a value that is neither a string nor an object, or that
// carries an unreadable expiredAt, is an error rather than a silent blank.
func decodePaymentInfo(raw json.RawMessage, loc *time.Location) (PaymentInfo, error) {
	if isNullRaw(raw) {
		return PaymentInfo{}, nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		text = strings.TrimSpace(text)
		info := PaymentInfo{Text: text}
		if isFourDigits(text) {
			info.CardLast4 = text
		}
		return info, nil
	}
	var wire wirePaymentInfo
	if err := decodeExact(raw, &wire); err != nil {
		return PaymentInfo{}, fmt.Errorf("decode paymentInfo: %w", err)
	}
	expiredAt, err := optionalTime(wire.ExpiredAt, loc)
	if err != nil {
		return PaymentInfo{}, fmt.Errorf("paymentInfo expiredAt: %w", err)
	}
	info := PaymentInfo{
		Method:    PaymentMethod(rawString(wire.Method)),
		CardLast4: lastFour(rawString(wire.CardNum)),
		CardType:  rawString(wire.CardType),
		CardName:  rawString(wire.CardName),
		BankCode:  rawString(wire.BankCode),
		BankName:  rawString(wire.BankName),
		Account:   rawString(wire.Account),
		CVSName:   rawString(wire.CVSName),
		Code:      firstNonEmpty(rawString(wire.Code), rawString(wire.CVSCode)),
		ExpiredAt: expiredAt,
	}
	if info.Method == "" {
		switch {
		case info.CardLast4 != "" || info.CardType != "":
			info.Method = MethodCard
		case info.Account != "" || info.BankCode != "":
			info.Method = MethodATM
		case info.CVSName != "" || info.Code != "":
			info.Method = MethodCVS
		}
	}
	return info, nil
}

func isFourDigits(value string) bool {
	if len(value) != 4 {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
