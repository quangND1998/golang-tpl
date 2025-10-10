package server

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// ErrorRecovery handles error recovery and resilience patterns
type ErrorRecovery struct {
	logger *logger.Logger
}

// NewErrorRecovery creates a new error recovery handler
func NewErrorRecovery(logger *logger.Logger) *ErrorRecovery {
	return &ErrorRecovery{
		logger: logger,
	}
}

// RecoverPanic recovers from panic and logs the error
func (er *ErrorRecovery) RecoverPanic(component string) {
	if r := recover(); r != nil {
		stack := er.getStackTrace()
		er.logger.Error("Panic recovered",
			"component", component,
			"panic", r,
			"stack", stack,
		)
	}
}

// RecoverPanicWithCallback recovers from panic and executes a callback
func (er *ErrorRecovery) RecoverPanicWithCallback(component string, callback func()) {
	if r := recover(); r != nil {
		stack := er.getStackTrace()
		er.logger.Error("Panic recovered with callback",
			"component", component,
			"panic", r,
			"stack", stack,
		)
		if callback != nil {
			callback()
		}
	}
}

// SafeExecute executes a function with panic recovery
func (er *ErrorRecovery) SafeExecute(component string, fn func() error) error {
	defer er.RecoverPanic(component)
	return fn()
}

// SafeExecuteWithTimeout executes a function with timeout and panic recovery
func (er *ErrorRecovery) SafeExecuteWithTimeout(component string, timeout time.Duration, fn func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		defer er.RecoverPanic(component)
		done <- fn()
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("operation timeout after %v", timeout)
	}
}

// getStackTrace gets the current stack trace
func (er *ErrorRecovery) getStackTrace() string {
	buf := make([]byte, 1024)
	for {
		n := runtime.Stack(buf, false)
		if n < len(buf) {
			return string(buf[:n])
		}
		buf = make([]byte, 2*len(buf))
	}
}

// MonitorGoroutine monitors a goroutine and recovers from panics
func (er *ErrorRecovery) MonitorGoroutine(component string, fn func()) {
	go func() {
		defer er.RecoverPanic(component)
		fn()
	}()
}

// MonitorGoroutineWithRecovery monitors a goroutine with custom recovery
func (er *ErrorRecovery) MonitorGoroutineWithRecovery(component string, fn func(), recovery func()) {
	go func() {
		defer er.RecoverPanicWithCallback(component, recovery)
		fn()
	}()
}

// HealthCheck performs a health check on a component
func (er *ErrorRecovery) HealthCheck(component string, check func() error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		defer er.RecoverPanic(component)
		done <- check()
	}()

	select {
	case err := <-done:
		if err != nil {
			er.logger.Warn("Health check failed",
				"component", component,
				"error", err)
		}
		return err
	case <-ctx.Done():
		er.logger.Error("Health check timeout",
			"component", component,
			"timeout", "5s")
		return fmt.Errorf("health check timeout for %s", component)
	}
}
