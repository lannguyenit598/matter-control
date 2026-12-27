package matter

import "testing"

func TestContractIssueRegister(t *testing.T) {
	i := ContractIssue{ID: "one", Number: "2.1", Class: "A", Cluster: "Rent", Step: "Handover", Evidence: "Minute", Consequence: "Earlier rent", Treatment: "Redraft", Question: "Accept?", CommercialReason: "negotiated threshold", Locations: []IssueLocation{{Version: "lease", Reference: "clause 5"}, {Reference: "Annex 2 row 4", MissingOwner: "staff"}}}
	if i.Valid(nil) {
		t.Fatal("A needs alternatives")
	}
	i.Desired, i.Minimum, i.Alternative = "handover", "month 1", "if rent free"
	if !i.Valid(nil) || !i.Blocked() {
		t.Fatal("missing annex must block")
	}
	i.Locations = i.Locations[:1]
	if i.Blocked() {
		t.Fatal("commercial allocation needs no authority")
	}
	i.DependsOn = "two"
	if i.Valid([]ContractIssue{{ID: "two", DependsOn: "one"}}) {
		t.Fatal("cycle")
	}
	i.DependsOn = ""
	i.Class = "C"
	i.Substantive = true
	if i.Valid(nil) {
		t.Fatal("material C")
	}
	i.Class = "A"
	i.Escalation = IssueQuestion{Number: "2.1a", Kind: "MANAGEMENT"}
	if !i.Blocked() {
		t.Fatal("open escalation")
	}
	i.Escalation.Answer = "agreed"
	if i.Blocked() {
		t.Fatal("answered")
	}
	i.Source = IssueSource{Role: "PRIMARY", Level: "S1"}
	if !i.Blocked() {
		t.Fatal("A needs S2")
	}
	i.Source.Level = "S2"
	if !i.Blocked() {
		t.Fatal("no confirmed actor")
	}
	if !SuggestClassification([]ContractIssue{{Class: "A"}, {Class: "A"}, {Class: "B"}, {Class: "C"}, {Class: "C"}}) {
		t.Fatal("high A concentration")
	}
}
