# Changelog

Everything worth knowing about a release of Arandu Permission is recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
the versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

A published module version is immutable: Go serves it from the proxy forever, so
a release is corrected by another release and never by moving a tag.

## [Unreleased]

## [0.14.0] - 2026-12-31

### Added

- `Config.People`, `func(ctx context.Context, actor security.Subject, userIDs
  []string) (map[string]Person, error)`: the read that names the people on a
  screen. It is optional and asked once per screen, after the policy answered.
  The people list, a person's screen, a group's members and the summary of a
  change of members draw the name with the e-mail under it; somebody the
  application does not name keeps the identifier, and an error is logged and
  draws identifiers.
- `Person` and `People`, with `People.Label`, `People.Detail` and
  `People.Named`, and a `People` field on `MembersPageData`, `MemberPageData`,
  `GroupPageData` and `SummaryPageData`.
- `SummaryPageData.Label`, what a person reads in place of one value of the
  change.
- The lines `catalogue.empty_title`, `catalogue.empty_message` and
  `members.search_placeholder`, in `en` and `pt-BR`.

### Fixed

- The summary shown before a bulk write named each permission by its
  identifier, whatever label the application's catalogue gave it. It now reads
  the label, as every other screen does.
- An empty catalogue was described in English in every language.
- The search of the people screen promised to find a name, and it narrows by
  identifier only. Its placeholder now says so.

## [0.13.3] - 2026-11-21

### Added

- `permission:grant` with no `--as` attaches an action nobody holds. The first
  group carries the actions that existed when it was made, and an action an
  application declares later could never be granted, because nobody holds it and
  nobody hands out what they do not hold. With no `--as` the command now asks
  `PermissionService.BootstrapActions`, which accepts only actions in the
  catalogue that no group and no person in the tenant holds. It writes through
  `SetActions`, so the policies answer, the version token moves and the
  listeners hear it with `bootstrap` as the actor, and the console says it was a
  bootstrap of a new action.
- `ErrActionHeld`, returned when somebody already holds an action asked for with
  no `--as`. The request is refused whole and is granted with `--as` by the
  ordinary rules. `permission:revoke` and every other command still require
  `--as`.
- Three tests: the grant with no `--as` when nobody holds the action, its refusal
  when a group or a person holds it, and its refusal for an action outside the
  catalogue.

## [0.13.2] - 2026-11-20

### Fixed

- The summary shown before a bulk write no longer answers 500. Both the group's
  summary (`POST /groups/{id}/summary`, for permissions and for members) and the
  person's (`POST /users/{id}/summary`) draw a confirmation form with `@csrf`,
  and `SummaryPageData`, being a fragment that embeds no page chrome, had no
  `CSRFToken() string`, so the view failed with "@csrf needs the page data to
  provide the token". `SummaryPageData` now answers it with the token the
  middleware issued for the request. The token is not a field of the values a
  client that draws for itself receives; that answer already carries it beside
  them.
- Two sentences of the published views were fixed English in every language:
  the word beside each member's checkbox on the group screen ("keep") and the
  example in the slug field of the new-group form ("editors"). They now read the
  catalogue lines `control.keep` and `control.slug_placeholder`, added in `en`
  and `pt-BR`.

### Added

- A test that serves both summaries behind the CSRF middleware and a test that
  holds every published view with a form to page data that provides the token.

## [0.13.1] - 2026-11-15

### Changed

- Requires hesape v0.109.0, framework v0.71.0 and Kyse v0.53.1.

## [0.13.0] - 2026-11-15

### Changed

- The published group, user and matrix summary views write their attributes the
  way YPY reads them (`ypy-put`, `ypy-post`, `ypy-target`, `ypy-swap`).
- `Labels.TableLines` fills `RowsOne` and `RowsMany`, the footer in the singular
  and the plural, from the new catalogue lines `table.rows_one` and
  `table.rows_many` in `en` and `pt-BR`. The published list views keep the
  counted sentence ("3 people.") as the footer of both forms. Requires Kyse
  v0.53.0 or later.

## [0.12.0] - 2026-11-14

### Added

- `Config.AccountName`, an optional read of the name of the person signed in.
  `view.New` leaves `UserName` empty because a subject carries an identifier and
  not a display name, so a layout that draws the account at the foot of its menu
  drew a placeholder on every screen of this module (a question mark where the
  administrator's name should be). With the read configured, each screen's page
  carries the name it answers for the subject of the session, and only for a
  subject that is signed in. With it nil nothing changes.

## [0.11.1] - 2026-11-03

### Fixed

- Deleting a group no longer asks with the browser's own confirm box. The group
  screen's delete button opened the confirm attribute, which the old library
  turns into `window.confirm`. The published `groups/show.kyse.go` now draws a Kyse
  `Dialog`, centred over the page, opened by a `DialogTrigger`; the confirm
  button posts the `DELETE` as `_method`, the same address the request of
  the old library went to.

### Added

- `permission.control.delete` and `permission.control.cancel`, in English and
  Portuguese: the words on the two buttons of that dialog.

## [0.11.0] - 2026-11-01

### Changed

- The groups list is a Kyse data table, as the people list and the grid are: the
  panel's own sentences, a footer that counts the groups with the noun in the
  right form where the page holds the whole list, an empty result that names the
  search, the header menu and the columns menu, and a row that leads to its
  group. The search form and the cursor link stay as they were, so the
  addresses are the same.

### Added

- `GroupsPageData.Cursor`: the cursor the page was read from, empty on the first
  page, which is how the view knows the page holds the whole list.
- `permission.groups.none_found` and `permission.groups.none_found_message`, in
  English and Portuguese.

## [0.10.0] - 2026-10-31

### Fixed

- The footer count that `v0.9.0` set on the people list and on the grid was
  never drawn: Kyse draws the footer of a data table only where the size of the
  whole list is known, and a cursor page knows none. The first page with no page
  after it holds the whole list, and now hands the table a counted page, so
  "2 people." is drawn there; a page of a longer list says no total, because it
  has none.

### Added

- `MembersPageData.Cursor` and `MatrixPageData.Cursor`: the cursor the page was
  read from, empty on the first page, which is how a view knows the page holds
  the whole list.

### Removed

- `Labels.Footer`, added in `v0.9.0` the same day and used by no view that was
  ever drawn: it counted a page that was not the last with "more on the next
  page", which no footer could show. `Labels.Count` is what the views use, and
  `permission.table.more_pages` goes with it.

## [0.9.0] - 2026-10-31

### Added

- `Labels.TableLines`, `Labels.Count` and `Labels.Footer`: the sentences of a
  data table in the locale of the request (`permission.table.*`), a number with
  its noun in the form that agrees with it (`permission.entity.*`: "1 person",
  "2 people"), and the footer of a table that says when the page is not the last.
  An application that wants other words writes the same keys in its own
  catalogue, as for every other line of the panel.

### Changed

- The people list (`users/index`) and the groups-against-permissions grid
  (`matrix/index`) have the finish every list of a Kyse application has: the
  panel's own sentences for the search placeholder, the pager and the columns
  menu instead of Kyse's English, a footer that counts what the page holds with
  the right plural, an empty result that names who was looked for ("No person
  found.") apart from the empty state of a panel with nobody in it, the header
  menu, and an identifying cell that carries `data-row-link` so a script that
  follows it makes the whole row lead to its record. The headers of the people,
  the person, the groups, the group and the catalogue pages wrap on a narrow
  screen, as the matrix's already did.
- Require Kyse `v0.46.0` (Hesape `v0.89.2` with it): the views set `Lines` and
  `HeaderMenu`, which Kyse draws from `v0.45.0`.
- The suite compiles the published views in a project of its own with the view
  compiler of `aru@v0.81.3` and no longer skips when nobody built them first.

## [0.8.1] - 2026-10-31

### Fixed

- `Module.Roles` mounted twice on one request -- once for every route and again
  behind a route group, as an application does -- read the tenant's version
  token and resolved the subject twice. The second mount now reuses the answer
  of the first for the same person and tenant. The answer is kept on the
  request's context and dies with it: the next request reads the token as
  before, so a revocation holds on the next request.

## [0.8.0] - 2026-10-25

### Changed

- Require Go `1.26.10`, the release that fixes the standard library
  vulnerabilities a module built on the Arandu kernel reaches (CVE-2026-111943
  in crypto/x509 and the net/http HTTP/2 and CONNECT fixes); the manifest floor
  is `framework = ">= 0.66"`.

## [0.7.1] - 2026-10-23

### Fixed

- The release workflow tests the tag archive over PostgreSQL, as CI does. The
  conformance suite added in `v0.7.0` refuses to skip without a database when
  `CI` is set, so the `v0.7.0` release stopped before publishing its notes; the
  module version itself is unchanged and `v0.7.1` carries the same code.

## [0.7.0] - 2026-10-23

### Added

- `github.com/hyz-is/arandu-permission/conformance`: `Permissions(t, open)`, the
  kit an application calls from `tests/Conformance`. It signs in for real and
  proves that a group's actions reach the application's guard only inside its
  organization, that nobody grants what they do not hold or puts themselves in
  a group, that a revocation holds on the next request, and that every screen
  refuses a reader without a Grant.

### Changed

- Require Framework `v0.64.0` and Hesape `v0.84.1`; the manifest floor is
  `framework = ">= 0.64"`.
- The four policies implement `auth.Writes`, so a Grant issued for
  `permission.view`, `permission.list` or `permission.resolve` cannot write.
- CI runs the suite against PostgreSQL through `ARANDU_TEST_DATABASE_URL`.

## [0.6.0] - 2026-10-19

### Added

- The migration `20261019_0003_widen_permission_time_precision`: the groups
  table's `created_at` and `updated_at`, which an earlier framework default
  created in whole seconds -- PostgreSQL rounds a value to the second there,
  MySQL truncates it -- are raised to microseconds through Hesape's
  `migrations.WidenTimePrecision`. A column already in microseconds is left
  alone, SQLite has nothing to widen, and the rollback keeps the columns wide.

### Changed

- Require Framework `v0.58.0` and Hesape `v0.69.0`, whose schema declares a
  date-time column in microseconds by default; the SQLite connector stays at
  `v0.11.0`, and the PostgreSQL connector `v0.11.0` is required by the suite
  only. `arandu.mod.toml` declares `framework = ">= 0.58"`.

## [0.5.5] - 2026-10-09

### Changed

- Require Framework `v0.56.0`, Hesape `v0.54.0` and Kyse `v0.34.1`; the SQLite
  connector stays at `v0.11.0`. `arandu.mod.toml` declares
  `framework = ">= 0.56"`. Routes, migrations, actions, policy decisions,
  tenant scoping and the published views are unchanged.

### Fixed

- The brand on the screens reads the application's `APP_NAME`, which the
  Application puts on every request and `view.New` reads. It was drawn empty:
  the module never knew the name, and still takes none.

## [0.5.4] - 2026-10-09

### Fixed

- The layout links around the screens are filled. The brand, sign-in,
  sign-out and register links come from the routes the application named
  `home`, `auth.login`, `auth.logout` and `auth.register`, as on the
  application's own screens, instead of being drawn as `href=""`. A signed-in
  administrator was offered a Sign out link with nowhere to go. A route the
  application did not register draws no link.
- The forms carry the CSRF token `middleware.CSRFProtect` issued for the
  request. The screens issued their own from the session id with the issuer
  handed to `New`, so they worked only while the application kept that issuer
  in step with the one the middleware checks against. The page is now built
  with `view.New`.
- The screens carry the messages and the typed input of a rejected attempt
  from the flash, which `view.New` reads.

### Deprecated

- The `csrf` argument of `New`. It is no longer read, and `New` no longer
  refuses `nil`.

## [0.5.3] - 2026-10-09

### Changed

- Require Framework `v0.55.1`, Hesape `v0.52.0` and Kyse `v0.33.0`; the SQLite
  connector stays at `v0.11.0`. `arandu.mod.toml` declares
  `framework = ">= 0.55"`. Routes, migrations, actions, policy decisions, tenant
  scoping and the published views are unchanged.

## [0.5.2] - 2026-10-09

### Changed

- The `permission-package` skill carries `audience: app` under `metadata` in its
  frontmatter, which is what `aru skills:sync` reads to copy it into an
  application whose `go.mod` requires this package. No other skill is marked.

## [0.5.1] - 2026-10-04

### Fixed

- `GroupQuery` gains `GetQuery`, the statement under the query, so a consumer
  can lock a group row (`GetQuery().LockForUpdate()`) as it could through the
  generic builder of v0.4.2. Without it the only way in was `Base()`, which
  `aru doctor` refuses outside the package that declares the entity.

## [0.5.0] - 2026-10-03

### Changed

- **Breaking.** `Group`, `GroupAction`, `GroupUser`, `UserAction` and `Version`
  embed the non-generic `model.Model` of Hesape `v0.47.0`, and each table is
  declared once in `model.go`. The fields and methods `model.Model[T]` promoted
  onto them are gone; `Exists` and `WasRecentlyCreated` are methods.
- **Breaking.** `Groups`, `GroupActions`, `GroupUsers`, `UserActions` and
  `Versions` are generated beside `model.go` and return the concrete
  `*GroupQuery`, `*GroupActionQuery`, `*GroupUserQuery`, `*UserActionQuery` and
  `*VersionQuery`, taking a `model.DB`. `Get` returns `GroupCollection` and its
  siblings, and `New` replaces `NewInstance(nil, false)`.
- **Breaking.** The struct `ListGroups` and `ViewMatrix` take is
  `GroupListQuery`, with the same fields: `GroupQuery` is the generated query on
  the groups table.
- Require Hesape `v0.48.0`, Framework `v0.50.2` and the SQLite connector
  `v0.11.0`; `arandu.mod.toml` declares `framework = ">= 0.50"`. Routes,
  migrations, actions, policy decisions and tenant scoping are unchanged.

### Fixed

Carried from v0.4.3, which was prepared and never tagged:


- Render the permission-member group filter through the native Kyse Select component instead of placing a template directive inside an HTML option attribute.
- Keep the published permission views compatible with the strict CSP/client-directive contract used by Arandu applications.

## [0.4.2] - 2026-09-18

### Fixed

- Render both the permissions matrix and the permission-member listing through the native Kyse DataTable instead of hand-written HTML tables.
- Search permission members by identifier inside the module QueryBuilder while preserving cursor pagination across group memberships and direct grants.
- Consume Kyse v0.29.4 so DataTable search and facets share one native GET form, preserve caller query parameters and work without JavaScript.
- Make permission administration pages use a bounded responsive content container rather than stretching against the viewport edges.
- Add localized labels for the native matrix column chooser; application-owned action labels remain overridable through Config.Translator.


## [0.4.1] - 2026-09-17

### Fixed

- Pin Framework v0.47.1, Hesape v0.41.1 and Kyse v0.29.1 so consumers receive the corrected native UI initialization.
- Run the existing CI checks on develop before promoting to main.
- Keep the package APIs, authorization decisions and tenant isolation unchanged.

## [0.3.0] - 2026-09-07

### Fixed

- The resolved permissions go into `Subject.Actions`, not `Subject.Roles`. A
  role is what somebody is; an action is what they may do. This package wrote
  the flat list of actions into `Roles` because that was the only field
  `auth.Subject` had -- and from the moment its middleware ran, every policy in
  the application asking `HasRole("admin")` answered false. Both sides were
  `[]string`, so nothing in the build said a word, and what the application saw
  was administrators losing everything. Reported by the Corujão.ai team against
  144 `HasRole` calls in 30 policies. Hesape `v0.28.0` adds `Subject.Actions`
  and `Subject.Can`; this fills the first and asks the second.
- An action declared by both this package and the application is refused rather
  than deduplicated. The guide says to splice the two lists, so a repeat of one
  of this package's actions means the application chose the same slug -- and the
  two are not the same authorization: this package's `permission.create` opens
  the screen that administers groups, and an application's governs whatever its
  own policy reads. They collapsed into one entry, silently, and granting either
  granted both. `NewCatalogue` now names the action and says that renaming one
  is a decision only whoever wrote both lists can take. A repeat of the
  application's own action is still free.

### Changed

- `Effective.Roles() []string` is `Effective.Actions() []security.Action`.
- `Resolution.Roles []string` is `Resolution.Actions []security.Action`.
- `(*Resolver).Resolve` answers `[]security.Action`.
- The minimum Hesape version is now `v0.28.0`.

## [0.2.3] - 2026-09-06

### Added

- Three tests that hold the two release files against the code: an action
  declared in `policy.go` and a migration declared in `module.go` have to be
  named under a version heading rather than under `[Unreleased]`, and the two
  files have to describe the same set of versions.

### Fixed

- `v0.2.1` and `v0.2.2` are recorded. Both went out with no entry in either
  file, and `currentVersion` in the release test still named `0.2.0`, so the
  test that exists to hold the two files to the release being prepared was
  holding them to a release two tags old.

## [0.2.2] - 2026-09-05

### Fixed

- The archive carries the view sources rather than what the compiler writes
  beside them. The view compiler decides by the existence of `resources/views`:
  without it, it treats the module as a component library and writes the
  compiled Go next to the source, so running the build the guides ask for put
  compiled views into the archive -- published over a page the project had
  already generated. The embed pattern names the extension now, and the output
  is ignored.

## [0.2.1] - 2026-09-05

### Fixed

- The published module carries its view sources. They were kept at
  `resources/views/vendor/permission/`, which is the address an application
  looks for them at, and `go mod` drops every path with a segment named
  `vendor` when it packs a module, at any depth -- so the files were in the
  repository and absent from what anybody downloads, and an import failed on the
  embed on a tree where every gate here was green. The archive keeps them under
  `resources/publish/` and the publication carries where they come from and
  where they go, so they still land at the same addresses.

### Added

- A gate that refuses a published view no handler draws.

## [0.2.0] - 2026-09-05

Parity with what the reference administers, ported as effect rather than as
form. Nothing was removed: an application on v0.1.0 compiles against this
unchanged, and `aru migrate` is the one step that is not optional.

### Added

- A permission given to one person in their own right, outside every group —
  what the reference calls an extra permission. `UserAction`, `UserActions`,
  `UserActionPolicy`, and `DirectActionsOf`, `PreviewDirectActions` and
  `SetDirectActions` on the service, with a screen and two routes. It is the
  same action from the same closed catalogue, resolved into the same set, and
  `UserActionPolicy` refuses the two moves that matter: handing out what you do
  not hold, and handing anything to yourself.
- `Catalogue.Match`: a selector naming many permissions at once —
  `invoice.*`, `*.delete`, `invoice.create,update`. It is read where it is
  written and never stored, so what lands in a row is always a concrete action
  the catalogue holds. A selector that names nothing is `ErrNoMatch`.
- `PermissionService.Bootstrap` and `BootstrapRequest`: the first group of a
  tenant, refused as soon as there is one. It replaces the subject a seed used
  to build by hand, which had no such check and stayed runnable forever.
- `Event`, `EventKind`, `Listener` and `Config.Listeners`: seven kinds covering
  every write that could change a decision, each dispatched after the write has
  committed.
- `(*Module).Require`: a route guard that refuses and never admits. There is no
  counterpart taking group names, and the omission is deliberate.
- `(*Module).Commands`: eight commands over the same use cases — `show`,
  `create-group`, `grant`, `revoke`, `assign`, `unassign`, `give` and
  `cache-reset`. Each takes `--as`, and what that person may do is read out of
  the database rather than asserted by whoever typed the command.
- `PermissionService.Refresh`, which moves the tenant's token so every process
  re-reads. It is what the reference's cache reset becomes where there is no
  shared cache to clear.
- A catalogue of sentences in English and Brazilian Portuguese, embedded rather
  than published. `Labels`, `(*Module).Labels`, `Lines`, `Locales`,
  `TranslationGroup`, `ActionKeyPrefix`, `DomainKeyPrefix`. The label of an
  action is derived from the action and resolved when the page is drawn; one
  nobody has written a sentence for reads as its identifier.
- A listing of the people this panel has written a row about, with the group it
  is narrowed by: `MemberRef`, `MemberQuery`, `MemberPage`, `ListMembers`, the
  `/users` route and a seventh view. It is not a list of the application's users
  and cannot be — this package does not own that table.
- `(*Module).Service`, so a seed, a migration or a job reaches the same
  authorized use cases a screen calls.
- `permission.grant_direct` and `permission.revoke_direct`, in `Actions()`.
- `ErrNoMatch`, `ErrTooMany`, `ErrInvalidMember` and `ErrBootstrapped`, each
  answered with its own status. The first two used to be unnamed errors, so a
  client that sent one member too many was told the server had failed.
- One migration, `20260905_0002_create_permission_user_actions`.
- A runnable example: `go run -tags example ./example`.

### Changed

- `NewPermissionService` takes variadic listeners. Existing calls compile
  unchanged.
- `EffectiveGrant` gained `Direct` and `Effective` gained `Direct`, so a screen
  can say that a permission came from nobody's group.
- `SummaryPageData` gained `Target`, and every page carries `Labels`.
- The published views read their sentences from the catalogue instead of
  carrying English in the markup.

### Notes

- There is still no permissions table and still no way to make one. Two sources
  now reach a person, and they meet in the same resolved set before anything
  decides anything.

## [0.1.0] - 2026-09-05

The first release. It administers who may do what, and decides nothing.

### Added

- `Group`, `GroupAction`, `GroupUser` and `Version`, with `Groups`,
  `GroupActions`, `GroupUsers` and `Versions` as the configured, tenant-scoped
  models over the four tables this package owns.
- `Catalogue` and `NewCatalogue`: the closed set of actions a group may carry,
  built from what the application's own code declares and handed to `New` as
  `Config.Actions`. A write naming anything outside it is refused, which is what
  keeps a screen from inventing a permission no rule reads.
- `GroupPolicy`, `ActionPolicy` and `MembershipPolicy`. Each answers about one
  entity, and between them they hold the three refusals that matter: a record of
  another tenant, granting an action the subject does not hold, and putting
  oneself into a group. The actions they answer about are `PermissionView`,
  `PermissionList`, `PermissionCreate`, `PermissionUpdate`, `PermissionDelete`,
  `PermissionGrant`, `PermissionRevoke`, `PermissionAssign`,
  `PermissionUnassign`, `PermissionGrantDirect`, `PermissionRevokeDirect` and
  `PermissionResolve`. Administering a permission is split from holding it:
  somebody who may list groups is not thereby somebody who may grant an action
  to one, and granting an action to a person directly is a separate decision
  from granting it to a group they belong to.
- `20260905_0001_create_permission_tables` and
  `20260905_0002_create_permission_user_actions`.
- `PermissionService`, the one owner of the database handle. Every use case
  authorizes before it reaches a model, and the tenant of every row it writes
  comes from the Grant.
- `(*Module).Roles`, the middleware that fills in what the acting subject may
  do. It reads the tenant's version token on every request and re-reads the
  memberships only when the token changed, so a revoked permission cannot be
  served from a remembered answer.
- `Actions`, this package's own actions, for an application to splice into its
  catalogue.
- Six published views: the group listing, one group, the catalogue by domain,
  the group-by-permission matrix, the summary a bulk change is approved from,
  and one person's effective permissions with the group each of them comes from.
- One migration, `20260905_0001_create_permission_tables`, creating
  `permission_groups`, `permission_group_actions`, `permission_group_users` and
  `permission_versions`.

### Notes

- The minimum Framework version is `v0.46.0`, with Hesape `v0.25.1`.
- There is no permissions table and no way to make one. A row here links a group
  to a permission that already exists because some policy in Go reads it.

[Unreleased]: https://github.com/hyz-is/arandu-permission/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/hyz-is/arandu-permission/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/hyz-is/arandu-permission/releases/tag/v0.1.0
