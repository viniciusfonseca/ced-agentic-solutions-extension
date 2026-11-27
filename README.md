# Agentic Solutions para CED

Esta extensão abre arquivos `.alsn` no CED usando uma adaptação do
[Node Editor do CUI](https://yappologistic.github.io/CUI/#/c/node-editor).
Com suporte a prévias de grafo, o CED usa o contexto CUI da janela para
desenhar a grade, os cartões e as ligações e processar os gestos do mouse.
A extensão lê o grafo do buffer e aplica as edições concluídas. Versões
anteriores do CED com prévias interativas usam a imagem renderizada pela
extensão e oferecem os controles por clique.

## Build e instalação

Depois de clonar o repositório, inicialize o submódulo com
`git submodule update --init --recursive`. Rode `make` com Go 1.23 ou
superior e um compilador C (Clang ou GCC).
Em CED, use **Install Extension from
Folder** para instalar a pasta `dist/<plataforma>`. Autorize a leitura e a
edição de documentos, confie no workspace e abra `examples/pipeline.alsn`.
Para usar hover e arraste, compile o CED com suporte a
`documentGraphProtocol: 1` e instale esta versão da extensão.

Para compilar para outra plataforma, informe um compilador C para o destino.
Os exemplos abaixo usam Zig.

```sh
make GOOS=windows GOARCH=amd64 CC='zig cc -target x86_64-windows-gnu'
make GOOS=linux GOARCH=arm64 CC='zig cc -target aarch64-linux-gnu.2.17'
```

Rode `make test` para testar o editor no ambiente local.

## Controles

- Na prévia nativa, **Zoom in** e **Zoom out** ajustam a escala em torno do
  centro do canvas. O canvas ocupa toda a área disponível da aba.
- Passe o cursor sobre um nó para destacá-lo. Arraste pelo interior do nó
  para movê-lo. As ligações acompanham a posição durante o movimento e a
  nova posição é gravada no buffer ao soltar.
- Clique perto de qualquer ponto da borda de um nó e depois na borda de outro
  nó para traçar a ligação. Na prévia nativa, também é possível arrastar de
  uma borda a outra. As posições são armazenadas de forma proporcional ao
  comprimento de cada lado.
- **Style** alterna entre contínuo, pontilhado e tracejado. **Arrow** alterna
  entre seta no destino, na origem, em ambas as pontas ou sem seta.
- **+ Node** inicia a criação de um retângulo. Clique na tela para posicioná-lo.
  **Cancel** desfaz a escolha em andamento.
- **Source** abre o JSON para editar rótulos, posições e ligações existentes.
  As mudanças feitas pelo diagrama aparecem no buffer aberto. Salve pelo CED
  para gravá-las no arquivo.

Cada ligação registra `from`, `to`, `style` e `direction`. Cada extremidade
tem um ID de nó, um lado e um `offset` entre 0 e 1. Um arquivo vazio inicia com
um diagrama vazio. O exemplo mostra o formato JSON completo.

## Código do CUI

O submódulo `third_party/cui` aponta para o
[commit `6e6b353` do CUI](https://github.com/yappologistic/CUI/tree/6e6b35326f655405822fcf863fac0d3bb35bb787).
O arquivo `cui_nodes.c` contém a adaptação do Node Editor usada na prévia por imagem.
As licenças acompanham o pacote em `licenses/`.
