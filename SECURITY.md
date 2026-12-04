# Security policy

## Reporting a vulnerability

Please do not open a public issue for a security problem. Report it privately through GitHub instead: [open a security advisory](https://github.com/ormy-go/ormy/security/advisories/new) in this repository. Use this repository for problems in the drivers ([mysql](https://github.com/ormy-go/mysql), [postgres](https://github.com/ormy-go/postgres), [sqlite](https://github.com/ormy-go/sqlite), [sqlserver](https://github.com/ormy-go/sqlserver)) too.

A useful report says which version you use, what an attacker can do, and how to reproduce it. A failing test or a small program is best.

## What happens next

- We confirm that we received the report within 7 days.
- We tell you whether we can reproduce it and how we plan to fix it.
- We fix it in a private fork of the repository, release a new version and publish the advisory. You get credit in the advisory unless you ask us not to name you.

## Supported versions

ormy is before 1.0. Security fixes go into the latest minor release only, so upgrade to get them.

## Problems that came from gorm

ormy started as a fork of gorm, so a vulnerability in gorm may also be in ormy. If you reported one to gorm, report it here too.
