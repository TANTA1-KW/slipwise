package domain

import (
	"context"
	"errors"
	"regexp"
	"time"
)

type UserID string
type CategoryID string
type TransactionID string
type SlipRefID string
type ObjectKey string
type MonthYear string // YYYY-MM

var monthYearRe = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

// ParseMonthYear validates and returns a MonthYear in YYYY-MM format.
func ParseMonthYear(raw string) (MonthYear, error) {
	if !monthYearRe.MatchString(raw) {
		return "", errors.New("month_year must be YYYY-MM")
	}
	return MonthYear(raw), nil
}

type TransactionType string

const (
	TypeIncome  TransactionType = "INCOME"
	TypeExpense TransactionType = "EXPENSE"
)

// ParseTransactionType validates and normalizes a transaction type string.
func ParseTransactionType(raw string) (TransactionType, error) {
	switch TransactionType(raw) {
	case TypeIncome:
		return TypeIncome, nil
	case TypeExpense:
		return TypeExpense, nil
	default:
		return "", errors.New("transaction type must be INCOME or EXPENSE")
	}
}

// Confidence represents an AI extraction confidence score in [0.000, 1.000].
type Confidence float64

const DefaultConfidenceThreshold Confidence = 0.70

type ExtractedField[T any] struct {
	Value      T          `json:"value"`
	Confidence Confidence `json:"confidence"`
}

type DuplicateMatch struct {
	TransactionID   TransactionID `json:"transaction_id"`
	TransactionDate time.Time     `json:"transaction_date"`
	Amount          Satang        `json:"amount"`
}

type SlipScanResult struct {
	ScanID          string                          `json:"scan_id"`
	ImageKey        ObjectKey                       `json:"image_key"`
	ImagePreviewURL string                          `json:"image_preview_url"`
	Type            ExtractedField[TransactionType] `json:"type"`
	Amount          ExtractedField[Satang]          `json:"amount"`
	TransactionAt   ExtractedField[time.Time]       `json:"transaction_at"`
	MerchantName    ExtractedField[string]          `json:"merchant_name"`
	SourceBank      ExtractedField[string]          `json:"source_bank"`
	SlipRefID       ExtractedField[string]          `json:"slip_ref_id"`
	SuggestedCatID  *CategoryID                     `json:"suggested_category_id,omitempty"`
	LowConfFields   []string                        `json:"low_confidence_fields"`
	DuplicateOf     *DuplicateMatch                 `json:"duplicate_of,omitempty"`
}

// RawOCRResult holds unvalidated output from an external OCR/Vision provider.
type RawOCRResult struct {
	RawJSON           []byte
	Type              string
	Amount            string
	TransactionAtRFC  string
	MerchantName      string
	SourceBank        string
	SlipRefID         string
	Memo              string
	FieldConfidences  map[string]float64
	OverallConfidence float64
}

// ParsedOCRFields holds boundary-validated values extracted from RawOCRResult.
type ParsedOCRFields struct {
	Type              ExtractedField[TransactionType]
	Amount            ExtractedField[Satang]
	TransactionAt     ExtractedField[time.Time]
	MerchantName      ExtractedField[string]
	SourceBank        ExtractedField[string]
	SlipRefID         ExtractedField[string]
	LowConfFields     []string
	OverallConfidence Confidence
}

type BudgetAlertStatus string

const (
	BudgetNormal   BudgetAlertStatus = "NORMAL"
	BudgetWarning  BudgetAlertStatus = "WARNING"
	BudgetExceeded BudgetAlertStatus = "EXCEEDED"
)

type BudgetAlert struct {
	CategoryID  *CategoryID       `json:"category_id,omitempty"`
	MonthYear   MonthYear         `json:"month_year"`
	Limit       Satang            `json:"limit"`
	Spent       Satang            `json:"spent"`
	PercentUsed int               `json:"percent_used"`
	Status      BudgetAlertStatus `json:"status"`
}

type User struct {
	ID           UserID
	Email        string
	PasswordHash *string
	CurrencyCode string
	CreatedAt    time.Time
}

type Category struct {
	ID       CategoryID
	UserID   *UserID
	Name     string
	Type     TransactionType
	IsActive bool
}

type Transaction struct {
	ID              TransactionID
	UserID          UserID
	CategoryID      CategoryID
	Type            TransactionType
	Amount          Satang
	MerchantName    *string
	TransactionDate time.Time
	SlipRefID       *SlipRefID
	SlipImageKey    *ObjectKey
	DeletedAt       *time.Time
}

type Budget struct {
	ID          string
	UserID      UserID
	CategoryID  *CategoryID
	MonthYear   MonthYear
	LimitAmount Satang
}

// OCRProvider defines the external Vision/OCR boundary.
type OCRProvider interface {
	ExtractSlip(ctx context.Context, image []byte, mimeType string) (RawOCRResult, error)
}

// ObjectStore defines the private object storage boundary.
type ObjectStore interface {
	PutPrivate(ctx context.Context, key ObjectKey, data []byte, mimeType string) error
	PresignGet(ctx context.Context, key ObjectKey, ttl time.Duration) (string, error)
	DeleteByPrefix(ctx context.Context, prefix string) error
}

