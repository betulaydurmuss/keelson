# Security policy

## Reporting

Please report problems in private through
[GitHub security advisories](https://github.com/betulaydurmuss/keelson/security/advisories/new).
You will get an answer within a week. The newest release is supported.

## Secrets

- Values are hidden when the rule or the name of a setting calls for it, and so
  are passwords in addresses. Only `keelson show -reveal` writes them.
- The name is a guess. A secret under a harmless name is shown until its rule says
  `secret: true`, so read the schema through once.
- A row tells whether hidden values are equal. Nothing else about them leaves the
  program, apart from what a finding says, such as that one is too short.

## What it touches

- keelson reads the schema and the files it names, and those may lie outside the
  folder. Only check projects whose schema you trust, or do it in a container.
- It writes nothing, except the new schema of `init` and the new folder of `demo`.
- It runs no other program and opens no connection of its own. Commands in `.env`
  files, such as `$(...)`, are not run.
- Files, nesting and what YAML aliases unfold into are limited.

## The panel

- It listens on 127.0.0.1:8775 by default. Any other address needs `-listen-any`
  and a token (`-token` or `KEELSON_TOKEN`), which is compared in constant time.
- Without a token, requests are only answered under a loopback name, and requests
  from other sites are refused.
- It is served with a strict Content Security Policy: no inline script, no inline
  style, no outside origin. Text from files is only ever shown as text.
- A text on the Try page is sent to this server, checked in memory and forgotten.
