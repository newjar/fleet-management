package model

type VehicleLocation struct {
	VehicleID   string  `json:"vehicle_id"`
	Longitude   float64 `json:"longitude"`
	Latitude    float64 `json:"latitude"`
	Timestamp   int64   `json:"timestamp"`
	EwkbHexGeom *string `json:"ewkb_hex_geom"`
}

type EventVehicleLocation struct {
	VehicleID string     `json:"vehicle_id"`
	Event     string     `json:"event"`
	Location  Coordinate `json:"location"`
	Timestamp int64      `json:"timestamp"`
}

type Coordinate struct {
	Longitude float64 `json:"longitude"`
	Latitude  float64 `json:"latitude"`
}
