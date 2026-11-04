package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"euromillones/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
)

var ErrDrawNotFound = errors.New("sorteo no encontrado")

type PaginatedDraws struct {
	Draws []models.Draw `json:"draws"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

type DrawRepository struct {
	db *sql.DB
}

func NewDrawRepository(db *sql.DB) *DrawRepository {
	return &DrawRepository{db: db}
}

func (r *DrawRepository) List(page int, limit int) (PaginatedDraws, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var total int64
	if err := r.db.QueryRow(`SELECT COUNT(*) FROM draws`).Scan(&total); err != nil {
		return PaginatedDraws{}, err
	}
	rows, err := r.db.Query(drawColumns+` ORDER BY draw_date DESC LIMIT $1 OFFSET $2`, limit, (page-1)*limit)
	if err != nil {
		return PaginatedDraws{}, err
	}
	defer rows.Close()

	draws, err := scanDraws(rows)
	return PaginatedDraws{Draws: draws, Total: total, Page: page, Limit: limit}, err
}

func (r *DrawRepository) All() ([]models.Draw, error) {
	rows, err := r.db.Query(drawColumns + ` ORDER BY draw_date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanDraws(rows)
}

func (r *DrawRepository) Find(id uint) (models.Draw, error) {
	draw, err := scanDraw(r.db.QueryRow(drawColumns+` WHERE id = $1`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return models.Draw{}, ErrDrawNotFound
	}
	return draw, err
}

func (r *DrawRepository) Create(draw models.Draw) (models.Draw, error) {
	tx, err := r.db.BeginTx(context.Background(), nil)
	if err != nil {
		return models.Draw{}, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`LOCK TABLE draws IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return models.Draw{}, err
	}
	if err := tx.QueryRow(`SELECT COALESCE(MAX(draw_number), 0) + 1 FROM draws WHERE draw_year = $1`, draw.DrawDate.Year()).Scan(&draw.DrawNumber); err != nil {
		return models.Draw{}, err
	}

	draw, err = scanDraw(tx.QueryRow(`
		INSERT INTO draws (draw_number, draw_year, draw_date, n1, n2, n3, n4, n5, star1, star2)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, draw_number, draw_date, n1, n2, n3, n4, n5, star1, star2, created_at, updated_at`,
		draw.DrawNumber, draw.DrawDate.Year(), draw.DrawDate, draw.N1, draw.N2, draw.N3, draw.N4, draw.N5, draw.Star1, draw.Star2,
	))
	if err != nil {
		return models.Draw{}, drawError(err)
	}
	if err := tx.Commit(); err != nil {
		return models.Draw{}, err
	}
	return draw, nil
}

func (r *DrawRepository) Update(id uint, draw models.Draw) (models.Draw, error) {
	tx, err := r.db.BeginTx(context.Background(), nil)
	if err != nil {
		return models.Draw{}, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`LOCK TABLE draws IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return models.Draw{}, err
	}

	var currentYear, drawNumber int
	err = tx.QueryRow(`SELECT draw_year, draw_number FROM draws WHERE id = $1 FOR UPDATE`, id).Scan(&currentYear, &drawNumber)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Draw{}, ErrDrawNotFound
	}
	if err != nil {
		return models.Draw{}, err
	}
	if currentYear != draw.DrawDate.Year() {
		if err := tx.QueryRow(`SELECT COALESCE(MAX(draw_number), 0) + 1 FROM draws WHERE draw_year = $1`, draw.DrawDate.Year()).Scan(&drawNumber); err != nil {
			return models.Draw{}, err
		}
	}

	updated, err := scanDraw(tx.QueryRow(`
		UPDATE draws SET draw_number = $2, draw_date = $3, draw_year = $4, n1 = $5, n2 = $6, n3 = $7, n4 = $8, n5 = $9,
			star1 = $10, star2 = $11, updated_at = NOW()
		WHERE id = $1
		RETURNING id, draw_number, draw_date, n1, n2, n3, n4, n5, star1, star2, created_at, updated_at`,
		id, drawNumber, draw.DrawDate, draw.DrawDate.Year(), draw.N1, draw.N2, draw.N3, draw.N4, draw.N5, draw.Star1, draw.Star2,
	))
	if err != nil {
		return models.Draw{}, drawError(err)
	}
	if err := tx.Commit(); err != nil {
		return models.Draw{}, err
	}
	return updated, nil
}

func (r *DrawRepository) Delete(id uint) error {
	result, err := r.db.Exec(`DELETE FROM draws WHERE id = $1`, id)
	if err != nil {
		return err
	}
	deleted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrDrawNotFound
	}
	return nil
}

const drawColumns = `SELECT id, draw_number, draw_date, n1, n2, n3, n4, n5, star1, star2, created_at, updated_at FROM draws`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDraw(row rowScanner) (models.Draw, error) {
	var draw models.Draw
	err := row.Scan(
		&draw.ID, &draw.DrawNumber, &draw.DrawDate,
		&draw.N1, &draw.N2, &draw.N3, &draw.N4, &draw.N5,
		&draw.Star1, &draw.Star2, &draw.CreatedAt, &draw.UpdatedAt,
	)
	return draw, err
}

func scanDraws(rows *sql.Rows) ([]models.Draw, error) {
	draws := []models.Draw{}
	for rows.Next() {
		draw, err := scanDraw(rows)
		if err != nil {
			return nil, err
		}
		draws = append(draws, draw)
	}
	return draws, rows.Err()
}

func drawError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return errors.New("ya existe un sorteo con esa fecha o número")
	}
	return fmt.Errorf("guardar sorteo: %w", err)
}
