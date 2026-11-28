Primeira versão experimental da GUI SDL2 para Kinhank K36 e Ubuntu AMD64.

- **K36 ARM64** inclui executável, entrada de Ports, instalador, instruções de instalação e remoção e hashes SHA-256.
- **Ubuntu AMD64** inclui executável, instruções e hashes SHA-256.
- A GUI inclui diagnóstico, catálogo do EmulationStation e navegação somente leitura de bibliotecas com cache, filtros e atualização por sistema.

Os executáveis são os mesmos das validações experimentais. Por isso ainda exibem o identificador interno **0.4.3**. O pacote para K36 usa o fluxo normal de Ports, com os wrappers do firmware. O log do aparelho registrou código de saída 0 e avisos `Could not restore CRTC`. A conferência visual do retorno da imagem não foi registrada.

Confira os arquivos com `sha256sum -c SHA256SUMS` depois de extrair o pacote. Aplique o instalador apenas no K36 compatível. No Ubuntu, execute `./stark gui` ou `./stark gui --demo`.
