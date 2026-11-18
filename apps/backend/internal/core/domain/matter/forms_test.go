package matter

import (
	"errors"
	"testing"
)

// ValidateFormFields rejects unknown codes and over-long values; empty values are allowed — the
// record may be saved half-filled, the render step demands completeness.
func TestValidateFormFields(t *testing.T) {
	_, err := ValidateFormFields(FormChangeLegalRep, map[string]string{
		"TEN_CONG_TY": "  Công ty A  ",
		"SO_NQ":       "12/2026",
		"UNKNOWN_X":   "x",
	})
	if err == nil {
		t.Fatalf("unknown code must be rejected")
	}
	var re *RejectedError
	if !errors.As(err, &re) || re.Code != "unknown-field" {
		t.Fatalf("want unknown-field, got %v", err)
	}
	fields, err := ValidateFormFields(FormChangeLegalRep, map[string]string{
		"TEN_CONG_TY": "  Công ty A  ",
		"NGAY_NQ":     "",
	})
	if err != nil {
		t.Fatalf("empty value allowed: %v", err)
	}
	if fields["TEN_CONG_TY"] != "Công ty A" || fields["NGAY_NQ"] != "" {
		t.Fatalf("trimmed values %v", fields)
	}
	over := make([]rune, 501)
	for i := range over {
		over[i] = 'x'
	}
	if _, err := ValidateFormFields(FormChangeLegalRep, map[string]string{"TEN_CONG_TY": string(over)}); err == nil {
		t.Fatalf("over-long value must be rejected")
	}
}

// MissingFormFields lists the record's empty fields among the template's required codes.
func TestMissingFormFields(t *testing.T) {
	missing := MissingFormFields([]string{"TEN_CONG_TY", "SO_NQ", "NGAY_CO_HIEU"}, map[string]string{
		"TEN_CONG_TY": "Công ty A", "SO_NQ": "", "NGAY_CO_HIEU": "  ",
	})
	if len(missing) != 2 {
		t.Fatalf("missing %v", missing)
	}
}
