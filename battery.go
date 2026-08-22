package dryvers

import (
	"os"
	"strings"
)

type Battery struct {
	path string
}

// IsLow returns true if the battery is low (less than 10%) or
// an error if there was a problem.
func (b *Battery) IsLow() (bool, error) {
	v, err := b.Get()
	if err != nil {
		return false, err
	}

	return v < 0.1, nil
}

func (b *Battery) pickChargeOrEnergy() (string, string) {
	_, err := os.Stat(b.path + "charge_now")
	if err != nil {
		return "energy_now", "energy_full"
	}
	return "charge_now", "charge_full"
}

// NewBattery creates a new instance of the batter driver.
func NewBattery() *Battery {
	batPath := "/sys/class/power_supply/BAT0/"
	if _, err := os.Stat(batPath); err != nil {
		batPath = strings.ReplaceAll(batPath, "BAT0", "BAT1")
		if _, err := os.Stat(batPath); err != nil {
			batPath = ""
		}
	}

	return &Battery{path: batPath}
}
