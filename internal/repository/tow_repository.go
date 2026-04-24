package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type TowRequestRow struct {
	ID                 int64
	UserID             int64
	VehicleID          int64
	SnapshotBrandID    sql.NullString
	SnapshotBrandName  string
	SnapshotModelName  string
	SnapshotModelYear  int
	SnapshotVehicleType string
	SnapshotLicensePlate string
	SnapshotVIN        sql.NullString
	PickupLatitude     float64
	PickupLongitude    float64
	RequestPhoneE164   string
	Status             string
	AcceptedAt         sql.NullTime
	AcceptedByDriverID sql.NullInt64
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type TowRepository interface {
	InsertOpen(ctx context.Context, db DBTX, in TowInsertParams) (int64, error)
	ListByStatus(ctx context.Context, db DBTX, status string) ([]TowRequestRow, error)
	GetByID(ctx context.Context, db DBTX, id int64) (*TowRequestRow, error)
	// TryAccept locks the row, transitions OPEN -> ACCEPTED, or returns ErrNotFound / ErrConflict.
	TryAccept(ctx context.Context, tx *sql.Tx, id int64, driverID int64, at time.Time) error
}

type TowInsertParams struct {
	UserID               int64
	VehicleID            int64
	SnapshotBrandID      sql.NullString
	SnapshotBrandName    string
	SnapshotModelName    string
	SnapshotModelYear    int
	SnapshotVehicleType  string
	SnapshotLicensePlate string
	SnapshotVIN          sql.NullString
	PickupLatitude       float64
	PickupLongitude      float64
	RequestPhoneE164     string
}

type mysqlTowRepository struct{}

func NewTowRepository() TowRepository {
	return &mysqlTowRepository{}
}

func (r *mysqlTowRepository) InsertOpen(ctx context.Context, db DBTX, in TowInsertParams) (int64, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO tow_truck_request (
			user_id, vehicle_id,
			snapshot_brand_id, snapshot_brand_name, snapshot_model_name, snapshot_model_year,
			snapshot_vehicle_type, snapshot_license_plate, snapshot_vin,
			pickup_latitude, pickup_longitude, request_phone_e164, status
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'OPEN')`,
		in.UserID, in.VehicleID,
		in.SnapshotBrandID, in.SnapshotBrandName, in.SnapshotModelName, in.SnapshotModelYear,
		in.SnapshotVehicleType, in.SnapshotLicensePlate, in.SnapshotVIN,
		in.PickupLatitude, in.PickupLongitude, in.RequestPhoneE164,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *mysqlTowRepository) ListByStatus(ctx context.Context, db DBTX, status string) ([]TowRequestRow, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, user_id, vehicle_id,
			snapshot_brand_id, snapshot_brand_name, snapshot_model_name, snapshot_model_year,
			snapshot_vehicle_type, snapshot_license_plate, snapshot_vin,
			pickup_latitude, pickup_longitude, request_phone_e164, status,
			accepted_at, accepted_by_driver_id, created_at, updated_at
		 FROM tow_truck_request WHERE status = ? ORDER BY created_at DESC`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return r.scanRows(rows)
}

func (r *mysqlTowRepository) GetByID(ctx context.Context, db DBTX, id int64) (*TowRequestRow, error) {
	row := db.QueryRowContext(ctx,
		`SELECT id, user_id, vehicle_id,
			snapshot_brand_id, snapshot_brand_name, snapshot_model_name, snapshot_model_year,
			snapshot_vehicle_type, snapshot_license_plate, snapshot_vin,
			pickup_latitude, pickup_longitude, request_phone_e164, status,
			accepted_at, accepted_by_driver_id, created_at, updated_at
		 FROM tow_truck_request WHERE id = ?`, id)
	var t TowRequestRow
	err := row.Scan(
		&t.ID, &t.UserID, &t.VehicleID,
		&t.SnapshotBrandID, &t.SnapshotBrandName, &t.SnapshotModelName, &t.SnapshotModelYear,
		&t.SnapshotVehicleType, &t.SnapshotLicensePlate, &t.SnapshotVIN,
		&t.PickupLatitude, &t.PickupLongitude, &t.RequestPhoneE164, &t.Status,
		&t.AcceptedAt, &t.AcceptedByDriverID, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *mysqlTowRepository) scanRows(rows *sql.Rows) ([]TowRequestRow, error) {
	var out []TowRequestRow
	for rows.Next() {
		var t TowRequestRow
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.VehicleID,
			&t.SnapshotBrandID, &t.SnapshotBrandName, &t.SnapshotModelName, &t.SnapshotModelYear,
			&t.SnapshotVehicleType, &t.SnapshotLicensePlate, &t.SnapshotVIN,
			&t.PickupLatitude, &t.PickupLongitude, &t.RequestPhoneE164, &t.Status,
			&t.AcceptedAt, &t.AcceptedByDriverID, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *mysqlTowRepository) TryAccept(ctx context.Context, tx *sql.Tx, id int64, driverID int64, at time.Time) error {
	var st string
	err := tx.QueryRowContext(ctx,
		`SELECT status FROM tow_truck_request WHERE id = ? FOR UPDATE`, id).Scan(&st)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if st != "OPEN" {
		return ErrConflict
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE tow_truck_request SET
			status = 'ACCEPTED',
			accepted_at = ?,
			accepted_by_driver_id = ?
		 WHERE id = ? AND status = 'OPEN'`,
		at, driverID, id,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}
