package presentation

import (
	"fmt"
	"io"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func WriteFormatCoverage(w io.Writer, rows []library.FormatCoverage) error {
	var out strings.Builder
	out.WriteString("| Sistema | Pasta | Declaradas | Reconhecidas | Sem regra de ROM |\n|---|---|---|---|---|\n")
	clean := strings.NewReplacer("|", "\\|", "\n", " ", "\r", " ")
	for _, row := range rows {
		fmt.Fprintf(&out, "| %s (%s) | %s | %s | %s | %s |\n", clean.Replace(row.FullName), clean.Replace(row.Name),
			clean.Replace(row.Path), clean.Replace(strings.Join(row.Declared, " ")), clean.Replace(strings.Join(row.Recognized, " ")),
			clean.Replace(strings.Join(row.Uncovered, " ")))
	}
	_, err := io.WriteString(w, out.String())
	return err
}
