//go:build !darwin

package hardware

import "aliante-rc/go-app/internal/flight"

// FallbackProvider è lo stub multipiattaforma per build e test fuori da macOS.
type FallbackProvider struct{}

// NewJoystickProvider restituisce un provider vuoto sulle piattaforme non macOS.
func NewJoystickProvider() (*FallbackProvider, error) {
	return &FallbackProvider{}, nil
}

func (p *FallbackProvider) Close() {}

func (p *FallbackProvider) ListDevices() ([]flight.ControllerDevice, error) {
	return nil, nil
}

func (p *FallbackProvider) SelectDevice(id string) error {
	return nil
}

func (p *FallbackProvider) AxisLabels(deviceID string) []string {
	return nil
}

func (p *FallbackProvider) ReadSnapshot() flight.ControllerSnapshot {
	return flight.ControllerSnapshot{Connected: false}
}
