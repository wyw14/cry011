package domain

import "time"

type Activity struct {
	ID          string         `json:"id"`
	StationID string         `json:"station_id"`
	ActorID     string         `json:"actor_id"`
	ParcelID      string         `json:"parcel_id,omitempty"`
	Kind        string         `json:"kind"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type AuditEvent struct {
	ID          string         `json:"id"`
	ActorID     string         `json:"actor_id"`
	StationID string         `json:"station_id,omitempty"`
	Action      string         `json:"action"`
	TargetType  string         `json:"target_type"`
	TargetID    string         `json:"target_id"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	RequestID   string         `json:"request_id,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
}

type Stats struct {
	Users         int            `json:"users"`
	Stations    int            `json:"active_stations"`
	Published     int            `json:"published_parcels"`
	Comments      int            `json:"comments"`
	Recent30Days  map[string]int `json:"recent_30_days"`
	VisibleParcels  int            `json:"visible_parcels"`
	PrivateHidden int            `json:"-"`
}
