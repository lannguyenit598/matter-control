package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
)

// Observations only. A successful read never attests that the file is safe to send.
type ContractInspection struct {
	Tracked                                               bool
	Internal, Personal, Unresolved, Uninspected, Warnings []string
	Paragraphs                                            map[string]string
}

var errContractFile = errors.New("contract file could not be inspected")
var identityNumber = regexp.MustCompile(`[0-9]{12}`)

func InspectContract(ctx context.Context, raw []byte) (ContractInspection, error) {
	return inspectOffice(ctx, raw, false)
}

func inspectOffice(ctx context.Context, raw []byte, sheet bool) (ContractInspection, error) {
	const limit = 8 << 20
	var empty ContractInspection
	if len(raw) > 25<<20 {
		return empty, errContractFile
	}
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil || len(archive.File) > 256 {
		return empty, errContractFile
	}
	remaining := int64(limit)
	seen := map[string]bool{}
	result := ContractInspection{Paragraphs: map[string]string{}}
	for _, f := range archive.File {
		if err := ctx.Err(); err != nil {
			return empty, err
		}
		name := f.Name
		if f.FileInfo().IsDir() {
			continue
		}
		if f.Flags&1 != 0 || len(name) > 512 || !fs.ValidPath(name) || strings.Contains(name, "\\") || seen[strings.ToLower(name)] || f.UncompressedSize64 > uint64(remaining) {
			return empty, errContractFile
		}
		seen[strings.ToLower(name)] = true
		reader, err := f.Open()
		if err != nil {
			return empty, errContractFile
		}
		data, err := io.ReadAll(io.LimitReader(reader, remaining+1))
		closeErr := reader.Close()
		if err != nil || closeErr != nil || int64(len(data)) > remaining {
			return empty, errContractFile
		}
		remaining -= int64(len(data))
		if !strings.HasSuffix(name, ".xml") && !strings.HasSuffix(name, ".rels") {
			result.Uninspected = append(result.Uninspected, name)
			continue
		}
		if err := result.inspectPart(ctx, name, data); err != nil {
			return empty, err
		}
	}
	if sheet {
		found := false
		for name := range seen {
			if strings.HasPrefix(name, "xl/worksheets/") && strings.HasSuffix(name, ".xml") {
				found = true
			}
		}
		if !seen["xl/workbook.xml"] || !found {
			return empty, errContractFile
		}
		result.Uninspected = append(result.Uninspected, "worksheet layout and formulas")
	} else if !hasBodyParagraph(result.Paragraphs) {
		return empty, errContractFile
	}
	return result, nil
}

func hasBodyParagraph(lines map[string]string) bool {
	for k, v := range lines {
		if strings.HasPrefix(k, "word/document.xml#") && strings.TrimSpace(v) != "" {
			return true
		}
	}
	return false
}

func (r *ContractInspection) inspectPart(ctx context.Context, name string, data []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var paragraph strings.Builder
	depth, paraDepth, index := 0, 0, 0
	root := false
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) && root && depth == 0 {
			return nil
		}
		if err != nil {
			return errContractFile
		}
		switch el := tok.(type) {
		case xml.Directive:
			return errContractFile
		case xml.StartElement:
			if depth == 0 {
				if root || (name == "word/document.xml" && el.Name.Local != "document") {
					return errContractFile
				}
				root = true
			}
			depth++
			if depth > 128 || len(r.Uninspected) > 10000 {
				return errContractFile
			}
			for _, a := range el.Attr {
				if a.Name.Local == "TargetMode" && strings.EqualFold(strings.TrimSpace(a.Value), "external") {
					return errContractFile
				}
			}
			switch el.Name.Local {
			case "p", "si", "c", "comment":
				if el.Name.Local != "p" && !strings.HasPrefix(name, "xl/") {
					continue
				}
				if paraDepth != 0 {
					return errContractFile
				}
				paraDepth = depth
				paragraph.Reset()
			case "ins", "del", "moveFrom", "moveTo":
				if strings.HasPrefix(name, "word/") && paraDepth != 0 {
					r.Tracked = true
				}
			case "altChunk", "object", "drawing", "fldSimple", "instrText", "pict":
				r.Uninspected = append(r.Uninspected, name+"#"+el.Name.Local)
			}
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(el)) > 0 {
				return errContractFile
			}
			if paraDepth != 0 {
				paragraph.Write(el)
			}
		case xml.EndElement:
			if depth == paraDepth {
				index++
				if index > 20000 || len(r.Paragraphs) > 30000 || len(r.Uninspected) > 10000 {
					return errContractFile
				}
				key := name + "#" + strconv.Itoa(index)
				v := paragraph.String()
				r.Paragraphs[key] = v
				upper := strings.ToUpper(v)
				if strings.Contains(upper, "[NB]") {
					r.Internal = append(r.Internal, key)
				}
				if strings.Contains(upper, "[CẦN XÁC NHẬN]") {
					r.Unresolved = append(r.Unresolved, key)
				}
				if strings.Contains(v, "[●]") {
					r.Warnings = append(r.Warnings, key)
				}
				if identityNumber.MatchString(v) {
					r.Personal = append(r.Personal, key)
				}
				paraDepth = 0
			}
			depth--
		}
	}
}
