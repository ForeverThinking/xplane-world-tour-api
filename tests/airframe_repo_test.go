package tests

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/foreverthinking/xplane-world-tour-api/src/models"
	"github.com/foreverthinking/xplane-world-tour-api/src/repositories"
	"github.com/stretchr/testify/assert"
)

func TestAirframeRepository_Create(t *testing.T) {
	// Arrange
	db, mock, _ := sqlmock.New()
	defer db.Close()

	repo := repositories.NewAirframeRepo(db)

	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO airframes (manufacturer, model) VALUES ($1, $2) RETURNING id`)).WithArgs("Cessna", "172 Skyhawk").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	airframe := &models.Airframe{Manufacturer: "Cessna", Model: "172 Skyhawk"}

	// Act
	err := repo.Create(context.Background(), airframe)
	
	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if airframe.AirframeID != 1 {
		t.Fatalf("expected ID 1, got %d", airframe.AirframeID)
	}
}

func TestAirframeRepository_GetAll(t *testing.T) {
	// Arrange
	db, mock, _ := sqlmock.New()
	defer db.Close()

	repo := repositories.NewAirframeRepo(db)

	columns := []string{"airframeId", "manufacturer", "model"}
	mockRows := sqlmock.NewRows(columns).
	AddRow(1, "Cessna", "Skyhawk").
	AddRow(2, "Boeing", "747")

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT airframeId, manufacturer, model FROM airframes`)).WillReturnRows(mockRows)

	// Act
	airframes, err := repo.GetAll(context.Background())

	//Assert
	assert.NoError(t, err)
	assert.Len(t, airframes, 2)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were exceptions: %s", err)
	}
}

func TestAirframeRepository_Update(t *testing.T) {
	// Arrange
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open a stub database connection: %s", err)
	}
	defer db.Close()

	repo := repositories.NewAirframeRepo(db)

	testAirframe := &models.Airframe{
		AirframeID:   1,
		Manufacturer: "Boeing",
		Model:        "737-MAX",
	}

	expectedQuery := regexp.QuoteMeta(`UPDATE airframes SET manufacturer=$1, model=$2 WHERE id=$3`)
	
	mock.ExpectExec(expectedQuery).
		WithArgs(testAirframe.Manufacturer, testAirframe.Model, testAirframe.AirframeID).
		WillReturnResult(sqlmock.NewResult(1, 1)) // Simulates 1 row updated successfully

	// Act
	err = repo.Update(context.Background(), testAirframe)

	// Assert
	if err != nil {
		t.Errorf("expected no error, but got: %s", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("there were unfulfilled expectations: %s", err)
	}
}