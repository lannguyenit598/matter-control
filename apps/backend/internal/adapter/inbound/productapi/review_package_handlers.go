package productapi

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"

	"github.com/labstack/echo/v5"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

type reviewGrantBody struct {
	Reviewer    string `json:"reviewer"`
	Reason      string `json:"reason"`
	Neutral     bool   `json:"neutral"`
	Independent bool   `json:"independent"`
}
type findingBody struct {
	Location string `json:"location"`
	Position string `json:"position"`
	Reason   string `json:"reason"`
}
type comparisonBody struct {
	Kind      string `json:"kind"`
	IssueID   string `json:"issueId"`
	Reason    string `json:"reason"`
	Finding   int    `json:"finding"`
	Rechecked bool   `json:"rechecked"`
}
type reviewSummary struct {
	ID          string           `json:"id"`
	Reviewer    string           `json:"reviewer"`
	Status      string           `json:"status"`
	Reason      string           `json:"reason"`
	Current     bool             `json:"current"`
	Findings    []findingBody    `json:"findings"`
	Comparisons []comparisonBody `json:"comparisons"`
}

func reviewDTO(p matter.ReviewPackage) *reviewSummary {
	if p.ID == "" {
		return nil
	}
	r := reviewSummary{ID: p.ID, Reviewer: p.Reviewer, Status: p.Status, Reason: p.Reason, Current: p.Current, Findings: []findingBody{}, Comparisons: []comparisonBody{}}
	for _, f := range p.Findings {
		r.Findings = append(r.Findings, findingBody(f))
	}
	for _, v := range p.Comparisons {
		r.Comparisons = append(r.Comparisons, comparisonBody(v))
	}
	return &r
}

type reviewFileBody struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
}
type restrictedBody struct {
	ID    string            `json:"id"`
	Brief *neutralBriefBody `json:"brief"`
	Files []reviewFileBody  `json:"files"`
}

func restrictedDTO(p matter.ReviewPackage) restrictedBody {
	b := restrictedBody{ID: p.ID, Brief: neutralBriefDTO(p.Inputs.Brief)}
	for _, f := range p.Inputs.Files {
		b.Files = append(b.Files, reviewFileBody{f.ID, f.Filename})
	}
	return b
}
func (s *server) restricted(c *echo.Context) (matter.ReviewPackage, error) {
	c.Response().Header().Set("Cache-Control", "private, no-store")
	p, err := s.Evidence.ReadPackage(c.Request().Context(), actorOf(c), c.Param("packageId"))
	if err != nil {
		return matter.ReviewPackage{}, err
	}
	if !s.pilotEnabled(p.MatterID) {
		return matter.ReviewPackage{}, port.ErrNotFound
	}
	return p, nil
}
func (s *server) readPackage(c *echo.Context) error {
	p, err := s.restricted(c)
	if err != nil {
		return err
	}
	_, err = respond(c, 200, restrictedDTO(p), true)
	return err
}
func (s *server) reviewFile(c *echo.Context) error {
	p, err := s.restricted(c)
	if err != nil {
		return err
	}
	f, reader, err := s.Evidence.OpenPackageFile(c.Request().Context(), actorOf(c), p.ID, c.Param("versionId"))
	if err != nil {
		return err
	}
	defer reader.Close()
	h := c.Response().Header()
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": f.Filename}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Type", "application/octet-stream")
	if _, err := io.Copy(c.Response(), reader); err != nil {
		panic(http.ErrAbortHandler)
	}
	return nil
}
func (s *server) submitReview(c *echo.Context) error {
	p, err := s.restricted(c)
	if err != nil {
		return err
	}
	var req struct {
		Independent bool          `json:"independent"`
		Findings    []findingBody `json:"findings"`
		Reason      string        `json:"reason"`
	}
	raw, err := readJSON(c, &req)
	if err != nil {
		return err
	}
	key, err := idempotencyKey(c)
	if err != nil {
		return err
	}
	rev, err := expectedRevision(c.Request().Header.Get("If-Match"), func() ([]byte, int64, error) {
		body, err := json.Marshal(restrictedDTO(p))
		return body, p.Revision, err
	})
	if err != nil {
		return err
	}
	cmd := port.ReviewSubmission{ActorID: actorOf(c), PackageID: p.ID, Operation: c.Param("operation"), Independent: req.Independent, Reason: req.Reason, ExpectedRevision: rev, IdempotencyKey: key, RequestHash: s.fp(c, raw)}
	for _, f := range req.Findings {
		cmd.Findings = append(cmd.Findings, matter.Finding(f))
	}
	res, err := s.Evidence.SubmitPackage(c.Request().Context(), cmd)
	if err != nil {
		return err
	}
	_, err = respond(c, 201, map[string]string{"id": res.ID}, false)
	return err
}
