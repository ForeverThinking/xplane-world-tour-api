package repositories

import (
	"context"
	"database/sql"

	"github.com/foreverthinking/xplane-world-tour-api/src/models"
)

type AirframeRepo interface {
	Create(ctx context.Context, a *models.Airframe) error
	GetAll(ctx context.Context) ([]models.Airframe, error)
	Update(ctx context.Context, a *models.Airframe) error
	Delete(ctx context.Context, id int) error
}

type airframeRepo struct {
	db *sql.DB
}

func NewAirframeRepo(db *sql.DB) AirframeRepo {
	return &airframeRepo{db: db}
}

func (r airframeRepo) Create(ctx context.Context, a *models.Airframe) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO airframes (manufacturer, model) VALUES ($1, $2) RETURNING id`,
		a.Manufacturer, a.Model).Scan(&a.AirframeID)
}

func (r airframeRepo) GetAll(ctx context.Context) ([]models.Airframe, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT airframeId, manufacturer, model FROM airframes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var airframes []models.Airframe
	for rows.Next() {
		var airframe models.Airframe

		if err := rows.Scan(&airframe.AirframeID, &airframe.Manufacturer, &airframe.Model); err != nil {
			return nil, err
		}

		airframes = append(airframes, airframe)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return airframes, nil
}

func (r airframeRepo) Update(ctx context.Context, a *models.Airframe) error {
	_, err := r.db.ExecContext(ctx, `UPDATE airframes SET manufacturer=$1, model=$2 WHERE id=$3`,
		a.Manufacturer, a.Model, a.AirframeID)

	return err
}

func (r airframeRepo) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM airframes WHERE id=$1`, id)

	return err
}
