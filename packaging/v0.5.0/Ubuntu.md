# Stark Manager v0.5.0 experimental para Ubuntu AMD64

Extraia o pacote no Ubuntu AMD64 e execute na pasta extraída:

```sh
sha256sum -c SHA256SUMS
ldd ./stark
./stark gui
```

O executável usa o runtime SDL2 e requer glibc compatível com 2.34. Se o `ldd` mostrar uma
dependência ausente, use um Ubuntu que ofereça o runtime correspondente.
Não é necessário instalar Go. Use `./stark gui --demo` para conferir a
interface com dados fictícios ou `./stark gui --root "/caminho/biblioteca"`
para indicar um backup local. Para remover, apague a pasta extraída.

A indicação interna de versão é 0.4.3 porque o pacote reaproveita o
executável experimental já validado.
