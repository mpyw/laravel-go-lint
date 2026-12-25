// Package starter calls package worker, and imports nothing of the framework.
package starter

import "example.com/app/route/handled/worker"

// Start starts the application.
func Start() { worker.Run() }
