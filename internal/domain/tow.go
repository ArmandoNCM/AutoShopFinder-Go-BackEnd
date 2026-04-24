package domain

import "time"

type TowRequestStatus string

const (
	TowOpen      TowRequestStatus = "OPEN"
	TowAccepted  TowRequestStatus = "ACCEPTED"
	TowCompleted TowRequestStatus = "COMPLETED"
	TowCancelled TowRequestStatus = "CANCELLED"
)

type CreateTowRequest struct {
	VehicleID          int64   `json:"vehicle_id"`
	PickupLatitude       float64 `json:"pickup_latitude"`
	PickupLongitude      float64 `json:"pickup_longitude"`
	RequestPhoneE164     string  `json:"request_phone_e164"`
}

type TowTruckRequest struct {
	ID                    int64            `json:"id"`
	UserID                int64            `json:"user_id"`
	VehicleID             int64            `json:"vehicle_id"`
	SnapshotBrandID       *string          `json:"snapshot_brand_id,omitempty"`
	SnapshotBrandName     string           `json:"snapshot_brand_name"`
	SnapshotModelName     string           `json:"snapshot_model_name"`
	SnapshotModelYear     int              `json:"snapshot_model_year"`
	SnapshotVehicleType   VehicleType      `json:"snapshot_vehicle_type"`
	SnapshotLicensePlate  string           `json:"snapshot_license_plate"`
	SnapshotVIN           *string          `json:"snapshot_vin,omitempty"`
	PickupLatitude        float64          `json:"pickup_latitude"`
	PickupLongitude       float64          `json:"pickup_longitude"`
	RequestPhoneE164      string           `json:"request_phone_e164"`
	Status                TowRequestStatus `json:"status"`
	AcceptedAt            *time.Time       `json:"accepted_at,omitempty"`
	AcceptedByDriverID    *int64           `json:"accepted_by_driver_id,omitempty"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
}
