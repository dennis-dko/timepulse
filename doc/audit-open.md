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

Raised by the audit of 2026-12-08, branch `fix/audit-2026-12-08`, and D15 to
D18 by its continuation on 2026-12-09, branch `audit/main-go-reads-2026-12-09`.
The rest of them were decided on 2026-12-09, each in the commit that removed
its row; D6 and D15 to D18 wait on the maintainer.

| | Question |
| --- | --- |
| D6 | `CLAUDE.md` gives the commit trailer as `Claude Opus 5 (1M context)`, while `main` carries four, each naming the model that did the work - `Claude Opus 5` and `Claude Opus 5.5`, each with and without `(1M context)` - and its newest commits the last, which this branch uses. Write the rule as "the model that did the work", or hold every commit to one spelling? |
| D15 | GoFr opens its PostgreSQL and MySQL connections with no connect timeout unless `DB_CONNECT_TIMEOUT` (whole seconds, GoFr's since v1.63) is set, and lib/pq takes none from a request's context - so a database that takes connections and stops answering holds every request that needs a new one, as the start's probe was held until it was given `connect_timeout`. No example file and no guide names the variable. Name it in `cmd/configs/.env`, `deploy/.env.binary.example` and the operations guide as the pool settings are, commented out at GoFr's default; ship a value such as the probe's eight seconds; or leave it? |
| D16 | The jobs main schedules go on while maintenance mode is on - the directory run, which creates and deletes accounts with their hours, the session pruning and the push - though the maintenance middleware names "nobody is writing to this database right now" as the whole point. None writes time somebody recorded, which is what the maintenance card says the window loses, and each is reconciled by its next run: a directory run during a move is repeated on the new database. Have the directory run wait while maintenance is on, as people do, or leave the jobs running? |
| D17 | A fix that buys little. The installer saves the connection before the application restores the backup into it (`installer.go:508`), so a restore killed without a word - SIGKILL, an out-of-memory kill, the power; an error and a stop are handled - leaves the next start to come up as a new installation on the database the backup was for, with the built-in administrator in it, which the installer then refuses for a restore until somebody empties it by hand. Nothing is lost: the backup is still the operator's. Saving the connection only once the restore has committed would close it, at the cost of moving a write on the path that puts recorded hours back. Move the write, say it in the operations guide, or leave it? |
| D18 | Managers came back on 2026-10-22 and book for the accounts assigned to them through the form, as those accounts, but the workbook import still takes only the importer's own rows (`workbook_handler.go`, `mayWriteAll`), as it has since the manager role was taken out in August; nobody decided that when managers returned. Let a manager import rows for the accounts assigned to them - each row asked of `TeamService.Reaches`, and carrying their id as `recorded_by`, which the import does not write today - or keep the import the account's own? |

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
