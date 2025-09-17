package car

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/delaquash/carzone/models"
	"github.com/google/uuid"
)

type Store struct {
	db *sql.DB
}

// New creates and returns a new Store
func New(db *sql.DB) Store {
	return Store{db: db}
}

// GetCarById retrieves a car by its ID with optional engine details
func (s Store) GetCarById(ctx context.Context, id string) (models.Car, error) {
	var car models.Car

	query := `
		SELECT 
			c.id, c.name, c.year, c.brand, c.fuel_type, c.engine_id, c.price, c.created_at, c.updated_at,
			e.id, e.displacement, e.no_of_cylinders, e.car_range
		FROM car c
		LEFT JOIN engine e ON c.engine_id = e.id
		WHERE c.id = $1
	`

	row := s.db.QueryRowContext(ctx, query, id)
	err := row.Scan(
		&car.ID,
		&car.Name,
		&car.Year,
		&car.Brand,
		&car.FuelType,
		&car.Engine.EngineID,
		&car.Price,
		&car.CreatedAt,
		&car.UpdatedAt,
		&car.Engine.EngineID,
		&car.Engine.Displacement,
		&car.Engine.NoOfCylinders,
		&car.Engine.CarRange,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return car, nil
		}
		return car, err
	}
	return car, nil
}

// GetCarByBrand fetches all cars by brand, optionally including engine details
func (s Store) GetCarByBrand(ctx context.Context, brand string, isEngine bool) ([]models.Car, error) {
	var cars []models.Car
	var query string

	if isEngine {
		query = `
			SELECT 
				c.id, c.name, c.year, c.brand, c.fuel_type, c.engine_id, c.price, c.created_at, c.updated_at,
				e.id, e.displacement, e.no_of_cylinders, e.car_range 
			FROM car c
			LEFT JOIN engine e ON c.engine_id = e.id
			WHERE c.brand = $1
		`
	} else {
		query = `
			SELECT 
				id, name, year, brand, fuel_type, engine_id, price, created_at, updated_at 
			FROM car 
			WHERE brand = $1
		`
	}

	rows, err := s.db.QueryContext(ctx, query, brand)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var car models.Car
		if isEngine {
			err := rows.Scan(
				&car.ID,
				&car.Name,
				&car.Year,
				&car.Brand,
				&car.FuelType,
				&car.Engine.EngineID,
				&car.Price,
				&car.CreatedAt,
				&car.UpdatedAt,
				&car.Engine.EngineID,
				&car.Engine.Displacement,
				&car.Engine.NoOfCylinders,
				&car.Engine.CarRange,
			)
			if err != nil {
				return nil, err
			}
		} else {
			err := rows.Scan(
				&car.ID,
				&car.Name,
				&car.Year,
				&car.Brand,
				&car.FuelType,
				&car.Engine.EngineID,
				&car.Price,
				&car.CreatedAt,
				&car.UpdatedAt,
			)
			if err != nil {
				return nil, err
			}
		}
		cars = append(cars, car)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}
	return cars, nil
}

// CreateCar adds a new car to the database
func (s Store) CreateCar(ctx context.Context, carReg *models.CarRequest) (models.Car, error) {
	var createdCar models.Car

	// Validate engine ID
	var engineID uuid.UUID
	err := s.db.QueryRowContext(ctx, "SELECT id FROM engine WHERE id=$1", carReg.Engine.EngineID).Scan(&engineID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return createdCar, errors.New("engine_id does not exist in the engine table")
		}
		return createdCar, err
	}

	carID := uuid.New()
	createdAt := time.Now()
	updatedAt := createdAt

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return createdCar, err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	query := `
		INSERT INTO car (id, name, year, brand, fuel_type, engine_id, price, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, name, year, brand, fuel_type, engine_id, price, created_at, updated_at
	`

	err = tx.QueryRowContext(ctx, query,
		carID,
		carReg.Name,
		carReg.Year,
		carReg.Brand,
		carReg.FuelType,
		carReg.Engine.EngineID,
		carReg.Price,
		createdAt,
		updatedAt,
	).Scan(
		&createdCar.ID,
		&createdCar.Name,
		&createdCar.Year,
		&createdCar.Brand,
		&createdCar.FuelType,
		&createdCar.Engine.EngineID,
		&createdCar.Price,
		&createdCar.CreatedAt,
		&createdCar.UpdatedAt,
	)

	return createdCar, err
}

// UpdateCar updates an existing car in the database
func (s Store) Updatecar(ctx context.Context, id string, carReg *models.CarRequest) (models.Car, error) {
	var updatedCar models.Car

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return updatedCar, err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	query := `
		UPDATE car
		SET name = $2, year = $3, brand = $4, fuel_type = $5, engine_id = $6, price = $7, updated_at = $8
		WHERE id = $1
		RETURNING id, name, year, brand, fuel_type, engine_id, price, created_at, updated_at
	`

	err = tx.QueryRowContext(ctx, query,
		id,
		carReg.Name,
		carReg.Year,
		carReg.Brand,
		carReg.FuelType,
		carReg.Engine.EngineID,
		carReg.Price,
		time.Now(),
	).Scan(
		&updatedCar.ID,
		&updatedCar.Name,
		&updatedCar.Year,
		&updatedCar.Brand,
		&updatedCar.FuelType,
		&updatedCar.Engine.EngineID,
		&updatedCar.Price,
		&updatedCar.CreatedAt,
		&updatedCar.UpdatedAt,
	)

	return updatedCar, err
}

// DeleteCar deletes a car by ID and returns the deleted car
// DeleteCar deletes a car by ID and returns the deleted car
func (s Store) DeleteCar(ctx context.Context, id string) (models.Car, error) {
	var deletedCar models.Car

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return deletedCar, err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	err = tx.QueryRowContext(ctx, `
		SELECT id, name, year, brand, fuel_type, engine_id, price, created_at, updated_at 
		FROM car 
		WHERE id = $1
	`, id).Scan(
		&deletedCar.ID,
		&deletedCar.Name,
		&deletedCar.Year,
		&deletedCar.Brand,
		&deletedCar.FuelType,
		&deletedCar.Engine.EngineID,
		&deletedCar.Price,
		&deletedCar.CreatedAt,
		&deletedCar.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Car{}, errors.New("car not found")
		}
		return models.Car{}, err
	}

	result, err := tx.ExecContext(ctx, "DELETE FROM car WHERE id = $1", id)
	if err != nil {
		return models.Car{}, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return models.Car{}, err
	}
	if rowsAffected == 0 {
		return models.Car{}, errors.New("no rows were deleted")
	}

	return deletedCar, nil
}
