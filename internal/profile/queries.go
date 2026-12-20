package profile

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
	"github.com/xalonious/portfolio-a-la-ssh/internal/content"
)

const primaryQuery = `
SELECT id, COALESCE(short_name, name)
FROM published_primary_stack
ORDER BY primary_sort_order, id`

const technologyQuery = `
SELECT t.id, t.name, t.level, c.id, c.name, c.color
FROM published_technologies AS t
JOIN published_technology_categories AS c ON c.id = t.category_id
WHERE t.show_in_radar = 1
ORDER BY c.sort_order, c.id, t.sort_order, t.id`

const experienceQuery = `
SELECT id, title, company, employment_type, start_date, end_date, description, statistics_json, achievements_json
FROM published_experiences
ORDER BY sort_order, id`

const educationQuery = `
SELECT id, degree, institution, specialisation, start_date, end_date, description
FROM published_education
ORDER BY sort_order, id`

const referenceQuery = `
SELECT x.experience_id, t.id, t.name
FROM published_experience_technologies AS x
JOIN published_technologies AS t ON t.id = x.technology_id
ORDER BY x.experience_id, x.sort_order, t.id`

type technologyRow struct {
	group      content.TechGroup
	technology content.Technology
}

type technologyReference struct {
	experienceID string
	name         string
}

func scanPrimary(rows *sql.Rows) (string, error) {
	var id, name string
	if err := rows.Scan(&id, &name); err != nil {
		return "", err
	}
	name = cleanLabel(name)
	return name, requireText(id, name)
}

func scanTechnology(rows *sql.Rows) (technologyRow, error) {
	var row technologyRow
	group, tech := &row.group, &row.technology
	if err := rows.Scan(&tech.ID, &tech.Name, &tech.Level, &group.ID, &group.Name, &group.Color); err != nil {
		return row, err
	}
	tech.Name = cleanLabel(tech.Name)
	group.Name = cleanLabel(group.Name)
	if tech.Level != "Proficient" && tech.Level != "Familiar" {
		return row, errors.New("invalid technology proficiency")
	}
	return row, requireText(tech.ID, tech.Name, group.ID, group.Name)
}

func scanExperience(rows *sql.Rows) (content.Experience, error) {
	var entry content.Experience
	var employment, end sql.NullString
	var statistics, achievements string
	if err := rows.Scan(&entry.ID, &entry.Title, &entry.Company, &employment, &entry.StartDate, &end,
		&entry.Description, &statistics, &achievements); err != nil {
		return entry, err
	}
	entry.Title, entry.Company = cleanLabel(entry.Title), cleanLabel(entry.Company)
	entry.EmploymentType = cleanLabel(employment.String)
	entry.StartDate, entry.EndDate = cleanLabel(entry.StartDate), optionalDate(end)
	entry.Description = cleanText(entry.Description)
	if err := requireText(entry.ID, entry.Title, entry.Company, entry.StartDate, entry.Description); err != nil {
		return entry, err
	}
	if err := decodeArray(statistics, &entry.Statistics); err != nil {
		return entry, fmt.Errorf("decode statistics_json: %w", err)
	}
	if err := decodeArray(achievements, &entry.Achievements); err != nil {
		return entry, fmt.Errorf("decode achievements_json: %w", err)
	}
	for i := range entry.Statistics {
		stat := &entry.Statistics[i]
		stat.Value, stat.Label = cleanLabel(stat.Value), cleanLabel(stat.Label)
		if err := requireText(stat.ID, stat.Value, stat.Label); err != nil {
			return entry, fmt.Errorf("statistic %d: %w", i+1, err)
		}
	}
	for i := range entry.Achievements {
		item := &entry.Achievements[i]
		item.Title, item.Description = cleanLabel(item.Title), cleanText(item.Description)
		if err := requireText(item.ID, item.Title, item.Description); err != nil {
			return entry, fmt.Errorf("achievement %d: %w", i+1, err)
		}
	}
	return entry, nil
}

func scanEducation(rows *sql.Rows) (content.Education, error) {
	var entry content.Education
	var specialisation, end sql.NullString
	if err := rows.Scan(&entry.ID, &entry.Degree, &entry.Institution, &specialisation, &entry.StartDate, &end, &entry.Description); err != nil {
		return entry, err
	}
	entry.Degree, entry.Institution = cleanLabel(entry.Degree), cleanLabel(entry.Institution)
	entry.Specialisation = cleanLabel(specialisation.String)
	entry.StartDate, entry.EndDate = cleanLabel(entry.StartDate), optionalDate(end)
	entry.Description = cleanText(entry.Description)
	return entry, requireText(entry.ID, entry.Degree, entry.Institution, entry.StartDate, entry.Description)
}

func scanReference(rows *sql.Rows) (technologyReference, error) {
	var ref technologyReference
	var technologyID string
	if err := rows.Scan(&ref.experienceID, &technologyID, &ref.name); err != nil {
		return ref, err
	}
	ref.name = cleanLabel(ref.name)
	return ref, requireText(ref.experienceID, technologyID, ref.name)
}

func decodeArray[T any](raw string, destination *[]T) error {
	if err := json.Unmarshal([]byte(raw), destination); err != nil {
		return err
	}
	if *destination == nil {
		return errors.New("expected a JSON array")
	}
	return nil
}

func requireText(values ...string) error {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return errors.New("missing required text")
		}
	}
	return nil
}

func optionalDate(date sql.NullString) *string {
	if !date.Valid {
		return nil
	}
	label := cleanLabel(date.String)
	return &label
}

// Strip escape sequences before removing any remaining C0, DEL or C1 controls.
// Preserve line breaks in descriptions and use spaces for tabs.
func cleanText(value string) string {
	value = ansi.Strip(value)
	value = strings.ReplaceAll(value, "\r\n", "\n")
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\r' || r == '\u2028' || r == '\u2029':
			return '\n'
		case r == '\t':
			return ' '
		case r == '\n':
			return r
		case unicode.IsControl(r):
			return -1
		default:
			return r
		}
	}, value))
}

func cleanLabel(value string) string {
	return strings.Join(strings.Fields(cleanText(value)), " ")
}
