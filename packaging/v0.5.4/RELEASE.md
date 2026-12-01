# Stark Manager v0.5.4 experimental

Pré-release experimental. A Biblioteca foi validada visualmente no Ubuntu.
A interface v0.5.4 ainda não foi validada fisicamente no K36.

- Catalogação rápida na partida, com reaproveitamento do cache e fila em segundo plano.
- Inspeção manual de ZIP e 7z, por pasta ou para a biblioteca inteira, com confirmação, cancelamento e reaproveitamento de resultados.
- Catálogo embutido do K36, filtros de sistemas, saves e arquivos desconhecidos, e resumo de arquivos e tamanhos.
- Barra de progresso global com porcentagem quando há um total conhecido, e confirmação de saída no Início.

## Downloads e verificação

- `stark-manager_0.5.4_amd64.deb` para Ubuntu Linux AMD64.
- `stark-manager-v0.5.4-k36-arm64.zip` para Kinhank K36 com dArkOS ARM64.
- `SHA256SUMS` com os hashes dos dois pacotes.

Na pasta em que os arquivos foram baixados, execute
`sha256sum -c SHA256SUMS --ignore-missing` e confira se o pacote escolhido
aparece como OK.

## Ubuntu AMD64

No Ubuntu AMD64, instale com `sudo apt install ./stark-manager_0.5.4_amd64.deb`
e abra Stark Manager no menu. Para remover, use `sudo apt remove stark-manager`.

## Kinhank K36

1. Confira o hash do ZIP com `sha256sum -c SHA256SUMS --ignore-missing`.
2. Baixe o ZIP ARM64 desta pré-release e extraia os dois arquivos diretamente em `/roms/ports/`.
   Se já houver um arquivo chamado `stark` ou `Instalar Stark Manager.sh`,
   preserve-o e resolva o conflito antes de extrair.
3. No EmulationStation, abra **Ports → Instalar Stark Manager**. O instalador
   verifica o payload, instala o binário em `/opt/stark-manager/stark` e cria
   **Stark Manager.sh**. Após confirmar a instalação, remove os dois arquivos
   temporários. O aplicativo será aberto somente quando você escolher
   **Ports → Stark Manager**. O instalador solicita uma atualização automática
   após o término de `perfnorm`. Se ela não ocorrer, atualize a lista pelo menu.
   O log do supervisor pode ser consultado por SSH com
   `journalctl -u stark-ports-refresh.service -n 30 --no-pager`.

O instalador preserva arquivos diferentes nos destinos. Se já houver uma versão
anterior, remova-a primeiro com o instalador daquela versão. Para remover a
v0.5.4, identifique o atalho e o binário do Stark e execute como `ark`:

```sh
rm -- '/roms/ports/Stark Manager.sh'
sudo -n rm -- /opt/stark-manager/stark
```

A remoção não exige apagar a pasta Ports. O cache e a configuração do
lançador ficam em RAM. O firmware continua executando seus wrappers de Ports.

O fluxo de atualização automática do EmulationStation foi confirmado
fisicamente com o instalador da v0.5.3. O pacote v0.5.4 preserva esse fluxo
e inicia a GUI com o modo K36 explícito. O cache em RAM é perdido ao
reiniciar o aparelho. A inspeção de pacotes identifica formatos internos
e pode ter limitações para arquivos inválidos, criptografados ou não suportados.

## Reproduzir os pacotes

No Ubuntu AMD64 com Go, SDL2 de desenvolvimento, Python 3, dpkg-deb,
binutils, compilador cruzado AArch64 e sysroot do K36 com SDL2, execute
`K36_SYSROOT="$HOME/k36-sysroot" packaging/v0.5.4/build.sh /tmp/stark-packages`
em um checkout limpo da tag. Use as mesmas versões de ferramentas e
bibliotecas para reproduzir os binários.
