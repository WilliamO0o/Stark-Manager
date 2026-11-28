# Navegador de bibliotecas SDL2

A janela abre em **Início**. Use esquerda e direita no teclado ou direcional
para percorrer o carrossel e **A/Enter** para abrir o cartão. **B/Esc** volta
a Início. As telas de biblioteca e demonstração preservam a seleção em memória.

## Escolher e examinar bibliotecas

1. Abra **Bibliotecas** e pressione **P/Y** para abrir o seletor de pastas.
2. Escolha **Início** para abrir a pasta pessoal ou **Dispositivos** para
   listar volumes de dados. No Linux e no K36, a lista usa as montagens
   acessíveis, com o rótulo do volume quando disponível e o ponto de montagem.
   No Windows, usa as unidades acessíveis e suas letras. Os cartões separam
   volumes removíveis identificados, outras montagens e caminhos vinculados.
   O rodapé indica o intervalo visível quando há mais itens.
   Partições detectadas sem montagem aparecem no fim e ficam indisponíveis
   para navegação.
3. Use cima/baixo para selecionar, **A/Enter** para entrar e esquerda para
   subir ou voltar à lista de locais. Entre em `EASYROMS` e pressione **R/X**
   para adicionar a pasta atual. Repita para `EEROMS`. **B/Esc** fecha o seletor.
   O seletor começa com pastas ocultas escondidas. **H/Y** alterna
   **Mostrar ocultos**. Esse filtro é só do seletor. Arquivos e subpastas
   ocultos continuam contando no inventário e no tamanho.
4. Pressione **O/RB** para alternar entre todas as origens e cada pasta.
   O cabeçalho e o rodapé mostram **Todas as origens** ou a posição e o nome
   da origem, como **Origem 1 de 2 - EASYROMS**. A seleção é lembrada por
   origem. Escolha uma linha e pressione **R/X** para examinar apenas aquele sistema
   naquela origem.

A GUI salva as origens adicionadas em `stark-manager/gui-roots.json` na pasta
de configuração do usuário. A configuração e o cache precisam estar fora
das bibliotecas e dos dispositivos MMC identificados. Se o armazenamento
local do K36 estiver num MMC, a gravação é recusada. As origens também podem
ser passadas na linha de comando para uma sessão:

```bash
/tmp/stark-gui-amd64 gui --root "/caminho/EASYROMS" --root "/caminho/EEROMS"
```

Quando não há origens salvas nem argumentos `--root`, Bibliotecas usa a
descoberta de `stark library`. Um inventário completo em cache aparece com
a data da análise, sem reler o conteúdo da pasta do sistema. Se uma origem
cadastrada estiver indisponível, seu último inventário completo aparece
identificado como histórico. Nas pastas sem cache, a listagem imediata
distingue pastas vazias de pastas com conteúdo. Quando faltam tamanhos, a GUI
mede por metadados em segundo plano e informa o progresso no rodapé.
Essa medição não abre jogos ou pacotes e não atualiza o inventário.

**R/X** inicia ou refaz a análise do sistema selecionado na origem indicada.
O rodapé mostra etapa, arquivos processados e tempo decorrido. Use
**C/Start** para cancelar durante a análise. O cancelamento é atendido entre operações de
leitura e antes de substituir o cache. Uma leitura de pacote em andamento
pode levar algum tempo para retornar. Cancelamento ou falha preserva o último
cache completo. A janela aceita uma análise por vez.

A lista mostra o tamanho total disponível. Os detalhes mostram os tamanhos
de jogos e saves. As medidas usam os bytes dos arquivos no disco, contando
cada ZIP ou 7z uma vez, sem calcular hashes. Uma pasta confirmada vazia
mostra `0 B`, mesmo com o inventário marcado como **Sem cache**. Se a análise
falhar ao abrir um pacote mas conseguir medir todos os arquivos, a GUI pode
mostrar o total medido sem substituir o inventário anterior. Outros totais
indisponíveis aparecem como `não calculado`.

**F/LB** alterna entre sistemas, pastas vazias e auxiliares. Consoles e
portáteis vazios ficam ocultos na lista principal, com a quantidade no
rodapé. Pastas auxiliares têm sua própria visão. **U/L3** alterna a coluna
central entre jogos e arquivos desconhecidos do sistema selecionado.
**A/Enter** entra na lista de arquivos e abre os detalhes do item selecionado.
**B/Esc** fecha os detalhes e mantém a seleção, o sistema e a origem.

Para conferir o escopo, escolha um sistema presente em duas origens, atualize
a linha de `EASYROMS` e alterne para `EEROMS`. Confira a origem exibida ao
concluir e compare com a linha que manteve o inventário anterior.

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

A interface mantém a área lógica de 640×480 e a proporção ao redimensionar
a janela. Para conferir a animação, abra a GUI normalmente, mova o carrossel
com esquerda/direita e entre e saia de Bibliotecas. Use o modo demo para
conferir a abertura e o retorno dos detalhes sem acessar um cartão.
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

### Lançador experimental do K36

Com o binário ARM64 `stark` e `stark-k36.sh` na mesma pasta privada
`/tmp/stark-k36-experimental.*`, rode o teste de pré-condições como `ark`:

```sh
./stark-k36.sh --check
```

Na mesma pasta, `./stark-k36.sh` abre a GUI em modo normal. Essa segunda
execução interrompe temporariamente a unidade `emulationstation.service`
verificada no K36. O systemd executa o Stark como `ark` e inicia a unidade
original depois da saída, inclusive se o processo do Stark falhar.
A interrupção é feita pela unidade, com o grupo de processos que ela
gerencia. O teste experimental deve ser iniciado de uma sessão independente,
como SSH. Se for preciso interromper o Stark durante o teste, use outra
sessão SSH e rode `sudo -n systemctl stop stark-k36-experimental.service`.
Para inspecionar o resultado, use
`journalctl -u stark-k36-experimental.service -n 60 --no-pager`.
Nada precisa ser colocado em `/roms/ports`. Os temporários somem ao reiniciar.

Nas listas, mantenha cima ou baixo pressionado para repetir a navegação.
Solte para parar. Em Sistema, a barra de bateria usa a capacidade do sysfs
quando disponível. O indicador de energia externa depende de uma fonte
online exposta pelo kernel.

Nesta instalação, `/roms/bgmusic` existe e o binário do EmulationStation
contém o gerenciador de música e a opção `audio.bgmusic`. Não foi
identificado um player separado nem uma interface para pausar e retomar
a mesma faixa preservando a posição. O lançador deixa a música a cargo
do frontend ao retornar. Um controle de música no Stark fica para depois.
