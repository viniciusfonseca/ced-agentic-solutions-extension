# Agentic Solutions for CED

This extension opens `.alsn` files in CED using an adaptation of the
[CUI Node Editor](https://yappologistic.github.io/CUI/#/c/node-editor).
With native graph previews, CED uses the window's CUI context to draw the
grid, nodes, and links and handle mouse gestures. The extension reads the
graph from the document buffer and applies completed edits. Older versions
of CED with interactive previews display an image rendered by the extension
and support click-based controls.

## Build and installation

After cloning the repository, initialize the submodule with
`git submodule update --init --recursive`. Run `make` with Go 1.23 or later
and a C compiler such as Clang or GCC.

In CED, use **Install Extension from Folder** to install the
`dist/<platform>` directory. Grant document read and edit permissions, trust
the workspace, and open `examples/pipeline.alsn`. For hover and drag support,
build CED with `documentGraphProtocol: 1` support and install this version of
the extension.

To cross-compile, specify a C compiler for the target platform. These examples
use Zig.

```sh
make GOOS=windows GOARCH=amd64 CC='zig cc -target x86_64-windows-gnu'
make GOOS=linux GOARCH=arm64 CC='zig cc -target aarch64-linux-gnu.2.17'
```

Run `make test` to test the editor locally.

## Controls

- In the native preview, **Zoom in** and **Zoom out** scale the diagram around
  the center of the canvas. The canvas fills the available space in the tab.
- Hover over a node to highlight it. Drag from inside a node to move it. Links
  follow the node as you drag, and the new position is written to the document
  buffer when you release the mouse button.
- Click near any point along one node's border, then click near another node's
  border to create a link. In the native preview, you can also drag from one
  border to another. Endpoint positions are stored as a fraction of each side's
  length.
- **Style** cycles through solid, dotted, and dashed lines. **Arrow** cycles
  through an arrowhead at the destination, at the source, at both ends, or no
  arrowhead.
- **+ Node** starts creating a rectangular node. Click the canvas to place it.
  **Cancel** cancels the action in progress.
- **Source** opens the JSON so you can edit labels, positions, and existing
  links. Changes made in the diagram appear in the open buffer. Save in CED to
  write them to disk.

Each link records `from`, `to`, `style`, and `direction`. Each endpoint has a
node ID, a side, and an `offset` between 0 and 1. An empty file opens as a blank
diagram. The example shows the complete JSON format.

## CUI source

The `third_party/cui` submodule is pinned to
[CUI commit `6e6b353`](https://github.com/yappologistic/CUI/tree/6e6b35326f655405822fcf863fac0d3bb35bb787).
The `cui_nodes.c` file contains the Node Editor adaptation used for image
previews. Licenses are included in the package under `licenses/`.
