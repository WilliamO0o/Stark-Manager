//go:build !linux && !windows

package gui

import "errors"

func pickerVolumes() ([]pickerVolume, error) {
	return nil, errors.New("lista de dispositivos indisponível nesta plataforma")
}
