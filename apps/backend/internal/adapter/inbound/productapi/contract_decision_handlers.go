package productapi

type decisionBody struct {
	IssueID       string   `json:"issueId"`
	Choice        string   `json:"choice"`
	Terms         string   `json:"terms"`
	Reason        string   `json:"reason"`
	Alternatives  string   `json:"alternatives"`
	Conditions    string   `json:"conditions"`
	IssueRevision int64    `json:"issueRevision"`
	Locations     []string `json:"locations"`
}
