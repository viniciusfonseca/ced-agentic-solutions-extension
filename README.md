# Agentic Solutions for CED

This extension opens `.asln` files in CED using an adaptation of the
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
the workspace, and open `examples/pipeline.asln`. Use a CED build with
`documentGraphProtocol: 3` for the native controls below.

To cross-compile, specify a C compiler for the target platform. These examples
use Zig.

```sh
make GOOS=windows GOARCH=amd64 CC='zig cc -target x86_64-windows-gnu'
make GOOS=linux GOARCH=arm64 CC='zig cc -target aarch64-linux-gnu.2.17'
```

Run `make test` to test the editor locally.

## Agentic Solutions sidebar

Put your `.asln` files in `~/.ced/solutions` and open **Agentic Solutions**
in the left sidebar. Select a file to open its diagram. Use **Refresh** to
pick up files added or removed outside CED.

Click **+**, enter a name, and choose **Create** to start a blank solution.
The extension adds `.asln` if needed and creates the directory if it is missing.
Creating a solution requires the document-edit grant. The icon toolbar uses
a CED build with `tabWidgets: 13`.

## Controls

- In the native preview, **Zoom in** and **Zoom out** scale the diagram around
  the center of the canvas. The canvas fills the available space in the tab.
- Pan by dragging with the middle mouse button or holding **Space** while
  dragging with the left button. Scroll to pan vertically or hold **Shift**
  to pan horizontally. Hold **Cmd** (**Ctrl** on Windows and Linux) while
  scrolling to zoom around the pointer.
- Hover over a node to highlight it. Drag from inside a node to move it. Links
  follow the node as you drag, and the new position is written to the document
  buffer when you release the mouse button. Drag a corner to resize the node.
  The diagonal cursor follows the orientation of the corner.
- Click inside a node or on a link to select it. Hold **Shift**, **Ctrl**, or
  **Command** (on macOS) while clicking to toggle items in the selection.
  Click an empty area to clear the selection. Press **Delete** while the canvas
  has focus to remove the selected nodes and links.
- Click near any point along one node's border, then click near another node's
  border to create a link. In the native preview, you can also drag from one
  border to another. Near the center of a side, the endpoint snaps to its
  midpoint. Elsewhere it follows the pointer along the border.
- Select a link and drag either endpoint handle to reposition it on the same
  border or attach it to another node. Endpoint positions are stored as a
  fraction of each side's length.
- **Style** cycles through solid, dotted, and dashed lines. **Arrow** cycles
  through an arrowhead at the destination, at the source, at both ends, or no
  arrowhead.
- Right-click the canvas and choose **Add Node** to place a node at the
  pointer, or **Remove Selected Nodes** to remove the selected nodes and
  their attached links. Right-click a node to edit its label and size or remove
  that node. Right-click a link to remove it, or choose **Remove Selected
  Links** to remove several selected links. Press **Esc** to cancel a link in
  progress.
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
