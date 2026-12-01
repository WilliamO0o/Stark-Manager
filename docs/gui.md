# Navegador de bibliotecas SDL2 — v0.5.5

A janela abre em **Início**. Use esquerda e direita no teclado ou direcional
para percorrer o carrossel e **A/Enter** para abrir o cartão. **B/Esc** volta à tela anterior. As telas de biblioteca e demonstração preservam a seleção em memória.

## Escolher a pasta principal

No Ubuntu, abra **Bibliotecas**. Sem uma pasta principal configurada, o
seletor abre em **Escolha a pasta das ROMs**. Use cima/baixo para selecionar, **A/Enter**
para entrar e esquerda para subir. Ao chegar à pasta que contém os sistemas,
por exemplo `EASYROMS` com as subpastas `snes` e `gba`, confirme com **R/X**.
A Biblioteca mostra apenas os sistemas dessa pasta. Se a pasta não puder
ser lida ou não tiver sistemas reconhecidos, o Stark explica o problema e
mantém a escolha anterior. Pressione **P/Y** para tentar outra pasta.

Na lista de locais, **Pasta pessoal** abre sua pasta pessoal e
**Discos e partições** lista os volumes de dados acessíveis,
com rótulo e ponto de montagem quando disponíveis. No Windows, o seletor
mostra as unidades e suas letras. Partições detectadas sem montagem
aparecem no fim e ficam indisponíveis para navegação. **H/Y** alterna
**Mostrar ocultos** apenas no seletor. O inventário e as medidas continuam
incluindo entradas ocultas. **B/Esc** fecha o seletor.

Com uma pasta configurada, **P/Y** abre as opções **Trocar pasta** e
**Remover somente o caminho salvo**. Para trocar, navegue até a nova pasta
e confirme com **R/X**. **Trocar pasta** abre **Escolha a pasta das ROMs**.
A pasta pessoal só é aberta após selecionar **Pasta pessoal**.
Remover apaga apenas a preferência ativa,
preservando os arquivos e inventários em cache.

A preferência fica em `stark-manager/gui-library.json` na pasta de
configuração do usuário. Se existir apenas uma pasta em `gui-roots.json`,
ela será reutilizada. Se houver várias, **Pastas salvas** aparece como terceira
entrada do seletor. Ali você pode escolher qual usar como principal.
O arquivo antigo é preservado.
Uma remoção explícita não reativa a escolha antiga.

No K36, o lançador abre `stark gui --k36` e preserva a descoberta automática
das pastas convencionais. A GUI usa `/roms` se puder listá-lo, mesmo que esteja
vazio. Se estiver indisponível, tenta `/roms2` e depois outros caminhos
convencionais detectados. Usa um único local por vez, sem depender de uma
preferência do desktop. O modo é definido pelo lançador.

Para desenvolvimento, é possível abrir uma pasta temporária, sem alterar
a preferência salva. A GUI aceita um único `--root` por sessão.

```bash
/tmp/stark-gui-amd64 gui --root "/caminho/EASYROMS"
```

## Examinar a biblioteca

Na partida, o Stark carrega os inventários em cache e cataloga em segundo
plano as pastas acessíveis que estiverem pendentes. Use **R/X** para atualizar a catalogação rápida de uma pasta. Essa
catalogação lê nomes e metadados, sem abrir pacotes ou calcular hashes.

Em **M/Select → Analisar pacotes compactados**, escolha a pasta selecionada
ou a biblioteca inteira. **I/RB** abre a ação no menu da pasta. A tela de
confirmação informa a quantidade de pacotes quando há um inventário
disponível e começa com **Cancelar** selecionado. Após iniciar, a inspeção
roda em segundo plano. O progresso aparece também fora da Biblioteca.
Use **C/Start** para cancelar. Resultados salvos podem ser reaproveitados
na próxima análise.

A inspeção usa os leitores de ZIP e 7z da Comparação e mostra os formatos
internos reconhecidos junto ao formato do pacote. RAR continua sem
inspeção interna. O cache de inspeção é separado do inventário rápido.

A Biblioteca abre em **Sistemas + Resumo**. Confirme com **A/Enter**
para abrir **Jogos + Detalhes**. O cartão de Sistemas desliza para
a esquerda e revela a lista de arquivos. **B/Esc** volta ao resumo e
preserva o sistema selecionado. Abra-o novamente para retomar o item
selecionado, quando a lista ainda for compatível. Os dois painéis
contextuais mostram os totais de Saves, Jogos e Total do sistema.

Em **M/Select → FILTROS**, as seções são independentes:

- **Pastas:** combine **Sistemas**, **Pastas sem jogos** e **Outras pastas**.
  Pelo menos uma deve ficar marcada. **F/LB** alterna entre as categorias
  individuais.
- **Arquivos:** **Jogos** mostra todos os jogos. Marque **Somente jogos com
  saves** para restringir a lista a jogos com saves associados. **Mostrar
  saves** inclui os próprios arquivos de save sem ocultar os jogos.
- **Mostrar arquivos desconhecidos** inclui esses arquivos na lista.
  **Somente arquivos desconhecidos** desmarca e desabilita Jogos e Saves
  enquanto estiver ativo. Ao sair desse modo, reative os filtros que desejar.
  **U/L3** alterna a exibição de desconhecidos. O filtro de arquivos não
  muda as categorias de pastas.

Na configuração inicial ficam ativos **Sistemas** e **Jogos**. Os filtros
duram apenas a sessão atual. Um arquivo já classificado como save recebe
um título como **SAVE · GBA** em Detalhes, com formato, tamanho e origem.

O catálogo rápido usa a subpasta `stark-manager/catalog` do cache do
usuário. Para testar uma abertura sem catálogo e uma reabertura com o
mesmo cache, use duas vezes o comando abaixo com a mesma variável `cache`
e uma pasta de teste com subpastas de sistemas:

```bash
cache=$(mktemp -d)
XDG_CACHE_HOME="$cache" /tmp/stark-gui-amd64 gui --root "/caminho/para/fixture"
```

## Demonstração e diagnóstico

Abra **Demonstração** em Início ou execute `stark gui --demo`. O aviso
**DADOS FICTÍCIOS** identifica a tela. **B/Esc** retorna a Início.
Em **Diagnóstico**, esquerda/direita alterna entre os relatórios de sistema,
armazenamento e catálogo do EmulationStation. Cima/baixo rola o relatório.
**Sistema** mostra barras de RAM e do sistema de arquivos em `/` quando há
medidas disponíveis. A bateria e o percentual aparecem conforme os dados
fornecidos pelo sistema. Em **Armazenamento**, use **A/Enter** em um disco para
ver as partições e montagens. A barra de usado e livre só aparece quando
a montagem fornece medidas. A seção **Montagens vinculadas** lista origem e
destino. Loop, Snap e squashfs ficam fora da lista normal. O indicador
**Itens ... de ...** mostra a posição. **B/Esc** volta ao nível anterior.
**Catálogo** mostra os sistemas declarados, caminhos esperados e extensões
configuradas no EmulationStation. O inventário de jogos fica em **Bibliotecas**.
Quando o catálogo não pode ser consultado ou a configuração ativa é incerta,
a comparação aparece como indeterminada.
**Comparação** está marcada como em desenvolvimento.

No PC, a primeira abertura usa uma janela centralizada com 50% da largura
e 50% da altura úteis do monitor. Ao fechar normalmente, o Stark guarda o
último tamanho e posição em `stark-manager/desktop-window.json` na pasta
de configuração do usuário. **F11** alterna tela cheia e restaura a
geometria anterior ao voltar. Em Wayland, o compositor pode decidir a
posição da janela.

O layout acompanha a proporção da janela e usa escala sem suavização no
PC para manter a fonte pixelada nítida. No K36, a partida permanece em
640×480 e o lançador não usa os ajustes nem o F11 do PC. A interface da
v0.5.5 ainda precisa de validação física no K36.

A fonte bitmap exibe os acentos e a cedilha do português, incluindo
maiúsculas. Para conferir, crie uma pasta de teste chamada
`Coleção de Ação - Edição Ímpar` dentro da pasta pessoal e abra-a pelo
seletor. Confira a grafia na lista e no caminho atual. Se o nome for
longo, o encurtamento é só visual. O seletor usa o nome original no
sistema de arquivos. Símbolos conhecidos têm equivalentes legíveis. Outros caracteres fora da
fonte aparecem como um quadrado, preservando o nome original no disco.
O seletor Windows pode ser compilado com um toolchain C e o SDK SDL2
para Windows. O inventário e diagnóstico existentes continuam voltados
à estrutura de arquivos e montagens do Linux.

## Ubuntu AMD64

O módulo usa Go 1.22 ou posterior e o binding `go-sdl2` v0.4.40.
Para a variante gráfica, instale no computador de desenvolvimento um
compilador C, `pkg-config` e `libsdl2-dev`. O runtime SDL2 também precisa
estar disponível na máquina que executar o binário.

```bash
pkg-config --modversion sdl2
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -tags sdl2 -o /tmp/stark-gui-amd64 ./cmd/stark
/tmp/stark-gui-amd64 gui --demo
SDL_VIDEODRIVER=dummy CGO_ENABLED=1 go test -tags sdl2 ./...
```

A distribuição normal da CLI continua disponível com
`CGO_ENABLED=0 go build ./cmd/stark`. Essa compilação mantém os comandos
existentes e informa os requisitos ao tentar abrir `gui`.

## Linux ARM64 para o K36

Compile num ambiente ARM64 compatível com a distribuição do aparelho,
por exemplo um ambiente de desenvolvimento Debian 13 ARM64 com Go,
GCC, `pkg-config` e `libsdl2-dev`. Nesse ambiente, rode:

```bash
pkg-config --modversion sdl2
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 go build -tags sdl2 -o /tmp/stark-gui-arm64 ./cmd/stark
file /tmp/stark-gui-arm64
```

Para compilar num host AMD64, use `aarch64-linux-gnu-gcc` e um sysroot ARM64
compatível com o K36. O sysroot precisa conter headers e bibliotecas de
desenvolvimento ARM64 da libc e do SDL2, incluindo `sdl2.pc`. Defina
`K36_SYSROOT` como caminho absoluto desse sysroot no computador:

```bash
export PKG_CONFIG_SYSROOT_DIR="$K36_SYSROOT"
export PKG_CONFIG_LIBDIR="$K36_SYSROOT/usr/lib/aarch64-linux-gnu/pkgconfig:$K36_SYSROOT/usr/share/pkgconfig"
export PKG_CONFIG_PATH=
pkg-config --modversion sdl2
CC="aarch64-linux-gnu-gcc --sysroot=$K36_SYSROOT" \
  CGO_CPPFLAGS="-I$K36_SYSROOT/usr/include/aarch64-linux-gnu" \
  CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
  go build -tags sdl2 -o /tmp/stark-gui-arm64 ./cmd/stark
file /tmp/stark-gui-arm64
```

O binário gráfico tem ligação dinâmica. No K36, use `ldd` para conferir
o runtime SDL2 e a compatibilidade da libc. Execute a partir de uma sessão
com acesso ao backend de vídeo e ao controle do aparelho:

```bash
./stark-gui-arm64 gui --demo --debug-input
```

Confira o direcional, A, B, a saída e a fluidez durante o ciclo de progresso.
Se o SDL não reconhecer o controle, a saída de diagnóstico mostra nome,
GUID, botões brutos, hats e eixos. Os hats ainda permitem navegar.
Use esses eventos para confirmar quais números correspondem a A e B.
Depois de verificar o mapa, forneça-o por ambiente e reinicie o demo,
sem alterar o mapeamento do sistema:

```bash
SDL_GAMECONTROLLERCONFIG="$MAPA_SDL_VERIFICADO" ./stark-gui-arm64 gui --demo --debug-input
```

A configuração SDL usa o GUID seguido do nome e das associações, como
`a:bN` para o botão bruto observado. Um direcional em hat usa máscaras:
1 para cima, 2 para direita, 4 para baixo e 8 para esquerda. O teclado é
a alternativa durante a calibração.

No GO-Super Gamepad do K36 identificado pelo GUID SDL completo
`1900bb3e4b4800000011000000010000`, o Stark corrige A/B internamente.
O log de `--debug-input` mostra o nome e o número SDL, o índice bruto
quando disponível e o botão interpretado pelo Stark. No demo, R1 não
troca origem porque os nomes de origem são ilustrativos.

Para investigar o retorno do vídeo no K36, execute o demo a partir do fluxo
local que libera o DRM e capture a saída em `/tmp`. Volte ao início e use B
para sair. Compare o estado da tela com o log. A linha `SDL saída normal:
fechar janela` indica que o loop saiu normalmente. Se `Could not restore
CRTC` aparecer nessa etapa, o KMSDRM já tentou restaurar o modo e recebeu
um erro mesmo sem panic. Uma saída marcada como `interrompida` pode vir
da limpeza durante o desenrolar de um panic. O log registra a tentativa
de restauração, enquanto a volta da imagem precisa ser conferida na tela.

## Instalação dos pacotes

Consulte as [notas da pré-release v0.5.5](https://github.com/WilliamO0o/Stark-Manager/releases/tag/v0.5.5)
para instalar, remover ou verificar os pacotes Ubuntu AMD64 e K36 ARM64.
