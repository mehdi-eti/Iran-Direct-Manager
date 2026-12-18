package api

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"

	"directmanager/internal/control"
	"directmanager/internal/rules"
	"directmanager/internal/state"
	"github.com/labstack/echo/v5"
)

func contextWithTimeout(c *echo.Context, duration time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request().Context(), duration)
}

var uid = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)
var errNoImportRules = errors.New("No valid rules to import")

type importRow struct {
	Row       int          `json:"row"`
	Rule      rules.Rule   `json:"rule"`
	Error     string       `json:"error,omitempty"`
	Conflicts []rules.Rule `json:"conflicts,omitempty"`
}

func csvEscape(text string) string {
	candidate := strings.TrimLeft(text, " ")
	if candidate != "" && strings.ContainsRune("='+-@\t\r\n", rune(candidate[0])) {
		return "'" + text
	}
	return text
}
func csvUnescape(text string) string {
	if strings.HasPrefix(text, "'") && csvEscape(text[1:]) == text {
		return text[1:]
	}
	return text
}

func parseImport(format, text string) ([]importRow, error) {
	rows := []importRow{}
	if format == "json" {
		var records []json.RawMessage
		if err := json.Unmarshal([]byte(strings.TrimPrefix(text, "\uFEFF")), &records); err != nil || records == nil {
			return nil, errors.New("Expected a JSON array of rules")
		}
		for i, record := range records {
			row := importRow{Row: i + 1}
			if json.Unmarshal(record, &row.Rule) != nil {
				row.Error = "Invalid rule fields"
			}
			rows = append(rows, row)
		}
		return rows, nil
	}
	if format != "csv" {
		return nil, errors.New("Choose JSON or CSV")
	}
	parser := csv.NewReader(strings.NewReader(strings.TrimPrefix(text, "\uFEFF")))
	header, err := parser.Read()
	if err != nil || strings.Join(header, ",") != "id,name,type,match,action,priority,enabled,description" {
		return nil, errors.New("CSV columns must match the export header")
	}
	for {
		record, err := parser.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		row := importRow{Row: len(rows) + 1}
		if err != nil {
			row.Error = "Invalid CSV record"
			rows = append(rows, row)
			continue
		}
		p, priorityErr := strconv.Atoi(record[5])
		enabled, enabledErr := strconv.ParseBool(record[6])
		if priorityErr != nil || enabledErr != nil {
			row.Error = "Invalid priority or enabled value"
		}
		row.Rule = rules.Rule{ID: record[0], Name: csvUnescape(record[1]), Type: rules.Kind(record[2]), Match: csvUnescape(record[3]), Action: rules.Action(record[4]), Priority: p, Enabled: enabled, Description: csvUnescape(record[7])}
		rows = append(rows, row)
	}
	return rows, nil
}
func preview(existing []rules.Rule, proposed []importRow) ([]importRow, []rules.Rule) {
	rows := make([]importRow, 0, len(proposed))
	combined := append([]rules.Rule{}, existing...)
	for _, row := range proposed {
		if row.Error != "" {
			rows = append(rows, row)
			continue
		}
		r := row.Rule
		if !uid.MatchString(r.ID) {
			r.ID = id()
		}
		r, err := rules.Normalize(r)
		row.Rule = r
		if err == nil && index(state.Data{Rules: combined}, r.ID) >= 0 {
			err = errors.New("Rule ID already exists")
		}
		if err == nil {
			err = rules.Duplicate(combined, r)
		}
		if err != nil {
			row.Error = err.Error()
		} else {
			row.Conflicts = rules.Conflicts(combined, r)
			combined = append(combined, r)
		}
		rows = append(rows, row)
	}
	return rows, combined[len(existing):]
}
func imports(e *echo.Echo, a *control.App) {
	e.POST(prefix+"/rules/import", func(c *echo.Context) error {
		request, err := read[struct {
			Format  string `json:"format"`
			Text    string `json:"text"`
			Confirm bool   `json:"confirm"`
		}](c)
		if err != nil {
			return bad(c, err)
		}
		proposed, err := parseImport(request.Format, request.Text)
		if err != nil {
			return bad(c, err)
		}
		if len(proposed) > 2000 {
			return bad(c, errors.New("Import is limited to 2000 rules at a time"))
		}
		if !request.Confirm {
			d, _ := a.Snapshot()
			rows, _ := preview(d.Rules, proposed)
			return c.JSON(200, rows)
		}
		var rows []importRow
		err = a.Change("Rules imported", true, func(d *state.Data) error {
			var valid []rules.Rule
			rows, valid = preview(d.Rules, proposed)
			if len(valid) == 0 {
				return errNoImportRules
			}
			now := time.Now().UTC()
			for i := range valid {
				valid[i].CreatedAt = now
				valid[i].UpdatedAt = now
			}
			d.Rules = append(d.Rules, valid...)
			return nil
		})
		if err != nil && !errors.Is(err, errNoImportRules) {
			return bad(c, err)
		}
		return c.JSON(200, rows)
	})
	e.GET(prefix+"/rules/export", func(c *echo.Context) error {
		d, _ := a.Snapshot()
		list := rules.Sorted(d.Rules)
		if c.QueryParam("format") != "csv" {
			return c.JSON(200, list)
		}
		var text strings.Builder
		writer := csv.NewWriter(&text)
		if err := writer.Write([]string{"id", "name", "type", "match", "action", "priority", "enabled", "description"}); err != nil {
			return err
		}
		for _, r := range list {
			if err := writer.Write([]string{r.ID, csvEscape(r.Name), string(r.Type), csvEscape(r.Match), string(r.Action), strconv.Itoa(r.Priority), strconv.FormatBool(r.Enabled), csvEscape(r.Description)}); err != nil {
				return err
			}
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return err
		}
		return c.Blob(200, "text/csv; charset=utf-8", []byte(text.String()))
	})
}
