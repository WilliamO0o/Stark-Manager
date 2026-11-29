# Stark Manager v0.5.2 experimental

A CLI, a interface SDL2 e Diagnóstico → Sistema identificam esta versão como
v0.5.2. A v0.5.0 permanece disponível com os binários experimentais originais.

No Ubuntu AMD64, instale com `sudo apt install ./stark-manager_0.5.2_amd64.deb`
e abra Stark Manager no menu. Para remover, use `sudo apt remove stark-manager`.

## Kinhank K36

1. Confira o hash do ZIP com `sha256sum -c SHA256SUMS --ignore-missing`.
2. Extraia os dois arquivos do ZIP diretamente em `/roms/ports/`.
   Se já houver um arquivo chamado `stark` ou `Instalar Stark Manager.sh`,
   preserve-o e resolva o conflito antes de extrair.
3. No EmulationStation, abra **Ports → Instalar Stark Manager**. O instalador
   verifica o payload, instala o binário em `/opt/stark-manager/stark` e cria
   **Stark Manager.sh**. Após confirmar a instalação, remove os dois arquivos
   temporários. O aplicativo será aberto somente quando você escolher
   **Ports → Stark Manager**. Atualize a lista pelo menu se necessário.

O instalador preserva arquivos diferentes nos destinos. Se já houver uma versão
anterior, remova-a primeiro com o instalador daquela versão. Para remover a
v0.5.2, identifique o atalho e o binário do Stark e execute como `ark`:

```sh
rm -- '/roms/ports/Stark Manager.sh'
sudo -n rm -- /opt/stark-manager/stark
```

A remoção não exige apagar a pasta Ports. O cache e a configuração do
lançador ficam em RAM. O firmware continua executando seus wrappers de Ports.
