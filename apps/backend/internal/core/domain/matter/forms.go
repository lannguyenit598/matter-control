package matter

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Registration-form automation (MC-ZCODE-FORM-AUTOMATION-20261111, direction B): the product's
// own stable form-family identifiers and a closed per-family field vocabulary. The official form
// layout under one code changes with the governing instrument (biểu mẫu đổi 2021→2025→2026), so
// the template registry tracks versions separately — the code never does.

// FormCode identifies one registration-filing form family.
type FormCode string

const (
	// FormChangeLegalRep: hồ sơ thay đổi người đại diện theo pháp luật ("sang tên người ĐDN").
	FormChangeLegalRep FormCode = "CHANGE_LEGAL_REP"
)

// ParseFormCode validates the wire value.
func ParseFormCode(raw string) (FormCode, error) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(FormChangeLegalRep):
		return FormChangeLegalRep, nil
	}
	return "", fmt.Errorf("unknown form code %q", raw)
}

// FormFieldCode is one named data field a template may reference as {{CODE}}. The set is closed
// per family: a template referencing an unknown code is rejected, and the record stores no field
// outside the set. Values are deterministic merge inputs only — nothing here guesses, and
// nothing here is AI-generated content.
type FormFieldCode string

const (
	FieldCompanyName     FormFieldCode = "TEN_CONG_TY"
	FieldTaxCode         FormFieldCode = "MA_SO_THUE"
	FieldHeadquarters    FormFieldCode = "DIA_CHI_TRU_SO"
	FieldResolutionNo    FormFieldCode = "SO_NQ"
	FieldResolutionDate  FormFieldCode = "NGAY_NQ"
	FieldEffectiveDate   FormFieldCode = "NGAY_CO_HIEU"
	FieldLegalRepOld     FormFieldCode = "NGUOI_DDN_CU"
	FieldLegalRepNew     FormFieldCode = "NGUOI_DDN_MOI"
	FieldNewRepTitle     FormFieldCode = "CHUC_DANH_MOI"
	FieldNewRepIDNumber  FormFieldCode = "CCCD_NGUOI_DDN_MOI"
	FieldNewRepIDDate    FormFieldCode = "NGAY_CAP_CCCD_MOI"
	FieldNewRepIDPlace   FormFieldCode = "NOI_CAP_CCCD_MOI"
	FieldNewRepAddress   FormFieldCode = "DIA_CHI_NGUOI_DDN_MOI"
	FieldBeneficialOwner FormFieldCode = "CHU_SO_HUU_HUONG_LOI"
)

// FormFieldCodes lists every field code of one form family, sorted for stable comparisons.
func FormFieldCodes(code FormCode) []FormFieldCode {
	if code != FormChangeLegalRep {
		return nil
	}
	return []FormFieldCode{
		FieldBeneficialOwner, FieldCompanyName, FieldEffectiveDate, FieldHeadquarters,
		FieldLegalRepNew, FieldLegalRepOld, FieldNewRepAddress, FieldNewRepIDDate,
		FieldNewRepIDNumber, FieldNewRepIDPlace, FieldNewRepTitle, FieldResolutionDate,
		FieldResolutionNo, FieldTaxCode,
	}
}

// knownFormFields builds the lookup set of one family's codes.
func knownFormFields(code FormCode) map[FormFieldCode]bool {
	known := make(map[FormFieldCode]bool)
	for _, c := range FormFieldCodes(code) {
		known[c] = true
	}
	return known
}

// ValidateFormFields rejects unknown codes and over-long or control-character values; empty
// values are allowed because a record may be saved half-filled — the render step is what
// demands completeness.
func ValidateFormFields(code FormCode, fields map[string]string) (map[string]string, error) {
	known := knownFormFields(code)
	clean := make(map[string]string, len(fields))
	for k, v := range fields {
		if !known[FormFieldCode(k)] {
			return nil, &RejectedError{Code: "unknown-field", Message: fmt.Sprintf("unknown form field %q", k)}
		}
		v = strings.Map(func(r rune) rune {
			if r == 0 || (r < 0x20 && r != '\t' && r != '\n') || r == 0x7f {
				return ' '
			}
			return r
		}, strings.TrimSpace(v))
		if len([]rune(v)) > 500 {
			return nil, &RejectedError{Code: "invalid-field", Message: fmt.Sprintf("form field %q is over the 500-character limit", k)}
		}
		clean[k] = v
	}
	return clean, nil
}

// MissingFormFields lists the record's empty fields among the template's required codes.
func MissingFormFields(required []string, fields map[string]string) []string {
	var out []string
	for _, c := range required {
		if strings.TrimSpace(fields[c]) == "" {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

// FormTemplateID identifies one registered template row (immutable; a newer file for the same
// family is a new row, and the newest one is that family's current template).
type FormTemplateID string

// String returns the id in its string form.
func (id FormTemplateID) String() string { return string(id) }

// FormDataRecordID identifies one matter's data record for a form family.
type FormDataRecordID string

// String returns the id in its string form.
func (id FormDataRecordID) String() string { return string(id) }

// FormTemplate is one registered official-form file. Content lives in the store, carried
// separately by the content query.
type FormTemplate struct {
	ID                  FormTemplateID
	WorkspaceID         WorkspaceID
	FormCode            FormCode
	Title               string
	Filename            string
	GoverningInstrument string
	MediaType           string
	SHA256              string
	// RequiredFields lists the {{CODE}} tokens the template's text parts contain, sorted at
	// registration; the render step fills exactly these.
	RequiredFields []string
	CreatedBy      ActorID
	CreatedAt      time.Time
	// Latest marks the newest registered row of its (workspace, form code); superseded rows
	// stay for provenance and keep rendering available.
	Latest bool
	// Replayed stays false in stored rows; the service marks replayed copies so the answer
	// can carry the house Idempotent-Replayed flag (same convention as CreatedResult).
	Replayed bool
}

// FormDataRecord is one matter's typed data record for a form family: the single source the
// merge reads from, revised by CAS so two editors never clobber each other.
type FormDataRecord struct {
	ID         FormDataRecordID
	MatterID   MatterID
	FormCode   FormCode
	Fields     map[string]string
	RecordedBy ActorID
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Revision   int64
}

// FormRendered is the outcome of one deterministic render: the filled official form stored as an
// ordinary document + immutable version. Superseded warns that a newer template row exists for
// the same form code.
type FormRendered struct {
	DocumentID string
	VersionID  string
	Filename   string
	Seq        int64
	Replayed   bool
	Superseded bool
}
