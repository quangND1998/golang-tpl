package dto

// HealthCheckResponse is the standard health check response
type HealthCheckResponse struct {
	Status   string                   `json:"status"`
	Version  string                   `json:"version"`
	Services map[string]ServiceHealth `json:"services"`
}

// ServiceHealth represents health status of a service
type ServiceHealth struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// NewHealthCheckResponse creates a new health check response
func NewHealthCheckResponse(status, version string, services map[string]ServiceHealth) *HealthCheckResponse {
	return &HealthCheckResponse{
		Status:   status,
		Version:  version,
		Services: services,
	}
}

// NewHealthyResponse creates a healthy health check response with default services
func NewHealthyResponse() *HealthCheckResponse {
	return &HealthCheckResponse{
		Status:  "healthy",
		Version: "1.0.0",
		Services: map[string]ServiceHealth{
			"mysql": {
				Status:  "up",
				Message: "MySQL connection healthy",
			},
			"mongodb": {
				Status:  "up",
				Message: "MongoDB connection healthy",
			},
		},
	}
}

// AddService adds a service health status
func (h *HealthCheckResponse) AddService(name, status, message string) *HealthCheckResponse {
	if h.Services == nil {
		h.Services = make(map[string]ServiceHealth)
	}
	h.Services[name] = ServiceHealth{
		Status:  status,
		Message: message,
	}
	return h
}

// IsHealthy returns true if all services are up
func (h *HealthCheckResponse) IsHealthy() bool {
	if h.Status != "healthy" {
		return false
	}

	for _, service := range h.Services {
		if service.Status != "up" {
			return false
		}
	}

	return true
}
