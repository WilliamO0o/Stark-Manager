package presentation

import (
	"fmt"
	"io"
	"strings"

	"github.com/WilliamO0o/Stark-Manager/internal/library"
)

func WriteComparison(w io.Writer, report library.Comparison) error {
	var out strings.Builder
	fmt.Fprintf(&out, "COMPARAÇÃO DE BACKUPS\nEsquerda: %q\nDireita: %q\n", report.Left, report.Right)
	if !report.Complete {
		fmt.Fprintln(&out, "Cobertura parcial. Exclusividades refletem apenas o conteúdo verificado.")
	}
	for _, system := range report.Systems {
		fmt.Fprintf(&out, "\n%s | compartilhados por SHA-256: %d | só à esquerda: %d | só à direita: %d | possíveis conflitos de título: %d\n",
			system.Name, len(system.Shared), len(system.LeftOnly), len(system.RightOnly), len(system.TitleMatches))
		for _, group := range system.Auxiliary {
			fmt.Fprintf(&out, "  %s por caminho: %d comuns, %d só à esquerda, %d só à direita\n", group.Category, len(group.Shared), len(group.Left), len(group.Right))
		}
		for _, pair := range system.TitleMatches {
			fmt.Fprintf(&out, "  Possível versão diferente: %q\n", pair.Key)
		}
		if len(system.Multidisc) > 0 {
			fmt.Fprintf(&out, "  Possíveis itens multidisco: %d\n", len(system.Multidisc))
		}
	}
	for _, pending := range report.Inventory.Pending {
		if pending.Kind != "" {
			fmt.Fprintf(&out, "Pendente %q [%s]: %s\n", pending.Path, pending.Kind, pending.Reason)
		} else {
			fmt.Fprintf(&out, "Pendente %q: %s\n", pending.Path, pending.Reason)
		}
	}
	for _, system := range report.Inventory.Systems {
		for _, file := range system.UninspectedPackages {
			fmt.Fprintf(&out, "Pacote não inspecionado: %q\n", file)
		}
	}
	for _, note := range report.Inventory.Limitations {
		fmt.Fprintln(&out, "Limitação:", note)
	}
	_, err := io.WriteString(w, out.String())
	return err
}
