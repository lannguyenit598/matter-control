package productapi

import (
	"leonx.me/matter-control/internal/core/domain/matter"
)

type issueLocationBody struct {
	Version      string `json:"version"`
	Reference    string `json:"reference"`
	MissingOwner string `json:"missingOwner"`
}
type issueSourceBody struct {
	Role          string `json:"role"`
	Level         string `json:"level"`
	Citation      string `json:"citation"`
	Provision     string `json:"provision"`
	Access        string `json:"access"`
	AccessDate    string `json:"accessDate"`
	Applicability string `json:"applicability"`
	Transition    string `json:"transition"`
	Confidence    string `json:"confidence"`
}
type issueQuestionBody struct {
	Number    string `json:"number"`
	Kind      string `json:"kind"`
	Text      string `json:"text"`
	Recipient string `json:"recipient"`
	DueDate   string `json:"dueDate"`
	Impact    string `json:"impact"`
}
type issueInput struct {
	ID               string              `json:"id"`
	Number           string              `json:"number"`
	Class            string              `json:"class"`
	Cluster          string              `json:"cluster"`
	Step             string              `json:"step"`
	Evidence         string              `json:"evidence"`
	Consequence      string              `json:"consequence"`
	Treatment        string              `json:"treatment"`
	Question         string              `json:"question"`
	DependsOn        string              `json:"dependsOn"`
	Desired          string              `json:"desired"`
	Minimum          string              `json:"minimum"`
	Alternative      string              `json:"alternative"`
	CommercialReason string              `json:"commercialReason"`
	Substantive      bool                `json:"substantive"`
	Source           issueSourceBody     `json:"source"`
	Escalation       issueQuestionBody   `json:"escalation"`
	Locations        []issueLocationBody `json:"locations"`
}
type issueBody struct {
	issueInput
	Revision      int64  `json:"revision"`
	BriefRevision int64  `json:"briefRevision"`
	Blocked       bool   `json:"blocked"`
	ConfirmedBy   string `json:"confirmedBy"`
	ConfirmedAt   string `json:"confirmedAt"`
	Answer        string `json:"answer"`
	AnsweredBy    string `json:"answeredBy"`
	AnsweredAt    string `json:"answeredAt"`
}

func (b issueInput) issue() matter.ContractIssue {
	v := matter.ContractIssue{Number: b.Number, Class: b.Class, Cluster: b.Cluster, Step: b.Step, Evidence: b.Evidence, Consequence: b.Consequence, Treatment: b.Treatment, Question: b.Question, DependsOn: b.DependsOn, Desired: b.Desired, Minimum: b.Minimum, Alternative: b.Alternative, CommercialReason: b.CommercialReason, Substantive: b.Substantive, Source: matter.IssueSource{Role: b.Source.Role, Level: b.Source.Level, Citation: b.Source.Citation, Provision: b.Source.Provision, Access: b.Source.Access, AccessDate: b.Source.AccessDate, Applicability: b.Source.Applicability, Transition: b.Source.Transition, Confidence: b.Source.Confidence}, Escalation: matter.IssueQuestion{Number: b.Escalation.Number, Kind: b.Escalation.Kind, Text: b.Escalation.Text, Recipient: b.Escalation.Recipient, DueDate: b.Escalation.DueDate, Impact: b.Escalation.Impact}}
	for _, loc := range b.Locations {
		v.Locations = append(v.Locations, matter.IssueLocation{Version: loc.Version, Reference: loc.Reference, MissingOwner: loc.MissingOwner})
	}
	return v
}
func issueDTO(v matter.ContractIssue, blocked bool) issueBody {
	b := issueInput{ID: v.ID, Number: v.Number, Class: v.Class, Cluster: v.Cluster, Step: v.Step, Evidence: v.Evidence, Consequence: v.Consequence, Treatment: v.Treatment, Question: v.Question, DependsOn: v.DependsOn, Desired: v.Desired, Minimum: v.Minimum, Alternative: v.Alternative, CommercialReason: v.CommercialReason, Substantive: v.Substantive, Source: issueSourceBody{Role: v.Source.Role, Level: v.Source.Level, Citation: v.Source.Citation, Provision: v.Source.Provision, Access: v.Source.Access, AccessDate: v.Source.AccessDate, Applicability: v.Source.Applicability, Transition: v.Source.Transition, Confidence: v.Source.Confidence}, Escalation: issueQuestionBody{Number: v.Escalation.Number, Kind: v.Escalation.Kind, Text: v.Escalation.Text, Recipient: v.Escalation.Recipient, DueDate: v.Escalation.DueDate, Impact: v.Escalation.Impact}}
	for _, loc := range v.Locations {
		b.Locations = append(b.Locations, issueLocationBody{Version: loc.Version, Reference: loc.Reference, MissingOwner: loc.MissingOwner})
	}
	return issueBody{issueInput: b, Revision: v.Revision, BriefRevision: v.BriefRevision, Blocked: blocked, ConfirmedBy: v.Source.ConfirmedBy, ConfirmedAt: v.Source.ConfirmedAt, Answer: v.Escalation.Answer, AnsweredAt: v.Escalation.AnsweredAt, AnsweredBy: v.Escalation.AnsweredBy}
}
