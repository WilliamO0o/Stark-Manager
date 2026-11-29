# Stark Manager 🚀

A game library and storage management project for
Linux-based retro handheld consoles.

O Stark Manager foi criado por Will Stark (O Mestre da Impressão 3D).

## Baixar Stark Manager v0.5.3

- [Kinhank K36 / ARM64](https://github.com/WilliamO0o/Stark-Manager/releases/download/v0.5.3/stark-manager-v0.5.3-k36-arm64.zip)
- [Ubuntu / AMD64](https://github.com/WilliamO0o/Stark-Manager/releases/download/v0.5.3/stark-manager_0.5.3_amd64.deb)
- [Checksums SHA-256](https://github.com/WilliamO0o/Stark-Manager/releases/download/v0.5.3/SHA256SUMS)
- [Notas e instruções](https://github.com/WilliamO0o/Stark-Manager/releases/tag/v0.5.3)

## 🎯 Project Goals

Create an intuitive tool to manage games, storage
devices, game saves and backups.

## 🛠️ Planned Features

- Unified game library across multiple SD cards
- Automatic bind mounts
- Individual and batch game transfers
- Duplicate game detection
- Save file management and backups
- PortMaster game management
- PC backup comparison and synchronization
- Storage usage analysis
- Safe file operations with integrity verification
- Handheld-friendly interface

## 📱 Target Systems

- ArkOS
- dArkOS
- Compatible Linux-based handheld systems

## 📌 Development Status

A v0.4.3 corrige a compilação em checkouts limpos dos comandos
`compare` e `formats`. A comparação de backups locais é somente leitura
e usa SHA-256 para identificar conteúdo idêntico em ROMs soltas e em
membros de arquivos ZIP e 7z suportados, amplia a identificação de
formatos e reaproveita resultados válidos no cache após leituras parciais.
A CLI também oferece diagnóstico do sistema, armazenamento e catálogo
EmulationStation, com saída em texto ou JSON.

## Executar o diagnóstico

Na raiz do repositório, com Go 1.22 ou posterior:

```bash
go run ./cmd/stark status
go run ./cmd/stark status --json
go run ./cmd/stark storage
go run ./cmd/stark storage --json
go run ./cmd/stark library
go run ./cmd/stark library snes --json
go run ./cmd/stark systems
go run ./cmd/stark systems --json
go test ./...
go vet ./...
```

O [guia de diagnóstico](docs/diagnostico.md) descreve o relatório,
as fontes consultadas e os principais arquivos do projeto. Veja também o
[roteiro de teste no Kinhank K36](docs/teste-k36.md), com compilação ARM64,
transferência por SCP e execução por SSH.

O [guia da biblioteca de ROMs](docs/biblioteca.md) explica o inventário,
a comparação de backups e o cache. A
[tabela de formatos](docs/formatos.md) registra a cobertura por sistema.

## 👨‍💻 Developer

Will Stark

## 💡 Vision

Make managing retro game libraries simple, safe,
flexible and accessible.

## Licença

Copyright (C) 2026 Will Stark (O Mestre da Impressão 3D)

O Stark Manager é licenciado sob a GNU General Public License versão 3
(GPL-3.0-only). O texto integral está no arquivo [LICENSE](LICENSE).

## Navegador gráfico

No Ubuntu com os headers de desenvolvimento do SDL2:

```bash
CGO_ENABLED=1 go run -tags sdl2 ./cmd/stark gui
CGO_ENABLED=1 go run -tags sdl2 ./cmd/stark gui --demo
```

O [guia do navegador SDL2](docs/gui.md) descreve a compilação, os controles
e a validação no K36.
