package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/bruli-lab/watersystem-agent/internal/domain/reg"
)

type zonesFile struct {
	Zones []zoneEntry `json:"zones"`
}

type zoneEntry struct {
	Name         string             `json:"name"`
	Measurement  string             `json:"moisture_voltage_measurement"`
	Calibrations []calibrationEntry `json:"calibrations"`
}

type calibrationEntry struct {
	ValidFrom   string  `json:"valid_from"`
	V40         float64 `json:"v40"`
	V100        float64 `json:"v100"`
	Measurement string  `json:"moisture_voltage_measurement"`
}

func LoadZones(path string) (reg.Zones, error) {
	data, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, fmt.Errorf("error reading zones file: %w", err)
	}
	var file zonesFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("error parsing zones file: %w", err)
	}
	zones := make([]reg.Zone, 0, len(file.Zones))
	for _, entry := range file.Zones {
		zone, err := entry.toDomain()
		if err != nil {
			return nil, fmt.Errorf("invalid zone %q: %w", entry.Name, err)
		}
		zones = append(zones, zone)
	}
	return reg.NewZones(zones)
}

func (z zoneEntry) toDomain() (reg.Zone, error) {
	calibrations := make([]reg.Calibration, 0, len(z.Calibrations))
	for _, entry := range z.Calibrations {
		validFrom, err := time.Parse(time.DateOnly, entry.ValidFrom)
		if err != nil {
			return reg.Zone{}, err
		}
		measurement := entry.Measurement
		if measurement == "" {
			measurement = z.Measurement
		}
		calibration, err := reg.NewCalibration(validFrom, entry.V40, entry.V100, measurement)
		if err != nil {
			return reg.Zone{}, err
		}
		calibrations = append(calibrations, calibration)
	}
	return reg.NewZone(z.Name, calibrations)
}
