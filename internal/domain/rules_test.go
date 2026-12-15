package domain

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestParseSatangAndFormat(t *testing.T) {
	tests := []struct {
		raw     string
		want    Satang
		wantStr string
		wantErr bool
	}{
		{raw: "123.45", want: 12345, wantStr: "123.45"},
		{raw: "5,000", want: 500000, wantStr: "5000.00"},
		{raw: "42.5", want: 4250, wantStr: "42.50"},
		{raw: ".75", want: 75, wantStr: "0.75"},
		{raw: "-10.00", wantErr: true},
		{raw: "12.345", wantErr: true},
		{raw: "", wantErr: true},
	}

	for _, tc := range tests {
		got, err := ParseSatang(tc.raw)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("ParseSatang(%q) expected error, got %d", tc.raw, got)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ParseSatang(%q) unexpected error: %v", tc.raw, err)
		}
		if got != tc.want {
			t.Fatalf("ParseSatang(%q) = %d, want %d", tc.raw, got, tc.want)
		}
		if got.FormatDecimal() != tc.wantStr {
			t.Fatalf("FormatDecimal() = %q, want %q", got.FormatDecimal(), tc.wantStr)
		}
	}
}

func TestParseOCRResult_LowConfidenceFlagging(t *testing.T) {
	raw := RawOCRResult{
		Type:              "EXPENSE",
		Amount:            "300.00",
		TransactionAtRFC:  "2026-12-14T15:04:05+07:00",
		MerchantName:      "ร้านอาหารตัวอย่าง",
		SourceBank:        "KBANK",
		SlipRefID:         "20261214ABC001",
		OverallConfidence: 0.92,
		FieldConfidences: map[string]float64{
			"merchant_name": 0.55,
			"amount":        0.98,
		},
	}

	parsed, err := ParseOCRResult(raw, DefaultConfidenceThreshold)
	if err != nil {
		t.Fatalf("ParseOCRResult() error = %v", err)
	}
	if parsed.Amount.Value != 30000 {
		t.Fatalf("Amount = %d, want 30000", parsed.Amount.Value)
	}
	if parsed.TransactionAt.Value.Location() != time.UTC {
		t.Fatalf("TransactionAt location = %v, want UTC", parsed.TransactionAt.Value.Location())
	}
	wantLow := []string{"merchant_name"}
	if !reflect.DeepEqual(parsed.LowConfFields, wantLow) {
		t.Fatalf("LowConfFields = %v, want %v", parsed.LowConfFields, wantLow)
	}
}

func TestParseOCRResult_RejectsUnreadable(t *testing.T) {
	_, err := ParseOCRResult(RawOCRResult{Amount: "0", TransactionAtRFC: "2026-12-14T15:04:05Z"}, DefaultConfidenceThreshold)
	if !errors.Is(err, ErrUnreadableSlip) {
		t.Fatalf("expected ErrUnreadableSlip, got %v", err)
	}
}

func TestComputeBudgetAlert(t *testing.T) {
	// US-03 AC-01: 3800 + 300 = 4100 out of 5000 -> 82% WARNING
	alert, err := ComputeBudgetAlert(500000, 410000)
	if err != nil {
		t.Fatalf("ComputeBudgetAlert() error = %v", err)
	}
	if alert.Status != BudgetWarning || alert.PercentUsed != 82 {
		t.Fatalf("got status=%s percent=%d, want WARNING 82", alert.Status, alert.PercentUsed)
	}

	// Below 80% -> NORMAL
	normal, _ := ComputeBudgetAlert(500000, 399900)
	if normal.Status != BudgetNormal {
		t.Fatalf("got status=%s, want NORMAL", normal.Status)
	}

	// Above 100% -> EXCEEDED
	exceeded, _ := ComputeBudgetAlert(500000, 500100)
	if exceeded.Status != BudgetExceeded {
		t.Fatalf("got status=%s, want EXCEEDED", exceeded.Status)
	}
}

func TestMonthRangeUTC_BangkokBoundaries(t *testing.T) {
	start, end, err := MonthRangeUTC("2026-12")
	if err != nil {
		t.Fatalf("MonthRangeUTC() error = %v", err)
	}
	wantStart := time.Date(2026, 11, 30, 17, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, 12, 31, 17, 0, 0, 0, time.UTC)
	if !start.Equal(wantStart) || !end.Equal(wantEnd) {
		t.Fatalf("got [%v, %v), want [%v, %v)", start, end, wantStart, wantEnd)
	}
}

func TestCanDeleteCategory(t *testing.T) {
	if err := CanDeleteCategory(0); err != nil {
		t.Fatalf("expected nil for 0 refs, got %v", err)
	}
	if err := CanDeleteCategory(2); !errors.Is(err, ErrCategoryInUse) {
		t.Fatalf("expected ErrCategoryInUse, got %v", err)
	}
}

func BenchmarkEvaluateConfidence(b *testing.B) {
	fields := map[string]Confidence{
		"amount":           0.98,
		"transaction_at":   0.95,
		"merchant_name":    0.55,
		"source_bank":      0.91,
		"slip_ref_id":      0.88,
		"transaction_type": 0.99,
	}
	for b.Loop() {
		_ = EvaluateConfidence(fields, DefaultConfidenceThreshold)
	}
}

func BenchmarkComputeBudgetAlert(b *testing.B) {
	for b.Loop() {
		_, _ = ComputeBudgetAlert(500000, 410000)
	}
}

