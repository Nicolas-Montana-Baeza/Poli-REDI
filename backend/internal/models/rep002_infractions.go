package models

import "time"

// AdminCreateInfractionRequest nunca incluye actor_user_id.
// La identidad administrativa se resuelve en el ejecutor.
type AdminCreateInfractionRequest struct {
	ReservationID *int   `json:"reservation_id,omitempty"`
	Reason        string `json:"reason"`
}

type AdminInfraction struct {
	ID            int       `json:"id"`
	TargetUserID  int       `json:"target_user_id"`
	ReservationID *int      `json:"reservation_id"`
	ActorUserID   int       `json:"actor_user_id"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}
