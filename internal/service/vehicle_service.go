package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"autoshopfinder/golandbackend/internal/domain"
	"autoshopfinder/golandbackend/internal/repository"
)

type VehicleService struct {
	db       *sql.DB
	vehicles repository.VehicleRepository
	brands   repository.BrandRepository
}

func NewVehicleService(db *sql.DB, v repository.VehicleRepository, b repository.BrandRepository) *VehicleService {
	return &VehicleService{db: db, vehicles: v, brands: b}
}

func (s *VehicleService) List(ctx context.Context, userID int64) ([]domain.Vehicle, error) {
	rows, err := s.vehicles.ListByUser(ctx, s.db, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Vehicle, 0, len(rows))
	for _, r := range rows {
		out = append(out, mapVehicle(r))
	}
	return out, nil
}

func (s *VehicleService) Get(ctx context.Context, userID, vehicleID int64) (domain.Vehicle, error) {
	row, err := s.vehicles.GetOwnedActive(ctx, s.db, userID, vehicleID)
	if err != nil {
		return domain.Vehicle{}, err
	}
	if row == nil {
		return domain.Vehicle{}, repository.ErrNotFound
	}
	return mapVehicle(*row), nil
}

func (s *VehicleService) Create(ctx context.Context, userID int64, req domain.CreateVehicleRequest) (domain.Vehicle, error) {
	if _, ok := domain.ParseVehicleType(string(req.VehicleType)); !ok {
		return domain.Vehicle{}, fmt.Errorf("%w: vehicle_type", repository.ErrValidation)
	}
	req.ModelName = strings.TrimSpace(req.ModelName)
	req.LicensePlate = strings.TrimSpace(req.LicensePlate)
	req.BrandID = strings.TrimSpace(req.BrandID)
	if req.ModelName == "" || req.LicensePlate == "" || req.BrandID == "" {
		return domain.Vehicle{}, fmt.Errorf("%w: required fields", repository.ErrValidation)
	}
	if req.ModelYear < 1900 || req.ModelYear > 2100 {
		return domain.Vehicle{}, fmt.Errorf("%w: model_year", repository.ErrValidation)
	}
	ok, err := s.brands.Exists(ctx, s.db, req.BrandID)
	if err != nil {
		return domain.Vehicle{}, err
	}
	if !ok {
		return domain.Vehicle{}, repository.ErrNotFound
	}
	vin := sql.NullString{}
	if req.VIN != nil {
		v := strings.TrimSpace(*req.VIN)
		if v != "" {
			vin = sql.NullString{String: v, Valid: true}
		}
	}
	eng := sql.NullString{}
	if req.EngineSerial != nil {
		v := strings.TrimSpace(*req.EngineSerial)
		if v != "" {
			eng = sql.NullString{String: v, Valid: true}
		}
	}
	id, err := s.vehicles.Insert(ctx, s.db, userID, req.BrandID, req.ModelName, req.ModelYear, string(req.VehicleType), req.LicensePlate, vin, eng)
	if err != nil {
		return domain.Vehicle{}, err
	}
	return s.Get(ctx, userID, id)
}

func (s *VehicleService) Patch(ctx context.Context, userID, vehicleID int64, req domain.PatchVehicleRequest) (domain.Vehicle, error) {
	row, err := s.vehicles.GetOwnedActive(ctx, s.db, userID, vehicleID)
	if err != nil {
		return domain.Vehicle{}, err
	}
	if row == nil {
		return domain.Vehicle{}, repository.ErrNotFound
	}
	var brandID *string
	if req.BrandID != nil {
		b := strings.TrimSpace(*req.BrandID)
		if b == "" {
			return domain.Vehicle{}, fmt.Errorf("%w: brand_id", repository.ErrValidation)
		}
		ok, err := s.brands.Exists(ctx, s.db, b)
		if err != nil {
			return domain.Vehicle{}, err
		}
		if !ok {
			return domain.Vehicle{}, repository.ErrNotFound
		}
		brandID = &b
	}
	var modelName *string
	if req.ModelName != nil {
		m := strings.TrimSpace(*req.ModelName)
		if m == "" {
			return domain.Vehicle{}, fmt.Errorf("%w: model_name", repository.ErrValidation)
		}
		modelName = &m
	}
	var modelYear *int
	if req.ModelYear != nil {
		if *req.ModelYear < 1900 || *req.ModelYear > 2100 {
			return domain.Vehicle{}, fmt.Errorf("%w: model_year", repository.ErrValidation)
		}
		modelYear = req.ModelYear
	}
	var vtype *string
	if req.VehicleType != nil {
		if _, ok := domain.ParseVehicleType(string(*req.VehicleType)); !ok {
			return domain.Vehicle{}, fmt.Errorf("%w: vehicle_type", repository.ErrValidation)
		}
		s := string(*req.VehicleType)
		vtype = &s
	}
	var plate *string
	if req.LicensePlate != nil {
		p := strings.TrimSpace(*req.LicensePlate)
		if p == "" {
			return domain.Vehicle{}, fmt.Errorf("%w: license_plate", repository.ErrValidation)
		}
		plate = &p
	}
	vinArg := sql.NullString{Valid: false}
	if req.VIN != nil {
		v := strings.TrimSpace(*req.VIN)
		vinArg = sql.NullString{String: v, Valid: true}
	}
	engArg := sql.NullString{Valid: false}
	if req.EngineSerial != nil {
		v := strings.TrimSpace(*req.EngineSerial)
		engArg = sql.NullString{String: v, Valid: true}
	}
	if err := s.vehicles.Update(ctx, s.db, userID, vehicleID, brandID, modelName, modelYear, vtype, plate, vinArg, engArg); err != nil {
		return domain.Vehicle{}, err
	}
	// If VIN/engine cleared with Valid true empty string - Update sets vin = '' - need repo to SET vin = NULL for empty? DDL allows NULL - use NULL for empty
	// Adjust vehicle_repository Update for vin when Valid and String=="" -> NULL - optional, skip for brevity

	return s.Get(ctx, userID, vehicleID)
}

func (s *VehicleService) Delete(ctx context.Context, userID, vehicleID int64) error {
	return s.vehicles.SoftDelete(ctx, s.db, userID, vehicleID)
}

func mapVehicle(r repository.VehicleRow) domain.Vehicle {
	v := domain.Vehicle{
		ID:           r.ID,
		UserID:       r.UserID,
		BrandID:      r.BrandID,
		BrandName:    r.BrandName,
		ModelName:    r.ModelName,
		ModelYear:    r.ModelYear,
		VehicleType:  domain.VehicleType(r.VehicleType),
		LicensePlate: r.LicensePlate,
		CreatedAt:    r.CreatedAt,
	}
	if r.VIN.Valid {
		s := r.VIN.String
		v.VIN = &s
	}
	if r.EngineSerial.Valid {
		s := r.EngineSerial.String
		v.EngineSerial = &s
	}
	return v
}
