package domain

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Satang represents money in integer 1/100ths of a currency unit (100 Satang = 1.00 THB),
// mapping losslessly to SQL DECIMAL(12,2).
type Satang int64

var (
	ErrInvalidAmount     = errors.New("invalid money amount")
	ErrNonPositiveAmount = errors.New("amount must be greater than zero")
)

// ParseSatang parses a decimal string (e.g. "123.45", "5000", "1,250.5") into Satang
// without floating-point arithmetic.
func ParseSatang(raw string) (Satang, error) {
	s := strings.TrimSpace(strings.ReplaceAll(raw, ",", ""))
	if s == "" || strings.HasPrefix(s, "-") {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, raw)
	}
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, raw)
	}
	wholeStr := parts[0]
	if wholeStr == "" {
		wholeStr = "0"
	}
	whole, err := strconv.ParseInt(wholeStr, 10, 64)
	if err != nil || whole < 0 {
		return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, raw)
	}
	var frac int64
	if len(parts) == 2 {
		fracStr := parts[1]
		if len(fracStr) > 2 {
			return 0, fmt.Errorf("%w: too many decimal places in %q", ErrInvalidAmount, raw)
		}
		if len(fracStr) == 1 {
			fracStr += "0"
		}
		if fracStr != "" {
			frac, err = strconv.ParseInt(fracStr, 10, 64)
			if err != nil || frac < 0 {
				return 0, fmt.Errorf("%w: %q", ErrInvalidAmount, raw)
			}
		}
	}
	return Satang(whole*100 + frac), nil
}

// RequirePositive returns an error when s <= 0.
func (s Satang) RequirePositive() error {
	if s <= 0 {
		return ErrNonPositiveAmount
	}
	return nil
}

// FormatDecimal formats Satang as a fixed 2-decimal string (e.g. "123.45").
func (s Satang) FormatDecimal() string {
	sign := ""
	v := int64(s)
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

