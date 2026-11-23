package dto

// HealthResponse describes process readiness, not external dependency health.
type HealthResponse struct {
	Status string `json:"status"`
}
