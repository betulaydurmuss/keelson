<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wordmark-dark.svg">
    <img src="docs/assets/wordmark-light.svg" alt="keelson" width="430">
  </picture>
</p>

<p align="center">
  <a href="https://github.com/betulaydurmuss/keelson/actions/workflows/ci.yml"><img src="https://github.com/betulaydurmuss/keelson/actions/workflows/ci.yml/badge.svg" alt="ci"></a>
  <a href="https://github.com/betulaydurmuss/keelson/actions/workflows/codeql.yml"><img src="https://github.com/betulaydurmuss/keelson/actions/workflows/codeql.yml/badge.svg" alt="codeql"></a>
  <img src="https://img.shields.io/badge/go-1.25-12305b" alt="Go 1.25">
  <img src="https://img.shields.io/badge/license-MIT-12305b" alt="MIT license">
</p>

keelson checks `.env`, YAML, TOML and JSON settings against one schema and shows
where your environments drift apart: a timeout that only staging has, a secret
that tests share with production, a `log.level` nobody's logger knows.

Every value keeps the file and line it came from, also when several files are
laid over each other. Secrets stay hidden. It is one binary without
dependencies, and it reads all four formats with its own readers.

![The board: one row for each setting, one line of signal flags for each environment](docs/screenshots/board.png)

## Try it

```sh
go install github.com/betulaydurmuss/keelson/cmd/keelson@latest
keelson serve -demo
```

or take a binary from the [releases](https://github.com/betulaydurmuss/keelson/releases).
The panel opens on <http://127.0.0.1:8775> with the made-up settings of a harbour.

In a project of your own, `keelson init` writes a first `keelson.yaml` from files
such as `.env.prod` or `config/dev.yaml`. If yours have other names, say which
belong together:

```sh
keelson init dev=config/base.yaml,dev.env prod=config/base.yaml,prod.env
keelson check
```

```
LEVEL  ENV      PLACE                 SETTING           WHAT                                                     CODE
bad    prod     config/prod.toml:7    log.level         warning: it has to be one of debug, info, warn, error    not-allowed
bad    prod     config/prod.toml:10   berths.max_ships  60: it has to be at most 40                              out-of-range
warn   prod     config/prod.toml:4    server.time_out   the schema does not know it; is it server.timeout?       unknown-key
warn   all      prod.env:2            PILOT_API_KEY     prod and staging use the same secret                     shared-secret
```

## The schema

```yaml
environments:
  dev: [config/base.yaml, config/dev.yaml, "dev.env?"]   # ? means it may be missing
  prod:
    files: [config/base.yaml, config/prod.toml, prod.env]
    live: true

extra: warn        # settings without a rule: warn, allow or refuse

keys:
  server.port: port
  server.timeout: {type: duration, default: 30s, max: 2m}
  log.level: {values: [debug, info, warn, error], default: info}
  "docks.*.depth": {type: number, min: 2, required: true}
  DATABASE_URL: {type: url, required: true, differ: true}
  SESSION_SECRET: {required: true, min: 16}
  SEED_DATA: {type: bool, only: [dev]}
```

It is `keelson.yaml`, `keelson.json` or `keelson.toml`, looked for in the folder
and those above it. Later files of an environment lie over earlier ones. In a
path `*` stands for one part and `**` at the end for everything below; the rule
with the fewest stars wins.

| Field | |
| --- | --- |
| `type` | `string` (default), `int`, `number`, `bool`, `port`, `url`, `host`, `email`, `duration`, `size`, `time`, `list`, `map`, `any` |
| `required`, `default` | whether it has to be set, and what holds if it is not |
| `values`, `pattern` | the values allowed, or a regular expression for the whole value |
| `min`, `max` | limits of numbers, durations and sizes, or the length of texts and lists |
| `only` | environments it belongs to |
| `same`, `differ` | whether all environments share the value or none do |
| `secret` | hide it; names such as `DB_PASSWORD` or `apiKey` are secret unless this is `false` |
| `deprecated`, `description`, `example` | for people |

## Commands

| Command | What it does |
| --- | --- |
| `keelson check` | everything that is wrong; exits 1 on mistakes, with `-strict` on warnings, too |
| `keelson drift` | settings that differ or are missing, side by side; `-all` for every one |
| `keelson show -env prod` | what comes out of all files, and where from; `-reveal` writes secrets |
| `keelson init` | a first schema from the files that are there |
| `keelson example` | an `.env.example` with comments, or YAML with `-as yaml` |
| `keelson docs` | a Markdown table of all settings |
| `keelson rules` | what `check` looks for |
| `keelson serve` | the panel |
| `keelson demo -dir DIR` | a made-up project to try things on |

`check`, `drift`, `show` and `rules` also write `-format markdown` and
`-format json`. In a pipeline, a file that was just rendered can be checked
before it is used:

```sh
keelson check -strict
keelson check -env prod -stdin env < rendered.env
```

## What it finds

Besides rules that are broken: settings nobody knows, with the name that was
probably meant; keys written twice; placeholders such as `CHANGE_ME`; secrets
that are short or shared with a live environment; live environments that point at
`localhost`; variables that are not set; values such as `no`, `0644` or `1.10`
that readers of YAML do not agree on. `keelson rules` lists them all.

![Findings with place and rule](docs/screenshots/findings.png)

## The panel

| | |
| --- | --- |
| ![One environment with its files and the values they hide](docs/screenshots/env.png) | ![A pasted text is checked while it is written](docs/screenshots/try.png) |
| ![The schema for people](docs/screenshots/schema.png) | ![Rules with the number of times they are broken](docs/screenshots/rules.png) |

On the board the same flag in a row means the same value, so equal secrets can be
told without showing them. The page follows changes to the files by itself and
never writes one.

`keelson serve` listens on loopback. Any other address needs `-listen-any` and a
token (`-token` or `KEELSON_TOKEN`). `deploy/docker-compose.yml` runs it in a
container over a read-only mount.

## Limits

- YAML is read after the core schema of 1.2. Tags other than `!!str`, keys written
  with `?`, and lists or maps as keys are refused. A file holds one document.
- Texts that hold `${NAME}` are filled in by something else later, so their value
  is not checked. In `.env` files, variables set above in the same file are filled
  in.
- Settings in `.env` files are found under their own name; `SERVER_PORT` is not
  matched with `server.port`.
- Files may have up to 4 MiB.

How it is built: [docs/architecture.md](docs/architecture.md).

## License

[MIT](LICENSE)
