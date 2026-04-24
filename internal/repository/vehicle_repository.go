package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type VehicleRow struct {
	ID           int64
	UserID       int64
	BrandID      string
	BrandName    string
	ModelName    string
	ModelYear    int
	VehicleType  string
	LicensePlate string
	VIN          sql.NullString
	EngineSerial sql.NullString
	CreatedAt    time.Time
	DeletedAt    sql.NullTime
}

type VehicleRepository interface {
	Insert(ctx context.Context, db DBTX, userID int64, brandID, modelName string, modelYear int, vehicleType, licensePlate string, vin, engineSerial sql.NullString) (int64, error)
	GetOwnedActive(ctx context.Context, db DBTX, userID, vehicleID int64) (*VehicleRow, error)
	ListByUser(ctx context.Context, db DBTX, userID int64) ([]VehicleRow, error)
	SoftDelete(ctx context.Context, db DBTX, userID, vehicleID int64) error
	Update(ctx context.Context, db DBTX, userID, vehicleID int64, brandID *string, modelName *string, modelYear *int, vehicleType *string, licensePlate *string, vin, engineSerial sql.NullString) error
	BrandName(ctx context.Context, db DBTX, brandID string) (string, error)
}

type mysqlVehicleRepository struct{}

func NewVehicleRepository() VehicleRepository {
	return &mysqlVehicleRepository{}
}

func (r *mysqlVehicleRepository) Insert(ctx context.Context, db DBTX, userID int64, brandID, modelName string, modelYear int, vehicleType, licensePlate string, vin, engineSerial sql.NullString) (int64, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO vehicle (user_id, brand_id, model_name, model_year, vehicle_type, license_plate, vin, engine_serial)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, brandID, modelName, modelYear, vehicleType, licensePlate, vin, engineSerial,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *mysqlVehicleRepository) scanVehicle(row *sql.Row) (*VehicleRow, error) {
	var v VehicleRow
	err := row.Scan(
		&v.ID, &v.UserID, &v.BrandID, &v.BrandName, &v.ModelName, &v.ModelYear, &v.VehicleType,
		&v.LicensePlate, &v.VIN, &v.EngineSerial, &v.CreatedAt, &v.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

func (r *mysqlVehicleRepository) GetOwnedActive(ctx context.Context, db DBTX, userID, vehicleID int64) (*VehicleRow, error) {
	return r.scanVehicle(db.QueryRowContext(ctx,
		`SELECT v.id, v.user_id, v.brand_id, b.name, v.model_name, v.model_year, v.vehicle_type, v.license_plate, v.vin, v.engine_serial, v.created_at, v.deleted_at
		 FROM vehicle v INNER JOIN brand b ON b.id = v.brand_id
		 WHERE v.id = ? AND v.user_id = ? AND v.deleted_at IS NULL`, vehicleID, userID))
}

func (r *mysqlVehicleRepository) ListByUser(ctx context.Context, db DBTX, userID int64) ([]VehicleRow, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT v.id, v.user_id, v.brand_id, b.name, v.model_name, v.model_year, v.vehicle_type, v.license_plate, v.vin, v.engine_serial, v.created_at, v.deleted_at
		 FROM vehicle v INNER JOIN brand b ON b.id = v.brand_id
		 WHERE v.user_id = ? AND v.deleted_at IS NULL ORDER BY v.id`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VehicleRow
	for rows.Next() {
		var v VehicleRow
		if err := rows.Scan(
			&v.ID, &v.UserID, &v.BrandID, &v.BrandName, &v.ModelName, &v.ModelYear, &v.VehicleType,
			&v.LicensePlate, &v.VIN, &v.EngineSerial, &v.CreatedAt, &v.DeletedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *mysqlVehicleRepository) SoftDelete(ctx context.Context, db DBTX, userID, vehicleID int64) error {
	res, err := db.ExecContext(ctx,
		`UPDATE vehicle SET deleted_at = CURRENT_TIMESTAMP(6) WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		vehicleID, userID,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *mysqlVehicleRepository) Update(ctx context.Context, db DBTX, userID, vehicleID int64, brandID *string, modelName *string, modelYear *int, vehicleType *string, licensePlate *string, vin, engineSerial sql.NullString) error {
	// Dynamic update minimal: always patch provided fields
	if brandID != nil {
		if _, err := db.ExecContext(ctx, `UPDATE vehicle SET brand_id = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, *brandID, vehicleID, userID); err != nil {
			return err
		}
	}
	if modelName != nil {
		if _, err := db.ExecContext(ctx, `UPDATE vehicle SET model_name = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, *modelName, vehicleID, userID); err != nil {
			return err
		}
	}
	if modelYear != nil {
		if _, err := db.ExecContext(ctx, `UPDATE vehicle SET model_year = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, *modelYear, vehicleID, userID); err != nil {
			return err
		}
	}
	if vehicleType != nil {
		if _, err := db.ExecContext(ctx, `UPDATE vehicle SET vehicle_type = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, *vehicleType, vehicleID, userID); err != nil {
			return err
		}
	}
	if licensePlate != nil {
		if _, err := db.ExecContext(ctx, `UPDATE vehicle SET license_plate = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, *licensePlate, vehicleID, userID); err != nil {
			return err
		}
	}
	if vin.Valid {
		if _, err := db.ExecContext(ctx, `UPDATE vehicle SET vin = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, vin, vehicleID, userID); err != nil {
			return err
		}
	}
	if engineSerial.Valid {
		if _, err := db.ExecContext(ctx, `UPDATE vehicle SET engine_serial = ? WHERE id = ? AND user_id = ? AND deleted_at IS NULL`, engineSerial, vehicleID, userID); err != nil {
			return err
		}
	}
	return r.assertOneActive(ctx, db, userID, vehicleID)
}

func (r *mysqlVehicleRepository) assertOneActive(ctx context.Context, db DBTX, userID, vehicleID int64) error {
	var n int64
	err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM vehicle WHERE id = ? AND user_id = ? AND deleted_at IS NULL`,
		vehicleID, userID).Scan(&n)
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *mysqlVehicleRepository) BrandName(ctx context.Context, db DBTX, brandID string) (string, error) {
	var name string
	err := db.QueryRowContext(ctx, `SELECT name FROM brand WHERE id = ?`, brandID).Scan(&name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return name, nil
}
