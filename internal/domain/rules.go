package domain

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

var (
	ErrCategoryInUse  = errors.New("category has referenced transactions and cannot be hard-deleted")
	ErrUnreadableSlip = errors.New("slip image could not be parsed into required fields")
	ErrInvalidBudget  = errors.New("budget limit must be greater than zero")
	bangkokFixedZone  = time.FixedZone("Asia/Bangkok", 7*3600)
)

// EvaluateConfidence returns sorted field names whose confidence is strictly below threshold (BR-01).
func EvaluateConfidence(fields map[string]Confidence, threshold Confidence) []string {
	var low []string
	for name, score := range fields {
		if score < threshold {
			low = append(low, name)
		}
	}
	sort.Strings(low)
	return low
}

// ParseOCRResult validates and narrows external OCR output at the domain boundary.
func ParseOCRResult(raw RawOCRResult, threshold Confidence) (ParsedOCRFields, error) {
	amount, err := ParseSatang(raw.Amount)
	if err != nil || amount <= 0 {
		return ParsedOCRFields{}, fmt.Errorf("%w: invalid amount %q", ErrUnreadableSlip, raw.Amount)
	}

	txType := TypeExpense
	if strings.TrimSpace(raw.Type) != "" {
		parsedType, err := ParseTransactionType(strings.ToUpper(strings.TrimSpace(raw.Type)))
		if err != nil {
			return ParsedOCRFields{}, fmt.Errorf("%w: %v", ErrUnreadableSlip, err)
		}
		txType = parsedType
	}

	txTime, err := time.Parse(time.RFC3339, strings.TrimSpace(raw.TransactionAtRFC))
	if err != nil {
		return ParsedOCRFields{}, fmt.Errorf("%w: invalid timestamp %q", ErrUnreadableSlip, raw.TransactionAtRFC)
	}
	txTime = NormalizeUTC(txTime)

	conf := func(field string) Confidence {
		if v, ok := raw.FieldConfidences[field]; ok {
			return Confidence(v)
		}
		return Confidence(raw.OverallConfidence)
	}

	fieldScores := map[string]Confidence{
		"amount":           conf("amount"),
		"transaction_at":   conf("transaction_at"),
		"merchant_name":    conf("merchant_name"),
		"source_bank":      conf("source_bank"),
		"slip_ref_id":      conf("slip_ref_id"),
		"transaction_type": conf("transaction_type"),
	}

	return ParsedOCRFields{
		Type:              ExtractedField[TransactionType]{Value: txType, Confidence: fieldScores["transaction_type"]},
		Amount:            ExtractedField[Satang]{Value: amount, Confidence: fieldScores["amount"]},
		TransactionAt:     ExtractedField[time.Time]{Value: txTime, Confidence: fieldScores["transaction_at"]},
		MerchantName:      ExtractedField[string]{Value: strings.TrimSpace(raw.MerchantName), Confidence: fieldScores["merchant_name"]},
		SourceBank:        ExtractedField[string]{Value: strings.TrimSpace(raw.SourceBank), Confidence: fieldScores["source_bank"]},
		SlipRefID:         ExtractedField[string]{Value: strings.TrimSpace(raw.SlipRefID), Confidence: fieldScores["slip_ref_id"]},
		LowConfFields:     EvaluateConfidence(fieldScores, threshold),
		OverallConfidence: Confidence(raw.OverallConfidence),
	}, nil
}

// ComputeBudgetAlert evaluates spending against limit using integer arithmetic (FR-TXN-03, BR-02).
// Thresholds: >= 80% is WARNING, > 100% is EXCEEDED.
func ComputeBudgetAlert(limit, spent Satang) (BudgetAlert, error) {
	if limit <= 0 {
		return BudgetAlert{}, ErrInvalidBudget
	}
	if spent < 0 {
		spent = 0
	}
	percent := int((int64(spent) * 100) / int64(limit))
	status := BudgetNormal
	if spent > limit {
		status = BudgetExceeded
	} else if int64(spent)*100 >= int64(limit)*80 {
		status = BudgetWarning
	}
	return BudgetAlert{
		Limit:       limit,
		Spent:       spent,
		PercentUsed: percent,
		Status:      status,
	}, nil
}

// CanDeleteCategory enforces BR-04: categories with referenced transactions must be deactivated instead.
func CanDeleteCategory(referencedTxCount int) error {
	if referencedTxCount > 0 {
		return ErrCategoryInUse
	}
	return nil
}

// NormalizeUTC converts any timestamp to UTC for storage (BR-03).
func NormalizeUTC(t time.Time) time.Time {
	return t.UTC()
}

// FormatBangkok formats a UTC timestamp in Asia/Bangkok (UTC+7) RFC3339 (BR-03).
func FormatBangkok(t time.Time) string {
	return t.In(bangkokFixedZone).Format(time.RFC3339)
}

// MonthRangeUTC returns the half-open UTC interval [start, end) for a Bangkok calendar month (BR-02, BR-03).
func MonthRangeUTC(month MonthYear) (time.Time, time.Time, error) {
	if _, err := ParseMonthYear(string(month)); err != nil {
		return time.Time{}, time.Time{}, err
	}
	parts := strings.Split(string(month), "-")
	year, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	startBKK := time.Date(year, time.Month(m), 1, 0, 0, 0, 0, bangkokFixedZone)
	endBKK := startBKK.AddDate(0, 1, 0)
	return startBKK.UTC(), endBKK.UTC(), nil
}
