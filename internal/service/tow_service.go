package service

import (
	"context"
	"database/sql"
	"fmt"

	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/phone"
	"autoshopfinder/golandbackend/internal/repository"
)

type TowService struct {
	db       *sql.DB
	tows     repository.TowRepository
	vehicles repository.VehicleRepository
	users    repository.UserRepository
}

func NewTowService(db *sql.DB, tows repository.TowRepository, vehicles repository.VehicleRepository, users repository.UserRepository) *TowService {
	return &TowService{db: db, tows: tows, vehicles: vehicles, users: users}
}

func (s *TowService) Create(ctx context.Context, userID int64, req domain.CreateTowRequest) (domain.TowTruckRequest, error) {
	var out domain.TowTruckRequest
	reqPhone, err := phone.NormalizeE164(req.RequestPhoneE164)
	if err != nil {
		return out, fmt.Errorf("%w: request_phone_e164", repository.ErrValidation)
	}
	u, err := s.users.GetByID(ctx, s.db, userID)
	if err != nil {
		return out, err
	}
	if u == nil {
		return out, repository.ErrNotFound
	}
	if !u.PhoneE164.Valid || !u.PhoneVerifiedAt.Valid {
		return out, fmt.Errorf("%w: phone not verified", repository.ErrValidation)
	}
	userPhone, err := phone.NormalizeE164(u.PhoneE164.String)
	if err != nil || userPhone != reqPhone {
		return out, fmt.Errorf("%w: request_phone must match verified phone", repository.ErrValidation)
	}
	v, err := s.vehicles.GetOwnedActive(ctx, s.db, userID, req.VehicleID)
	if err != nil {
		return out, err
	}
	if v == nil {
		return out, repository.ErrNotFound
	}
	brandName, err := s.vehicles.BrandName(ctx, s.db, v.BrandID)
	if err != nil {
		return out, err
	}
	snapBrand := sql.NullString{String: v.BrandID, Valid: true}
	snapVIN := sql.NullString{}
	if v.VIN.Valid {
		snapVIN = v.VIN
	}
	in := repository.TowInsertParams{
		UserID:               userID,
		VehicleID:            v.ID,
		SnapshotBrandID:      snapBrand,
		SnapshotBrandName:    brandName,
		SnapshotModelName:    v.ModelName,
		SnapshotModelYear:    v.ModelYear,
		SnapshotVehicleType:  v.VehicleType,
		SnapshotLicensePlate: v.LicensePlate,
		SnapshotVIN:          snapVIN,
		PickupLatitude:       req.PickupLatitude,
		PickupLongitude:      req.PickupLongitude,
		RequestPhoneE164:     reqPhone,
	}
	id, err := s.tows.InsertOpen(ctx, s.db, in)
	if err != nil {
		return out, err
	}
	row, err := s.tows.GetByID(ctx, s.db, id)
	if err != nil {
		return out, err
	}
	if row == nil {
		return out, repository.ErrNotFound
	}
	return mapTowRow(*row), nil
}

func mapTowRow(t repository.TowRequestRow) domain.TowTruckRequest {
	out := domain.TowTruckRequest{
		ID:                   t.ID,
		UserID:               t.UserID,
		VehicleID:            t.VehicleID,
		SnapshotBrandName:    t.SnapshotBrandName,
		SnapshotModelName:    t.SnapshotModelName,
		SnapshotModelYear:    t.SnapshotModelYear,
		SnapshotVehicleType:  domain.VehicleType(t.SnapshotVehicleType),
		SnapshotLicensePlate: t.SnapshotLicensePlate,
		PickupLatitude:       t.PickupLatitude,
		PickupLongitude:      t.PickupLongitude,
		RequestPhoneE164:     t.RequestPhoneE164,
		Status:               domain.TowRequestStatus(t.Status),
		CreatedAt:            t.CreatedAt,
		UpdatedAt:            t.UpdatedAt,
	}
	if t.SnapshotBrandID.Valid {
		s := t.SnapshotBrandID.String
		out.SnapshotBrandID = &s
	}
	if t.SnapshotVIN.Valid {
		s := t.SnapshotVIN.String
		out.SnapshotVIN = &s
	}
	if t.AcceptedAt.Valid {
		at := t.AcceptedAt.Time
		out.AcceptedAt = &at
	}
	if t.AcceptedByDriverID.Valid {
		id := t.AcceptedByDriverID.Int64
		out.AcceptedByDriverID = &id
	}
	return out
}
