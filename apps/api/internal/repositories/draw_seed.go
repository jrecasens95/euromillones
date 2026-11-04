package repositories

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"euromillones/internal/models"
)

type yearDraw struct {
	DrawNumber int    `json:"sorteo"`
	Date       string `json:"fecha"`
	Numbers    []int  `json:"numeros"`
	Stars      []int  `json:"estrellas"`
	DrawYear   int    `json:"-"`
}

func (d *yearDraw) UnmarshalJSON(data []byte) error {
	var raw struct {
		DrawNumber json.RawMessage `json:"sorteo"`
		Date       string          `json:"fecha"`
		Numbers    []int           `json:"numeros"`
		Stars      []int           `json:"estrellas"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	drawNumber, drawYear, err := parseYearDrawNumber(raw.DrawNumber)
	if err != nil {
		return err
	}
	d.DrawNumber, d.DrawYear, d.Date, d.Numbers, d.Stars = drawNumber, drawYear, raw.Date, raw.Numbers, raw.Stars
	return nil
}

func SeedDraws(db *sql.DB, dataDir string) error {
	files, err := filepath.Glob(filepath.Join(dataDir, "*.json"))
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, file := range files {
		year, err := yearFromFile(file)
		if err != nil {
			continue
		}
		draws, err := readYearFile(file, year)
		if err != nil {
			return err
		}
		for _, draw := range draws {
			_, err := tx.Exec(`
				INSERT INTO draws (id, draw_number, draw_year, draw_date, n1, n2, n3, n4, n5, star1, star2)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
				ON CONFLICT DO NOTHING`,
				draw.ID, draw.DrawNumber, draw.DrawDate.Year(), draw.DrawDate,
				draw.N1, draw.N2, draw.N3, draw.N4, draw.N5, draw.Star1, draw.Star2,
			)
			if err != nil {
				return fmt.Errorf("importar %s: %w", file, err)
			}
		}
	}
	if _, err := tx.Exec(`SELECT setval(pg_get_serial_sequence('draws', 'id'), COALESCE(MAX(id), 1), MAX(id) IS NOT NULL) FROM draws`); err != nil {
		return err
	}
	return tx.Commit()
}

func readYearFile(file string, year int) ([]models.Draw, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if len(strings.TrimSpace(string(content))) == 0 {
		return []models.Draw{}, nil
	}
	rawDraws := []yearDraw{}
	if err := json.Unmarshal(content, &rawDraws); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}

	draws := make([]models.Draw, 0, len(rawDraws))
	for index, raw := range rawDraws {
		drawDate, err := parseYearDrawDate(raw.Date, year)
		if err != nil {
			return nil, fmt.Errorf("%s sorteo %d: %w", file, raw.DrawNumber, err)
		}
		drawYear := drawDate.Year()
		if raw.DrawYear != 0 {
			drawYear = raw.DrawYear
		} else if index == 0 && !dateHasExplicitYear(raw.Date) && drawDate.Month() == time.December {
			drawYear = year - 1
		}
		if drawYear != drawDate.Year() {
			drawDate = time.Date(drawYear, drawDate.Month(), drawDate.Day(), 0, 0, 0, 0, time.UTC)
		}
		if len(raw.Numbers) != 5 || len(raw.Stars) != 2 {
			return nil, fmt.Errorf("%s sorteo %d: estructura de numeros/estrellas invalida", file, raw.DrawNumber)
		}
		numbers, stars := append([]int{}, raw.Numbers...), append([]int{}, raw.Stars...)
		sort.Ints(numbers)
		sort.Ints(stars)
		draws = append(draws, models.Draw{
			ID: idFor(drawYear, raw.DrawNumber), DrawNumber: raw.DrawNumber, DrawDate: drawDate,
			N1: numbers[0], N2: numbers[1], N3: numbers[2], N4: numbers[3], N5: numbers[4],
			Star1: stars[0], Star2: stars[1],
		})
	}
	return draws, nil
}

func yearFromFile(file string) (int, error) {
	name := strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
	return strconv.Atoi(name)
}

func parseYearDrawNumber(raw json.RawMessage) (int, int, error) {
	var number int
	if err := json.Unmarshal(raw, &number); err == nil {
		return number, 0, nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return 0, 0, fmt.Errorf("sorteo invalido %s", string(raw))
	}
	value = strings.TrimSpace(value)
	parts := strings.Split(value, "/")
	if len(parts) == 2 {
		drawYear, err := strconv.Atoi(parts[0])
		if err != nil {
			return 0, 0, fmt.Errorf("sorteo invalido %q", value)
		}
		drawNumber, err := strconv.Atoi(parts[1])
		if err != nil {
			return 0, 0, fmt.Errorf("sorteo invalido %q", value)
		}
		return drawNumber, drawYear, nil
	}
	drawNumber, err := strconv.Atoi(value)
	if err != nil {
		return 0, 0, fmt.Errorf("sorteo invalido %q", value)
	}
	return drawNumber, 0, nil
}

func parseYearDrawDate(value string, fallbackYear int) (time.Time, error) {
	value = normalizeSpanishMonthDate(value)
	for _, layout := range []string{"02-01-2006", "2-1-2006", "02-01-06"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, nil
		}
	}
	for _, layout := range []string{"02-01", "2-1"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return time.Date(fallbackYear, parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}
	return time.Time{}, fmt.Errorf("fecha invalida %q", value)
}

func dateHasExplicitYear(value string) bool {
	return len(strings.Split(strings.TrimSpace(value), "-")) == 3
}

func normalizeSpanishMonthDate(value string) string {
	parts := strings.Split(strings.TrimSpace(strings.ToLower(value)), "-")
	months := map[string]string{"ene": "01", "feb": "02", "mar": "03", "abr": "04", "may": "05", "jun": "06", "jul": "07", "ago": "08", "sep": "09", "oct": "10", "nov": "11", "dic": "12"}
	for index, part := range parts {
		if month, ok := months[part]; ok {
			parts[index] = month
		}
	}
	return strings.Join(parts, "-")
}

func idFor(year int, drawNumber int) uint {
	return uint(year*10000 + drawNumber)
}
