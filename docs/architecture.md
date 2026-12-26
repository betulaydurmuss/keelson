# Architecture

```
.env, YAML, TOML, JSON ──> dotenv, yaml, toml ──> tree ──> project ──> check ──> report, server
                                                   │          ▲          │
                                    keelson.yaml ──┴─> schema ┘──────────┴─> drift
```

| Package | Job |
| --- | --- |
| `internal/tree` | values with their file and line, paths, and laying one tree over another |
| `internal/dotenv`, `internal/yaml`, `internal/toml` | readers |
| `internal/schema` | the schema, matching paths with rules, types, and hiding secrets |
| `internal/project` | the files of all environments as a snapshot, and watching them |
| `internal/check` | the catalog of findings and what raises them |
| `internal/drift` | environments side by side |
| `internal/infer` | a first schema from files |
| `internal/sample` | examples and tables for people |
| `internal/demo` | the harbour |
| `internal/report` | tables, Markdown and JSON for the command line |
| `internal/server` | API, stream and panel |

## Readers

All formats end up as the same tree. A node knows its line and column, so a
finding can always name a place. Things that are odd but can be read, such as a
key written twice, become notes; everything else is an error with a place.

Values of `.env` files are marked as loose: the format has no types, so `8080`
may be a number there. In YAML and TOML a `"8080"` in quotes is a text, and
a rule that asks for a number says so.

Nesting is limited, and so is the number of values that YAML aliases may unfold
into. Large maps keep an index that is only changed while a file is read, so a
snapshot can be used by several requests at once.

## Settings

A tree is cut into settings before anything is compared. A scalar is one, and
so is a list, unless a rule looks inside it. A rule of type `list` or `map` also
makes one setting of everything below it.

If several rules match a path, the one with the fewest stars holds. A required
rule with a star asks for its key in each map that is there: `docks.*.depth`
wants a depth for every dock, but no dock.

## Secrets

A setting is secret if its rule says so, or else if its name does. There is one
function that turns values into text for others, `Show` of the schema, and it
replaces secrets and passwords in addresses. Findings are written without values
unless `Show` left nothing out. Errors of readers do not repeat values either. A
test asks the server for everything and looks for each secret of the demo.

Whether two hidden values are equal is told by a letter in the row, not by a hash,
which could be tried out.

## The panel

A snapshot is never changed. When a file changes, a new one takes its place and
the stream tells the page, which asks again for what it shows. If the schema
cannot be read, the last good snapshot stays and the page says what is wrong; a
broken settings file is a finding like any other.

The page is plain JavaScript in modules, without a build step.
