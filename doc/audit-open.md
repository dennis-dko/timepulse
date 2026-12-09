# What the audits have left open

The audits' leftovers that have to outlive them: decisions put to the
maintainer - the code is right and the taste is arguable, a fix that buys
little, or one of the critical decisions `CLAUDE.md` names - and measurements
that reading cannot make. They used to live in `AUDIT_REPORT.md`, a git-ignored
scratchpad that is now started fresh for every audit, so they live here.

An item is added in the commit of the read that raises it, and removed in the
commit that settles it, with the decision in that commit's message.

Carried over on 2026-10-09 from the report of the audits since late September.
Left out as settled by then: D-new-9 (a restart and a cold start give one answer
since the restart hands on the environment the process started with), D-new-26
(the installer's prefill behind the token, #284), D6 (MySQL refuses to start in
another zone, #317), D1 and D2 (no such comments and no such splits remain).
What is below was raised and is not recorded as decided anywhere.

## Decisions waiting on the maintainer

Raised by the audit of 2026-12-08, branch `fix/audit-2026-12-08`; the one
before them was decided on 2026-11-17.

| | Question |
| --- | --- |
| D1 | The work days' booked total comes to the hundredth (`WorkTotalOf`, `workday_application_service.go:56`), while every other total of hours is settled to a billionth by `model.SettledHours`. Nothing wrong follows today, since both are shown with two decimals. Settle it like the rest, or keep the hundredth and say why beside it? |
| D2 | About forty dropped errors outside a `defer` carry no sentence above them - mostly a `Close` on an error path or a write to a `ResponseWriter`, but also `seal.go:106`, `imageupdate.go:101`, `selfupdate.go:596` and `parse.go:220`. The audit method asks a sentence of every best-effort drop: add them, or narrow the rule to drops that are neither a `Close` nor a write to the client? |
| D3 | A fix that buys little: four banner links in `app.js` (`openTheVersionCard`, `openTheRestartCard`, `openTheBalanceBounds`, `openTheStopwatch`) repeat `openTheCardOn` with `block: 'center'` where it has `'start'`, and `loadManagersSwitch` and `loadPushSwitch` are one function twice. About thirty lines and a browser run to prove them. Merge, or leave? |
| D4 | A fix that buys little: the calendar feed, the statement and the statistics read each project booked on with a `GetByID` of its own, and the team and the entries' names each person the same way. One read each would do, over dozens of rows. Batch, or leave? |
| D5 | A fix that buys little: `swap.go:48` drops the error of the rename that puts the running binary back after `swap.go:45` failed. If both fail, nothing is at the binary's path, while every screen is told "The update was not installed and nothing has changed" (`announce.cancelled`, published at `update_handler.go:534`); `--rollback` would recover, and nothing says to run it. `selfupdate.go:516` is the same inside `--rollback`. Both need the filesystem to refuse a rename in a directory where one has just succeeded. (a) Leave; (b) a truthful error for the log, through a rename injected into `Source` - about twenty lines with a test; (c) (b) and a standing banner for a binary missing from its path - a new announcement kind, its German, a browser case. |
| D6 | `CLAUDE.md` gives the commit trailer as `Claude Opus 5 (1M context)`, while `main` carries four, each naming the model that did the work - `Claude Opus 5` and `Claude Opus 5.5`, each with and without `(1M context)` - and its newest commits the last, which this branch uses. Write the rule as "the model that did the work", or hold every commit to one spelling? |
| D7 | A fix that buys little: `DeleteProject` counts the project's entries (`project_application_service.go:497`), counts its running clocks (`:513`) and deletes it (`:524`) in three statements, so an entry booked in between is left on a project that is gone - SQLite asks for no foreign keys and MySQL ignores column references. Only the owner, or a manager acting as them, can book on and delete the same project, within milliseconds, and since `74805a78` such an entry no longer breaks the statement or the chart. A conditional delete would close it, proven on all three dialects, MySQL's being real infrastructure. Close it, or leave? |
| D8 | A fix that buys little: two lines of main's start hook say more than happened, each in one corner. `main.go:843` says "the demo data was added only in part" for every error of the seed, and its first two come before it writes anything (`demo_application_service.go:123` and `:132`); saying which would take the seed reporting whether it wrote, since its summary is empty either way. And a failure to read the directory settings ends the hook at `main.go:857`, before the check at `:877` that warns when the administered metrics and tracing settings were not applied - which matters only where both reads fail at one start for different reasons, since a database that is down fails both and that check is silent then on purpose. Correct both, or leave? |
| D9 | A SQLite database is made readable only by the user the process runs as now (`openDatabase`, `datasource.go`), and one made before stays readable by every user of the machine - the driver made them 0644. The Pi is not affected: it runs PostgreSQL. The operations guide says how to narrow one by hand. Should every start narrow such a file itself, keeping the group's bits so a backup group keeps its access; say so in the log on every start, as it says the documented password while that still opens the built-in account; or leave it to the guide? |
| D10 | A fix that buys little: `timepulse-web recover` (`cmd/recover.go`) opens the database without running the migrations, so a binary newer than the schema - one a self-update has written while the restart that would migrate is still waiting - fails on the first column the schema does not have yet: its first statement reads `deactivated_at`, `locked_until` and `deactivated_by_directory`, which the migrations from `20261206010000` on add, and the refusal is the database's words with nothing about why. Nothing is changed before that statement, so nothing is lost. Asking the schema first (`InspectDatasource`, which answers `older`) would let it say to restart the application once, or to run the binary that is running. Do it, or leave? |
| D11 | The image bakes in `DB_NAME=/data/timepulse` (`Dockerfile:98`) and nothing for the backups, so a bare container (shape D) keeps them in `/app/backups`, in its writable layer, and they go with the container - compose sets `BACKUP_DIR: /data/backups`, and the operations guide now names the default. Baking `BACKUP_DIR=/data/backups` in as well would keep them on the volume, but a real environment variable beats a mounted `configs/.env`, which is why the ports were taken out of the image; the image's own `configs/.env` is shared with `task dev`. Bake it in, or leave it to the guide? |
| D12 | CodeQL's alert #13 (`go/path-injection`, high) is on the file `openDatabase` makes before the driver opens a new SQLite database (`datasource.go`, since `0eb47a24`), and it holds the pull request's CodeQL check red. It is the flow #11 and #12 were dismissed for on 2026-12-03: the SQLite name is where the operator puts the database, it arrives only past the installer's setup token or `settings:manage`, and the driver opens and creates the same path a moment later - this makes the new file 0600 rather than 0644, and `O_EXCL` never touches one already there. A guard the scanner accepts, such as refusing a name holding `..`, would leave such a name readable by every user of the machine rather than protect anything. Dismiss #13 as won't fix with #11's reason, or take the 0600 file out again? |
| D13 | A directory run that only took accounts out of use or put them back leaves no row in `directory_runs` - `record` asks for a removal or an addition (`ldapsync_application_service.go`) - so *Recent runs* and its API never show it, and the lines the log now carries for each account are its only record, filtered out above WARN. Count the accounts switched off and on there too - two columns, a migration on three dialects, the card's table, its German and the API description - or leave it to the log? |
| D14 | A fix that buys little: a directory run indexes the answer by address keeping the last entry of each (`ldapsync_application_service.go`), so for an account matched by its address alone - one never signed in through the directory since identifiers were recorded - an Active Directory holding two entries of that address, one switched off, decides by the order of its answer whether the run takes the account out of use and ends its sessions. It heals at the person's next sign-in through the directory, which records the identifier of the entry that accepted the password. Keeping every entry of an address would close it, but the same index decides whether an account linked to a vanished entry is held or deleted, so the change runs through the deletion path. Fix, or leave? |

## Measurements reading cannot make

Each needs real infrastructure, and none is a change to make on a guess.

- Whether an account can come to depend on a directory entry behind a referral.
  A run collects referrals and does not follow them; `task test:ldap` runs
  OpenLDAP, and this needs a real Active Directory.
- Whether a desktop browser's history keeps the `/?token=` address the
  installer's page was opened with. The page takes it out of the address bar at
  once; headless Chrome records no history, so this needs a real browser.
- The wall time of a first directory run over thousands of accounts on SQLite,
  and on the Pi: one commit per arrival.
