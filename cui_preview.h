#ifndef CED_CUI_PREVIEW_H
#define CED_CUI_PREVIEW_H

#include <stdbool.h>
#include <stdint.h>

enum { CED_MAX_NODES = 64, CED_MAX_LINKS = 256, CED_TOOL_COUNT = 2 };
enum { CED_TOP, CED_RIGHT, CED_BOTTOM, CED_LEFT };
enum { CED_SOLID, CED_DOTTED, CED_DASHED };
enum { CED_NO_ARROW, CED_FORWARD, CED_BACKWARD, CED_BOTH };

typedef struct {
    float x, y;
    int side;
} ced_anchor;

typedef struct {
    ced_anchor from, to;
    int style, direction;
} ced_link;

typedef struct {
    int x, y, width, height;
    int title_len, icon;
    char title[128 * 4 + 1];
} ced_node;

typedef struct {
    int x, y, width, height;
    bool active;
    char label[32];
} ced_tool;

typedef struct {
    ced_node nodes[CED_MAX_NODES];
    ced_link links[CED_MAX_LINKS];
    ced_tool tools[CED_TOOL_COUNT];
    int node_count, link_count, toolbar_height;
    bool editable, linking;
    ced_anchor start;
    char status[96];
} ced_scene;

bool ced_render(const ced_scene *scene, uint8_t *pixels, int width, int height);

#endif
