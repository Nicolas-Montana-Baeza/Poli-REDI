package models

import "time"

// PublicScheduleItem es una proyección allowlist, no un AvailabilityItem.
// Jamás agregar aquí datos de usuarios, títulos libres, IDs de reservas
// ni códigos de invitación.
type PublicScheduleItem struct {
	ResourceID      int       `json:"resourceId"`
	ResourceName    string    `json:"resourceName"`
	StartTime       time.Time `json:"startTime"`
	DurationMinutes int       `json:"durationMinutes"`
	Kind            string    `json:"kind"`
	Label           string    `json:"label"`
}

type PublicScheduleResource struct {
	ResourceID   int    `json:"resourceId"`
	ResourceName string `json:"resourceName"`
}
