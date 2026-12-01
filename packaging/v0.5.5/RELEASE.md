# Stark Manager v0.5.5 experimental

Esta pré-release experimental reúne os ajustes da Biblioteca e da janela
desde a v0.5.4.

- A Biblioteca abre em **Sistemas + Resumo**. **A/Enter** revela **Jogos +
  Detalhes** com uma transição entre cartões. **B/Esc** volta ao resumo e
  mantém o sistema selecionado.
- **M/Select** separa os filtros de **Pastas** e **Arquivos**. Pelo menos
  uma categoria de pasta permanece ativa. É possível exibir todos os jogos,
  só jogos com saves, arquivos de save ou arquivos desconhecidos misturados
  ou em modo exclusivo. **Analisar pacotes compactados** permanece separado.
- Saves já classificados exibem identificação como **SAVE · GBA**, formato,
  tamanho e origem. Os filtros valem apenas durante a sessão.
- No PC, a primeira janela abre centralizada com 50% da largura e da altura
  úteis. O layout acompanha o redimensionamento, a janela guarda tamanho e
  posição no fechamento normal e **F11** alterna tela cheia. O compositor
  Wayland pode controlar a posição da janela.
- O K36 mantém a geometria inicial de 640×480, a descoberta local e o catálogo
  de reconhecimento embutido. Os ajustes de janela do PC não se aplicam ao K36.

**Validação física pendente:** a interface e o pacote da v0.5.5 ainda
precisam ser conferidos pelo menu Ports em um K36 real. Os testes SDL2
no PC usam o driver `dummy` para verificar o comportamento sem uma tela.

## Downloads e verificação

- `stark-manager_0.5.5_amd64.deb` para Ubuntu Linux AMD64.
- `stark-manager-v0.5.5-k36-arm64.zip` para Kinhank K36 com dArkOS ARM64.
- `SHA256SUMS` com os hashes dos dois pacotes.

Na pasta em que os arquivos foram baixados, execute
`sha256sum -c SHA256SUMS --ignore-missing` e confira se o pacote escolhido
aparece como OK.

## Ubuntu AMD64

No Ubuntu AMD64, instale com `sudo apt install ./stark-manager_0.5.5_amd64.deb`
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
anterior, remova primeiro o executável e o atalho Stark da instalação anterior, conforme abaixo. Para remover a
v0.5.5, identifique o atalho e o binário do Stark e execute como `ark`:

```sh
rm -- '/roms/ports/Stark Manager.sh'
sudo -n rm -- /opt/stark-manager/stark
```

A remoção não exige apagar a pasta Ports. O cache e a configuração do
lançador ficam em RAM. O firmware continua executando seus wrappers de Ports.

O fluxo de atualização automática do EmulationStation foi confirmado
fisicamente com o instalador da v0.5.3. O pacote v0.5.5 preserva esse fluxo
e inicia a GUI com o modo K36 explícito. O cache em RAM é perdido ao
reiniciar o aparelho. A inspeção de pacotes identifica formatos internos
e pode ter limitações para arquivos inválidos, criptografados ou não suportados.

## Reproduzir os pacotes

No Ubuntu AMD64 com Go, SDL2 de desenvolvimento, Python 3, dpkg-deb,
binutils, compilador cruzado AArch64 e sysroot do K36 com SDL2, execute
`K36_SYSROOT="$HOME/k36-sysroot" packaging/v0.5.5/build.sh /tmp/stark-packages`
em um checkout limpo da tag. Use as mesmas versões de ferramentas e
bibliotecas para reproduzir os binários.
