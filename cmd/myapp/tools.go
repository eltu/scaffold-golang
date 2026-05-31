//go:build tools

package main

import (
	// mockgen generates interface mocks — run via go generate inside each package.
	// Example: //go:generate go run go.uber.org/mock/mockgen -source=port.go -destination=mocks/mock_port.go
	_ "go.uber.org/mock/mockgen"
)
