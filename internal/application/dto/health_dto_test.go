package dto

import (
	"testing"
)

func TestNewHealthyResponse(t *testing.T) {
	response := NewHealthyResponse()

	if response.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got %s", response.Status)
	}

	if response.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got %s", response.Version)
	}

	// Check services
	expectedServices := []string{"mysql", "mongodb"}
	for _, service := range expectedServices {
		if _, ok := response.Services[service]; !ok {
			t.Errorf("Expected service %s to exist", service)
		}

		if response.Services[service].Status != "up" {
			t.Errorf("Expected service %s status to be 'up', got %s", service, response.Services[service].Status)
		}

		if response.Services[service].Message == "" {
			t.Errorf("Expected service %s to have a message", service)
		}
	}
}

func TestHealthCheckResponse_AddService(t *testing.T) {
	response := &HealthCheckResponse{
		Status:   "healthy",
		Version:  "1.0.0",
		Services: make(map[string]ServiceHealth),
	}

	response.AddService("redis", "up", "Redis connection healthy")

	if len(response.Services) != 1 {
		t.Errorf("Expected 1 service, got %d", len(response.Services))
	}

	redis, ok := response.Services["redis"]
	if !ok {
		t.Error("Expected redis service to exist")
	}

	if redis.Status != "up" {
		t.Errorf("Expected status 'up', got %s", redis.Status)
	}

	if redis.Message != "Redis connection healthy" {
		t.Errorf("Expected message 'Redis connection healthy', got %s", redis.Message)
	}
}

func TestHealthCheckResponse_IsHealthy(t *testing.T) {
	tests := []struct {
		name     string
		response *HealthCheckResponse
		want     bool
	}{
		{
			name: "All services up",
			response: &HealthCheckResponse{
				Status:  "healthy",
				Version: "1.0.0",
				Services: map[string]ServiceHealth{
					"mysql": {Status: "up", Message: "OK"},
					"redis": {Status: "up", Message: "OK"},
				},
			},
			want: true,
		},
		{
			name: "One service down",
			response: &HealthCheckResponse{
				Status:  "healthy",
				Version: "1.0.0",
				Services: map[string]ServiceHealth{
					"mysql": {Status: "up", Message: "OK"},
					"redis": {Status: "down", Message: "Connection failed"},
				},
			},
			want: false,
		},
		{
			name: "Status not healthy",
			response: &HealthCheckResponse{
				Status:  "unhealthy",
				Version: "1.0.0",
				Services: map[string]ServiceHealth{
					"mysql": {Status: "up", Message: "OK"},
				},
			},
			want: false,
		},
		{
			name: "Empty services",
			response: &HealthCheckResponse{
				Status:   "healthy",
				Version:  "1.0.0",
				Services: map[string]ServiceHealth{},
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.response.IsHealthy()
			if got != tt.want {
				t.Errorf("IsHealthy() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewHealthCheckResponse(t *testing.T) {
	services := map[string]ServiceHealth{
		"postgresql": {
			Status:  "up",
			Message: "PostgreSQL connection healthy",
		},
	}

	response := NewHealthCheckResponse("healthy", "2.0.0", services)

	if response.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got %s", response.Status)
	}

	if response.Version != "2.0.0" {
		t.Errorf("Expected version '2.0.0', got %s", response.Version)
	}

	if len(response.Services) != 1 {
		t.Errorf("Expected 1 service, got %d", len(response.Services))
	}
}

func TestServiceHealth(t *testing.T) {
	service := ServiceHealth{
		Status:  "up",
		Message: "Service is healthy",
	}

	if service.Status != "up" {
		t.Errorf("Expected status 'up', got %s", service.Status)
	}

	if service.Message != "Service is healthy" {
		t.Errorf("Expected message 'Service is healthy', got %s", service.Message)
	}
}
