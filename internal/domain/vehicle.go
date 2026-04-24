package domain

import "time"

type VehicleType string

const (
	VehicleSedan       VehicleType = "SEDAN"
	VehicleHatchback   VehicleType = "HATCHBACK"
	VehicleSUV         VehicleType = "SUV"
	VehiclePickUpTruck VehicleType = "PICK_UP_TRUCK"
	VehicleCargoTruck  VehicleType = "CARGO_TRUCK"
	VehicleSemiTruck   VehicleType = "SEMI_TRUCK"
)

var vehicleTypes = map[VehicleType]struct{}{
	VehicleSedan:       {},
	VehicleHatchback:   {},
	VehicleSUV:         {},
	VehiclePickUpTruck: {},
	VehicleCargoTruck:  {},
	VehicleSemiTruck:   {},
}

func ParseVehicleType(s string) (VehicleType, bool) {
	v := VehicleType(s)
	_, ok := vehicleTypes[v]
	return v, ok
}

type Vehicle struct {
	ID           int64       `json:"id"`
	UserID       int64       `json:"user_id"`
	BrandID      string      `json:"brand_id"`
	BrandName    string      `json:"brand_name,omitempty"`
	ModelName    string      `json:"model_name"`
	ModelYear    int         `json:"model_year"`
	VehicleType  VehicleType `json:"vehicle_type"`
	LicensePlate string      `json:"license_plate"`
	VIN          *string     `json:"vin,omitempty"`
	EngineSerial *string     `json:"engine_serial,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
}

type CreateVehicleRequest struct {
	BrandID      string      `json:"brand_id"`
	ModelName    string      `json:"model_name"`
	ModelYear    int         `json:"model_year"`
	VehicleType  VehicleType `json:"vehicle_type"`
	LicensePlate string      `json:"license_plate"`
	VIN          *string     `json:"vin,omitempty"`
	EngineSerial *string     `json:"engine_serial,omitempty"`
}

type PatchVehicleRequest struct {
	BrandID      *string      `json:"brand_id,omitempty"`
	ModelName    *string      `json:"model_name,omitempty"`
	ModelYear    *int         `json:"model_year,omitempty"`
	VehicleType  *VehicleType `json:"vehicle_type,omitempty"`
	LicensePlate *string      `json:"license_plate,omitempty"`
	VIN          *string      `json:"vin,omitempty"`
	EngineSerial *string      `json:"engine_serial,omitempty"`
}
