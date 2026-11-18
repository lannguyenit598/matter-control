package productapi

// MC-ZCODE-FORM-AUTOMATION-20261111 HTTP surface: workspace form-template registry (upload/
// list/download) and matter form-data + deterministic render. The template upload follows the
// house raw-body pattern; the merged output is an ordinary document + immutable version.

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"leonx.me/matter-control/internal/core/domain/matter"
	"leonx.me/matter-control/internal/core/port"
)

const formTemplateContentRoute = "/workspaces/:id/form-templates/:templateId/content"

type formTemplateBody struct {
	ID                  string   `json:"id"`
	FormCode            string   `json:"formCode"`
	Title               string   `json:"title"`
	Filename            string   `json:"filename"`
	GoverningInstrument string   `json:"governingInstrument"`
	SHA256              string   `json:"sha256"`
	RequiredFields      []string `json:"requiredFields"`
	CreatedAt           string   `json:"createdAt"`
	Latest              bool     `json:"latest"`
}

func formTemplateDTO(t matter.FormTemplate) formTemplateBody {
	return formTemplateBody{
		ID: t.ID.String(), FormCode: string(t.FormCode), Title: t.Title, Filename: t.Filename,
		GoverningInstrument: t.GoverningInstrument, SHA256: t.SHA256, RequiredFields: t.RequiredFields,
		CreatedAt: ts(t.CreatedAt), Latest: t.Latest,
	}
}

// createFormTemplate takes the official form file as the raw request body (the house upload
// pattern): the file name travels in X-Filename, the registration metadata in the query. The
// body is read bounded before the service validates the file completely.
func (s *server) createFormTemplate(c *echo.Context) error {
	if err := requireNoIfMatch(c); err != nil {
		return err
	}
	key, err := idempotencyKey(c)
	if err != nil {
		return err
	}
	content, err := io.ReadAll(io.LimitReader(c.Request().Body, (2<<20)+1))
	if err != nil {
		return fmt.Errorf("%w: read template body", errBadRequest)
	}
	title := strings.TrimSpace(c.QueryParam("title"))
	instrument := strings.TrimSpace(c.QueryParam("instrument"))
	tmpl, err := s.Forms.CreateFormTemplate(c.Request().Context(), port.CreateFormTemplateCmd{
		ActorID: actorOf(c), WorkspaceID: c.Param("id"), FormCode: c.QueryParam("formCode"),
		Title: title, Filename: strings.TrimSpace(c.Request().Header.Get("X-Filename")),
		GoverningInstrument: instrument, Content: content,
		IdempotencyKey: key, RequestHash: s.fp(c, []byte(title+"|"+instrument+"|"+c.QueryParam("formCode"))),
	})
	if err != nil {
		return err
	}
	c.Response().Header().Set("Location", apiPrefix+"/workspaces/"+c.Param("id")+"/form-templates/"+tmpl.ID.String())
	markReplay(c, tmpl.Replayed)
	_, err = respond(c, http.StatusCreated, formTemplateDTO(tmpl), false)
	return err
}

func (s *server) listFormTemplates(c *echo.Context) error {
	rows, err := s.Forms.ListFormTemplates(c.Request().Context(), port.ListFormTemplatesQuery{
		ActorID: actorOf(c), WorkspaceID: c.Param("id"), FormCode: c.QueryParam("formCode"),
	})
	if err != nil {
		return err
	}
	items := make([]formTemplateBody, 0, len(rows))
	for _, t := range rows {
		items = append(items, formTemplateDTO(t))
	}
	total := len(items)
	_, err = respond(c, http.StatusOK, page[formTemplateBody]{Items: items, Page: pageMeta{Limit: total, MaxLimit: maxPageLimit, Total: &total}}, false)
	return err
}

// formTemplateContent streams the registered official file, always an attachment of opaque
// bytes, never rendered by the browser from this origin.
func (s *server) formTemplateContent(c *echo.Context) error {
	tmpl, content, err := s.Forms.FormTemplateContent(c.Request().Context(), port.FormTemplateContentQuery{
		ActorID: actorOf(c), WorkspaceID: c.Param("id"), TemplateID: c.Param("templateId"),
	})
	if err != nil {
		return err
	}
	h := c.Response().Header()
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": tmpl.Filename}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-store")
	h.Set("MC-Content-SHA256", tmpl.SHA256)
	c.Response().WriteHeader(http.StatusOK)
	h.Set("Content-Type", "application/octet-stream")
	if _, err := io.Copy(c.Response(), strings.NewReader(string(content))); err != nil {
		panic(http.ErrAbortHandler)
	}
	return nil
}

type formDataBody struct {
	ID        string            `json:"id"`
	FormCode  string            `json:"formCode"`
	Fields    map[string]string `json:"fields"`
	Revision  int64             `json:"revision"`
	UpdatedAt string            `json:"updatedAt"`
	ETag      string            `json:"etag"`
}

// formTagBytes is the pre-hash representation backing the form-data body etag. The PATCH CAS
// compares the client's If-Match against etagOf(formTagBytes(current)) — the same single hash
// the GET body etag field carries (the savedview body-etag CAS pattern, F-BE-01).
func formTagBytes(r matter.FormDataRecord) []byte {
	return []byte(fmt.Sprintf("FORM_DATA|%s|%d", r.ID.String(), r.Revision))
}

func formDataETag(r matter.FormDataRecord) string {
	return etagOf(formTagBytes(r))
}

func formDataDTO(r matter.FormDataRecord) formDataBody {
	return formDataBody{
		ID: r.ID.String(), FormCode: string(r.FormCode), Fields: r.Fields,
		Revision: r.Revision, UpdatedAt: ts(r.UpdatedAt), ETag: formDataETag(r),
	}
}

func (s *server) getFormData(c *echo.Context) error {
	r, err := s.Forms.GetFormData(c.Request().Context(), port.GetFormDataQuery{
		ActorID: actorOf(c), MatterID: c.Param("id"), FormCode: c.QueryParam("formCode"),
	})
	if err != nil {
		return err
	}
	_, err = respond(c, http.StatusOK, formDataDTO(r), true)
	return err
}

type createFormDataRequest struct {
	FormCode string            `json:"formCode"`
	Fields   map[string]string `json:"fields"`
}

func (s *server) createFormData(c *echo.Context) error {
	if err := requireNoIfMatch(c); err != nil {
		return err
	}
	var req createFormDataRequest
	raw, err := readJSON(c, &req)
	if err != nil {
		return err
	}
	key, err := idempotencyKey(c)
	if err != nil {
		return err
	}
	res, err := s.Forms.CreateFormData(c.Request().Context(), port.CreateFormDataCmd{
		ActorID: actorOf(c), MatterID: c.Param("id"), FormCode: req.FormCode, Fields: req.Fields,
		IdempotencyKey: key, RequestHash: s.fp(c, raw),
	})
	if err != nil {
		return err
	}
	markReplay(c, res.Replayed)
	c.Response().Header().Set("Location", apiPrefix+"/matters/"+c.Param("id")+"/form-data?formCode="+req.FormCode)
	_, err = respond(c, http.StatusCreated, createdBody{ID: res.ID, Kind: res.Kind, Seq: res.Seq}, false)
	return err
}

func (s *server) patchFormData(c *echo.Context) error {
	code, err := formCodeQuery(c)
	if err != nil {
		return err
	}
	var req patchFormDataRequest
	if _, err := readJSON(c, &req); err != nil {
		return err
	}
	current, err := s.Forms.GetFormData(c.Request().Context(), port.GetFormDataQuery{
		ActorID: actorOf(c), MatterID: c.Param("id"), FormCode: code,
	})
	if err != nil {
		return err
	}
	revision, err := expectedRevision(c.Request().Header.Get("If-Match"), func() ([]byte, int64, error) {
		return formTagBytes(current), current.Revision, nil
	})
	if err != nil {
		return err
	}
	updated, err := s.Forms.PatchFormData(c.Request().Context(), port.PatchFormDataCmd{
		ActorID: actorOf(c), MatterID: c.Param("id"), RecordID: current.ID.String(),
		Fields: req.Fields, ExpectedRevision: revision,
	})
	if err != nil {
		return err
	}
	_, err = respond(c, http.StatusOK, formDataDTO(updated), false)
	return err
}

func formCodeQuery(c *echo.Context) (string, error) {
	code := strings.TrimSpace(c.QueryParam("formCode"))
	if code == "" {
		return "", fmt.Errorf("%w: formCode is required", errBadRequest)
	}
	return code, nil
}

type patchFormDataRequest struct {
	Fields map[string]string `json:"fields"`
}

type renderFormRequest struct {
	TemplateID string `json:"templateId"`
}

// renderForm fills the chosen template from the matter's data record and stores the merged file
// as an ordinary document + immutable version. A newer registered template for the same family
// travels back as a warning flag, never as an error.
func (s *server) renderForm(c *echo.Context) error {
	if err := requireNoIfMatch(c); err != nil {
		return err
	}
	var req renderFormRequest
	raw, err := readJSON(c, &req)
	if err != nil {
		return err
	}
	key, err := idempotencyKey(c)
	if err != nil {
		return err
	}
	res, err := s.Forms.RenderForm(c.Request().Context(), port.RenderFormCmd{
		ActorID: actorOf(c), MatterID: c.Param("id"), TemplateID: req.TemplateID,
		IdempotencyKey: key, RequestHash: s.fp(c, raw),
	})
	if err != nil {
		return err
	}
	markReplay(c, res.Replayed)
	c.Response().Header().Set("Location", apiPrefix+"/matters/"+c.Param("id")+"/documents/"+res.DocumentID)
	_, err = respond(c, http.StatusCreated, map[string]any{
		"documentId": res.DocumentID, "versionId": res.VersionID, "filename": res.Filename,
		"replayed": res.Replayed, "superseded": res.Superseded,
	}, false)
	return err
}
