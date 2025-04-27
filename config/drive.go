package config

import (
	"errors"
	"fmt"

	"github.com/craftbyte-dev/pivotwright/drive"
)

type rawDrive struct {
	Motor  float64 `json:"motor"`
	Hz     float64 `json:"hz"`
	Centre float64 `json:"centre"`
	Wheel  float64 `json:"wheel"`
	Tyre   string  `json:"tyre"`
}

// driveSpeed is the last tower's speed from its drive train.
func driveSpeed(r rawDrive) (float64, error) {
	t := drive.Train{Motor: r.Motor, Centre: r.Centre, Wheel: r.Wheel}
	switch {
	case r.Motor != 0 && r.Hz != 0:
		return 0, errors.New("drive: give the motor's speed or the supply's frequency, not both")
	case r.Hz != 0:
		if r.Hz != 50 && r.Hz != 60 {
			return 0, fmt.Errorf("drive.hz: %g is neither 50 nor 60", r.Hz)
		}
		t.Motor = drive.MotorAt(r.Hz)
	case r.Motor == 0:
		t.Motor = drive.MotorAt(60)
	}
	if r.Tyre == "" {
		r.Tyre = "11.2-38"
	}
	ty, err := drive.ParseTyre(r.Tyre)
	if err != nil {
		return 0, fmt.Errorf("drive.tyre: %v", err)
	}
	t.Tyre = ty
	if err := t.Validate(); err != nil {
		return 0, fmt.Errorf("drive: %v", err)
	}
	return t.Speed(), nil
}
