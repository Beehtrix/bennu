"""Draws receivers.svg: how the sugar transform records a handler's receiver.

Run: python3 book/diagrams/receivers.py > book/diagrams/receivers.svg
The style follows bennu-cli.svg: three panels of monospace code, underlined
spans with small labels, and translucent connectors between related spans.
"""
import html

CW = 6.62  # the width of one monospace character at 11px
LH = 24  # the line height of code
MONO = 'font-family="Menlo, Consolas, monospace"'

BLUE = ("#2563EB", "#1E40AF")  # a field of the state
PURPLE = ("#7C3AED", "#5B21B6")  # the loop's element
AMBER = ("#D97706", "#92400E")  # a field of the element
GREEN = ("#059669", "#065F46")  # a component on a field
GRAY = "#94A3B8"

out = []
spans = {}  # name -> (x1, x2, y) of an underlined span


def panel(x, y, w, h, title):
    out.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="8" fill="#F1F5F9" stroke="#CBD5E1"/>'
               f'<line x1="{x}" y1="{y + 26}" x2="{x + w}" y2="{y + 26}" stroke="#CBD5E1"/>')
    out.append(f'<text x="{x + 12}" y="{y + 17}" font-size="12" font-weight="bold" fill="#475569" {MONO}>{html.escape(title)}</text>')


def code(x, y0, lines):
    """Writes code lines from (x, y0); returns a function giving a span's geometry."""
    for i, line in enumerate(lines):
        out.append(f'<text x="{x}" y="{y0 + i * LH}" font-size="11" fill="#334155" {MONO} xml:space="preserve">{html.escape(line)}</text>')

    def span(name, line, text, color, label, label_dx=0, occurrence=0):
        col = lines[line].index(text)
        for _ in range(occurrence):
            col = lines[line].index(text, col + 1)
        x1, x2 = x + col * CW, x + (col + len(text)) * CW
        y = y0 + line * LH + 3
        out.append(f'<line x1="{x1:.1f}" y1="{y}" x2="{x2:.1f}" y2="{y}" stroke="{color[0]}" stroke-width="2"/>')
        if label:
            out.append(f'<text x="{x1 + label_dx:.1f}" y="{y - 14}" font-size="9" font-weight="bold" fill="{color[1]}">{html.escape(label)}</text>')
        spans[name] = (x1, x2, y)

    return span


def connect(a, b, color):
    """Draws a translucent curve from the middle of span a's underline to span b's."""
    x1, x2, y1 = spans[a]
    u1, u2, y2 = spans[b]
    sx, tx = (x1 + x2) / 2, (u1 + u2) / 2
    my = (y1 + y2) / 2
    out.append(f'<path d="M{sx:.1f},{y1} C{sx:.1f},{my:.1f} {tx:.1f},{my:.1f} {tx:.1f},{y2 - 12}" fill="none" '
               f'stroke="{color[0]}" stroke-opacity="0.2" stroke-width="9" stroke-linecap="round"/>')


def bracket(x, y1, y2, label, color):
    out.append(f'<path d="M{x + 6},{y1} L{x},{y1} L{x},{y2} L{x + 6},{y2}" fill="none" stroke="{color[0]}" stroke-width="1.5"/>')
    out.append(f'<text x="{x}" y="{y2 + 18}" font-size="9" font-weight="bold" fill="{color[1]}">{html.escape(label)}</text>')


def note(x, y, text, anchor="end"):
    out.append(f'<text x="{x}" y="{y}" font-size="11" fill="{GRAY}" text-anchor="{anchor}">{html.escape(text)}</text>')


# Panel 1: the template as written.
written = [
    "templ rowsPage(lv bennu.Ctx, r *rows) {",
    "  <button phx-click={ r.Stats.Hit }>hit</button>",
    "  <ul>",
    "    for _, it := range r.Items {",
    "      <li key={ it.ID }>",
    "        @rowCounter(lv, &it.Counter)",
    "        <button phx-click={ it.Bump }>+1</button>",
    "        <button phx-click={ it.Owner.Promote }>promote</button>",
    "      </li>",
    "    }",
    "  </ul>",
    "}",
]
panel(20, 20, 1020, 26 + 24 + LH * len(written) + 32, "rows.templ")
s = code(44, 20 + 57, written)
s("w-stats", 1, "r.Stats", BLUE, "a field of the state")
s("w-counter", 5, "&it.Counter", GREEN, "a component on a field of the element")
s("w-it", 6, "it", PURPLE, "the loop's element", occurrence=0)
s("w-owner", 7, "it.Owner", AMBER, "a field of the element")
bracket(32, 20 + 57 - 12, 20 + 57 + LH * (len(written) - 1) + 4, "the handlers as written, each a method of its receiver", PURPLE)

# Panel 2: after the sugar and keys transforms.
P2 = 20 + 26 + 24 + LH * len(written) + 32 + 40
sugared = [
    "templ rowsPage(lv bennu.Ctx, r *rows) {",
    '  {{ _lv_Stats := lv.WithID("Stats") }}',
    "  <button phx-click={ livegen.On(_lv_Stats.Target(&r.Stats), r.Stats.Hit) }>hit</button>",
    "  <ul>",
    "    for _, it := range r.Items {",
    "      {{ _key5_6 := it.ID }}",
    '      {{ /* row lv */ _lv_Items := lv.WithID(livegen.RowID("Items", _key5_6)) }}',
    '      {{ /* row lv */ _lv_Items_Owner := _lv_Items.WithID("Owner") }}',
    "      <li>",
    '        @rowCounter(lv.WithID(livegen.RowID("Items", _key5_6)).WithID("Counter"), &it.Counter)',
    "        <button phx-click={ livegen.On(_lv_Items.Target(it), it.Bump) }>+1</button>",
    "        <button phx-click={ livegen.On(_lv_Items_Owner.Target(it.Owner), it.Owner.Promote) }>promote</button>",
    "      </li>",
    "    }",
    "  </ul>",
    "}",
]
panel(20, P2, 1020, 26 + 24 + LH * len(sugared) + 32, "rows.templ, after the sugar and keys transforms")
s = code(44, P2 + 57, sugared)
s("t-stats-decl", 1, '_lv_Stats := lv.WithID("Stats")', BLUE, "the receiver's lv, declared once")
s("t-stats-site", 2, "_lv_Stats.Target(&r.Stats)", BLUE, "Target at the first site on the path")
s("t-key", 5, "_key5_6 := it.ID", GRAY and ("#64748B", "#475569"), "the row's key, which the keys transform puts first")
s("t-items-decl", 6, '_lv_Items := lv.WithID(livegen.RowID("Items", _key5_6))', PURPLE, "the row's lv, after the key")
s("t-owner-decl", 7, '_lv_Items_Owner := _lv_Items.WithID("Owner")', AMBER, "the field's lv, after the row's")
s("t-counter", 9, '.WithID("Counter")', GREEN, "the field's id after the row id, shared with a handler on it.Counter")
s("t-it-site", 10, "_lv_Items.Target(it)", PURPLE, "")
s("t-owner-site", 11, "_lv_Items_Owner.Target(it.Owner)", AMBER, "")
bracket(32, P2 + 57 - 12, P2 + 57 + LH * (len(sugared) - 1) + 4, "every receiver named and recorded, the later sites bare", PURPLE)

# Panel 3: what the bennu CLI writes for the receivers' types.
P3 = P2 + 26 + 24 + LH * len(sugared) + 32 + 40
tables_left = [
    "func (s *stats) DispatchTable() livegen.DispatchTable {",
    "  return livegen.DispatchTable{",
    '    "stats:Hit": func(lv bennu.Ctx, _ livegen.Event) error {',
    "      s.Hit(lv)",
    "      return nil",
    "    },",
    "  }",
    "}",
    "",
    "func (o *owner) DispatchTable() livegen.DispatchTable {",
    "  return livegen.DispatchTable{",
    '    "owner:Promote": func(lv bennu.Ctx, _ livegen.Event) error {',
    "      o.Promote(lv)",
    "      return nil",
    "    },",
    "  }",
    "}",
]
tables_right = [
    "func (i *item) DispatchTable() livegen.DispatchTable {",
    "  return livegen.DispatchTable{",
    '    "item:Bump": func(lv bennu.Ctx, _ livegen.Event) error {',
    "      i.Bump(lv)",
    "      return nil",
    "    },",
    "  }",
    "}",
    "",
    "// the event names the buttons render,",
    "// and the ids the lookup finds their receivers under",
    "Stats/stats:Hit                 Stats",
    "Items[3]/item:Bump              Items[3]",
    "Items[3]/Owner/owner:Promote    Items[3]/Owner",
    "Items[3]/Counter/counter:Inc    Items[3]/Counter",
]
panel(20, P3, 1020, 26 + 24 + LH * len(tables_left) + 32, "rows_live.go, written by the bennu CLI")
s = code(44, P3 + 57, tables_left)
s("g-stats", 0, "func (s *stats) DispatchTable()", BLUE, "a dispatch table per receiver type")
s("g-owner", 9, "func (o *owner) DispatchTable()", AMBER, "")
bracket(32, P3 + 57 - 12, P3 + 57 + LH * (len(tables_left) - 1) + 4, "the tables the bennu CLI writes for the receivers' types", PURPLE)
s2 = code(560, P3 + 57, tables_right)
s2("g-item", 0, "func (i *item) DispatchTable()", PURPLE, "")
s2("g-name-stats", 11, "Stats/stats:Hit", BLUE, "")
s2("g-name-it", 12, "Items[3]/item:Bump", PURPLE, "")
s2("g-name-owner", 13, "Items[3]/Owner/owner:Promote", AMBER, "")
s2("g-name-counter", 14, "Items[3]/Counter/counter:Inc", GREEN, "")
note(1028, P3 + 26 + 24 + LH * len(tables_left) + 32 - 8, "the key set's dead-render-only blocks are left out of the second panel")

connect("w-stats", "t-stats-site", BLUE)
connect("w-it", "t-it-site", PURPLE)
connect("w-owner", "t-owner-site", AMBER)
connect("w-counter", "t-counter", GREEN)
connect("t-stats-site", "g-stats", BLUE)
connect("t-it-site", "g-item", PURPLE)
connect("t-owner-site", "g-owner", AMBER)

H = P3 + 26 + 24 + LH * len(tables_left) + 32 + 20
print(f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1060 {H}" font-family="Helvetica, Arial, sans-serif">')
# the panels first, the connectors over them, the text on top, as in bennu-cli.svg
panels = [o for o in out if o.startswith("<rect")]
paths = [o for o in out if o.startswith("<path d=") and "stroke-opacity" in o]
rest = [o for o in out if o not in panels and o not in paths]
print("\n".join(panels))
print("\n".join(paths))
print("\n".join(rest))
print("</svg>")
