//go:build !sdl2 || !cgo || (!linux && !windows)

package gui

import (
	"errors"
	"io"
)

// Run starts the graphical browser when built with SDL2 support.
func Run(io.Writer, Options) error {
	return errors.New("GUI SDL2 indisponivel neste binario; compile com o SDK SDL2 da plataforma, CGO_ENABLED=1 e -tags sdl2")
}
