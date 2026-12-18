# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres
to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

All releases can be found on https://code.vikunja.io/vikunja/releases.

## [2.9.1] - 2026-12-18

### Bug Fixes

* *(build)* Give each parallel upx run its own output file

### Dependencies

* *(deps)* Update dependency vue-i18n to v11.5.1 (#4794)

## [2.9.0] - 2026-12-18

### Bug Fixes

* *(api)* Honour service.enableuserdeletion on v2 deletion routes
* *(api-v2)* Honour ?format=markdown on PATCH
* *(api/v2)* Hash the response body for read ETags
* *(assignees)* Preload project members when the input itself gets focus
* *(attachments)* Show 1024 of a unit as one of the next unit (#4420)
* *(attachments)* Hide internal upload error text
* *(attachments)* Use inert download types and restrict editor image sources
* *(audit)* Cap the request path stored in admin access denied entries
* *(audit)* Cap the client-chosen request id in audit entries
* *(auth)* Validate password before Enter submission
* *(auth)* Require a password model in every form
* *(auth)* Stop email confirm link looping for signed-in users (#4463)
* *(auth)* Ignore cancelled user refreshes when the API changes
* *(auth)* Refuse cookie token refresh from wildcard-port CORS origins
* *(auth)* Revoke reset and pending email tokens on credential changes
* *(auth)* Rotate pending authenticators and enforce one per user
* *(auth)* Return consistent login errors for inactive accounts
* *(auth)* Honor the local login setting for password authentication
* *(auth)* Match external issuer and subject exactly across database collations
* *(avatar)* Require 200 and cap the gravatar response size
* *(bots)* Reserve locked status for administrators
* *(caldav)* Ignore a saved filter's sort when only its newest update is asked for
* *(caldav)* Accept request bodies declaring an ASCII-compatible encoding
* *(caldav)* Create a task under its body's UID when the URL names nothing
* *(caldav)* Keep the stored title when an update has no SUMMARY
* *(caldav)* Answer a missing calendar like an unreadable one
* *(caldav)* Derive task ETags from the rendered VTODO
* *(caldav)* Export a VTODO's end as DURATION instead of DTEND
* *(caldav)* Stop unescaping VTODO descriptions twice
* *(caldav)* Keep escaped commas inside a CATEGORIES value
* *(caldav)* Render RELATED-TO lines in a stable order
* *(caldav)* Answer each task once in calendar-multiget
* *(caldav)* Answer supported-report-set on calendars
* *(caldav)* Answer current-user-privilege-set on calendars
* *(caldav)* Bound token issuance and login comparisons
* *(ci)* Describe PR head commit in preview builds
* *(ci)* Skip closed PRs when setting turn labels
* *(ci)* Check out the approved PR head sha in preview workflow
* *(ci)* Keep fetching the PR ref and verify the approved sha
* *(ci)* Ignore future-dated commits in review turn label
* *(ci)* Pin mage version in release workflow
* *(config)* Zero-pad a configured overdue reminder time to HH:MM
* *(cron)* Recover panicking jobs and report them to Sentry
* *(datepicker)* Scroll quick select instead of growing the popup
* *(db)* Restore empty string values as null for nullable unique columns (#4389)
* *(db)* Reserve the SQLite writer before CRUD permission checks
* *(db)* Panic instead of exiting when a transaction cannot begin
* *(desktop)* Sign and notarize macOS builds
* *(desktop)* Update electron-builder to 26.18.0
* *(desktop)* Validate the quick entry shortcut before registering it
* *(dev)* Verify scalar bundle checksum before writing
* *(doctor)* Share the single-connection database ping with health checks
* *(dropdown)* Style slotted dividers with the theme border color
* *(dropdown)* Keep the surrounding dialog open when Escape closes the menu
* *(dump)* Preserve NULL values in database dumps
* *(editor)* Show code copy buttons only in preview mode
* *(editor)* Let the slash and emoji menus handle Escape before discarding the edit
* *(editor)* Defer preview editing controls
* *(editor)* Convert typed markdown links into links
* *(editor)* Make bare URLs in existing task content clickable (#4660)
* *(editor)* Enforce safe link relationships on parse and render
* *(events)* Cap concurrent handlers at 30% of the database pool
* *(files)* Enforce byte-accurate upload and body limits
* *(filters)* Apply stored search text of saved filters
* *(filters)* Remove duplicate focus ring on filter input editor
* *(filters)* Use filter-specific placeholders for label and assignee inputs
* *(filters)* Open date picker on click with prosemirror-view 1.43+
* *(filters)* Discard stale autocomplete results after edits
* *(filters)* Cap expanded size of bucket_id replacements
* *(filters)* Reject empty filter buckets combined with or
* *(frontend)* Keep message text readable inside modals
* *(frontend)* Respect a view's include subprojects setting in gantt
* *(frontend)* Don't move a task to the project of the task row it is dropped on
* *(frontend)* Keep the list view's drag group stable so tasks can be reordered in dev
* *(frontend)* Say reload in the update notification (#4384)
* *(frontend)* Use border-block-end where border-bottom was intended (#4293)
* *(frontend)* Show new api token in a code element
* *(frontend)* Show new caldav token in a code element
* *(frontend)* Render the saved filter icon like other sidebar icons (#4488)
* *(frontend)* Stop the project card title clamp from clipping its shadow and descenders
* *(frontend)* Pick the project card text tone from the background, independent of the theme
* *(frontend)* Derive next kanban bucket page from loaded tasks
* *(frontend)* Load more tasks into kanban buckets that cannot scroll
* *(frontend)* Offer the migration form again when a failed attempt imported nothing
* *(frontend)* Keep view filters while a task modal is open
* *(frontend)* Replace removed useNow interval option with scheduler
* *(frontend)* Pass story layout width as number for histoire beta.2
* *(frontend)* Hide project navigation and attachments in task prints
* *(frontend)* Move sidebar drag handle out of the project link
* *(frontend)* Keep sidebar drag handle clickable and aligned in RTL
* *(frontend)* Detach native dragend before a list unmounts
* *(frontend)* Require a non-Shift modifier when recording the quick entry shortcut
* *(frontend)* Show OpenID callback error text only when state matches
* *(frontend)* Return home after removing your own share
* *(gantt)* Bars drawn one day late after a DST fall-back (#4359)
* *(health)* Ping the database without reserving a second connection
* *(import)* Bound CSV records before parsing and cap retained fields
* *(import)* Limit buckets per destination view
* *(import)* Enforce remaining storage while spooling Trello and Todoist files
* *(import)* Spool project backgrounds within the storage budget
* *(kanban)* Stop bucket search leaking into other filter buckets
* *(kanban)* Fill bucket task count on list endpoint with expand=count
* *(kanban)* Toggle completion when Cmd-clicking a task title
* *(kanban)* Reject sidebar projects dropped into task lists
* *(kanban)* Put a repeating task in the fallback bucket when it had none
* *(kanban)* Fill details for tasks shown in several filter buckets
* *(kanban)* Apply each filter bucket's own include-nulls setting
* *(kanban)* Swap bucket filters when the request includes nulls
* *(kanban)* Apply the bucket search on single-bucket loads
* *(labels)* Autocomplete existing labels on Enter (#4415)
* *(labels)* Reject labels without an existing id in bulk replace
* *(labels)* Return the stored labels after an update
* *(license)* Cap the license server response size
* *(lint)* Disable new stylelint 18 rules in vue files
* *(mage)* Allow the e2e frontend origin to refresh sessions
* *(mcp)* Use documented filters in plan-my-day
* *(mcp)* Hide bucket_id from task update tools and point to task_bucket_update
* *(metrics)* Share one registry across event and HTTP startup
* *(migration)* Skip task relation index when relation_kind is TEXT on mysql
* *(migration)* Zero-pad stored overdue tasks reminder times
* *(migration)* Read migration status without a transaction
* *(migration)* Keep the mapped project name for single-project csv imports
* *(migration)* Don't set an attachment as cover when the import has none
* *(migration)* Keep trello attachments on disk instead of in memory
* *(migration)* Keep todoist attachments on disk instead of in memory
* *(migration)* Don't set an empty trello attachment as cover
* *(migration)* Restore imported kanban bucket references after view creation
* *(migration)* Authenticate Todoist attachment downloads
* *(migration)* Linkify bare URLs in WeKan imports
* *(migration)* Linkify bare URLs in Trello imports
* *(migration)* Linkify bare URLs in Kaneo imports
* *(migration)* Import Microsoft To Do due dates on the intended day
* *(migration)* Place Microsoft To Do due dates in the user's timezone
* *(migration)* Read the user's timezone from the DB for To Do imports
* *(migration)* Keep a failing failure report from re-running the import
* *(migration)* Retry incomplete Microsoft To Do pages
* *(migration)* Retry Todoist snapshot and page reads
* *(migration)* Retry Planka reads within the import budget
* *(migration)* Share the retry limit across Kaneo JSON reads
* *(migration)* Retry individual Trello pages and attachment metadata
* *(migration)* Delete shares and invite links of deleted teams
* *(migration)* Stop todoist pagination on repeated cursor or page cap
* *(migration)* Preserve shared attachments across export and import
* *(migration)* Update only the cover column when importing attachments
* *(migration)* Disable stale project webhooks after access loss
* *(migration)* Show the error in the migration failed mail
* *(modal)* Ignore cancel events bubbling up from inside the dialog
* *(models)* Keep subproject task positions when recalculating a view
* *(models)* Close and stream attachment files when duplicating
* *(models)* Require access to configured webhook projects
* *(models)* Delete webhooks with their owner's account
* *(multiselect)* Keep search results out of the tab order
* *(multiselect)* Stop Enter from submitting the surrounding form while results are open
* *(multiselect)* Position search results with floating-ui
* *(multiselect)* Stop animating input width on first selection
* *(navigation)* Highlight trash on both tabs
* *(openid)* Do not exit the process when a required provider is down on a request
* *(popup)* Slide popup over its anchor when neither side fits
* *(previews)* Fit attachments within a bounded portrait height
* *(projects)* Order project list by id after position so pages don't skip projects
* *(projects)* Resolve identifiers only among projects the caller can read
* *(projects)* Deny deletion and archive changes through share links
* *(pwa)* Isolate API requests and clear runtime responses on upgrade and logout
* *(quick-add)* Ignore trailing whitespace after ordinal dates
* *(quick-add-magic)* Don't cut a longer label out of the title (#4414)
* *(quick-add-magic)* Parse repeat words in any case (#4399)
* *(quick-add-magic)* Only match date words that end the word (#4400)
* *(quick-add-magic)* Remove the matched repeat period, not an earlier word (#4422)
* *(reminders)* Don't let read-only users open the reminder editor
* *(reminders)* Use the regular date picker for date and time reminders
* *(reminders)* Use the user's local date for overdue reminder time
* *(renovate)* Match the dep type of pnpm-workspace.yaml overrides
* *(renovate)* Block major bumps of scoped overrides again
* *(renovate)* Update digests monthly again
* *(renovate)* Open the whole weekly batch on monday
* *(restore)* Derive json columns from registered tables
* *(restore)* Only reset id sequences of tables with a serial id
* *(richtext)* Only write valid usernames as raw mention markdown
* *(richtext)* Resolve mentions only for users with project access
* *(richtext)* Bound request Markdown and reject excessive nesting
* *(routes)* Let service.trustedproxies narrow proxy trust
* *(search)* Match short words exactly on ParadeDB
* *(search)* Prefix-match short words on ParadeDB
* *(security)* Disable MPTCP in the OpenRC service
* *(sentry)* Strip invite fragment from streamed navigation spans
* *(sentry)* Keep v10 data collection defaults
* *(sentry)* Filter detached node exceptions on translated pages
* *(sentry)* Redact share credentials in paths and fragments
* *(sentry)* Redact OAuth callback codes, state and tokens
* *(sentry)* Stop recording session replays
* *(sessions)* Delete pending OAuth codes when revoking all sessions
* *(settings)* Show chosen quick add default reminders
* *(shares)* Require project admin and scope reads by project
* *(task)* Save the task color once it is picked, not while dragging (#4648)
* *(task)* Patch only the title or description when saving them
* *(task)* Stop detail view saves from reverting an in-flight title or description
* *(task)* Return related tasks in a fixed order
* *(task)* Return the stored reminders after an update
* *(task-detail)* Align spacing, hover and focus styles across sidebar controls
* *(task-detail)* Name the date picker buttons after their property
* *(task-detail)* Keep a cleared end date empty
* *(task-heading)* Keep save status from squeezing the title
* *(tasks)* Don't reorder tasks in a list that includes subprojects
* *(tasks)* Create subtasks from tab-indented lists (#4419)
* *(tasks)* Stop tagging task assignees read-only
* *(tasks)* Do not echo unstored relations on task creation
* *(tasks)* Return the stored bucket instead of echoing bucket_id on update
* *(tasks)* Bump updated timestamps in the request transaction
* *(tasks)* Cap bulk task updates at 250 tasks
* *(tasks)* Move the bulk selection conflict to error code 4045
* *(tasks)* Restore recurring schedule when undoing completion
* *(tasks)* Use the same completion and undo on Kanban and related tasks
* *(teams)* Delete shares and invite links of empty sso teams
* *(teams)* Only clean up empty teams that have an external id
* *(test)* Keep generated ids clear of fixed test ids on MySQL
* *(tokens)* Check expansion scopes across query key casing
* *(user)* Vertically center avatar and name
* *(user)* Keep caller's FrontendSettings decoded after UpdateUser
* *(user)* Only list own bots with project access in project user search
* *(user)* Compare token cleanup cutoff in UTC
* *(user)* Invalidate previous password reset tokens on request
* *(user)* Invalidate previous account deletion tokens on request
* *(user)* Keep a disabled account disabled on lockout and password reset
* *(user)* Stop UpdateUser from writing the status column
* *(user)* Return the authenticated user's own email on GET /user
* *(users)* Respect email discovery in project searches
* *(users)* Bound display names and decode only the initial for avatars
* *(veans)* Report the task and finished steps when create or update fails midway
* *(veans)* Treat scrapped tasks as not done
* *(veans)* Make claim idempotent
* *(veans)* Keep e2e runs out of the macOS keychain
* *(veans)* Cap server-driven list pagination
* *(veans)* Strip control characters from project titles in the picker
* *(veans)* Sanitize config- and server-derived values in prime prompt
* *(views)* Keep saved sort when re-opening the current project
* *(webhooks)* Load the event project as the webhook creator
* *(webhooks)* Check account and bot owner status before dispatch
* Default the overdue tasks reminder time to 09:00 ([aa67395](aa67395684ea25016c16b6677b8c26c3913ca2d8))

### Dependencies

* *(deps)* Update postgres:18 docker digest to e3d24f6
* *(deps)* Update dependency @intlify/shared@<11.4.14 to v11.4.18
* *(deps)* Update dependency ip-address to v10.7.6
* *(deps)* Update dependency basic-ftp to v6.2.6
* *(deps)* Update module github.com/wneessen/go-mail to v0.8.2
* *(deps)* Update module golang.org/x/crypto to v0.59.0 [security]
* *(deps)* Update dependency @intlify/shared@<11.4.14 to v11.4.19
* *(deps)* Update postgres:18 docker digest to 2ea8630
* *(deps)* Bump go.opentelemetry.io/otel/trace from 1.42.0 to 1.47.0
* *(deps)* Bump go-sdk to main for the MCP skills extension
* *(deps)* Update docker/dockerfile:1 docker digest to 572cebb
* *(deps)* Replace dependency @tsconfig/node24 with @tsconfig/node26 (#4507)
* *(deps)* Update dependency ws to v8.23.0 [security]
* *(deps)* Update node.js to v26.14.0
* *(deps)* Update github-actions
* *(deps)* Update dependency tar to v8 [security]
* *(deps)* Update dependency @intlify/shared@<11.4.14 to v11.4.22 [security]
* *(deps)* Update dependency dompurify to v3.5.0 [security]
* *(deps)* Bump terser from 5.51.2 to 5.51.4 in /frontend
* *(deps)* Bump cross-spawn from 7.0.6 to 7.1.2 in /desktop
* *(deps)* Update dependency minimatch to v11.0.8 [security]
* *(deps)* Update dependency vue-i18n to v11.4.22 [security]
* *(deps)* Update go-oidc to v3.22.0 and go-jose to v4.1.9
* *(deps)* Update dependency minimatch to v11.0.10 [security]
* *(deps)* Update postgres:18 docker digest to 64c8b0d
* *(deps)* Update dependency @intlify/shared@<11.4.14 to v11.4.25
* *(deps)* Update dependency go to v1.27.4 (#4583)
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v11.2.9 (#4585)
* *(deps)* Update dependency nanoid to v6.0.2 (#4587)
* *(deps)* Update dependency dompurify to v3.5.1 (#4586)
* *(deps)* Update module github.com/arran4/golang-ical to v0.3.8 (#4590)
* *(deps)* Update module github.com/go-ldap/ldap/v3 to v3.4.15 (#4592)
* *(deps)* Update module github.com/coder/websocket to v1.8.16 (#4591)
* *(deps)* Update module github.com/huandu/go-clone/generic to v1.7.5 (#4593)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.53 (#4595)
* *(deps)* Update module github.com/traefik/yaegi to v0.16.3
* *(deps)* Update module github.com/labstack/echo/v5 to v5.4.7 (#4594)
* *(deps)* Update module xorm.io/xorm to v1.4.3 (#4598)
* *(deps)* Update axllent/mailpit docker tag to v1.34.1 (#4599)
* *(deps)* Update node.js to v26.14.0 (#4602)
* *(deps)* Update overrides (#4603)
* *(deps)* Update dependency @playwright/test to v1.65.2 (#4600)
* *(deps)* Update dependency @sentry/vue to v10.78.0 (#4606)
* *(deps)* Update aws-sdk-go (#4605)
* *(deps)* Update golang.org/x (#4613)
* *(deps)* Update dependency express to v5.3.0 (#4609)
* *(deps)* Update module charm.land/bubbletea/v2 to v2.2.0 (#4614)
* *(deps)* Update module github.com/jackc/pgx/v5 to v5.13.0 (#4621)
* *(deps)* Update module src.techknowlogick.com/xormigrate to v1.8.0 (#4627)
* *(deps)* Update module github.com/spf13/afero to v1.16.1 (#4625)
* *(deps)* Update module github.com/prometheus/client_golang to v1.25.0 (#4623)
* *(deps)* Update tiptap to v3.35.1 (#4628)
* *(deps)* Update dependency vue-i18n to v11.4.25 (#4589)
* *(deps)* Update dependency marked to v18.4.0 (#4610)
* *(deps)* Update pnpm to v12.26.0 (#4604)
* *(deps)* Update dependency emoji-picker-element-data to v1.9.0 (#4608)
* *(deps)* Update module github.com/adlio/trello to v1.14.0 (#4616)
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.11.0 (#4619)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.50.0 (#4618)
* *(deps)* Update module charm.land/lipgloss/v2 to v2.1.1 (#4615)
* *(deps)* Update module github.com/danielgtaylor/huma/v2 to v2.41.0 (#4617)
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.10.0 (#4622)
* *(deps)* Update module mvdan.cc/xurls/v2 to v2.7.0 (#4626)
* *(deps)* Update dependency @tanstack/vue-query to v5.108.5 (#4607)
* *(deps)* Update dependency rollup to v4.70.0 (#4601)
* *(deps)* Update dependency vue to v3.5.47 (#4588)
* *(deps)* Update dependency pinia to v4.1.0 (#4611)
* *(deps)* Update module github.com/golang-jwt/jwt/v5 to v5.4.0 (#4620)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.24.1 (#4624)
* *(deps)* Update postgres docker tag to v19
* *(deps)* Update dev-dependencies
* *(deps)* Keep typescript on 6.x
* *(deps)* Update module go.yaml.in/yaml/v3 to v4
* *(deps)* Migrate skill frontmatter parsing to go.yaml.in/yaml/v4
* *(deps)* Update vueuse to v15
* *(deps)* Update dependency @sentry/vue to v11
* *(deps)* Update module github.com/yuin/goldmark/v2 to v2.1.17 (#4597)
* *(deps)* Deny msw build script pulled in by histoire
* *(deps)* Update dependency vue-router to v5.6.1 (#4612)
* *(deps)* Lock file maintenance
* *(deps)* Update dependency vue-i18n to v11.4.29
* *(deps)* Update module github.com/labstack/echo/v5 to v5.5.0
* *(deps)* Update module charm.land/bubbletea/v2 to v2.3.0
* *(deps)* Update module github.com/arran4/golang-ical to v0.4.0
* *(deps)* Update dependency @sentry/vue to v11.26.0
* *(deps)* Update node.js to v26.15.0
* *(deps)* Update dependency @playwright/test to v1.66.0
* *(deps)* Update axllent/mailpit docker tag to v1.35.1
* *(deps)* Update golang.org/x
* *(deps)* Update tiptap to v3.35.2
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.55
* *(deps)* Update module github.com/google/jsonschema-go to v0.4.4
* *(deps)* Update dependency go to v1.27.5
* *(deps)* Update module github.com/getsentry/sentry-go to v0.50.1
* *(deps)* Update dependency marked to v18.4.1
* *(deps)* Update dependency rollup to v4.70.2
* *(deps)* Update dependency @tanstack/vue-query to v5.108.7
* *(deps)* Update softprops/action-gh-release action to v3.0.6 (#4718)
* *(deps)* Update aws-sdk-go (#4719)
* *(deps)* Update node.js to v26.15.0 (#4720)
* *(deps)* Update module golang.org/x/net to v0.65.0 (#4724)
* *(deps)* Update overrides (#4717)
* *(deps)* Update pnpm to v12.29.0 (#4721)
* *(deps)* Update dependency vue-router to v5.7.1
* *(deps)* Update dependency @sentry/vue to v11.27.0 (#4722)
* *(deps)* Update dependency vue-i18n to v11.5.0
* *(deps)* Update dev-dependencies (#4789)
* *(deps)* Update node.js to df75aad
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.27.x docker digest to b428ce1 (#4786)
* *(deps)* Update overrides (#4791)
* *(deps)* Update postgres:19 docker digest to ffa9a69 (#4788)
* *(deps)* Update github-actions (#4790)
* *(deps)* Update dependency marked to v18.4.2 (#4792)
* *(deps)* Update module github.com/zalando/go-keyring to v0.2.9 (#4796)
* *(deps)* Update module charm.land/bubbletea/v2 to v2.4.1 (#4800)
* *(deps)* Update aws-sdk-go (#4798)
* *(deps)* Update module github.com/yuin/goldmark/v2 to v2.2.0 (#4801)
* *(deps)* Update module golang.org/x/crypto to v0.62.0 (#4802)
* *(deps)* Update dependency rollup to v4.71.0 (#4797)

### Documentation

* *(ai)* Call Sentry tools directly in the sentry-triage skill (#4405)
* *(config)* Mention offline license tokens for license.key
* *(config)* Correct trustedproxies and ipextractionmethod comments
* *(config)* Describe the import storage and CSV field limits
* *(frontend)* Explain the emoji search model license
* *(search)* Note exact scoring of short words
* *(search)* Drop obsolete BM25 note for short words
* *(security)* List more recurring reports that are not vulnerabilities
* *(veans)* Shorten agent prompt and require terse task text
* *(veans)* Document --attach and attachments in prime
* *(veans)* Teach prime how to embed screenshots in comments
* Explain review status labels for contributors ([d38d0d1](d38d0d17e25e67db9a0d01712fb4afa158f9e16a))
* Document complexity budgets and suppression baseline ([cb98afd](cb98afd5f810d78aefd67bff5018b55be6774046))
* Document the mutation testing job ([e6b06ef](e6b06ef3d12c2f229a9921c204a7d10ae6805967))
* Cover frontend mutation testing ([914c0c2](914c0c293dc20ffe66a83cea0db242b0ef22ac66))
* Describe mutation groups and thresholds ([7d83fa9](7d83fa967926dfee140c1e353914f4ea7234db7d))
* Note exact CORS origin for split-port dev setups ([df001ad](df001ad2ade9ecd36b07db51fa54f44146321683))

### Features

* *(admin)* Add model action to update another user's settings
* *(admin)* Edit a user's general settings from the admin panel
* *(admin)* Show user avatar and display name in the admin user list
* *(admin)* Record changed setting names in the admin settings audit entry
* *(api)* Add v2 admin routes for user general settings
* *(api)* Include task details in time entry responses
* *(api)* Support label changes in bulk task updates
* *(api)* Add /api/v2 task reference routes
* *(api)* Add an action to enable a disabled webhook
* *(api)* Accept delete_webhooks on access removal routes
* *(api)* Accept revoke_link_shares on access removal routes
* *(api)* Accept cleanup choices on project moves
* *(api)* Accept ask_before_access_loss on project moves
* *(api)* Accept the bulk task selector on v2
* *(api)* Return the calling API token’s permissions on token checks
* *(api-tokens)* Rotate secrets in place
* *(attachments)* Collapsible section with detailed, list and gallery views
* *(attachments)* Share files when duplicating tasks and projects
* *(caldav)* Set the project color through PROPPATCH calendar-color
* *(caldav)* Answer calendar-color in collection PROPFIND
* *(caldav)* Add the replacement semantics and representation of a VTODO
* *(caldav)* Add the Calendar resource for projects, saved filters and favorites
* *(caldav)* Add GetObject, PutObject, PutCollectionObject, DeleteObject and ListObjects
* *(caldav)* Add GetCalendar, describing a calendar without loading its tasks
* *(caldav)* Add multistatus writer
* *(caldav)* Answer errors through the app's error handler
* *(caldav)* Add typed request targets
* *(caldav)* Answer OPTIONS, GET and HEAD through the domain layer
* *(caldav)* Answer PUT and DELETE through the domain layer
* *(caldav)* Add ListCalendars, GetOwner and SyncToken
* *(caldav)* Answer PROPFIND in-house from the domain layer
* *(caldav)* List a calendar's changes since a sync token through the domain layer
* *(caldav)* Add GetObjects for multiget
* *(caldav)* Answer REPORT in-house with real time-range filters
* *(caldav)* Add SetCalendarColor and the access a calendar grants
* *(caldav)* Answer PROPPATCH in-house through SetCalendarColor
* *(caldav)* Issue API tokens from CalDAV settings
* *(caldav)* Let users select token expiry
* *(caldav)* Allow naming tokens in the creation form
* *(checkbox)* Support mixed selections
* *(ci)* Include PR number in preview build version
* *(ci)* Add script deciding waiting for review/reply labels
* *(ci)* Reconcile turn labels on PR events and hourly
* *(ci)* Close PRs with canned message on close/* label
* *(cli)* Add license instance-id command
* *(color-picker)* Allow hiding the reset button
* *(config)* Add service.restrictsearchtoexternalteams setting
* *(config)* Rename the import storage quota to migration.maxuserstorage
- **BREAKING**: rename the import storage quota to migration.maxuserstorage
* *(db)* Report sustained pool exhaustion and transaction callers
* *(editor)* Add copy buttons to code blocks
* *(emoji)* Replace reaction picker with native Vue component
* *(emoji)* Load emoji data from emoji-picker-element-data package
* *(emoji)* Hide emoji the OS cannot render
* *(filters)* Add canonical simple filter queries
* *(filters)* Add simple and advanced filter editor
* *(frontend)* Offer include subprojects in list, table and gantt views
* *(frontend)* Let tasks be reordered in a list that includes subprojects
* *(frontend)* Show last change in task glance tooltip (#4385)
* *(frontend)* Sort overview tasks by priority within the same due date (#4370)
* *(frontend)* Show when a kanban card was last changed (#4386)
* *(frontend)* Show a star icon for the favorites pseudo project in the sidebar
* *(frontend)* Show a shared icon on shared projects in the sidebar and project cards
* *(frontend)* Tell from a blurhash whether a background is light
* *(frontend)* Ratchet complexity and max-depth with eslint suppressions
* *(frontend)* Add useViewRouteQuery reading the backdrop view query
* *(frontend)* Parse task refs and resolve task ids by project index
* *(frontend)* Open tasks by project identifier and index at /tasks/PROJ-12
* *(frontend)* Add local semantic search to the emoji picker
* *(frontend)* Fuse literal and semantic emoji search rankings
* *(frontend)* Add task references query module
* *(frontend)* Show task references in the task detail
* *(frontend)* Show the webhook owner
* *(frontend)* Enable disabled webhooks from the settings
* *(frontend)* Add access loss cleanup query helpers
* *(frontend)* Send cleanup choices when removing project shares
* *(frontend)* Send cleanup choices when removing team access
* *(frontend)* Show cleanup choices in the sharing dialogs
* *(frontend)* Show cleanup choices in the team dialogs
* *(frontend)* Confirm access loss before moving a project in its settings
* *(frontend)* Confirm access loss before a sidebar drag
* *(frontend)* Select every task matching a view in the task selection
* *(frontend)* Select all matching tasks from the bulk edit bar
* *(frontend)* Choose a bucket when bulk moving tasks to a project
* *(frontend)* Open project settings from the header title
* *(frontend)* Pin the create option in relation search (#4057)
* *(i18n)* Add message for bulk update task limit error
* *(license)* Verify offline license tokens
* *(license)* Log instance ID at startup
* *(lint)* Add golangci budget config and lint:budget target
* *(list)* Select tasks and bulk edit them
* *(log)* Log how each HTTP request was authenticated
* *(mage)* Add check targets for API compatibility
* *(mailer)* Add forcestarttls setting to require STARTTLS
* *(mcp)* Mark loopback requests dispatched by tool calls
* *(mcp)* Expose the current user as user_show
* *(mcp)* Serve workflow skills over the MCP skills extension
* *(mcp)* Strip read-only properties from nested input schemas
* *(mcp)* List bulk and kanban tools directly
* *(mcp)* Mention catalog, bulk and kanban tools in server instructions
* *(mcp)* Match find_action resource and action names against areas and normalized names
* *(mcp)* Hint at the do_action shape and likely action names
* *(mcp)* List accepted arguments in invalid-argument errors
* *(mcp)* Point direct calls of catalog actions to do_action
* *(mcp)* Point find_action of a direct tool to the direct call
* *(mcp)* Expose task reference upserts as a typed tool
* *(migration)* Add a file provider that spools downloads to disk
* *(migration)* Spool open bodies in SpooledFiles
* *(migration)* Import Kaneo workspaces
* *(migration)* Register the Kaneo import on API v2
* *(migration)* Add Kaneo to the migration UI
* *(migration)* Retry transient failures while reading JSON responses
* *(migration)* Add task_references table
* *(models)* Allow positioning subproject tasks in the parent project's views
* *(models)* Sort subproject tasks by their position in the parent's view
* *(models)* Look up a collection's tasks by uid through its own query
* *(models)* Look up when a collection's tasks were last updated through its own query
* *(models)* Add a set operation for a task's relations by uid
* *(models)* Add a set operation for a task's labels by title
* *(models)* Add TaskReference with URL normalization and reads
* *(models)* Upsert task references keyed by normalized URL
* *(models)* Delete task references
* *(models)* Wire task references into the task lifecycle
* *(models)* Transfer kept webhooks to the acting user
* *(models)* Disable kept webhooks the acting user cannot manage
* *(models)* Revoke link shares on access removal
* *(models)* Disable webhooks on team sync access loss
* *(models)* Clean up access lost by moving a project
* *(models)* Ask before a move removes access
* *(multiselect)* Let the results dropdown open above the input
* *(projects)* Expose whether a project is shared as is_shared
* *(projects)* Require identifiers to be unique only among accessible projects
* *(routes)* Add http_url validation tag
* *(settings)* Confirm API token rotation and copy the new secret
* *(sharing)* Require min length for link share passwords (#4772)
* *(table)* Select rows and bulk edit them
* *(task-detail)* Replace reveal-on-click sidebar with always-visible property panel
* *(task-detail)* Stack assignee avatars like the task list and spread them on hover
* *(task-detail)* Make the sidebar sticky
* *(task-detail)* Start the sidebar on the same line as the task header
* *(task-detail)* Line up the mark-done button with the task title
* *(tasks)* Add include_subprojects to the task collection (v1 + v2)
* *(tasks)* Suggest recently updated project tasks in relation picker
* *(tasks)* Find tasks by searching for their id (#4203)
* *(tasks)* Add task selection composable
* *(tasks)* Add bulk update task mutation
* *(tasks)* Add bulk edit bar
* *(tasks)* Edit labels from the bulk toolbar
* *(tasks)* Select bulk update tasks by a view filter
* *(tasks)* Land moved tasks in a chosen bucket of the target project
* *(tokens)* Add a Veans permission preset (#4461)
* *(user)* Restrict user search to external team members when enabled
* *(veans)* Set or remove a task's parent with update --parent / --no-parent
* *(veans)* Add --blocked-by-add / --blocked-by-remove to update
* *(veans)* Add --fields to task output and drop nested descriptions
* *(veans)* Accept a numeric task id via --id on show, update and claim
* *(veans)* Add task attachment upload to the client and bot scopes
* *(veans)* Add --attach to create and update
* *(veans)* Print an embeddable url for each attachment
* *(veans)* Add a command to set task references by URL
* *(veans)* Request reference access and prompt agents to link PRs when allowed
* *(webhooks)* Track the owner of each webhook
* *(webhooks)* Deliver based on the owner's access
* *(webhooks)* Skip disabled webhooks

### Miscellaneous Tasks

* *(ci)* Tidy comments in triage workflows
* *(client)* Regenerate the frontend api client for include_subprojects
* *(client)* Regenerate the frontend api client for subproject positions
* *(devenv)* Cache workspace dependencies in factory snapshots
* *(devenv)* Prebuild the API in factory setup
* *(devenv)* Add api and frontend processes
* *(frontend)* Regenerate API client for admin user settings
* *(frontend)* Regenerate API client for project is_shared
* *(frontend)* Regenerate API client for bucket list expand
* *(frontend)* Regenerate API client for PATCH format param
* *(frontend)* Regenerate API client for task references
* *(frontend)* Regenerate the API client for the bulk task selector
* *(frontend)* Regenerate the API client for bucket_id on a bulk move
* *(i18n)* Update translations via Crowdin
* *(lint)* Enforce package layering with depguard
* *(lint)* Drop the testify exception for pkg/files
* *(lint)* Require specific, explained nolint directives
* *(lint)* Explain the nolint directives in the token cleanup test
* *(renovate)* Disable major updates for yaegi
* *(renovate)* Hold typescript below 7
* *(renovate)* Regenerate the search index on emoji catalog updates
* Fix mimeType variable name typo in getMimeType (#4236) ([71ee287](71ee287a7da7f388d3352b47c74e3b567876154c))
* Add offline signing publickey ([094af82](094af82c3a014e6b991fcc914febe1b162178b2f))
* Regenerate bindings for API token rotation ([ffaafa5](ffaafa595eab88c8d7b4101728f280e5c170d872))

### Other

* *(e2e)* Shard Playwright by test and use ten shards
* *(e2e)* Run three Playwright workers per shard, each with its own API
* *(e2e)* Run Playwright on the runner instead of in its container
* *(mage)* Run plain go test instead of -p 1
* *(mage)* Compile tests with the release build tags
* *(mage)* Stop importing the API into the magefile
* *(mage)* Run test:e2e with several workers, one API instance each
* *(other)* Drop unlabel-on-push in favour of review-turn workflow
* *(other)* [skip ci] Updated swagger docs
* *(other)* Run mysql and mariadb test databases on tmpfs
* *(other)* Update review turn labels when a review is submitted
* *(other)* Build mage from go.mod tool and cache Go builds from a single job
* *(other)* [skip ci] Updated yaegi symbols
* *(other)* Make release binaries jobs wait for the mage artifact
* *(other)* Gate pull requests on API compatibility
* *(other)* Run the feature tests under the race detector
* *(other)* Run API compatibility checks through mage
* *(other)* Run the golangci budget ratchet on pull requests
* *(other)* Run the API compatibility checks inside the ci workflow
* *(other)* Run mutation testing weekly and notify the hook on failure
* *(other)* Add frontend mutation job and notify from a combined job
* *(other)* Run mutation groups as a matrix with measured timeouts
* *(other)* Cap the desktop build step at 45 minutes
* *(other)* Compare api checks against the merge commit's base
* *(other)* Allow the e2e frontend origin explicitly in CORS

### Performance

* *(caldav)* Compute a task's PROPFIND ETag once
* *(caldav)* Batch calendar access for the home set listing
* *(editor)* Reuse the syntax highlighter
* *(frontend)* Use embedded tasks when showing time entries
* *(mcp)* Build the tool index once at server start
* *(models)* Find each project's newest task without a correlated subquery
* *(teams)* Load team members via the indexed team_id join
* *(teams)* Sync external teams without loading each team
* *(teams)* Index teams.external_id

### Refactor

* *(api)* Share the task list filters method across v2 inputs
* *(auth)* Move the refresh origin guard into a route middleware
* *(caldav)* Expose the Apple color format of a hex color
* *(caldav)* Parse a VTODO into a ParsedTodo and adapt the caldav-go storage
* *(caldav)* Add the CalDAV hrefs and drop the caldav-go storage's own copies
* *(caldav)* Register the CalDAV routes in the caldav package, one route per in-house method
* *(caldav)* Route PROPFIND to the in-house handlers
* *(caldav)* Decide the dates a VTODO renders in one place
* *(caldav)* Route REPORT to the in-house handlers
* *(caldav)* Drop the caldav-go storage adapter
* *(caldav)* Compute task ETags with utils.ETag
* *(datepicker)* Extract the popup content into DatepickerPanel
* *(emoji)* Share catalog loading with autocomplete
* *(files)* Move test helpers out of the production file
* *(filters)* Extend shared pickers for simple filters
* *(filters)* Let a filter group override the inherited include-nulls setting
* *(form-select)* Add a flat variant for the task sidebar selects
* *(frontend)* Pass the view to the filter popup instead of its ids
* *(frontend)* Pass the current view down to the project views
* *(frontend)* Return the view default from useIncludeSubprojects
* *(frontend)* Derive the include subprojects filter state in one place
* *(frontend)* Let useTaskList own the include subprojects flag
* *(frontend)* Store the gantt include subprojects param via buildStoredQuery
* *(frontend)* Drop the unread include subprojects write when clearing filters
* *(frontend)* Type the view form filter with a required include_subprojects
* *(frontend)* Decouple general settings form from the current user
* *(frontend)* Share the API token expiry picker
* *(frontend)* Let a modal mount inside a host element
* *(import)* Flatten project background creation
* *(kanban)* Extract bucket task counting from checkBucketLimit
* *(list)* Build the subtask tree in a helper
* *(migration)* Let the download helper write to any writer
* *(migration)* Use the shared remove-on-close type in the file import
* *(migration)* Pass the request context to credential checks and heartbeat while they run
* *(migration)* Share the credential-safe redirect policy
* *(migration)* Add a shared per-job import budget
* *(migration)* Share the per-user import storage quota
* *(migration)* Decode Planka responses through the shared import budget
* *(migration)* Use the shared import budget error for Planka
* *(migration)* Extract Microsoft To Do task conversion
* *(migration)* Remove superseded GET helpers
* *(models)* Rename the saved filter position heal to ensureTaskPositionsForView (mechanical)
* *(models)* Expose the default project view definitions
* *(models)* Export IsErrInvalidFilter
* *(models)* Resolve readable teams in one query
* *(models)* Resolve lost access through the project access query
* *(models)* Export the instance admin check
* *(task-detail)* Extract the property row into TaskPropertyRow
* *(task-detail)* Build the priority and progress selects on FormSelect
* *(task-detail)* Move the sidebar control styles out of TaskPropertyRow
* *(tasks)* Use project_ancestors to find subprojects
* *(tasks)* Route single task updates through updateTasks
* *(tasks)* Move limit comment off the swagger-visible field
* *(tasks)* Extract bucket lookup and batch limit check from bulk create
* *(tasks)* Share completion and undo between task details and lists
* *(tasks)* Separate completion and undo from view feedback
* *(user)* Load the current user with email in a single lookup
* *(veans)* Split request sending from JSON encoding in client

### Styling

* Expand webhook scope test literals to repository format ([31500d8](31500d83c06d233d4bd809e4444a1b40d3f82c61))

### Testing

* *(api-tokens)* Cover route collection exclusions, read_all and PATCH scoping
* *(api-tokens)* Cover bot ownership, search, issued event and backfill on create
* *(caldav)* Add XML, PROPFIND body and integration helpers
* *(caldav)* Test PROPFIND answers per resource kind and depth
* *(caldav)* Test discovery and OPTIONS answers
* *(caldav)* Test CalDAV and API token authentication
* *(caldav)* Test access per permission path
* *(caldav)* Test GET, HEAD, PUT and DELETE answers
* *(caldav)* Test the status of unsupported methods
* *(caldav)* Test the PROPPATCH body limits
* *(caldav)* Test REPORT answers
* *(caldav)* Test sync-collection and CTag changes
* *(caldav)* Test client compatibility and task relations
* *(caldav)* Drop the webtests CalDAV suite covered by caldavtests
* *(caldav)* Test the OPTIONS Allow lists and the per-method access matrix
* *(caldav)* Test the GET, HEAD, PUT and DELETE answers
* *(caldav)* Test one calendar version everywhere and a moving ctag on pseudo calendars
* *(caldav)* Test the in-house PROPFIND answers and that access is decided before the body is read
* *(caldav)* Cover the trimmed filter grammar and its evaluation
* *(caldav)* Pin that sync-collection answers members like multiget, deletions and pseudo calendar syncs
* *(caldav)* Pin the in-house REPORT answers and that it decides access before reading the body
* *(caldav)* Pin the REPORT body limits and that filter attributes take no namespace
* *(caldav)* Test the colour PROPPATCH
* *(caldav)* Test the 405 and Allow of every method no route answers
* *(caldav)* Drop DTEND from the expected VTODO export
* *(caldav)* Expect the full-hash task ETag format
* *(config)* Cover the deprecated maxuserstorage key migration
* *(e2e)* Adapt task detail specs to the property sidebar
* *(e2e)* Check the bucket dropdown stacks above the remove assignee buttons
* *(e2e)* Cover the read-only task detail view for link shares
* *(e2e)* Cover the label and assignee shortcuts with values set
* *(e2e)* Check typing in the emoji picker fires no task shortcuts
* *(e2e)* Cover tabbing past assignee suggestions
* *(e2e)* Keep the task modal open when the file picker is cancelled
* *(e2e)* Close only the innermost popup on Escape in the task modal
* *(e2e)* Keep the editor draft when Escape dismisses the slash menu
* *(e2e)* Pick a team member with Enter without submitting the form
* *(e2e)* Check the date picker buttons carry their property name
* *(e2e)* Cover date and time reminders through the shared date picker
* *(e2e)* Cover admin editing a user's general settings
* *(e2e)* Reorder a subproject task between the parent's tasks
* *(e2e)* Cover relation picker suggestions before typing
* *(e2e)* Confirm a reminder in a short window
* *(e2e)* Leave room for CI font metrics in short window reminder test
* *(e2e)* Select the API per worker from a comma-separated API_URL
* *(e2e)* Drop manual setupApiUrl calls now that the context fixture sets it
* *(e2e)* Cover bulk edit in table and list views
* *(e2e)* Match checkboxes by their visible labels
* *(editor)* Expect plain paragraph for text with invalid list context
* *(editor)* Destroy editors after each test
* *(filters)* Cover simple mode and advanced flows
* *(frontend)* Drop unused store and query setup from the filter popup test
* *(frontend)* Add Stryker mutation testing for pure helpers
* *(frontend)* Mutate quick-add, filter and date helpers instead of trivial ones
* *(frontend)* Find primary button by class to avoid TS2590
* *(frontend)* Cover opening tasks by project ref
* *(frontend)* Find the draggable wrapper used by each view
* *(frontend)* Cover selecting all matching tasks across pages
* *(frontend)* Cover bulk moving into a chosen bucket
* *(kanban)* Select draggables through the shared component factory
* *(labels)* Deny inaccessible labels before looking up the task
* *(mcp)* Cover reference ids and bulk assignees through MCP
* *(migration)* Record Kaneo API fixtures
* *(models)* Pass purged ancestor ids in the webhook scope test
* *(notifications)* Cover project id resolution fallbacks
* *(projects)* Cover link share reads, detach-to-root and archived updates
* *(projects)* Wait for background settings to close
* *(richtext)* Use database independent input for the permission order check
* *(sharing)* Assert project timestamp bumps and share list pagination
* *(sharing)* Require project admin to attach a team the user can read
* *(task-detail)* Cover property rows, revealed sections and repeat summary
* *(tasks)* Drop include subprojects test duplicating the table case
* *(tasks)* Check write access on the target project when moving a task
* *(tasks)* Wait for due date popup dismissal
* *(tasks)* Cover the target bucket of a bulk move
* *(teams)* Keep the admin bypass on self-removal from a foreign team
* *(user)* Cover search restriction to external teams
* *(veans)* Cover update --blocked-by-add / --blocked-by-remove end to end
* *(webhooks)* Cover webhook create permissions
* Cover include subprojects in api and frontend ([44dff8e](44dff8e9317c632b71a22bde2af97ccbe3dc9561))
* Sync schema once per test process ([46378a0](46378a01393932af4358437db4af18b571cfbd4c))
* Skip fixture reload when nothing was written ([489f408](489f408a9956e32ef76db89b9f23ab250e5cfc1d))
* Count fixture-invalidating writes in a test-only hook ([00d95ad](00d95ad5898a93c955867f36f695759c5ce54b37))
* Reload only modified fixture tables on Postgres ([f9a0c5d](f9a0c5df858d850e54e06d1db82718843b5af430))
* Skip the per-load auto-increment reset on MySQL ([05d75ee](05d75eefeb0d738c132739e9c8c9c3e16f1dbf67))
* Don't sit through real retry delays ([8cd08e1](8cd08e15c1ed32b467fc98ab2cb2a6b5949a6756))
* Serialise packages on a shared test database with a database lock ([32f539d](32f539d451f4b255e8196b29418b39076345ac2b))
* Add mage target for gremlins mutation testing ([bd8da3c](bd8da3ce9745cd7ab8b71bad5ed3e9e0a671d761))
* Shard Go mutation testing into permission, task, auth and caldav groups ([fc63924](fc63924129c6d65ebb1c50884c9f78e5c82bb0f3))
* Share a log capture helper in models tests ([e7097d7](e7097d7cdc0dba4d8f419baac4662ec87b942adf))

## [2.8.0] - 2026-11-05

### Bug Fixes

* *(admin)* Use tw prefix so invite links table scrolls horizontally
* *(admin)* Keep users table within its card
* *(admin)* Keep projects table headers and dates on one line
* *(api)* Reject JSON bodies containing NUL on /api/v1
* *(api)* Reject JSON bodies containing NUL on /api/v2
* *(audit)* Cap captured User-Agent at 512 bytes
* *(audit)* Never overwrite an existing rotated log file
* *(auth)* Add spacing between password reset success message and login button
* *(auth)* Restore spacing between stacked OpenID login buttons
* *(backgrounds)* Cap the page number for the featured unsplash collection
* *(backgrounds)* Clear backgrounds that point at files used elsewhere
* *(caldav)* Reject non-VTODO and unparsable resources with 403 instead of 500
* *(caldav)* Apply calendar-query filters to tasks
* *(caldav)* Invalidate sync tokens after permanent deletion
* *(caldav)* Build iCalendar output linearly, cap reminders and titles
* *(caldav)* Only parse calendar bodies for PUT after access checks
* *(caldav)* Render a resource's content once per request
* *(caldav)* Answer requested props and multiget hrefs once
* *(caldav)* Answer rejected bodies on unreadable projects with 404
* *(caldav)* Answer task validation errors with 403 instead of 500
* *(cli)* Invalidate sessions when resetting a password directly
* *(cli)* Discard events after a failed user deletion
* *(colors)* Use colorblind-safe preset and random label colors
* *(db)* Rank accent-insensitive matches as exact
* *(db)* Use read committed transactions
* *(desktop)* Skip AppImage protocol handler for paths with backslashes
* *(devenv)* Drop golangci-lint override now that nixpkgs ships 2.15 on go 1.27
* *(doctor)* Don't follow OIDC discovery redirects to other origins
* *(doctor)* Escape control characters in report values
* *(editor)* Copy rich text as markdown to the plain-text clipboard
* *(editor)* Hide edit button on comments the user can't edit
* *(editor)* Limit implied table cells per document
* *(events)* Allow new handlers while draining
* *(events)* Record link shares as doer on relation, attachment and comment events
* *(export)* Only replace the export file pointer if it is unchanged
* *(export)* Export related tasks as references
* *(filters)* Treat search terms containing operator substrings as search
* *(filters)* Omit filter expression from invalid filter HTTP error (#4306)
* *(filters)* Measure filter nesting with the parser's own scanner
* *(filters)* Limit business day offsets in date math
* *(frontend)* Balance import service icons across rows
* *(frontend)* Match go-datemath in the datemath evaluator
* *(frontend)* Keep floating buttons above the bottom banners
* *(frontend)* Render favorites project description as text
* *(frontend)* Restore task cards to kanban boards
* *(frontend)* Preserve distinct toasts with actions
* *(frontend)* Show project trash details when opening a task
* *(frontend)* Synchronize reusable password fields with their model
* *(frontend)* Avoid a fragment directive on the week-start selector
* *(frontend)* Keep the shared clock independent of component hooks
* *(frontend)* Consume the OpenID state on every callback
* *(frontend)* Clear the csv import error once the preview is updated
* *(gantt)* Memoize derived child dates to avoid exponential traversal
* *(images)* Stop accepting TIFF uploads
* *(images)* Limit the side length of decoded images
* *(kanban)* Auto-scroll the board while dragging a task to off-screen buckets
* *(kanban)* Mark full buckets with an icon, not only red count
* *(kanban)* Expand collapsed buckets while dragging a task over them
* *(link-shares)* Hide creator emails in the share list
* *(mail)* Only expose the mail queue once the mailer started and bound enqueueing
* *(mcp)* Forward fields body argument on tools without projection
* *(mcp)* Allocate field projection map only when a field matches
* *(mcp)* Hint at listing all actions when find_action matches nothing
* *(migration)* Don't reuse a stale OAuth code when migrating again
* *(migration)* Explain blocked private planka hosts
* *(migration)* Recreate webhooks table missing its core columns
* *(migration)* Subscribe creators and assignees to their existing tasks
* *(migration)* Check filters.json item limit before decoding saved filters
* *(migration)* Skip null positions and task buckets on import
* *(migration)* Clean up stored import blobs when the import panics
* *(migration)* Count views and per-view task positions in import item limit
* *(migration)* Cap views per project on import
* *(migration)* Mask credentials in urls of failed migration errors
* *(migration)* Import repeated planka lists and cards only once
* *(migration)* Cap planka names copied into every task and comment
* *(migration)* Reject repeated csv column mappings, cap labels per row
* *(notifications)* Add type icons and restyle toasts like in-app messages
* *(notifications)* Space toasts out and span them across mobile screens
* *(notifications)* Keep error toasts visible for 10 seconds
* *(notifications)* Keep toasts above the bottom banners
* *(notifications)* Anchor toasts to the start side in RTL
* *(projects)* Reject moves that would create too many ancestor links
* *(projects)* Describe move size limit accurately
* *(projects)* Strip project card description HTML in linear time
* *(projects)* Reserve identifiers and repair trashed orphans
* *(projects)* Preserve trashed data during user cleanup
* *(projects)* Defer background deletion until purge commits
* *(projects)* Share background removal across API versions
* *(projects)* Archive duplicates after copying attachments
* *(projects)* Never take the background from a project create request
* *(projects)* Only respread positions of projects the user can write
* *(quick-actions)* Create the task instead of opening a lone search result
* *(reminders)* Skip disabled subscribers
* *(reminders)* Only remind subscribers
* *(reminders)* Limit overdue task events to the recipient's projects
* *(richtext)* Don't resolve mentions of other users' bots
* *(richtext)* Bound the cells tables expand to during conversion
* *(richtext)* Render markdown tables with minimal cell padding
* *(richtext)* Flatten quotes and lists nested deeper than ten levels
* *(routes)* Log the path of served frontend assets
* *(routes)* Only bind JSON, form and multipart request bodies
* *(security)* Disable MPTCP on listen sockets via GODEBUG
* *(sentry)* Drop vue dom errors on machine-translated pages
* *(settings)* Highlight import nav item on CSV import page
* *(shortcuts)* Respect Latin keyboard layouts
* *(shortcuts)* Ignore keydown events that are not KeyboardEvents
* *(subscriptions)* Subscribe creators and assignees regardless of project subscriptions
* *(tasks)* Mark overdue dates with an icon, not only red text
* *(tasks)* Drop the dash before due dates in task rows
* *(tasks)* Only return positions of the task's own project views
* *(tasks)* Expand shared subtasks only once in the project list
* *(tasks)* Cap the number of tasks visited by the relation cycle check
* *(tasks)* Only create import relations between tasks of the imported batch
* *(tasks)* Recheck write permission when a task moved between check and locked update
* *(tasks)* Preserve project trash details in task errors
* *(tasks)* Recheck write permission under the row lock before deleting a task
* *(tasks)* Recheck write permission and view fit under the row lock for bucket and position moves
* *(tasks)* Recheck child writes and relation endpoints under row locks
* *(tasks)* Lock views before tasks and recheck restores
* *(tasks)* Keep the deleting user's data out of the task deleted event
* *(teams)* Only sync external team memberships of the current issuer
* *(time-tracking)* Match task detail section header to related tasks
* *(time-tracking)* Stop running timer at a backdated new timer's start
* *(time-tracking)* End completed entries spanning a backdated timer's start
* *(time-tracking)* Show running timer comment below its status
* *(time-tracking)* Ignore client-supplied id when creating a time entry
* *(time-tracking)* Remove private entries when deleting their author
* *(time-tracking)* Enforce project trash container permissions
* *(upcoming)* Highlight datemath ranges in the date picker calendar
* *(user)* Reset failed attempt counter after account lockout
* *(user)* Match exact username search literally on PostgreSQL
* *(user)* Bind email confirmation to the token and pending address it was issued for
* *(user)* Deliver password reset emails to locked accounts
* *(user)* Verify the authenticated account's password on password change
* *(user)* Count wrong passwords on password change toward account lockout
* *(user)* Verify the authenticated account's password on email change
* *(user)* Build the TOTP replay key from the normalized passcode
* *(user)* Only take username, name and language when creating a bot
* *(webhooks)* Route project trash events through ancestors
* Separate time tracking comment label from action ([fbbd0a1](fbbd0a17199fbf9d13dffb5141c1501e0c789d7a))

### Dependencies

* *(deps)* Update postgres:18 docker digest to edb0c08
* *(deps)* Update module github.com/labstack/echo/v4 to v4.16.1 [security]
* *(deps)* Update module github.com/labstack/echo/v5 to v5.4.1 [security]
* *(deps)* Update dependency vite to v8.3.3 [security] (#4209)
* *(deps)* Update dependency markdown-it to v15.0.3 [security] (#4211)
* *(deps)* Update dependency electron to v43.8.1 [security] (#4232)
* *(deps)* Update dependency dompurify to v3.4.17 [security] (#4233)
* *(deps)* Update dependency serialize-javascript to v7.1.3 [security] (#4240)
* *(deps)* Update dependency fast-uri@3 to v4.2.3 [security] (#4241)
* *(deps)* Update dependency undici@7 to v8.12.2 [security] (#4243)
* *(deps)* Update module github.com/go-chi/chi/v5 to v5.4.0 [security] (#4244)
* *(deps)* Update dependency postcss to v8.5.31 (#4251)
* *(deps)* Update dependency happy-dom to v21 [security] (#4247)
* *(deps)* Update dependency undici@6 to v8.12.2 [security] (#4242)
* *(deps)* Bump body-parser from 2.3.0 to 2.4.0 in /desktop
* *(deps)* Update huma to v2.40.0
* *(deps)* Update module golang.org/x/net to v0.62.0 [security]
* *(deps)* Update module github.com/go-jose/go-jose/v4 to v4.1.6 [security]
* *(deps)* Bump vue-i18n from 11.4.10 to 11.4.14 in /frontend
* *(deps)* Update module github.com/labstack/echo/v4 to v4.16.3 [security]
* *(deps)* Pin dependencies
* *(deps)* Update dependency minimatch to v11 [security]
* *(deps)* Update dev-dependencies
* *(deps)* Retain TypeScript 6 for frontend tooling
* *(deps)* Update pnpm to v12
* *(deps)* Update aws-sdk-go
* *(deps)* Update dependency @babel/core to v8.0.10
* *(deps)* Bump follow-redirects from 1.16.1 to 1.16.2 in /frontend
* *(deps)* Update dependency ip-address to v10.7.5
* *(deps)* Update postgres:18 docker digest to 3a42645
* *(deps)* Update dependency postcss to v8.5.32
* *(deps)* Override @intlify/shared to patched version
* *(deps-dev)* Bump vite from 8.3.0 to 8.3.3 in /frontend

### Documentation

* *(ai)* Add crowdin translate skill
* *(config)* Clarify mailer forcessl and opportunistic starttls
* *(config)* Mark openid emailfallback and usernamefallback as deprecated
* *(quick-add-magic)* List spelled out relative dates in help
* Document unaccent for accent-insensitive search ([c238056](c2380569b0068fc6ce2ecf4dca2911037f78b509))
* Add security policy with threat model and known non-issues ([fb3a41a](fb3a41a5742bce49ced44fb1cf6c010cdf9b0597))

### Features

* *(api)* Return the user object instead of user_id on time entries
* *(api)* Return all legal links from /info
* *(api)* Include bot owner on bot user endpoints and created_by
* *(api)* Support structured domain error details
* *(api)* Expose project trash and subtree counts
* *(api)* Add reauthenticated OIDC identity management endpoints
* *(attachments)* Show checkerboard behind transparent images in lightbox (#4292)
* *(auth)* Sync teams from oidc groups claim (#4311)
* *(auth)* Log a deprecation warning on openid fallback matches
* *(auth)* Warn once per provider about enabled fallback options
* *(auth)* Persist linked OIDC identities and authenticate local accounts
* *(auth)* Preview verified OIDC accounts and reject unavailable identities
* *(config)* Add keyed legal links and deprecate imprinturl/privacyurl
* *(db)* Detect unaccent extension on postgres
* *(db)* Make ILIKE accent-insensitive when unaccent is available
* *(frontend)* Add balancedRows helper to split items into even rows
* *(frontend)* Mark task done and go back with Shift+T
* *(frontend)* Add datemath evaluator
* *(frontend)* Render configurable legal links
* *(frontend)* Show bot owner in bot badge tooltip
* *(frontend)* Open task glance tooltip instantly right after another one closed
* *(frontend)* Log and edit private time entries
* *(frontend)* Support read-only task rows
* *(frontend)* Add task trash queries and cache invalidation
* *(frontend)* Show trashed time entries read-only
* *(frontend)* Add the task trash page
* *(frontend)* Offer undo after deleting a task
* *(frontend)* Show task trash restore notices
* *(frontend)* Handle project count queries independently
* *(frontend)* Add project trash queries and cache updates
* *(frontend)* Add the project trash page
* *(frontend)* Preview project deletion and offer undo
* *(frontend)* Offer permitted trashed parent restoration
* *(frontend)* Gate permanent deletion with server permissions
* *(frontend)* Restore focus after removing trash rows and notices
* *(frontend)* Pause action toast expiry on hover and focus
* *(frontend)* Transfer focus to delete navigation toasts
* *(frontend)* Confirm emptying other users trash
* *(frontend)* Add strings for linked accounts and identity errors
* *(frontend)* Add query module for linked identities
* *(frontend)* Support OIDC linking redirects with account selection
* *(frontend)* Add linked account settings and verified callback confirmation
* *(migration)* Add a helper to mask credentials in error urls
* *(migration)* Index the columns that reference stored files
* *(models)* Add errors for linking user identities
* *(projects)* Add trash metadata and access filtering
* *(projects)* Trash and restore project trees
* *(projects)* Expose blocked restore root details
* *(projects)* Suspend link shares while projects are trashed
* *(projects)* Skip trashed projects in reminder jobs
* *(projects)* Exclude trashed projects from instance counts
* *(projects)* Audit and announce permanent project deletion
* *(projects)* Count trash and preserve other users deletions
* *(pwa)* Register a share target for creating tasks
* *(quick-add-magic)* Parse spelled out relative dates like "in two weeks"
* *(table)* Add quick-add task input below the table view
* *(tasks)* Allow disabling AddTask autofocus
* *(tasks)* Prefill quick add from home query params
* *(tasks)* Record who moves tasks to trash
* *(tasks)* Add task trash lifecycle and permissions
* *(tasks)* Audit and announce task trash events
* *(time-tracking)* Show who tracked each time entry
* *(time-tracking)* Hint when starting a timer backdates the running one
* *(time-tracking)* Hint when a backdated timer ends completed entries
* *(time-tracking)* Show and stop running timer on its task
* *(time-tracking)* Preserve time logged against trashed tasks
* *(time-tracking)* Support entries without a container
* *(user)* Attach bot owner to bot users in central loaders
* *(user)* Lock account after 10 failed password attempts
* *(user)* Notify users when an OIDC identity is linked
* *(utils)* Add CheckJSONForNUL to detect \u0000 escapes in JSON
* *(veans)* Add cancellable ReadLineContext to the prompter
* *(veans)* Accept a pasted OAuth redirect URL alongside the loopback callback
* *(webhooks)* Allow selecting all events or a whole event group
* Add basic auth config for health endpoints ([f77a1f9](f77a1f9ea0eea523f8a99a4f63f0bd95c57edda2))

### Miscellaneous Tasks

* *(client)* Regenerate frontend client for time entry create docs
* *(dev)* Run paseo worktree setup inside devenv
* *(devenv)* Update nixpkgs for pnpm 12.9
* *(errors)* Use error codes not taken by other pending changes
* *(frontend)* Regenerate API client for bot_owner
* *(frontend)* Regenerate API client for health endpoint docs
* *(frontend)* Regenerate API client for dropped TIFF support
* *(frontend)* Generate container-free time entry client
* *(frontend)* Regenerate the identity preview API client
* *(i18n)* Update translations via Crowdin
* *(plugins)* Regenerate the yaegi symbols for the identity endpoints
* Generate task trash client and plugin symbols ([75721bb](75721bb82e8ae8c0c2f8da7b61ae9d54eae6f1c9))
* Generate project trash client and plugin symbols ([d72e623](d72e623b7492226a789886f35cb0a346094a2bd9))
* Mark generated frontend client as linguist-generated ([87e19fb](87e19fbbfd00ce2171bfb40d8f6f951b72360e8a))

### Other

* *(crowdin)* Allow triggering the sync manually
* *(other)* Enable unaccent on the postgres test job
* *(other)* [skip ci] Updated yaegi symbols
* *(other)* [skip ci] Updated swagger docs

### Performance

* *(filters)* Look up matching tasks by id set when pruning filter kanban views
* *(migration)* Check the imported task hierarchy for cycles once instead of per relation
* *(projects)* Insert rebuilt project ancestors in batches
* *(tasks)* Index task relations by other task and kind

### Refactor

* *(filters)* Drop hand-rolled filter depth counter
* *(frontend)* Stack bottom banners in one container
* *(frontend)* Share deleted-item attribution labels
* *(frontend)* Share the view switch wrapper
* *(frontend)* Handle project trash errors per query
* *(frontend)* Share task and project trash notices
* *(frontend)* Share trash list actions and state
* *(frontend)* Resolve the default view before delete navigation
* *(frontend)* Share loaded-user guards for admin and TOTP settings
* *(frontend)* Share password and TOTP confirmation fields
* *(openid)* Extract issuer to provider lookup from the admin user view
* *(projects)* Centralize trashed project authorization
* *(projects)* Return a dedicated trash list type
* *(projects)* Build trash queries with the query builder
* *(quick-add-magic)* Share number word parsing with repeat parser
* *(routes)* Extract config-driven basic auth from metrics
* *(tasks)* Extract hierarchy edge helper for the import cycle check
* *(tasks)* Extract task view placement
* *(tasks)* Extract locked write-permission recheck into lockTaskForWrite
* *(time-tracking)* Extract elapsed timer into useElapsed
* *(trash)* Share the retention setting
* *(user)* Extract account lockout from TOTP failure handling
* *(user)* Share password and TOTP reauthentication
* *(utils)* Share rune-safe string truncation

### Styling

* *(frontend)* Give the bottom banners the toast shadow
* *(projects)* Simplify and format project trash code
* *(tasks)* Format literals and trim comments

### Testing

* *(api)* Cover NUL rejection in comment bodies on v1 and v2
* *(e2e)* Cover searching a filtered list view for a term containing "in"
* *(e2e)* Cover linked identity login, retries and duplicate rejection
* *(frontend)* Cover task trash and kanban undo
* *(frontend)* Cover the OpenID callback login flow
* *(kanban)* Wait for the task card to be actionable before dragging it off screen
* *(openid)* Pin callback login behaviour with a signing mock IdP
* *(openid)* Count code exchanges in the mock IdP
* *(projects)* Cover purge retention and stored invariants
* *(projects)* Share trash admin and webhook test setup
* *(table)* Cover creating tasks from the table view
* *(tasks)* Grant write access where tests move tasks out of unwritable projects
* *(tasks)* Cover race move to writable project and bulk update race
* *(user)* Assert lockout event and notification
* Pin error values for filter nesting and relation hierarchy limits ([294aad0](294aad055f407ddcd4913d94cb43e6253d5af904))

## [2.7.1] - 2026-10-20

### Bug Fixes

* *(api)* Treat page=0 as the first page on v1 list endpoints
* *(api-tokens)* Name non-CRUD permission keys by action across v1 and v2
* *(attachments)* Decode previews from the stream instead of buffering the file
* *(attachments)* Bound concurrent preview generation by decoded pixels
* *(attachments)* Generate a preview once for concurrent requests
* *(attachments)* Never upscale image previews
* *(attachments)* Skip previews of very large files
* *(attachments)* Bound how much of a file is read for the image header
* *(attachments)* Keep previews in the file storage instead of keyvalue
* *(attachments)* Only serve stored previews as jpeg or png
* *(attachments)* Drop a preview stored after its file was deleted
* *(attachments)* Reject v1 preview requests that cannot return a preview
* *(attachments)* Dispatch events after uploading attachments
* *(auth)* Drop stored tokens when the api server changes
* *(auth)* Read email link tokens from the url fragment
* *(auth)* Refuse email-unconfirmed accounts on every credential path
* *(auth)* Reject user JWTs whose session was revoked on the HTTP path
* *(auth)* Reject bot credentials while the bot's owner can't authenticate
* *(auth)* Sync OIDC and LDAP avatars after the login commits
* *(avatar)* Round requested size up to a fixed allowlist
* *(avatar)* Bound decode memory
* *(avatar)* Scale synced avatars while cropping them
* *(avatar)* Delete the old avatar only after the new one is saved
* *(avatar)* Answer 400 for uploads the decoder rejects
* *(avatar)* Sync LDAP and OIDC avatars through one decode
* *(avatar)* Decode avatars before opening a database session
* *(avatar)* Remove a replaced avatar's blob only after commit
* *(avatar)* Keep the shared default avatar when replacing it
* *(avatar)* Flush avatar caches only after the replacement commits
* *(avatar)* Cancel an avatar decode when the client goes away
* *(background)* Bound decode memory
* *(background)* Answer 400 for any image the decoder rejects
* *(background)* Name the right mime type when rejecting an image
* *(background)* Decode backgrounds before opening the write session
* *(build)* Pin xgo module version and docker image digest
* *(caldav)* Bound PROPPATCH response size
* *(caldav)* Redact credential headers and truncate body in debug logs
* *(caldav)* Merge multiple CATEGORIES properties into labels (#4183)
* *(caldav)* Cap and dedupe RELATED-TO placeholders per VTODO
* *(client)* Turn non-JSON error bodies into problem bodies
* *(client)* Throw failed responses as ApiError
* *(config)* Re-anchor database, log and plugin paths to the final rootpath
* *(datepicker)* Skip time step buttons when tabbing
* *(db)* Percent-encode postgres credentials in the connection URL
* *(desktop)* Restrict remote images to https in the CSP
* *(dump)* Log only env variable names on restore, not their values
* *(dump)* Create the dump archive 0600 and refuse existing paths
* *(editor)* Keep restored comment draft in edit mode
* *(editor)* Allowlist table cell background colors
* *(export)* Only detach expired exports in cleanup cron
* *(export)* Remove replaced and failed export archives
* *(files)* Write local files through a temporary file
* *(files)* Remove the previews of a file with it
* *(files)* Open s3 files without requiring a content length
* *(files)* Store local blobs 0600 in 0700 directories
* *(files)* Drop the file row when storing its content fails
* *(filters)* Hint at && and || when a filter value contains and/or
* *(filters)* Populate task cache in filter view cron
* *(frontend)* Show 'just now' for timestamps within the last minute
* *(frontend)* Cache created tasks with their view position
* *(frontend)* Close project settings dialogs opened without history
* *(frontend)* Apply the history fallback to the remaining route dialogs
* *(frontend)* Stop color picker from echoing model changes as updates
* *(frontend)* Handle Escape on keydown in Quick Actions (#4129)
* *(frontend)* Hide PWA banners until the user is logged in (#3964)
* *(frontend)* Validate oidc logout url scheme
* *(frontend)* Keep dropdown menus within the viewport
* *(frontend)* Keep dropdown menus clear of the fixed navbar
* *(frontend)* Send the oauth callback state with the migration request
* *(gantt)* Always draw bars at least one day wide (#4116)
* *(kanban)* Show no cover when the cover image fails to load
* *(kanban)* Allow auto-scrolling between buckets while dragging on mobile
* *(kanban)* Only request a cover preview for image attachments
* *(kanban)* Load cover images only when the card is visible
* *(kanban)* Drop cover fetches that resolve after the card moved on
* *(kanban)* Retry a cover once when the server is busy
* *(kanban)* Cap manual buckets at 100 per view
* *(kanban)* Reject bucket actions through another view's url
* *(kanban)* Only move tasks into buckets of their own project's view
* *(kanban)* Never dispatch the task object bound from a bucket move body
* *(ldap)* Match legacy group members against the ldap username
* *(ldap)* Keep the login when storing the synced avatar fails
* *(migration)* Skip indexes on mysql text columns instead of aborting
* *(migration)* Decode utf-16 and drop nul bytes in csv imports
* *(migration)* Escape checklist titles in trello and wekan imports
* *(migration)* Escape trello link attachment url and name
* *(migration)* Escape planka names in generated markdown
* *(migration)* Dispatch events after importing saved filters
* *(migration)* Cap the entry count of vikunja export archives
* *(migration)* Cap the number of items one import may create
* *(migration)* Reject wekan boards with duplicate ids or too many items
* *(migration)* Cap trello and todoist downloads at files.maxsize
* *(migration)* Bound todoist and microsoft todo api responses and item counts
* *(migration)* Bind oauth migration callbacks to the user who requested the auth url
* *(migration)* Rename stored API token permission keys
* *(migration)* Count vikunja export items before decoding data.json
* *(models)* Return 404 for missing api tokens on delete (#3944) (#4119)
* *(notifications)* Escape user input in conversational email header
* *(oidc)* Bound avatar decode memory
* *(openid)* Reject non-http(s) end_session_endpoint
* *(openid)* Copy oauth2 config before setting per-request redirect URL
* *(packaging)* Persist a service secret on package install
* *(project)* Strip styles and form elements from project descriptions
* *(quick-actions)* Update the search query during IME composition
* *(quick-add)* Apply default due time to dates without a time
* *(quick-add-magic)* Do not parse date ranges as due date
* *(reactions)* Never return a null user in a reaction list
* *(reactions)* Remove reactions whose user does not exist
* *(reminders)* Exclude bot users from task reminder recipients
* *(reminders)* Skip overdue webhook events when no webhook subscribes to them
* *(reminders)* Keep dispatching overdue events to plugin listeners
* *(routes)* Log route template instead of raw request URI
* *(routes)* Reject form-encoded bodies outside the OAuth token endpoint
* *(saved-filters)* Search titles case-insensitively on postgres
* *(sentry)* Handle cyclic objects when redacting events
* *(sentry)* Only report resource load failures from our own origin
* *(systemd)* Set UMask=0077 in vikunja.service
* *(tasks)* Strip the leading # from hex_color before saving an update
* *(tasks)* Don't clear assignees on bulk updates that don't name them
* *(tasks)* Don't clear reminders on bulk updates that don't name them
* *(tasks)* Don't change favorites on bulk updates that don't name them
* *(tasks)* Reject bulk updates without fields
* *(tasks)* Clamp day when advancing a monthly repeating task by one month (#4107)
* *(tasks)* Dedup task ids in bulk update
* *(teams)* Ignore client-set external_id on team create and update
* *(teams)* Require membership for team self-removal
* *(time-tracking)* Start timer at chosen start time
* *(totp)* Require a current passcode to disable totp
* *(totp)* Require the current password to enroll and enable totp
* *(unsplash)* Close pingback response body
* *(user)* Set default reminder settings on bot users and guard reminder parser (#4007)
* *(user)* Only reassign owned projects on account deletion
* *(user)* Remove export and avatar files on account deletion
* *(user)* Put account tokens in the email link fragment
* *(user)* Throttle password re-checks per user on sensitive account actions
* *(user)* Enforce the email confirmation cooldown on redis
* *(veans)* Never downgrade server discovery to http
* *(veans)* Gate repo-configured server before sending credentials
* *(veans)* Fence remote project metadata in the agent prompt
* *(veans)* Keep init writes inside the repo root
* *(veans)* Request renamed bucket permission keys for bot tokens
* *(views)* Reject bucket configurations without a filter
* *(views)* Cap filter bucket configurations at 50
* *(webhooks)* Route task events by the stored task and load payloads as the webhook creator
* *(webhooks)* Require project write access to list webhook targets
* *(webhooks)* Derive user- vs project-level webhooks from the route, never the body
* Use vite default build target ([0437395](04373954353c22b78f552044ad551e1407a92f24))
* Reject hex_color values that are not hex colors ([9125e1a](9125e1a93a282e53819c30884c6bef8f9a6be5c4))

### Dependencies

* *(deps)* Update module go.opentelemetry.io/otel to v1.42.0 [security]
* *(deps)* Bump brace-expansion from 5.0.9 to 5.0.12 in /frontend
* *(deps)* Update docker/dockerfile:1 docker digest to 4edf897
* *(deps)* Update module golang.org/x/net to v0.60.0 [security]
* *(deps)* Bump joi from 18.2.3 to 18.2.9 in /frontend
* *(deps)* Update postgres:18 docker digest to 74935e7
* *(deps)* Update axllent/mailpit docker tag to v1.31.5
* *(deps)* Update dependency @babel/core to v8.0.7
* *(deps)* Update dependency basic-ftp to v6.2.3
* *(deps)* Update dependency ip-address to v10.7.3
* *(deps)* Bump shell-quote from 1.10.0 to 1.12.0 in /frontend
* *(deps)* Bump proxy-addr from 2.0.7 to 2.0.8 in /desktop
* *(deps)* Bump js-yaml from 3.15.1 to 3.15.2 in /frontend
* *(deps)* Bump qs from 6.15.3 to 6.16.0 in /desktop
* *(deps)* Update module github.com/modelcontextprotocol/go-sdk to v1.8.0
* *(deps)* Update dependency launch-editor to v2.14.2
* *(deps)* Update dependency ip-address to v10.7.4
* *(deps)* Update dependency go to v1.27.2
* *(deps)* Update axllent/mailpit docker tag to v1.31.6
* *(deps)* Lock file maintenance
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.27.x docker digest to 783cf55
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.27.x docker digest to 7d5cab9
* *(deps)* Update go to 1.27.3 in mise

### Documentation

* *(agents)* Document supported database versions
* *(api)* Document decode failures on avatar and background uploads
* *(config)* Clarify CRITICAL and NOTICE log level aliases
* *(config)* Document group sync filter placeholders
* *(config)* Document the ldap id attribute
* *(filters)* Describe the filter grammar in filter parameter docs
* *(veans)* Document the server trust gate
* Docs(agents): point migration skill at minimum database versions [skip ci] ([fe4d602](fe4d602b372eeb737a3b598ac8f8fb66d5bcae8e))

### Features

* *(api)* Return per-view positions from task create
* *(attachments)* Encode opaque previews as jpeg
* *(attachments)* Add a repair command for the previews older versions left in keyvalue
* *(attachments)* Fail a v2 preview request that cannot produce a preview
* *(attachments)* Serve v2 previews from their own route
* *(attachments)* Always return the original from the v2 download route
- **BREAKING**: the v2 attachment download route ignores preview_size. Request previews from GET /tasks/{task}/attachments/{attachment}/preview?size= instead.
* *(auth)* Sync provider avatars in the background after login
* *(avatar)* Store every avatar as a centered square
- **BREAKING**: store every avatar as a centered square
* *(ci)* Add agentscan to check new PRs for automation signals
* *(datepicker)* Advance to minutes after typing the hour
* *(files)* Open a stored file together with its size
* *(files)* Store previews of a file in the file storage
* *(frontend)* Move editor toolbar buttons that don't fit into a More menu
* *(frontend)* Add project settings dropdown to project cards
* *(keyvalue)* Add atomic IncrByWithTTL for windowed counters
* *(ldap)* Query only the user's groups during group sync
* *(ldap)* Match users and groups by an immutable directory id
* *(log)* Add SafeHeaders to mask credential headers in logs
* *(mcp)* Let read tools return only requested fields
* *(mcp)* Add filter_syntax tool and resource
* *(mcp)* Point filter params, errors and instructions at filter_syntax
* *(models)* Migrate external team ids to a new identifier
* *(time-tracking)* Add formatTimeRange helper
* *(time-tracking)* Show date in time entry list
* *(veans)* Store frontend url in .veans.yml
* *(veans)* Include web ui url in task output
* *(veans)* Teach agents to reference tasks as pill links
* *(veans)* Backfill frontend_url in existing .veans.yml
* *(veans)* Add trust store and gate for server origins
* *(veans)* Trust the server typed during init

### Miscellaneous Tasks

* *(ci)* Bump golangci-lint to v2.14.0
* *(frontend)* Regenerate API client for bulk task fields doc
* *(frontend)* Regenerate API client for filter docs
* *(frontend)* Regenerate api client
* *(i18n)* Update translations via Crowdin
* Better wording ([e5a9631](e5a9631be1428bc12af8eb6674fa2b1c32c2c10f))

### Other

* *(lint)* Forbid logging raw http headers and env variables
* *(other)* [skip ci] Updated swagger docs
* *(other)* Sign release docker images with cosign
* *(other)* Attest build provenance for release docker images
* *(other)* [skip ci] Updated yaegi symbols

### Performance

* *(attachments)* Stream stored previews instead of buffering them
* *(attachments)* Generate every preview size from one decode
* *(keyvalue)* Unlink keys per scan page when deleting a prefix

### Refactor

* *(attachments)* Thread a context into preview generation (mechanical)
* *(attachments)* Split preview rendering from the cache lookup
* *(attachments)* Return why a preview could not be generated
* *(attachments)* Cut comment noise
* *(attachments)* Answer a download with either a preview or the original
* *(attachments)* Test previews against the real file storage
* *(attachments)* Split attachment downloads from previews
* *(attachments)* Request previews from the preview route
* *(files)* Move the preview sizes to the files package (mechanical)
* *(files)* Parse preview sizes from the stored size list
* *(files)* Export the stored preview size list
* *(imageutils)* Move pixel-weighted decode semaphore
* *(imageutils)* Drop ValidateReader
* *(imageutils)* Queue decodes on the caller's context
* *(imageutils)* Answer every busy decode with code 4037
- **BREAKING**: answer every busy decode with code 4037
* *(ldap)* Use go-ldap filter escaping for the user filter
* *(migration)* Read csv imports through one helper
* *(user)* Use keyvalue.GetInt64 for failed login and TOTP counters

### Testing

* *(attachments)* Pin image preview and fallback to the original
* *(attachments)* Fold the large-image test into the generator table
* *(e2e)* Cover closing directly opened project settings dialogs
* *(e2e)* Cover keyboard navigation of the editor toolbar overflow menu
* *(export)* Don't assume sequential file ids in the failed export test
* *(log)* Cover log level aliases
* *(mcp)* Drop session ID handling from stateless MCP test client
* *(models)* Fit invalid reminder time in column
* *(user)* Assert deleting a user removes their reactions

## [2.7.0] - 2026-10-02

### Bug Fixes

* *(a11y)* Open task datepickers when activating date fields
* *(a11y)* Focus the first date shortcut with a visible ring
* *(a11y)* Support keyboard navigation and confirmation in date shortcuts
* *(a11y)* Keep loading buttons focusable instead of natively disabling them
* *(account)* Preserve public mutation option types
* *(admin)* Show project owner with user component
* *(admin)* Rank exact and prefix user matches before the page cap
* *(admin)* Rank exact and prefix team matches before the page cap
* *(admin)* Match admin user search case-insensitively
* *(api)* Do not transform an already serialized payload on a retried request
* *(api)* Respect service.maxitemsperpage in v2 list endpoints
* *(api)* Describe public feature names as strings
* *(api-tokens)* Order token list by id before paging
* *(api/v2)* Bound the body read on upload routes instead of huma's 5s default
* *(assignees)* Include public team members in project user search
* *(auth)* Keep the request error as cause when refreshing user info fails
* *(auth)* Show request password reset error when the request has no response
* *(auth)* Show password reset error when the request has no response
* *(auth)* Link OIDC users by email when username fallback misses (#4012)
* *(auth)* Add an iat claim to issued JWTs
* *(auth)* Compute token expiry against server time
* *(auth)* Drop the v1 refresh fallback
* *(auth)* Drop the stale token once its refresh is rejected
* *(auth)* Skip the refresh retry when no refresh cookie was sent
* *(auth)* Type login registration and link share credentials
* *(auth)* Narrow refresh error causes before reading status
* *(auth)* Reject missing OpenID providers before callback
* *(auth)* Keep recoverable sessions after a failed refresh
* *(auth)* Send the refresh cookie with SameSite=Lax
* *(avatar)* Read FileReader result directly
* *(bots)* Allow owners to manage disabled bots
* *(bots)* 404 unowned bots, require status on PUT, audit owner status changes
* *(bots)* Order the bot list by id so pages are stable
* *(bots)* Lock the bot list while the previous page is shown
* *(bots)* Show a newly created bot on the page it lands on
* *(caldav)* Stop reporting home sets as calendars
* *(caldav)* Report home sets as non-calendars through caldav-go
* *(caldav)* Parse Z-suffixed timestamps as UTC (#3883)
* *(caldav-tokens)* Honour page in the v2 token list
* *(ci)* Use upstream LLM action
* *(cli)* Audit user change-status
* *(client)* Stamp the response status onto Echo-level error bodies
* *(client)* Keep a newer pending secret mutation when an older call settles
* *(client)* Hand mutations their request context and never toast its aborts
* *(comments)* Stop returning the author's email when reading a single comment
* *(config)* Migrate deprecated webhooks.* keys after loading the config
* *(datepicker)* Defer quick-select focus after pointer clicks
* *(datepicker)* Wait for Tab before focusing quick select
* *(datepicker)* Remove popup timing workarounds
* *(datepicker)* Confirm typed times with Enter
* *(dates)* Restore the DateKebab type
* *(dates)* Preserve text when no date expression matches
* *(dates)* Respect time format in date tooltips
* *(db)* Redact PostgreSQL credentials from connection errors (#3707)
* *(db)* Disable prepared statements when ParadeDB is installed
* *(desktop)* Re-add ad-hoc signing in macos builds
* *(doctor)* Qualify PostgreSQL system catalog queries
* *(doctor)* Check OIDC discovery through the outgoing proxy
* *(dragging)* Declare typed list items and draggable slots
* *(dump)* Rebuild project_ancestors after restoring a dump
* *(editor)* Don't strike through nested checklist items of a checked parent (#3715)
* *(editor)* Do not crash on enter with a selection starting at a block boundary
* *(editor)* Stop positioning suggestion popups after teardown
* *(editor)* Keep suggestion popups anchored to the caret while scrolling
* *(editor)* Do not crash when pasting markdown with an empty list item
* *(editor)* Repair pasted content the schema cannot hold
* *(editor)* Keep formatting when pasting rich text
* *(editor)* Test rendered filter decorations
* *(editor)* Remove ignored StarterKit history option
* *(editor)* Type slash command suggestion options
* *(editor)* Export the emoji suggestion prop type
* *(editor)* Narrow DOM targets and checkbox click events
* *(editor)* Keep double-clicked text in place and put the cursor there
* *(errors)* Update the attachment size webtest and yaegi symbols for the moved codes
* *(feeds)* Set target on task assigned notifications in atom feed
* *(files)* Map ErrFileDoesNotExist to a 404 http error
* *(files)* Move ErrCodeFileIsTooLarge off the task sort param code
- **BREAKING**: uploading a file larger than the configured limit now returns 4035 instead of 4013.
* *(filters)* Keep date filter boundaries inside the driver's year range
* *(filters)* Highlight unquoted date, label and project values
* *(filters)* Respect filter_include_nulls on saved filter views
* *(filters)* Return a boolean from query detection
* *(filters)* Preserve generic route filter ref types
* *(frontend)* Keep avatar and name visible in a narrow multiselect (#3714)
* *(frontend)* Don't report errors wrapping axios failures to sentry
* *(frontend)* Reload on stale chunk load errors instead of reporting them
* *(frontend)* Don't read attachment name after delete modal closes
* *(frontend)* Fall back to blob url when FileReader is unavailable
* *(frontend)* Don't render empty src on avatar images
* *(frontend)* Skip sentry reports for placeholder image sources
* *(frontend)* Use shared blob cache for attachment previews
* *(frontend)* Use shared blob cache for editor images
* *(frontend)* Don't crash the project view switcher when views are missing
* *(frontend)* Let the views computed keep its inferred type
* *(frontend)* Take the project id for gantt from props, not the route
* *(frontend)* Don't crash the archive modal when the project is gone
* *(frontend)* Don't render delete confirmation without a target
* *(frontend)* Don't touch the api token form after it unmounts
* *(frontend)* Guard password field focus on settings pages
* *(frontend)* Don't use the tiptap editor after it was destroyed
* *(frontend)* Guard mention suggestion teardown against a missing renderer
* *(frontend)* Reject instead of crashing when a blob request has no body
* *(frontend)* Ignore drag events without a pointer position
* *(frontend)* Don't render app routes in the logged out shell
* *(frontend)* Guard the external user check against a null user
* *(frontend)* Treat html-for-chunk mime errors as stale chunk loads
* *(frontend)* Don't report browser extension and webview injection errors to sentry
* *(frontend)* Drop empty sentry events
* *(frontend)* Fall back to a blob url when reading an svg attachment fails
* *(frontend)* Notify instead of throwing when an attachment upload fails
* *(frontend)* Keep Date instances intact when camel casing objects
* *(frontend)* Never serialize an invalid date
* *(frontend)* Render nothing instead of throwing on invalid dates
* *(frontend)* Guard the datepicker toISOString call sites
* *(frontend)* Keep flatpickr's alt input out of the expiry flex row
* *(frontend)* Show the server message of a request error given as cause
* *(frontend)* Drop sentry events for promises rejected with an empty object
* *(frontend)* Don't render the custom logo img without a custom logo
* *(frontend)* Skip image errors whose src resolves to the page itself
* *(frontend)* Disambiguate project and filter settings routes
* *(frontend)* Close the bucket dropdown after selecting a bucket
* *(frontend)* Keep the remove assignee button below popups
* *(frontend)* Stop dropping DOMExceptions before they reach sentry
* *(frontend)* Don't report broken images inside user content
* *(frontend)* Hold sidebar project list updates until a drag ends
* *(frontend)* Handle the pop sound play() rejection (#4030)
* *(frontend)* Delay task loading spinners for fast requests
* *(frontend)* Delay project, filter, sharing and time entry spinners
* *(frontend)* Delay spinners inside shared input and card components
* *(frontend)* Keep kanban add-task input disabled while the create is in flight
* *(frontend)* Delay task detail partial and quick actions spinners
* *(frontend)* Delay webhook, sharing and project background spinners
* *(frontend)* Delay admin, team, label and session spinners
* *(frontend)* Hide token creation on disabled bots
* *(frontend)* Show a rate limit message when booting hits a 429
* *(gantt)* Retain inferred route query type
* *(histoire)* Correct button import casing
* *(home)* Omit unset background filter styles
* *(home)* Filter empty label query values
* *(i18n)* Exclude bound keypaths from literal key checks
* *(i18n)* Type lowercase Day.js locale keys
* *(i18n)* Pass typed interpolation objects and plural counts
* *(i18n)* Derive the message schema from English translations
* *(import)* Create imported tasks in one batch with preserved indexes
* *(inputs)* Retain numeric multiselect result indexes
* *(inputs)* Type emoji picker component and element refs
* *(kanban)* Do not crash when moving a task into a bucket that is not loaded
* *(kanban)* Resolve the moved task by its id when dropping it
* *(kanban)* Resolve the moved bucket by its id when dropping it
* *(kanban)* Don't write a bucket update into a board that was replaced
* *(kanban)* Keep bucket footer out of the task scroll container
* *(kanban)* Keep the add task button under the bucket content (#3888)
* *(kanban)* Move tasks into saved filter done bucket when done elsewhere
* *(kanban)* Type drag events timers and debug flag
* *(labels)* Remove task associations when deleting a label
* *(list)* Resolve the dropped task by its id when saving its position
* *(mage)* Create the frontend dist placeholder for test and worktree targets
* *(mage)* Run webtests in test:filter instead of silently skipping them
* *(metrics)* Don't log an error for every unauthenticated request
* *(migration)* Quote index identifiers so the swap works on postgres
* *(migration)* Don't report upstream 4xx migration failures to sentry
* *(migration)* Return 400 when an import zip has no data file
* *(migration)* Use 14009 for ErrNoDataFileInZip to avoid clashing with #3745
* *(migration)* Handle a CSV without data rows
* *(migration)* Return 400 for unparseable import files
* *(migration)* Treat a truncated import file as a client error too
* *(migration)* Use 14010 for ErrInvalidImportFile, 14008 is taken
* *(migration)* Do not report 4xx domain errors to sentry
* *(migration)* Move zip/empty file error codes off the api token codes
- **BREAKING**: a failed import now returns 14011 instead of 14001 and 14012 instead of 14002.
* *(migration)* Return 400 instead of 500 for broken vikunja exports
* *(migration)* Preserve todoist task descriptions (#3819)
* *(migration)* Leave subscriptions unique index to its dedupe migration
* *(migration)* Answer 412 instead of 500 when a migration claim collides
* *(migration)* Judge an abandoned claim by a heartbeat, not by start time
* *(migration)* Log migration start and completion at info level
* *(migration)* Don't report a failed success mail as a failed migration
* *(migration)* Run file imports in the background
* *(migration)* Keep a queued import upload out of the storage quota
* *(migration)* Remove the partial blob of a failed import upload write
* *(migration)* Clean up label_tasks rows orphaned by deleted labels
* *(migration)* Route Trello API requests through the outgoing client
* *(multiselect)* Keep multiple value an array while a create is pending
* *(notifications)* Narrow unknown errors without crashing
* *(notifications)* Fetch the inbox only once the first socket connection settles
* *(notifications)* Skip mail rendering when the mailer is disabled
* *(popup)* Open the popup on browsers without the Popover API
* *(project)* Don't crash the background settings when no project is loaded
* *(project)* Skip background previews whose blur hash can't be decoded
* *(projects)* Narrow filter routes and specify submit events
* *(projects)* Normalize route ids before lookup
* *(projects)* Guard absent project ids in list actions
* *(projects)* Avoid refetching patched project lists
* *(projects)* Count a project as default only for its owner
* *(projects)* Let owners delete their own default project
* *(projects)* Let a nearer grant lower an inherited permission
* *(quick-actions)* Handle a null current project
* *(quick-actions)* Type keyboard shortcut events
* *(ratelimit)* Don't log an error for unauthenticated requests
* *(reminders)* Skip inactive assignees when collecting task users
* *(reminders)* Show due reminders in notifications without email
* *(restore)* Restore empty json column values as NULL
* *(restore)* Convert numeric bools when restoring into postgres
* *(router)* Type lazy modal component loaders
* *(router)* Declare the auth guard dependency contract
* *(router)* Use supported scroll position properties
* *(router)* Don't persist one-time tokens in last visited route
* *(routes)* Send and expose Retry-After on rate-limited responses
* *(saved-filters)* Delete by id instead of every loaded field
* *(sentry)* Drop the router and async component errors a stale chunk causes
* *(sentry)* Drop the WKWebView postMessage error host apps inject
* *(sentry)* Group reported errors by the error, not the reporting frame
* *(sentry)* Stop attaching component props to error events
* *(sentry)* Redact one-time tokens from urls in events, spans and replays
* *(sentry)* Only report resource load failures for fetched urls
* *(sessions)* Clamp the page against real data, not the placeholder
* *(sessions)* Break last_active ties by id so pages stay stable
* *(settings)* Only save the settings that changed onto the server's current settings
* *(sharing)* Require project admin to manage link shares
* *(sharing)* Delete a user's webhooks when they lose project access
* *(sharing)* List what is deleted when removing project access
* *(sharing)* Call the shared entity a project in the remove dialog
* *(shortcuts)* Narrow event targets and type test listeners
* *(table)* Show priorities for completed tasks
* *(table)* Preserve sort field types when filtering columns
* *(task)* Tolerate partial tasks when preparing a task for the api
* *(task)* Do not replace the related tasks of the task being saved
* *(task)* Type the related task entries in processModel
* *(task)* Remove duplicate close button in task detail modal
* *(task)* Make modal close button readable on task card
* *(task)* Cancel the debounced scroll-container lookup when the detail view unmounts
* *(tasks)* Stop mapTasksDeep from descending into the updated task
* *(tasks)* Keep cached related tasks one level deep like the API
* *(tasks)* Retain inferred task draft defaults
* *(tasks)* Type optional task color styles
* *(tasks)* Keep id as the final sort tie-breaker
* *(tasks)* Narrow caught task creation errors
* *(tasks)* Handle absent bucket and deferred date values
* *(tasks)* Handle absent repeat task values
* *(tasks)* Type task links and guard optional list fields
* *(tasks)* Align overview date and event types
* *(tasks)* Preserve detail draft types and narrow history state
* *(tasks)* Return no tasks when a search has no project scope
* *(tasks)* Skip position recalculation for views without projects
* *(teams)* Order team list by relevance and id before paginating
* *(teams)* Clamp an out-of-range team list page
* *(test)* Rebuild project_ancestors when the testing API resets projects
* *(tests)* Type fixture values for pgx parameter binding
* *(tests)* Narrow parsed dates before assertions
* *(tests)* Use the auth type value union
* *(typecheck)* Inherit app libraries in Vitest
* *(typecheck)* Declare Workbox service worker globals
* *(types)* Import reactive value types from Vue
* *(ui)* Avoid expanding icon unions in prop defaults
* *(ui)* Register buttons without expanding component unions
* *(upcoming)* Reload tasks when date filter toggles change
* *(user)* Move ErrCodeOpenIDCustomScopeMalformed off the username code
- **BREAKING**: a malformed OIDC custom scope now returns 1038 instead of 1022.
* *(user)* Give ErrCodeTOTPPasscodeUsed a unique error code
- **BREAKING**: a reused TOTP passcode now returns 1039 instead of 1025.
* *(user)* Give ErrCodeAccountLocked a unique error code
- **BREAKING**: a locked account now returns 1040 instead of 1026.
* *(user)* Fallback empty user timezone to valid UTC location (#3965) (#3991)
* *(user)* Only allow writable projects as the default project
* *(user)* Revoke sessions when too many TOTP attempts lock the account
* *(utils)* Honor proxy env vars for outgoing requests
* *(utils)* Exempt the proxy dial from the SSRF guard
* *(utils)* Use the configured proxy without a password
* *(utils)* Stop exempting direct requests to the proxy address from the SSRF guard
* *(validation)* Parse v2 request body errors
* *(views)* Preserve saved sort restoration during navigation
* *(views)* Load tasks after restoring the saved query
* *(webhooks)* Add stable id ordering to Webhook.ReadAll
* *(websocket)* Type the first-connection timer so clearTimeout accepts it
* *(websocket)* Check the session and close sockets on revocation
* *(websocket)* Refresh an expired token before reconnecting
* Don't report failed webhook deliveries to sentry ([8dcd71d](8dcd71db73ebc7466b0a00fb49b0742ed9910a9a))
* Return 404 instead of 500 when a stored file is missing from disk ([fe52d4e](fe52d4e23ee41975a8caea33c6ebedb2e2a8eb89))
* Fall back to full recalculation when updating a task position ([2069759](206975997f2301fd1ae183ac9cbdf63e26901ac5))
* Unwrap wrapped domain errors in the http error handler ([c7bd8ba](c7bd8ba20912af3f083cd2d4be031a3690bf095c))
* Unwrap wrapped domain errors in attachment upload results ([79083df](79083df2ea9dd21559184ff614d8a1771d206eac))
* Lock project views before writing task positions on create ([d20d4da](d20d4da86797f10bf36ef49b9f37d21dd6dd4546))
* Lock project views before writing task positions on update and delete ([2a0f16a](2a0f16a96770c08283cc1f5aa6c1934b6fd12494))
* Lock project views before writing task positions in saved filter sync ([33e82a9](33e82a956d49c1e0e69c78c32abf8b3b37128fea))
* Lock project views before deleting a project's task positions ([a9a9945](a9a9945bc88a18c7818c521c8ded47424bd7f8bc))
* Lock views before repairing task positions ([72844bf](72844bf71587d75aa72e492c3d9c3c09d03d6b91))

### Dependencies

* *(deps)* Update crowdin/github-action action to v3.0.1
* *(deps)* Update dependency @sentry/vue to v10.72.0
* *(deps)* Update aws-sdk-go-v2 monorepo
* *(deps)* Update dependency happy-dom to v20.11.15
* *(deps)* Update module github.com/aws/aws-sdk-go-v2/config to v1.33.2
* *(deps)* Update dependency ip-address to v10.7.0
* *(deps)* Update pnpm to v11.25.0
* *(deps)* Update dependency serialize-javascript to v7.1.1
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.21.0
* *(deps)* Update dependency go to v1.27.1
* *(deps)* Update dependency happy-dom to v20.12.0
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.10.1
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.27.x docker digest to 8cc742b
* *(deps)* Update module golang.org/x/crypto to v0.56.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v10.73.0
* *(deps)* Update tiptap to v3.30.6
* *(deps)* Update dependency undici@7 to v8.10.1
* *(deps)* Update module github.com/yuin/goldmark/v2 to v2.0.1
* *(deps)* Update dependency undici@6 to v8.10.1
* *(deps)* Update tiptap to v3.31.0
* *(deps)* Update crowdin/github-action action to v3.0.2
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.52
* *(deps)* Update dependency @tiptap/vue-3 to v3.31.0
* *(deps)* Update pnpm/action-setup action to v6.1.0
* *(deps)* Update dependency fast-uri@3 to v4.1.4
* *(deps)* Update dependency vue-router to v5.3.1
* *(deps)* Update dependency happy-dom to v20.13.2
* *(deps)* Update dependency postcss to v8.5.27
* *(deps)* Update tiptap to v3.31.1
* *(deps)* Update tiptap to v3.31.2
* *(deps)* Update mcr.microsoft.com/playwright docker tag to v1.63.0 (#3806)
* *(deps)* Update tiptap to v3.31.3
* *(deps)* Update danielroe/provenance-action digest to ba56f4e
* *(deps)* Update dependency postcss to v8.5.28
* *(deps)* Update module github.com/jackc/pgx/v5 to v5.11.0
* *(deps)* Update dependency undici@7 to v8.10.2
* *(deps)* Group all undici variants in Renovate
* *(deps)* Update dependency undici@6 to v8.10.2
* *(deps)* Update danielroe/provenance-action digest to 345413a
* *(deps)* Update module golang.org/x/oauth2 to v0.37.0
* *(deps)* Update module golang.org/x/sync to v0.23.0
* *(deps)* Update module golang.org/x/net to v0.59.0
* *(deps)* Update node.js to v24.21.0
* *(deps)* Update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.112.0
* *(deps)* Update dependency dompurify to v3.4.15
* *(deps)* Update module golang.org/x/term to v0.46.0
* *(deps)* Update module golang.org/x/image to v0.46.0
* *(deps)* Update module github.com/yuin/goldmark/v2 to v2.0.2
* *(deps)* Update pnpm to v11.26.0
* *(deps)* Update dependency marked to v18.0.12
* *(deps)* Pin caldav-go to the merged fork commit
* *(deps)* Add the MCP go-sdk and jsonschema-go
* *(deps)* Update appleboy/llm-action digest to 7752011
* *(deps)* Update module github.com/yuin/goldmark/v2 to v2.1.1
* *(deps)* Update dependency @sentry/vue to v10.74.0
* *(deps)* Update dependency @babel/core to v8.0.5
* *(deps)* Update dependency floating-vue to v5.4.0
* *(deps)* Update danielroe/provenance-action digest to c40e78d
* *(deps)* Update dependency markdown-it to v15.0.2
* *(deps)* Update dependency rollup to v4.63.2
* *(deps)* Update dependency js-yaml to v5.4.2
* *(deps)* Update dependency js-yaml@4 to v5.4.2
* *(deps)* Update dependency marked to v18.0.13
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.1.5
* *(deps)* Update docker/build-push-action action to v7.4.0
* *(deps)* Update docker/setup-buildx-action action to v4.4.1
* *(deps)* Update dependency rollup to v4.63.3
* *(deps)* Update pnpm to v11.27.0
* *(deps)* Update jlumbroso/free-disk-space action to v1.3.2
* *(deps)* Update module github.com/yuin/goldmark/v2 to v2.1.3
* *(deps)* Update axllent/mailpit docker tag to v1.31.2
* *(deps)* Update dependency ip-address to v10.7.2
* *(deps)* Update node.js to ebfe2f9
* *(deps)* Update dependency brace-expansion@5 to v5.0.12
* *(deps)* Update postgres:18 docker digest to 86c951e
* *(deps)* Update axllent/mailpit docker tag to v1.31.3
* *(deps)* Update postgres:18 docker digest to 5a5a84b
* *(deps)* Update aws-sdk-go
* *(deps)* Bump dompurify from 3.4.15 to 3.4.16 in /frontend
* *(deps)* Update dependency serialize-javascript to v7.1.2 [security]
* *(deps)* Update dependency fast-uri@3 to v4.1.5 [security]
* *(deps)* Update github-actions
* *(frontend)* Drop removed editor deps from extension tests

### Documentation

* *(agents)* Require generated clients for new API routes
* *(agents)* Document query cache conventions for frontend mutations
* *(agents)* Route component mutations through use*Mutation hooks
* *(agents)* Record conventions from the projects and project views migrations
* *(agents)* Add query cache and mutation call rules from the v2 sharing migration
* *(agents)* Add frontend UI state, v-model and focus rules
* *(agents)* Require stored-state e2e checks and flag tests that cannot fail
* *(agents)* Cover shared helper PRs, stack layers and i18n-safe renames
* *(agents)* Apply the one-entry-per-line literal rule to frontend code
* *(agents)* Record the v2 error shape, response normalization and patch-only boards
* *(agents)* Add e2e cache, drag fixture and sdk mock rules from the task migration review
* *(agents)* Fixup targets, cascade rebases and pre-merge squash for stacks
* *(agents)* Point secret-bearing mutations at useSecretMutation
* *(agents)* Describe the generated-client frontend conventions
* *(ai)* Add sentry-triage skill
* *(api)* Declare web.HTTPError and all refresh token 401 codes on v1 refresh
* *(code-style)* Require multi-line composite literals
* *(config)* Document proxy env var fallback for outgoing requests
* *(config)* Document proxy credentials and OIDC coverage
* *(e2e)* Add spec-writing gotchas and late full-suite failure triage
* *(queries)* Correct pagination limit behavior
* *(skills)* Only declare added columns in migration structs
* Add prepare-worktree and run-e2e-tests skills ([993d0cc](993d0ccf33dde190cfc79521c93e460758465062))
* Trim derivable content from AGENTS.md ([e4f8187](e4f8187c96de7802221205156a5976fb765ec311))
* Note sha256 convention for high-entropy tokens ([2699eb0](2699eb00bf79191e84571818443d56a0508ac4bc))
* Prefer existing e2e coverage over component tests ([5424113](5424113e990ffe072361ba6d0a08ae40a1c83b81))
* Add swagger annotations for the OAuth 2.0 endpoints (#3837) ([a59dbc2](a59dbc2842ca7ee014e36e894a77349540fa475d))
* Split AGENTS.md into progressive-disclosure docs ([0c2963d](0c2963d5a7520aa1a599ae851f5e3fdd71512827))
* Describe MCP exposure for v2 contributors ([f16a5d6](f16a5d6dff168d96b631a5fe5c6725df4fcf739f))

### Features

* *(account)* Save settings as a merge patch of the changed fields
* *(admin)* Filter and sort the admin project list
* *(admin)* Show the capped-results hint in the admin pickers
* *(admin)* Show the capped-results hint in the admin project owner filter
* *(api)* Generate canonical v2 frontend client
* *(api)* Redirect historical task indexes on v2
* *(api)* Read the current user's general settings on v2
* *(api-tokens)* Verify tokens by indexed sha256 instead of pbkdf2
* *(api-tokens)* Add the mcp:access scope and permission helpers
* *(api-v2)* Export the rich-text format header
* *(auth)* Return error code 16005 when the refresh cookie is missing
* *(auth)* Route OIDC requests through the outgoing proxy
* *(client)* Toast failed query reads globally
* *(config)* Default per-category log levels to log.level
* *(datepicker)* Add vue-native calendar, shortcut and time components
* *(datepicker)* Rebuild the date picker without flatpickr
* *(frontend)* Configure v2 client runtime
* *(frontend)* Add shared attachment blob cache
* *(frontend)* Add shared UserAvatar component
* *(frontend)* Show pro license status in about dialog
* *(frontend)* Filter and sort the admin project list
* *(frontend)* Add useDelayedLoading composable
* *(gantt)* Show tooltip with full title on bars too narrow for their label
* *(i18n)* Add section headings for the overdue tasks mail
* *(invites)* Add admin-managed user invite links
* *(license)* Add user_invites feature
* *(link-sharing)* Add generated queries and share helpers
* *(log)* Add log.httplevel and log requests by status
* *(mcp)* Derive tool specs from the v2 OpenAPI document
* *(mcp)* Dispatch tool calls through the v2 handlers
* *(mcp)* Add catalog discovery and execution meta-tools
* *(mcp)* Add the module and streamable-http transport
* *(mcp)* Expose connection settings and token presets
* *(metrics)* Optional Go profiler endpoint at /debug/pprof
* *(migration)* Typed error for failed upstream requests
* *(migration)* Add token_sha256 to api_tokens and make legacy hash columns nullable
* *(migration)* Create and backfill project_ancestors
* *(migration)* Record whether a migration succeeded
* *(migration)* Show import progress and outcome in the migration views
* *(migration)* Keep queued import uploads in the file storage
* *(multiselect)* Hint when the results list only the first matches
* *(popup)* Anchor with floating-ui and open as a bottom sheet on mobile
* *(project-sharing)* Add generated membership queries and mutations
* *(projects)* Maintain a project_ancestors closure table
* *(queries)* Support optimistic updates in contextMutationOptions
* *(quick-add)* Set first due date for repeating tasks without a date
* *(reminders)* Track whether a task user is an assignee
* *(reminders)* Split overdue mail into assigned and followed sections
* *(routes)* Serve the MCP endpoint at /api/v2/mcp
* *(sentry)* Derive a stable fingerprint from an error
* *(settings)* Add MCP tokens and client connection guides
* *(task)* Improve relation task search results (#3711)
* *(tasks)* Add task index counters and historical aliases
* *(tasks)* Allocate task indexes from the per-project counter
* *(teams)* Add generated queries and fenced membership mutations
* *(tokens)* Support supplied routes and locked permissions
* *(ui)* Add a bottom sheet variant to Modal
* *(user-search)* Add scoped generated client queries
* *(webhooks)* Paginate the webhook list
* *(websocket)* Expose whether the session's first connection is still pending
* *(websocket)* Re-authenticate open sockets with a renewed token
* Add /.well-known/change-password redirect ([5cb2838](5cb283802452ee1baf69e83686eaaee279740574))

### Miscellaneous Tasks

* *(ai)* Make vikunja skills generally available
* *(client)* Regenerate for the user settings read and patch
* *(client)* Regenerate the frontend API client
* *(frontend)* Disable sentry rage click issues
* *(frontend)* Regenerate v2 client for the per_page docs
* *(frontend)* Regenerate API client for admin project filters
* *(i18n)* Update translations via Crowdin
* *(renovate)* Default to a weekly schedule
* *(renovate)* Group overrides monthly and block major bumps
* *(renovate)* Update github actions and digests monthly
* *(renovate)* Group aws-sdk-go monthly and golang.org/x weekly
* *(renovate)* Update node and pnpm monthly
* *(renovate)* Group xgo image with go releases
* Remove flatpickr ([911842d](911842d1256b3889c3a5d1b5e8a18cc954795bfe))

### Other

* *(frontend)* Fail CI on typecheck errors
* *(other)* Verify generated frontend client is current
* *(other)* Update auth.go
* *(other)* [skip ci] Updated swagger docs
* *(other)* [skip ci] Updated yaegi symbols
* *(other)* Keep TaskModel.created and updated as plain Dates
* *(other)* Refactor comment for NewReadSession function

Updated the comment for NewReadSession to clarify its behavior regarding transaction handling and connection pooling.
* *(other)* Quote API cleanup trap for shellcheck

### Performance

* *(auth)* Reuse the api token owner from the request context
* *(db)* Use the pgx driver for postgres
* *(db)* Default connection lifetime 30 min instead of 10 s
* *(db)* Match the leading SQL keyword without regexps
* *(db)* Scan WITH statements for write verbs without a regexp
* *(db)* Memoize single-row task, project and user lookups per session
* *(db)* Read handlers and token auth run without a transaction
* *(log)* Skip formatting database log lines the level would drop
* *(projects)* Store the parent of top-level projects as null
* *(projects)* Partial index on parent_project_id for child projects (#3777)
* *(projects)* Resolve project access and ancestors through project_ancestors
* *(subscriptions)* Bind entity and user ids as parameters instead of literals (#3776)
* *(tasks)* Index (project_id, done, due_date) instead of (done, due_date)

### Refactor

* *(admin)* Add generated queries and scoped mutation callbacks
* *(admin)* Rename wire fields (mechanical)
* *(admin)* Use query subscriptions for admin pages
* *(admin)* Remove legacy resource stacks
* *(admin)* Fetch only the first page of user picker matches
* *(admin)* Fetch only the first page of team picker matches
* *(admin)* Share the picker page size
* *(admin)* Keep the match total in admin picker queries
* *(api-tokens)* Use the native date picker for custom expiry
* *(api-tokens)* Share the bearer selection and usage audit
* *(api-tokens)* Add generated queries and mutations
* *(api-tokens)* Use generated fields and types (mechanical)
* *(api-tokens)* Share cached lists across settings consumers
* *(api-tokens)* Delete legacy resource stack
* *(api-tokens)* Query token lists page by page
* *(api-tokens)* Paginate the token settings and bot token lists
* *(api-v2)* Rename the projecttask path parameter to task
* *(attachments)* Add generated queries and cache mutations
* *(attachments)* Switch consumers to generated types (mechanical)
* *(attachments)* Activate query-owned uploads and previews
* *(attachments)* Delete legacy attachment and file layers
* *(attachments)* Opt blob downloads out of the global error toast
* *(auth)* Expose identity key
* *(auth)* Refresh through generated public SDK calls
* *(auth)* Migrate session operations to the v2 SDK
* *(avatar)* Add image and provider query operations
* *(avatar)* Subscribe to blobs and mutate through v2
* *(avatar)* Delete the legacy avatar stack
* *(bots)* Add generated resource queries and mutations
* *(bots)* Subscribe settings to v2 query cache
* *(bots)* Delete legacy service
* *(bots)* Query the bot list one page at a time
* *(bots)* Paginate the bot settings page
* *(caldav)* Add token queries and generated mutations
* *(caldav)* Switch token types (mechanical)
* *(caldav)* Subscribe to tokens and scope creation secrets
* *(caldav)* Delete the legacy token stack
* *(caldav-tokens)* Page the token list query on the server
* *(caldav-tokens)* Paginate the settings token table
* *(caldav-tokens)* Adopt shared pagination helpers for the token list
* *(client)* Extract shared request-context infrastructure
* *(client)* Add a shared blob response guard
* *(client)* Move the blob response guards onto expectBlob
* *(client)* Add a secret-bearing mutation composable
* *(client)* Move URL imports off the fetcher (mechanical)
* *(client)* Store the API base suffix-less and canonicalize v2 URLs
* *(client)* Delete shared legacy infrastructure and Axios
* *(client)* Share the paginated envelope normalisation as toPaginated
* *(client)* Move normalizePageNumber into the pagination helpers
* *(client)* Share removing a deleted row from cached pages
* *(client)* Add a shared out-of-range page clamp
* *(comments)* Add paged queries and mutation bookkeeping
* *(comments)* Switch consumers to generated types (mechanical)
* *(comments)* Activate paged queries and local editor drafts
* *(comments)* Delete legacy comment layers
* *(config)* Switch consumers to wire fields (mechanical)
* *(config)* Bootstrap through the generated public client
* *(config)* Drop the no-op empty license.key default
* *(db)* Add search relevance order helper
* *(deletion)* Add generated account lifecycle mutations
* *(deletion)* Reconcile scheduled deletion through queries
* *(deletion)* Delete the legacy account service
* *(email)* Add generated account email mutations
* *(email)* Use the wire field in the form (mechanical)
* *(email)* Submit account changes through query mutations
* *(email)* Delete the legacy email stack
* *(export)* Add metadata query and generated actions
* *(export)* Query status and download through generated actions
* *(export)* Delete the legacy export service
* *(filters)* Reopen the date picker instead of ignoring clicks
* *(frontend)* Migrate labels to v2 client
* *(frontend)* Consolidate task identifier display
* *(frontend)* Use UserAvatar in User.vue
* *(frontend)* Use UserAvatar in Comments.vue
* *(frontend)* Use UserAvatar in the app header
* *(frontend)* Use UserAvatar in the mention suggestion list
* *(frontend)* Use UserAvatar in the comment quote node
* *(frontend)* Migrate project navigation to v2 client
* *(frontend)* Stop hydrating link-share project store
* *(frontend)* Extract useTableSort composable
* *(frontend)* Pass raw loading flags to self-delaying components
* *(frontend)* Drop the repeated rate limit check around ApiConfig
* *(gantt)* Replace the flatpickr range input with DateRangeInput
* *(helpers)* Extract getScrollParent from task detail view
* *(humabridge)* Export the echo-context accessor
* *(kanban)* Add bucket mutations and scoped pagination
* *(labels)* Move cache writes into mutation options
* *(labels)* Render the label create row through the createOption slot
* *(labels)* Fetch all label pages through fetchAllPages
* *(link-shares)* Create link shares through useSecretMutation
* *(link-sharing)* Use generated fields (mechanical)
* *(link-sharing)* Manage links through query subscriptions
* *(link-sharing)* Delete legacy link sharing layers
* *(migration)* Scan the vikunja-file archive once before importing
* *(migration)* Parse the csv import config once per request
* *(migration)* Tidy the ticktick, wekan and csv read paths
* *(migrators)* Add generated provider operations and status queries
* *(migrators)* Use generated credential body (mechanical)
* *(migrators)* Subscribe views and background polling to v2 queries
* *(migrators)* Remove legacy migration services
* *(models)* Load tasks by id through the memoized GetTaskByIDSimple
* *(models)* Drop the unused GetProjectsByIDs
- **BREAKING**: drop the unused GetProjectsByIDs
* *(multiselect)* Give the create option its own slot
* *(multiselect)* Drop unreachable string branches from search result slots
* *(notifications)* Rename local that shadowed the mail package
* *(notifications)* Add generated queries and display helpers
* *(notifications)* Rename read timestamp (mechanical)
* *(notifications)* Subscribe inbox to query cache
* *(notifications)* Remove legacy resource stack
* *(password)* Add generated password mutations
* *(password)* Use wire fields in the change form (mechanical)
* *(password)* Submit forms through generated mutations
* *(password)* Delete the legacy password stacks
* *(popup)* Show the popup box as a native popover
* *(popup)* Drop consumer styles the top layer replaces
* *(popup)* Drop the stale hint about positioning popups via CSS
* *(popup)* Drop the unused hasOverflow prop
* *(project)* Anchor the sort and column popups to their triggers
* *(project-backgrounds)* Migrate project backgrounds to v2 client
* *(project-backgrounds)* Derive the current project background from the query cache
* *(project-backgrounds)* Take the delete mutation input as an object
* *(project-backgrounds)* Fence background mutations through contextMutationOptions
* *(project-sharing)* Use generated relation types (mechanical)
* *(project-sharing)* Reconcile sharing controls through query caches
* *(project-sharing)* Remove legacy sharing layers
* *(project-sharing)* Render user and team sharing components (mechanical)
* *(project-views)* Migrate project views to the v2 client
* *(project-views)* Fence view mutations through contextMutationOptions
* *(projects)* Extract query and mutation data layer
* *(projects)* Fence project mutations through contextMutationOptions
* *(projects)* Fetch all project pages through fetchAllPages
* *(queries)* Remove hand-rolled request-context fencing helpers
* *(queries)* Share the paginated envelope, page count and page size helpers
* *(queries)* Pass optimistic context to settled callbacks
* *(queries)* Let full-list sweeps use the server page size
* *(queries)* Drop the stale v2 per_page maximum
* *(queries)* Let comments and time entries use the server page size
* *(reactions)* Add generated mutations and immutable updates
* *(reactions)* Switch consumers to generated types (mechanical)
* *(reactions)* Reconcile task reactions without refetching
* *(reactions)* Delete legacy reaction layers
* *(saved-filters)* Migrate saved filters to v2 client
* *(saved-filters)* Fence saved filter mutations through contextMutationOptions
* *(session)* Add session queries and revocation mutation
* *(session)* Use generated types and wire fields (mechanical)
* *(session)* Subscribe to the session cache
* *(session)* Delete the legacy session stack
* *(sessions)* Query the session list page by page
* *(sessions)* Paginate the session settings page
* *(settings)* Add account queries and editable drafts
* *(settings)* Use wire field names in consumers (mechanical)
* *(settings)* Read profile state from account queries
* *(settings)* Delete the legacy settings stack
* *(sharing)* Add a shared list for user and team project shares
* *(sharing)* Add user and team sharing components
* *(sharing)* Remove UserTeam component
* *(subscriptions)* Toggle project and task subscriptions through v2
* *(subscriptions)* Move task subscriptions into query mutations
* *(subscriptions)* Switch to generated fields (mechanical)
* *(subscriptions)* Remove adapters and wire task mutations
* *(subscriptions)* Delete legacy subscription model and type
* *(tasks)* Use the native picker for due dates, reminders and postponing
* *(tasks)* Create quick-add labels through the label mutation
* *(tasks)* Extract task domain helpers
* *(tasks)* Add task and board query definitions
* *(tasks)* Reconcile task detail list and board caches
* *(tasks)* Add generated task mutations and optimistic moves
* *(tasks)* Switch consumers to generated types (mechanical)
* *(tasks)* Activate query-owned tasks and boards
* *(tasks)* Retire legacy task and kanban stacks
* *(tasks)* Extract quick-add orchestration into useQuickAddTask
* *(tasks)* Switch quick-add consumers to useQuickAddTask
* *(tasks)* Give each task consumer the mutations it triggers
* *(tasks)* Let task rows own only the mutations they trigger
* *(tasks)* Remove the useTaskActions facade
* *(tasks)* Opt task reads out of the global error toast
* *(tasks)* Remove unused Zod repeat schema
* *(teams)* Use generated team types and fields (mechanical)
* *(teams)* Read live memberships and preserve edit drafts
* *(teams)* Move team selectors to query subscriptions
* *(teams)* Keep embedded team responses in generated form
* *(teams)* Delete legacy team and member layers
* *(teams)* Split the team list into paged and search queries
* *(teams)* Switch team pickers to the first-page search query
* *(teams)* Paginate the team list page
* *(teams)* Filter team list by membership subquery instead of DISTINCT join
* *(time-tracking)* Add entry queries and timer mutations
* *(time-tracking)* Switch generated fields (mechanical)
* *(time-tracking)* Activate query-owned timers and entry lists
* *(time-tracking)* Delete legacy timer store and service
* *(totp)* Add enrollment queries and mutations
* *(totp)* Subscribe to status and scope QR object URLs
* *(totp)* Delete the legacy enrollment stack
* *(user)* Extract display helpers and auth constants
* *(user)* Switch imports and wire fields (mechanical)
* *(user)* Preserve generated user objects in consumers
* *(user)* Remove legacy user model and interface
* *(user-search)* Use generated user types (mechanical)
* *(user-search)* Preserve generated user presentation and fields
* *(user-search)* Migrate selectors and imperative searches to v2
* *(user-search)* Remove legacy search services
* *(users)* Accept display fields in user component
* *(utils)* Split proxy-aware client from the SSRF guard
* *(utils)* Rename NewHTTPClient to NewUnguardedHTTPClient
* *(web)* Read source files through an fs.FS in the error code test
* *(webhooks)* Add scoped v2 queries and mutations
* *(webhooks)* Rename wire fields (mechanical)
* *(webhooks)* Share query-backed subscription management
* *(webhooks)* Remove legacy resource stack
* *(webhooks)* Key the webhook list by page instead of fetching every page
* *(websocket)* Reconcile server events through query mutations
* *(websocket)* Connect task and timer cache events
* *(websocket)* Track connection state as a single status
* Split deleteStaleFilterTasks into collect and delete ([7c11e71](7c11e71430b5afba59b564eb07755c688de948d4))

### Styling

* *(frontend)* Order delayed loading after macros in form components

### Testing

* *(admin)* Cover mutation invalidation and runtime license gating
* *(admin)* Make admin project search tests ParadeDB independent
* *(admin)* Pin user picker invalidation on user updates
* *(api)* Cover the create path of a retried request
* *(api-tokens)* Cover sha256 fast path, legacy backfill and null legacy columns
* *(api-tokens)* Verify scoped token persistence and revocation
* *(api-tokens)* Pin paged token lists and delete across pages
* *(api-tokens)* Pin route-driven paging of the token settings page
* *(attachments)* Pin v2 requests and cache reconciliation
* *(attachments)* Provide Pinia for date formatting
* *(auth)* Require an iat claim on issued JWTs
* *(auth)* Cover token expiry checks with a skewed browser clock
* *(auth)* Pin login with a skewed browser clock end to end
* *(auth)* Cover generated refresh and problem responses
* *(avatar)* Pin request sharing and blob lifecycle
* *(bots)* Cover management persistence and token cache eviction
* *(bots)* Reproduce disabled bot management failures
* *(bots)* Pin the paged bot list and cross-page mutations
* *(bots)* Cover paging through the bot settings page end to end
* *(bots)* Cover opening an out-of-range bot page directly
* *(caldav)* Pin one-time secrets and durable token changes
* *(caldav-tokens)* Pin paged token list and delete across pages
* *(client)* Pin the normalized shape of Echo-level error bodies
* *(client)* Pin the global query error toast
* *(client)* Pin the shared blob response guard
* *(client)* Pin that secret mutations drop their variables once settled
* *(client)* Pin v2 URL upgrade and native request errors
* *(comments)* Pin paging and mutation bookkeeping
* *(config)* Cover generated bootstrap and feature name schema
* *(datepicker)* Cover keyboard navigation and mobile opening
* *(db)* Let AssertExists and AssertMissing match NULL columns
* *(db)* Cover the session memo
* *(deletion)* Verify confirmation links and durable cancellation
* *(e2e)* Update date picker selectors, cover the mobile sheet, fix the API_URL slash
* *(e2e)* Verify invite registration and SMTP confirmation
* *(e2e)* Expect the translated invalid password reset token message
* *(e2e)* Open the used-up invite link in its own browser context
* *(e2e)* Allow non-routable IPs through outgoingrequests config
* *(e2e)* Cover admin project list filters and sorting
* *(e2e)* Expect the project wording in the remove share dialog
* *(e2e)* Cover websocket re-authentication
* *(email)* Pin pending account reconciliation and persistence
* *(export)* Verify metadata invalidation and ZIP downloads
* *(filters)* Cover reopening the date picker on another date value
* *(filters)* Mock async editor to avoid loading TipTap after teardown
* *(frontend)* Assert the archive modal keeps its document title
* *(frontend)* Type the api token create mock parameter
* *(frontend)* Cover UserAvatar and avatar cache invalidation
* *(frontend)* Wait for the delayed task row spinner
* *(kanban)* Cover saving the position of a dropped bucket
* *(kanban)* Cover bucket paging and metadata updates
* *(link-sharing)* Cover cached shares and view-specific URLs
* *(migration)* Cover api_tokens sha256 migration, sqlite rebuild and re-runs
* *(migration)* Build the orphan test data from the real label models
* *(migrators)* Cover cached progress and persistent CSV imports
* *(multiselect)* Pin search result and create option rendering
* *(notifications)* Cover inbox persistence and cache events
* *(notifications)* Cover single inbox fetch and polling fallback end to end
* *(password)* Verify reset links and changed login credentials
* *(popup)* Cover the popup without the Popover API
* *(project-sharing)* Cover membership caches and permissions
* *(project-sharing)* Cover user and team share lifecycles
* *(project-sharing)* Pin keyboard sharing, removal cancel and row details
* *(projects)* Insert raw test projects through one helper that writes their ancestors
* *(queries)* Pin optimistic and toast fencing for contextMutationOptions
* *(ratelimit)* Align basic auth rate limit webtests to a fresh window
* *(reactions)* Pin generated requests and task cache updates
* *(reminders)* Exercise the subscriber pass in the IsAssignee test
* *(reminders)* Include reminders exactly at the cron tick
* *(reminders)* Exclude notifications for completed tasks
* *(richtext)* Detect capitalization-only edits
* *(richtext)* Normalize CRLF in code blocks
* *(saved-filters)* Cover editing and deleting a saved filter end to end
* *(saved-filters)* Open filter settings modals from a direct URL
* *(session)* Pin paginated reads and durable revocation
* *(sessions)* Pin paged session query and revoke across pages
* *(sessions)* Cover paging and revoking the last row of a page
* *(settings)* Pin cache ownership and persisted preferences
* *(settings)* Cover a setting changed elsewhere while the form is open
* *(subscriptions)* Pin task subscription cache updates
* *(tasks)* Pin extracted task domain behavior
* *(tasks)* Pin query scope and board pagination
* *(tasks)* Cover reconciliation across task caches
* *(tasks)* Pin mutation writes rollback and partial bulk results
* *(tasks)* Verify query-backed consumers and navigation
* *(tasks)* Verify v2 writes and persisted board edits
* *(tasks)* Pin the loading state of a task list row
* *(teams)* Cover pagination membership and cache lifecycle
* *(teams)* Verify member changes and preserve open drafts
* *(teams)* Pin paged list and first-page search requests
* *(teams)* Assert the two team pages cover every seeded team once
* *(time-tracking)* Pin timer scope and list reconciliation
* *(totp)* Pin enrollment secret and QR lifecycle
* *(user)* Pin display and avatar cache behavior
* *(user)* Reject tokens issued for another purpose
* *(user)* Enforce CalDAV token deletion ownership
* *(user-search)* Cover scoped v2 search queries
* *(user-search)* Pin generated user presentation and embedding
* *(utils)* Preserve fractional duration components
* *(utils)* Assert avatar crop source pixels
* *(utils)* Preserve seconds when stripping nanoseconds
* *(web)* Fail when two packages claim the same world error code
* *(web)* Catch ErrorCode-prefixed constants in error code uniqueness check
* *(webhooks)* Verify scoped cache and stored subscriptions
* *(webhooks)* Pin paged list requests and delete across pages
* *(websocket)* Pin cache routing and stale connection rejection
* Expect ErrFileDoesNotExist from LoadFileByID in s3 integration test ([37649d1](37649d1dd2c6db3a7737f983e4b7ae3c479d9852))
* Remove component tests covered by e2e ([40c97e2](40c97e2e5871e70f1ae72daf2640b623c6ce832f))
* Focus due date action before keyboard shortcut ([c9a3264](c9a32645943382966ff0a983e67f92306a58f017))

## [2.6.0] - 2026-08-31

### Bug Fixes

* *(a11y)* Label the audio player and play button with the file name
* *(a11y)* Move focus into the main content when the skip link is used
* *(a11y)* Keep closed popups out of the tab order
* *(a11y)* Announce the quick action result type
* *(a11y)* Announce the description save state
* *(a11y)* Give password fields a prose placeholder
* *(a11y)* Label the link share password fields
* *(api)* Enforce token scopes for task expansions
* *(api tokens)* Don't audit autopatch's internal dispatch legs
* *(api/v1)* Validate the email update body and report the mailer-dependent message
* *(api/v2)* Don't require read_one for autopatch's internal GET
* *(attachments)* Manage the preview blob url lifecycle
* *(attachments)* Guard audio load against double clicks, failures and unmount races
* *(attachments)* Track the playing audio element from the play event
* *(attachments)* Give the video error state a panel
* *(auth)* Don't auto-redirect to the OIDC provider when the login URL must stay copyable
* *(auth)* Allow API tokens to call /api/v2/token/test (#3548)
* *(auth)* Send the refresh token cookie to the v2 refresh endpoint
* *(auth)* Clear the refresh cookie only when the token is unusable
* *(auth)* Reject bot accounts during OIDC fallback
* *(auth)* Hide enabled totp secrets
* *(button)* Restore shadow and wrap prop defaults
* *(caldav)* Don't duplicate a task when a client PUTs a stale href
* *(caldav)* Keep pseudo collection hrefs and reads inside their own collection
* *(caldav)* Let the permission check decide what a collection accepts
* *(caldav)* Force a full resync for pseudo collections
* *(caldav)* Stop advertising writes clients cannot make
* *(caldav)* Encode task uids in hrefs instead of interpolating them raw (#3560)
* *(caldav)* Stop answering requests out of process-wide state
* *(caldav)* Authorize task relations
* *(ci)* Bump LLM-action fork pin to root-container fix (#3430)
* *(ci)* Set repo for auto-merge label workflow via env
* *(ci)* Restore preview builds for fork PRs behind an approval gate
* *(doctor)* Stop creating the files directory during diagnostics
* *(doctor)* Stop creating the sqlite database during diagnostics
* *(doctor)* Stop creating a temp database for the ephemeral sentinel
* *(doctor)* Fail early when the database path is a directory
* *(doctor)* Print an absolute config file path
* *(doctor)* Time out the S3 storage probe
* *(doctor)* Print each check group as it completes
* *(doctor)* Accept matching directory owner
* *(e2etests)* Drain pending event handlers before seeding fixtures
* *(editor)* Join list items on backspace instead of splitting the list
* *(editor)* Open the lightbox only for resolved attachment images
* *(editor)* Don't trust stored image ids, scope and dedupe the blob lookup
* *(editor)* Preserve subscript and superscript in pasted text (#3606)
* *(events)* Don't log event payloads in the poison queue handler
* *(files)* Bound S3 storage calls with the caller's context
* *(filters)* Bound expression complexity
* *(frontend)* Keep focus in the multiselect input after selecting an option
* *(frontend)* Don't duplicate subtasks as top-level rows in saved filter list views
* *(frontend)* Show confirmation notice when registration requires email verification
* *(frontend)* Don't overlap project color with drag handle on touch capable desktops
* *(frontend)* Redeem email confirmation link while logged in
* *(frontend)* Do not retry a rate-limited token refresh
* *(frontend)* Keep API token delete target during modal close animation
* *(frontend)* Guard token delete flow against double submit
* *(frontend)* Add accessible name to custom expiry date input
* *(gantt)* Measure day width when the chart appears after loading
* *(images)* Bound decode and resize dimensions
* *(keyvalue)* Dedupe keys returned by redis SCAN
* *(keyvalue)* Escape glob metacharacters in redis ListKeys prefix
* *(labels)* Let bots use labels created by their owner (#3609)
* *(labels)* Return 403 instead of panicking on bulk label replace
* *(labels)* Share labels between all bots of the same owner
* *(labels)* Fail closed if the visibility condition degenerates
* *(lightbox)* Make the toolbar readable and labelled in both themes
* *(lightbox)* Surface image load failures instead of spinning forever
* *(lightbox)* Accept only blob urls and close on unsafe sources
* *(lightbox)* Keep double-click from closing the lightbox or entering edit mode
* *(lightbox)* Correct pan clamping, zoom anchoring and wheel sensitivity
* *(lightbox)* Harden the gesture lifecycle
* *(lightbox)* Fall back to a generic accessible name for empty alt
* *(link share)* Don't apply Bulma content typography to the shared project view
* *(metrics)* Store active users as TTL keys in keyvalue to avoid concurrent map access
* *(migration)* Don't fail todoist migration on undownloadable attachments
* *(migration)* Map exported assignees to the importing user instead of failing
* *(migration)* Don't panic on events for unregistered migrators
* *(migration)* Keep imported tasks done when they are placed in an imported bucket
* *(migration)* Cascade archived state to descendants on structure import
* *(migration)* Serialize imports per user
* *(migration)* Cap csv rows while decoding
* *(migration)* Bound planka import resources
* *(migration)* Bound vikunja file imports
* *(migration)* Reload conflicting claims after rollback
* *(modal)* Make the fullscreen variant closable on every viewport
* *(notifications)* Retry subscriber notifications instead of dropping them on error
* *(notifications)* Include the project prefix in task identifiers (#3538)
* *(openid)* Pin token endpoint auth method instead of probing (#3607)
* *(packaging)* Restart the service on package upgrades
* *(packaging)* Run the postinstall script on apk and arch upgrades
* *(packaging)* Stop rpm upgrades from replacing the config
* *(permissions)* Decode a null permission as unknown, not read
* *(plugins)* Exclude example plugin from module build
* *(popup)* Let a popup's own trigger close it again
* *(projects)* Make position healing include the moved project
* *(projects)* Reload projects when the api recalculated positions
* *(projects)* Deny writes to pseudo projects across the permission family
* *(projects)* Backfill is_archived for descendants of archived projects
* *(projects)* Only cascade archived state to descendants when it changes
* *(projects)* Reject un-archiving a child while its parent is archived
* *(projects)* Sub-resource permission checks no longer get the un-archive exception
* *(projects)* Allow un-archiving orphaned projects, batch descendant archive update
* *(projects)* Tolerate dangling stored parent when updating, keep admin bypass for filter buckets
* *(projects)* Report null for a max_permission nobody computed
* *(projects)* Report read for the Favorites pseudo project
* *(quick-add)* Reuse existing labels in the desktop quick entry window (#3533)
* *(ratelimit)* Namespace each limiter's counters by prefix
* *(ratelimit)* Give session renewal its own budget
* *(routes)* Extract the client IP for requests over a unix socket
* *(routes)* Rate limit /api/v2/user/token/refresh
* *(routes)* Share one unauth rate limiter with v1's public routes
* *(routes)* Rate limit the unauthenticated v2 auth routes
* *(routes)* Rate limit basic auth failures
* *(settings)* Show the current language in the settings select
* *(sharing)* Stop logging the link share password
* *(sharing)* Keep the link share password form after a wrong password
* *(sharing)* Restrict link share hash reads
* *(sharing)* Restrict team attachment visibility
* *(static)* Don't unescape already-decoded request paths (#3437)
* *(subscriptions)* Don't let implicit subscribes lift an explicit opt-out
* *(tasks)* Don't wrap reminders into the past when repeating from current date
* *(tasks)* Keep task attribute icons on the same line as a wrapped title
* *(tasks)* Vertically center the assignee avatar in the task row
* *(tasks)* Center color bubble, label tag and avatar on the task row line
* *(tasks)* Remove double spacing between assignee avatar and username
* *(tasks)* Scope saved filter view updates to filters that can see the task
* *(tasks)* Hide assignee email addresses
* *(tasks)* Authorize both sides of relation deletion
* *(tasks)* Restrict subtask expansion by access
* *(tasks)* Require access for favorites
* *(tasks)* Validate position target views
* *(teams)* Preserve members across list responses (#3486)
* *(user)* Keep email confirmation status after registration
* *(user)* Keep old email active until new one is confirmed
* *(user)* Expire used TOTP passcodes via keyvalue TTL
* *(users)* Reject link shares from user listings
* *(views)* Persist per-view sort and filter across page reloads
* *(webhooks)* Wrap long target URLs instead of overflowing the table
* Don't tag prerelease docker images as latest ([10cfb6a](10cfb6ae8d4121a5a0dbd930faa3212c26f9bdd7))
* Disable pagination previous/next links instead of rendering dead router links ([2812ace](2812ace274fe14cca84758a6f3fbaa04bb771ed3))
* Use caller's session in LoadFileMetaByID to prevent connection pool deadlock ([0441065](044106508a6be29e5395892f37236920a9a0cbce))
* Release db connection before reading attachment files from storage ([96ddc10](96ddc10110095196de00878eb4dfa9c348105215))
* Load export file meta inside transaction and open storage after commit ([6d2b5af](6d2b5aff54e13c2c04f5f068a93f53da03430439))
* Expose pkg/config and viper to yaegi plugins ([358d043](358d043fb996bcde0f0db7872c38bb9da76f8760))
* Expose xorm and xormigrate to yaegi plugins ([8dfb5d4](8dfb5d49ca3c38ec40f7dce7541da78681bd0813))
* Sort saved filters alphabetically in sidebar navigation 🤖🤖🤖 (#3497) ([4505e6e](4505e6ea4333a80b9addf5cddd3a04304951f4cd))

### Dependencies

* *(deps)* Update dependency basic-ftp to v6.1.0
* *(deps)* Update dependency @types/codemirror to v5.60.18
* *(deps)* Update dependency basic-ftp to v6.2.0
* *(deps)* Update node.js to v24.19.0
* *(deps)* Update dependency dompurify to v3.4.13 [security]
* *(deps)* Update danielroe/provenance-action digest to 2fb14fe
* *(deps)* Update pnpm to v11.21.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency undici@7 to v8.10.0
* *(deps)* Update dependency nanoid to v6.0.1
* *(deps)* Update aws-sdk-go-v2 monorepo
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.26.x docker digest to 1a7c89c
* *(deps)* Bump nanoid from 3.3.16 to 6.0.1 in /frontend
* *(deps)* Drop redundant esbuild devDependency
* *(deps)* Update nanoid to 3.3.18
* *(deps)* Update js-yaml to 3.15.1
* *(deps)* Update brace-expansion to 5.0.9
* *(deps)* Update brace-expansion to 5.0.9 in desktop
* *(deps)* Update fast-uri to 3.1.5
* *(deps)* Update docker/dockerfile:1 docker digest to ecfaec9
* *(deps)* Update dependency go to v1.26.6
* *(deps)* Update dependency postcss to v8.5.26
* *(deps)* Update dependency vue to v3.5.41
* *(deps)* Update module golang.org/x/image to v0.45.0
* *(deps)* Update dependency marked to v18.0.9
* *(deps)* Update cachix/install-nix-action action to v31.11.1
* *(deps)* Update module charm.land/lipgloss/v2 to v2.0.6
* *(deps)* Update dependency rollup-plugin-visualizer to v7.1.1
* *(deps)* Update module github.com/stretchr/testify to v1.12.0
* *(deps)* Update dependency serialize-javascript to v7.1.0
* *(deps)* Update dependency undici@6 to v8.10.0
* *(deps)* Update dependency ip-address to v10.5.0
* *(deps)* Update dependency pinia to v4.0.3
* *(deps)* Update tiptap to v3.30.1
* *(deps)* Update dependency esbuild to v0.28.2
* *(deps)* Update dependency @sentry/vue to v10.70.0
* *(deps)* Update dependency js-yaml@4 to v5.3.0
* *(deps)* Update e18e/action-dependency-diff action to v1.7.1
* *(deps)* Update module golang.org/x/net to v0.58.0
* *(deps)* Update dependency js-yaml to v5.3.0
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.50
* *(deps)* Update dependency fast-uri@3 to v4
* *(deps)* Update module github.com/arran4/golang-ical to v0.3.6
* *(deps)* Update dependency dayjs to v1.11.22
* *(deps)* Update docker/setup-buildx-action action to v4.3.0
* *(deps)* Update pnpm to v11.22.0
* *(deps)* Update module github.com/stretchr/testify to v1.12.1
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v11.2.5
* *(deps)* Update dependency go to v1.26.7
* *(deps)* Update module charm.land/bubbletea/v2 to v2.0.9
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.26.x docker digest to f4dc2c0
* *(deps)* Update crowdin/github-action action to v2.17.1
* *(deps)* Update dependency dayjs to v1.11.23
* *(deps)* Update module github.com/aws/smithy-go to v1.27.9
* *(deps)* Update dependency marked to v18.0.10
* *(deps)* Update dependency dompurify to v3.4.14
* *(deps)* Update danielroe/provenance-action digest to 755e844
* *(deps)* Update tiptap to v3.30.2
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.27.x docker digest to d3a0360
* *(deps)* Update dependency rollup to v4.62.5
* *(deps)* Update module github.com/aws/smithy-go to v1.28.1
* *(deps)* Update node.js to v24.20.0
* *(deps)* Update dependency vue-i18n to v11.4.9
* *(deps)* Update danielroe/provenance-action digest to b3ab830
* *(deps)* Update dependency fast-uri@3 to v4.1.3
* *(deps)* Update module github.com/threedotslabs/watermill to v1.5.3
* *(deps)* Update pnpm to v11.23.0
* *(deps)* Update tiptap to v3.30.3
* *(deps)* Update module github.com/getsentry/sentry-go to v0.49.0
* *(deps)* Update crowdin/github-action action to v3
* *(deps)* Update module github.com/yuin/goldmark to v2
* *(deps)* Update dependency picomatch to v4.0.7
* *(deps)* Update dependency @sentry/vue to v10.71.0
* *(deps)* Update pnpm to v11.24.0
* *(deps)* Update dependency marked to v18.0.11
* *(deps)* Update module github.com/yuin/goldmark to v2 (#3627)
* *(deps)* Update node.js to e67514e (#3638)
* *(deps)* Update dependency js-yaml to v5.4.0
* *(deps)* Update dependency js-yaml@4 to v5.4.0
* *(deps)* Update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.109.1
* *(deps)* Update dependency rollup to v4.63.0
* *(deps)* Update dependency vue-i18n to v11.4.10
* *(deps)* Update dependency axios to v1.20.0 (#3649)
* *(deps)* Update tiptap to v3.30.5
* *(deps)* Update dependency js-yaml@4 to v5.4.1
* *(deps)* Update dependency js-yaml to v5.4.1
* *(deps)* Update dependency vue to v3.5.42
* *(deps)* Update softprops/action-gh-release action to v3.0.3
* *(deps)* Update dependency happy-dom to v20.11.8
* *(deps)* Update dependency vue-router to v5.3.0
* *(deps)* Update dependency rollup to v4.63.1
* *(deps)* Update danielroe/provenance-action digest to 71d3c60
* *(deps)* Update postgres:18 docker digest to 4ef4dbc
* *(deps)* Update dependency markdown-it to v15.0.1
* *(deps)* Update dependency basic-ftp to v6.2.1

### Documentation

* *(api)* Correct v2 password-token description to match 404 behavior
* *(config)* Clarify realip trust semantics for ipextractionmethod

### Features

* *(a11y)* Show task glance tooltip on keyboard focus, dismiss with Escape
* *(a11y)* Close popups with Escape
* *(admin)* Port GET /admin/users to /api/v2 (#3676)
* *(api/v2)* Expose pending email, add cancel and resend endpoints
* *(attachments)* Compact attachment rows, move metadata into tooltips
* *(attachments)* Keep the uploader avatar in the attachment meta line
* *(attachments)* Add zoom & pan image lightbox
* *(attachments)* Play audio attachments when clicking the attachment row
* *(attachments)* Preview video attachments in a modal 🤖🤖🤖 (#3491)
* *(attachments)* Show a play icon for video attachments
* *(cmd)* Add --config flag to pin the config file (#3652)
* *(db)* Memoize per-session data and drop it on the first write
* *(doctor)* Report service.rootpath in the configuration group
* *(editor)* Add helper to parse task ids from same-origin task urls
* *(editor)* Add taskLink node rendered as a task pill
* *(frontend)* Show pending email change with resend and cancel
* *(frontend)* Add planka migration form
* *(frontend)* Refresh the token via /api/v2 with a v1 fallback
* *(frontend)* Let users unsubscribe from an inherited subscription
* *(keyvalue)* Add PutWithTTL to the storage interface
* *(labels)* Search labels by description, through MultiFieldSearch
* *(lightbox)* Keyboard zoom and pan
* *(migration)* Client-aware get and size-limited download helpers, bounded json decode
* *(migration)* Add planka api client
* *(migration)* Fetch planka projects and boards
* *(migration)* Convert planka data to vikunja structure
* *(migration)* Add planka migrator routes on v2
* *(notifications)* Notify subscribers when a task is created
* *(notifications)* Add clearing stored notifications (#2735)
* *(subscriptions)* Add muted column to subscriptions
* *(subscriptions)* Allow unsubscribing from an inherited subscription
* *(subscriptions)* Enforce one subscription row per user and entity
* *(tasks)* Subscribe task creator to their own task
* *(tasks)* Audio attachment preview
* *(user)* Add pending_email column
* *(user)* Notify the current address when an email change is requested
* *(user)* Add shared bot identity helpers
* Regenerate and commit swagger docs and yaegi symbols during release tagging ([339b9a2](339b9a2deb7012eb9a898aa1d9fa02b0e42710aa))
* Report ParadeDB extension and index status in doctor command ([7e4df58](7e4df58342e7c9c293c9c4d18338d967ea678d19))
* Drop columns for real in SQLite migrations ([88e8bcf](88e8bcf250d8c25dce8744b57e9994a441d06750))
* Expose database connection pool stats as prometheus metrics ([263c24f](263c24f0b7d97959927c68a9aef6e37c763cb2ef))
* Show relative time in api token expiry notifications ([7d91052](7d910529766a905247278aaa663d22ba8e1d33f1))
* Add shared task cache with service-level invalidation ([7d84f71](7d84f7189a05128593b04f528b70cb7514f76593))
* Add default due time settings (#3433) ([d71301f](d71301ff0cef2b84e25c016eebd18151bc3fb40e))
* Filter tasks by creator username (#2916) ([07927c5](07927c5b4fa945c24443df445019e9a0c84af340))

### Miscellaneous Tasks

* *(devenv)* Provide go 1.27.0 and golangci-lint 2.13.0 in dev shell
* *(i18n)* Update translations via Crowdin
* *(lint)* Ban replacing a session context outside pkg/db
* *(tasks)* Drop redundant comments
* Bump go to 1.27.0 ([c80aac2](c80aac2a99a592783e4bf1f5ef2f0103f05fda07))
* Bump golangci-lint to v2.13.0 ([8d6e0e5](8d6e0e55fcf82f8ab883877c4d003e6f0eac29e4))
* Regenerate yaegi symbols ([e38f210](e38f2106604adb3b81eacc5941c8ef3790283323))

### Other

* *(other)* [skip ci] Updated yaegi symbols
* *(other)* [skip ci] Updated swagger docs
* *(other)* Bump ParadeDB image to v0.25.3 to fix flaky block read errors
* *(other)* Add workflow to sync auto-merge label with PR auto-merge state
* *(other)* Remove "waiting for reply" label when a PR gets new commits
* *(other)* Link the preview deployment from the PR

### Performance

* *(labels)* List a user's labels without joining label_tasks
* *(projects)* Resolve a user's project access in one query per request
* *(projects)* Resolve project permissions from the access memo
* *(projects)* Filter accessible projects through the memo
* *(projects)* List a user's projects from the memo instead of recursive CTEs
* *(tasks)* Only use DISTINCT when a join can multiply rows
* *(tasks)* Add composite index on (done, due_date)

### Refactor

* *(attachments)* Show mime type in the file name tooltip
* *(attachments)* Rename AudioPreview prop to attachment
* *(attachments)* Drop the unused canPreview helper
* *(attachments)* Gate video previews on mime alone
* *(attachments)* Collapse blob previews into one state
* *(auth)* Give RefreshSession typed domain errors
* *(bots)* Take a verified user, not any web.Auth
* *(db)* Resolve the database path without creating anything
* *(editor)* Extract the TipTap extension list into createEditorExtensions
* *(files)* Split base path creation out of storage validation
* *(files)* Move base path creation and validation onto FileStorage
* *(frontend)* Centralize menu shortcuts (#2832)
* *(labels)* Split the label query into two honest functions
* *(labels)* Share one visibility condition between list and read
* *(lightbox)* Extract zoom math into helpers/imageZoom.ts with tests
* *(projects)* Read archived state from the materialized column only
* *(projects)* Dedupe effective parent lookup, tidy error ordering and comments
* *(projects)* Extract getUserIDsWithProjectAccess and make it authoritative
* *(routes)* Extract pathScoped middleware helper
* Share top-layer container lookup between editor popups and glance tooltip ([dec61cf](dec61cff3b649ef63c0ff7597f47fcc85004d4a5))
* Mount the lightbox only while open, keyed by url ([935f275](935f2753e43ca994465481407b8730287f4dcd32))
* Use IsBotOwnedBy for bot ownership checks ([669395e](669395e026a3a110bfb740f041db53df26db567e))

### Testing

* *(attachments)* Cover AudioPreview lifecycle, coordination and error paths
* *(db)* Make database path tests platform-aware
* *(e2e)* Cover registration flow when email confirmation is required
* *(e2e)* Spy on v2 refresh endpoint
* *(e2e)* Make team owner a fixture member
* *(editor)* Run task link tests against the real editor extension config
* *(files)* Restore the storage global after InitFileHandler
* *(files)* Cover Ensure and ValidateBasePath per backend
* *(frontend)* Cover delete modal close race and double submit guard
* *(migration)* Handle database id sequences
* *(projects)* Materialize inherited archived state in fixtures
* *(projects)* Cover the parent owner on member-created subprojects
* *(projects)* Assert search stays within the accessible set
* *(routes)* Cover the v2 unauthenticated rate limit
* *(subscriptions)* Cover the opt-out paths and the rows they leave behind
* *(tasks)* Cover saved filter view scoping, access paths and filter edge cases
* *(views)* Cover restoring persisted sort into the url query
* Ensure previous pagination button on first page does not navigate to negative page ([0db7607](0db760752fe48be26f9e3bc600af11ada506a0ed))
* Cover the doctor database checks ([363813f](363813f3bbd2a3b9eaaeb51244d71cb9af2da82e))
* Stop leaking config overrides between tests ([f42d1a6](f42d1a6ca949810905337340e3ee784fd65dfe4d))
* Assert both refresh cookie paths and consolidate the cookie helpers ([e955522](e955522590ad0003c25af4d8a3d4801f30c43bab))
* Cover the v2 admin license gate ([4864678](4864678f70ca38042c9dacee2df594a1b4160a9a))
* Merge overlapping refresh rate limit subtests ([4dbdc64](4dbdc64053fe1ef4ede67b48f13ce5abae0c8044))

## [2.5.0] - 2026-08-04

### Bug Fixes

* *(api tokens)* Guard GetTokenFromTokenString against short token strings
* *(api/v2)* Strip internal error detail in NewError, not NewErrorWithContext
* *(api/v2)* Stop leaking the healthcheck cause to unauthenticated callers
* *(api/v2)* Validate slice-of-struct body fields at the boundary
* *(auth)* Use configured bcrypt rounds everywhere
* *(auth)* Gate the v2 login route on local or ldap auth being enabled
* *(avatar)* Bounds-check size before narrowing int64 to int
* *(caldav)* Close username enumeration oracle in basic auth (#3349)
* *(caldav)* Answer PROPPATCH with 207/403 instead of a blanket 501 (#3364)
* *(caldav)* Return 404 for principal sub-paths and foreign usernames (#3371)
* *(caldav)* Remove double trailing slash from current-user-principal href
* *(caldav)* Don't wipe fields the parser doesn't understand on update
* *(caldav)* Anchor RELATED=END alarm triggers on due date when the task has one
* *(caldav)* Report completion status from Done instead of done_at
* *(caldav)* Stop corrupting percent signs in REPORT responses
* *(ci)* Tag preview images with the PR head sha
* *(ci)* Describe PR head instead of base branch for preview version
* *(ci)* Replace retired GitHub Models inference in auto-label workflow (#3415)
* *(ci)* Pin LLM-action to fork with reasoning model support
* *(config)* Apply deprecated service.jwtsecret to service.secret
* *(db)* Ping the database on connect so failures report the real error
* *(desktop)* Coordinate token refresh across renderer windows
* *(desktop)* Create quick-entry window lazily
* *(dump)* Parse dumped time strings so restore works on MySQL and MariaDB
* *(dump)* Skip directory entries in dump zip when restoring
* *(dump)* Reuse single stdin reader for all restore prompts
* *(filter)* Don't rewrite in/not in/like inside quoted values
* *(filters)* Skip saved filters owned by disabled users
* *(filters)* Don't let one filter fail the whole filter view maintenance
* *(frontend)* Route to not-found on forbidden task instead of blank shell
* *(frontend)* Don't reload page on first service worker install
* *(frontend)* Force rel=noopener on links in project descriptions
* *(gravatar)* Route avatar requests through the SSRF-safe http client
* *(labels)* Allow attaching labels via inherited child-project access (#3374)
* *(license)* Refuse redirects and use the SSRF-safe http client for checks
* *(mage)* Scaffold new migrations with partialSync
* *(migration)* Seed task positions for exports without order information
* *(migration)* Stop existing-table struct syncs from dropping indexes
* *(migration)* Recreate indexes dropped by partial-struct sync migrations
* *(migration)* Detect sqlite indexes created with lowercase SQL (#3354)
* *(migration)* Prevent stack overflow on ticktick parentId cycles
* *(migration)* Abort import on unexpected task creation error
* *(migration)* Repair kanban views without a bucket configuration mode
* *(migration/csv)* Cap CSV import buffer to the configured upload limit
* *(models)* Use ILIKE for the team search count query
* *(models)* Write back dates rescheduled by repeat logic under restricted column updates
* *(notifications)* Deliver task deleted notifications again
* *(notifications)* Don't notify subscribers who lost access to the entity
* *(notifications)* Check project access when reading notifications
* *(notifications)* Require a persisted notification to declare its project
* *(notifications)* Delete stored notifications of unknown types
* *(oauth2)* Burn authorization code even when validation fails (#3350)
* *(openid)* Stop logging raw token-endpoint response bodies
* *(packaging)* Return ENOSYS instead of SIGSYS for filtered syscalls
* *(packaging)* Stop masking filesystem paths in the systemd unit (#3306)
* *(plugins)* Regenerate stale yaegi symbol tables
* *(projects)* Don't report database errors as a missing project
* *(ratelimit)* Don't panic on unauthenticated requests
* *(ratelimit)* Key by ip when the configured kind is unknown
* *(security)* Rate limit the websocket upgrade endpoint (#3348)
* *(security)* Return the negated user id from LinkSharing.GetID
* *(security)* Reject link shares at team, bot and webhook permission checks
* *(security)* Reject link shares in Webhook.ReadAll
* *(security)* Reject non-user tokens in GetUserFromClaims
* *(subscriptions)* Declare subscription entity as string enum in v2 OpenAPI schema
* *(subscriptions)* Marshal unknown subscription entity type as null
* *(unsplash)* Route api requests through the SSRF-safe http client
* *(views)* Seed and maintain kanban buckets when a view's kind changes
* *(views)* Preselect manual bucket mode in the view edit form
* *(views)* Drop deleted bucket from view state after deleting it
* *(web)* Stop logging the full auth object on permission denials
* *(webhooks)* Bound the error response body read
* Shadow embedded CRUDable Update method on LinkSharing ([c580d51](c580d516f4d1add72dcee4109b0311356077e707))
* Shadow embedded CRUDable ReadAll method on SavedFilter ([6f65621](6f65621c1423e284531682727839dd21a580d0b9))
* Embed user.User by value in AdminUser ([4cc647b](4cc647b9b89407ed4d93313d90b0b96bba5b3579))
* Embed LinkSharing by value in LinkShareToken ([b8492a0](b8492a0ab94c8596318ae7f650e077f280a413a2))
* Always serialize parent_project_id for pseudo-projects ([2e0cd81](2e0cd81ce081a0d17a7606c20c2e0b077a88fb1e))
* Avoid panic on null jwt claim values ([ccba2e4](ccba2e4546abcca66b07f7a7706e1f23167ecea3))
* Report the real link share id in saved filter errors ([ed8dc89](ed8dc89f75dfa7009a9d52985fb0e44533081c5e))

### Dependencies

* *(deps)* Update postgres:18 docker digest to 3a82e1f
* *(deps)* Update dev-dependencies
* *(deps)* Update actions/checkout action to v7.0.1
* *(deps)* Update danielroe/provenance-action digest to 8ecbdd2
* *(deps)* Update pnpm to v11.14.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.24.0
* *(deps)* Update module github.com/labstack/echo/v5 to v5.3.1
* *(deps)* Update danielroe/provenance-action digest to fcc45fd
* *(deps)* Update pnpm to v11.15.0
* *(deps)* Update aws-sdk-go-v2 monorepo
* *(deps)* Update dependency happy-dom to v20.11.0
* *(deps)* Update dependency postcss to v8.5.20
* *(deps)* Update pnpm to v11.15.1
* *(deps)* Update dependency vue-i18n to v11.4.7
* *(deps)* Update dependency undici@7 to v8.8.0
* *(deps)* Update docker/login-action action to v4.5.0
* *(deps)* Update module github.com/ganigeorgiev/fexpr to v0.6.0
* *(deps)* Update dependency marked to v18.0.7
* *(deps)* Update dependency undici@6 to v8.8.0
* *(deps)* Update crowdin/github-action action to v2.17.0
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.15
* *(deps)* Update docker/login-action action to v4.5.1
* *(deps)* Update dependency js-yaml to v5.2.2 [security]
* *(deps)* Update dependency js-yaml@4 to v5.2.2 [security]
* *(deps)* Update dependency @sentry/vue to v10.67.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.24.1
* *(deps)* Update dependency tar to v7.5.21
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.3.3
* *(deps)* Update dependency flatted to v3.4.3
* *(deps)* Update dependency postcss to v8.5.22
* *(deps)* Update pnpm to v11.16.0
* *(deps)* Update pnpm to v11.17.0
* *(deps)* Lock file maintenance
* *(deps)* Update danielroe/provenance-action digest to b793421
* *(deps)* Update dependency @sentry/vue to v10.68.0
* *(deps)* Update dependency undici@7 to v8.9.0
* *(deps)* Update dependency postcss to v8.5.23
* *(deps)* Update tiptap to v3.29.0
* *(deps)* Update module github.com/aws/smithy-go to v1.27.5
* *(deps)* Update dependency tar to v7.5.22
* *(deps)* Update module github.com/yuin/goldmark to v1.8.5
* *(deps)* Update playwright to v1.62.0
* *(deps)* Update dependency undici@6 to v8.9.0
* *(deps)* Update dependency ip-address to v10.2.2
* *(deps)* Update danielroe/provenance-action digest to ec1767b
* *(deps)* Update actions/stale action to v11
* *(deps)* Update dependency basic-ftp to v6.0.2
* *(deps)* Update dependency ip-address to v10.3.1
* *(deps)* Update dependency vite-plugin-vue-devtools to v8.2.1
* *(deps)* Update docker/login-action action to v4.5.2
* *(deps)* Update docker/login-action action to v4.6.0
* *(deps)* Update dependency vue-i18n to v11.4.8
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.49
* *(deps)* Update module github.com/aws/smithy-go to v1.27.6
* *(deps)* Update dependency postcss to v8.5.25
* *(deps)* Update node.js to v24.18.1
* *(deps)* Update dependency minimatch to v10.2.6
* *(deps)* Update tiptap to v3.29.2
* *(deps)* Update dependency rollup to v4.62.3
* *(deps)* Update pnpm to v11.18.0
* *(deps)* Update dependency @sentry/vue to v10.69.0
* *(deps)* Update dependency axios to v1.19.0
* *(deps)* Update vueuse to v14.4.0
* *(deps)* Update dependency flatted to v3.4.4
* *(deps)* Update dependency markdown-it to v15
* *(deps)* Update pnpm/action-setup action to v6.0.10
* *(deps)* Update pnpm to v11.19.0
* *(deps)* Update danielroe/provenance-action digest to 193227b
* *(deps)* Update dependency ip-address to v10.4.0
* *(deps)* Update playwright to v1.62.1
* *(deps)* Update module github.com/danielgtaylor/huma/v2 to v2.39.1
* *(deps)* Update node.js to v24.19.0
* *(deps)* Update dependency js-yaml@4 to v5.2.3
* *(deps)* Update dependency js-yaml to v5.2.3
* *(deps)* Update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.106.4
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.22.0
* *(deps)* Update dependency rollup to v4.62.4

### Documentation

* *(agents)* Explicit mention of no raw sql [skip ci]
* *(skill)* Ban plain tx.Sync on existing tables in the migration skill
* Update readme with LLM disclosure, update sponsors [skip ci] ([7f7d61f](7f7d61fe5d3bfbab327e2ca31180cdd564c8691c))

### Features

* *(api/v2)* Add bulk task creation endpoint
* *(audit)* Audit full personal data export requests
* *(desktop)* Add a Content Security Policy to the app window (#3351)
* *(dev)* Add paseo config
* *(mage)* Add generate:yaegi-symbols and check:yaegi-symbols targets
* *(tasks)* Calculate top-of-view positions per batch
* *(tasks)* Generalize task creation to batches
* *(tasks)* Add BulkTaskCreation model
* *(tasks)* Update saved-filter views once per creation batch
* *(tasks)* Add bulk creation to the task service
* *(tasks)* Add bulk quick-add creation to the task store
* *(tasks)* Create quick-add tasks through the bulk endpoint

### Miscellaneous Tasks

* *(i18n)* Update translations via Crowdin
* Cleanup dead code ([1e081d3](1e081d34a7107302f05d614ba8233297a5d68319))

### Other

* *(lint)* Forbid plain Sync in migrations via forbidigo
* *(other)* Drop unused contents: write from generate-swagger-docs
* *(other)* [skip ci] Updated swagger docs
* *(other)* Auto-regenerate yaegi symbols alongside swagger docs
* *(other)* [skip ci] Updated yaegi symbols

### Performance

* *(tasks)* Index task_positions on (project_view_id, position)

### Refactor

* *(projects)* Resolve read permissions for many projects at once
* Drop redundant link share branch in comment permissions ([d545e3b](d545e3bbb14bb606d86bffe73e11c926ce1af378))

### Testing

* *(api-tokens)* Match permission checkbox name exactly
* *(e2e)* Cover multiline creation order and subtasks
* *(models)* Restore notification faking after user delete tests
* *(ratelimit)* Assert exact statuses instead of absence of 500
* Guard schema-link creation for all v2 response types ([f02df25](f02df25510827fda377e9e40bdc2b7bc06ae66d1))
* Guard parent_project_id in project responses ([aa62c00](aa62c00b780e7493b3a276e408805284aa437590))
* Cover link share principal confusion at the HTTP layer ([2b1558e](2b1558e8dfc9cda9b13fb52baac108108b9c3059))
* Assert link share attachments are not attributed to a colliding user ([4b35f5d](4b35f5d7e2ca93681bdd7ed29208682a31aeb816))

## [2.4.0] - 2026-07-19

### Bug Fixes

* *(a11y)* Make list view task links keyboard focusable and openable with Enter
* *(a11y)* Show a visible focus ring on checkboxes and other focusable controls
* *(a11y)* Make task title keyboard editable
* *(a11y)* Pick label text color by actual WCAG contrast ratio
* *(a11y)* Fix light theme contrast of success and danger text
* *(a11y)* Make kanban cards reachable and openable by keyboard
* *(a11y)* Show a keyboard-only focus ring on text inputs and editable titles
* *(a11y)* Move focus to main content when the skip link is activated
* *(a11y)* Add accessible names to all icon-only buttons
* *(a11y)* Login tab order, announced errors, combobox pattern, named dialogs and selects (#3228)
* *(a11y)* Expose expanded, sort, result-count and toggle states to assistive technology
* *(a11y)* Contrast tokens, empty-title feedback, structure and landmarks (#3234)
* *(a11y)* Render the kanban bucket footer as a list item
* *(a11y)* Un-nest the attachment rows
* *(a11y)* Keep the auth hero heading readable with a gradient scrim
* *(a11y)* Label the bucket selector with its purpose and current bucket
* *(a11y)* Announce comment and attachment counts on task cards and rows
* *(a11y)* Make the editor toolbar a single tab stop with roving focus
* *(admin)* Reload created user before returning in admin create handler
* *(ai)* Correct snake_case in json instructions
* *(api)* Uppercase project identifier before by-index lookup
* *(api)* Close the user data export reader after download
* *(api)* Export api-token permission groups in snake_case
* *(api)* Return 200 instead of 500 when listing attachments on a task with none
* *(api)* Derive API-token ownership from a verified user principal (GHSA-vvcv-vpph-h844)
* *(api)* Reject link shares on reaction and task-read endpoints (consistency; GHSA-vvcv-vpph-h844)
* *(api/docs)* Make redoc load docs.json from public URL
* *(api/docs)* Use Base in redoc template
* *(api/v2)* Publish OpenAPI Servers and make schemas publicly fetchable
* *(api/v2)* Return generic 401 instead of leaking internal auth error
* *(api/v2)* Don't leak internal error detail in 5xx responses
* *(api/v2)* Dedupe BucketConfigurationMode enum tag
* *(api/v2)* Guard against nil bucket configuration elements
* *(api/v2)* Scope project view delete to its parent project
* *(api/v2)* Apply rate limit before the admin gate
* *(api/v2)* Accept real image content-types on avatar upload
* *(api/v2)* Align avatar upload body limit with global overhead
* *(api/v2)* Reject non-decodable images (e.g. SVG) on avatar upload with 400
* *(api/v2)* Keep include_public out of the team body schema
* *(api/v2)* Omit project max_permission (null) when not expanded
* *(api/v2)* Drop ETag/conditional read on project get
* *(api/v2)* Map ValidationHTTPError to its HTTP status
* *(api/v2)* Return 200 from notifications mark-all (creates nothing)
* *(api/v2)* Group time-entries token routes under their own scope
* *(api/v2)* Expose v2-only token route groups via the routes endpoint
* *(api/v2)* Return ErrProjectDoesNotExist for unknown project identifiers
* *(api/v2)* Gate /register at registration time, not per request
* *(api/v2)* Close export reader when commit fails before streaming
* *(assignees)* Resolve 500 error when reading task assignees
* *(assignees)* Use db.ILIKE helper for assignee search count query
* *(attachments)* Keep blob mime type so pdf previews open inline (#3157)
* *(audit)* Handle reopen failure after a failed rotation
* *(audit)* Only attribute the logout event to user tokens
* *(auth)* Tolerate string booleans in oidc provider config (#2599)
* *(auth)* Make refresh token path respect to public URL
* *(auth)* Cleanup getRefreshTokenCookiePath implementation
* *(auth)* Don't panic on /token/test with API token
* *(auth)* Remove stale OIDC callback lock
* *(auth)* Roll back on commit failure in DeleteSession
* *(auth)* Return ErrAccountLocked for locked accounts on login
* *(auth)* Build OIDC end-session URL with RP-Initiated Logout params (#2943)
* *(auth)* Preserve desktop authorize URL when not signed in (#2944)
* *(auth)* Link OIDC username fallback on preferred_username, not just sub (#2945)
* *(auth)* Dedupe and retry token refresh to prevent spurious logouts (#2948)
* *(auth)* Allow api tokens to access global v2 task list endpoint
* *(auth)* Use binddn as group sync dn instead of userbind
* *(auth)* Require verified email before OIDC email-fallback account linking (GHSA-xv7q-fvmc-jx96)
* *(auth)* Reject API tokens at the OAuth authorize endpoint (GHSA-v3p6-34mc-hj7v)
* *(caldav)* Return 404 when trying to access a project that cannot exist with CalDAV (#2796)
* *(caldav)* Store markdown descriptions as HTML, skip spurious updates
* *(caldav)* Compute VTODO DURATION components correctly (#3155)
* *(caldav)* Parse ISO 8601 week durations in reminder triggers (#3183)
* *(ci)* Skip interactive prompt in nixpkgs update workflow
* *(ci)* Use working model
* *(ci)* Don’t close issue directly
* *(ci)* Add mage aliases for pacakge releases
* *(ci)* Configure gpg loopback pinentry for reprepro signing
* *(ci)* Sign APT Release files manually instead of via reprepro gpgme
* *(ci)* Install makepkg for repo-add utility scripts
* *(ci)* Rename .archlinux files to .pkg.tar.zst for repo-add
* *(ci)* Add debug step to list incoming package files
* *(ci)* Add deeper debug for archlinux/pacman package contents
* *(ci)* Install libarchive-tools for repo-add bsdtar dependency
* *(ci)* Set RELEASE_VERSION to avoid git dependency in containers
* *(ci)* Add libc6-compat for Alpine, fix S3 upload glob, add debug
* *(ci)* Inline APK repo generation to avoid glibc binary on Alpine
* *(ci)* Skip desktop .apk in APK repo, not a valid Alpine package
* *(ci)* Revert S3 glob to **/* and clean up directories before upload
* *(ci)* Update s3-action to skip directories during upload
* *(ci)* Pin s3-action to main branch
* *(ci)* Exclude package files from repo metadata upload
* *(ci)* Write GPG key directly to file instead of importing and exporting
* *(ci)* Resolve symlinks before upload instead of deleting them
* *(ci)* Commit newly added Crowdin translation files
* *(ci)* Escape ${{ secrets.* }} mention in release-binaries description
* *(ci)* Switch release composite actions to unstable on non-tag builds
* *(ci)* Drop "./" from PACKAGE_OUTPUT_DIR so strip-path-prefix matches
* *(ci)* Generate config.yml.sample in release-os-package for vikunja
* *(ci)* Copy pnpm-workspace.yaml into Docker frontend build
* *(cli)* Guard last admin on scheduled CLI deletion path
* *(cli)* Drain the mail queue before user commands exit
* *(comments)* Even padding around comment message
* *(db)* Interpolate table identifiers in truncate instead of binding them
* *(desktop)* Rebuild tray menu in place instead of recreating the Tray
* *(desktop)* Support Ctrl and mouse-wheel zoom shortcuts
* *(desktop)* Drop redundant zoom clamp
* *(desktop)* Show tray icon in packaged builds
* *(desktop)* Quit on SIGTERM and SIGINT
* *(desktop)* Show hidden window when relaunched from tray
* *(desktop)* Set the main window icon on Linux
* *(desktop)* Register vikunja-desktop:// scheme handler for AppImage (#3203)
* *(docker)* Make /tmp world-writable so exports work under any UID
* *(editor)* Render floating popups inside the task dialog (Kanban popup)
* *(editor)* Render link prompt inside the task dialog so it works in the Kanban popup (#2940)
* *(editor)* Make link prompt a sub-modal — Escape cancels it without closing the task dialog
* *(events)* Build event doers without re-fetching the user
* *(events)* Handle nil auth when building event doers
* *(export)* Treat a missing export meta row as no export in the status
* *(files)* Never cache file downloads in v1 or v2
* *(filter)* Accept non-zero-padded dates in task filters
* *(filters)* Resolve relative and absolute date filters in UTC (#3181) 🤖🤖🤖 (#3229)
* *(frontend)* Render editor popups inside modal dialog top-layer
* *(frontend)* Guard caldav and totp settings routes when disabled
* *(frontend)* Guard Object.keys against null in refactored helpers
* *(frontend)* Restore tablet pagination layout (space-between + flex order)
* *(frontend)* Make sw.ts respect to frontend base URL
* *(frontend)* Fix hard-coded API base in checkAndSetApiUrl.ts
* *(frontend)* Use import.meta.env.MODE instead of DEV for testid directive
* *(frontend)* Respect week_start setting when language is not explicitly set
* *(frontend)* Add postcss-html as explicit devDependency
* *(frontend)* Focus quick actions input after modal opens
* *(frontend)* Respect user's 12h/24h time format in date pickers
* *(frontend)* Extend checkbox hit target to 44x44
* *(frontend)* Skip task detail on label and checkbox clicks
* *(frontend)* Scope checkbox hit-area pseudo to the task row
* *(frontend)* Ensure text color inherits in filter autocomplete component
* *(frontend)* Prevent avatar layout shift while loading
* *(frontend)* Wrap notifications in Teleport to appear above modals for #2744
* *(frontend)* Fix buttons alignments in rtl direction
* *(frontend)* Restore quick actions menu styling and height limit
* *(frontend)* Auto-refresh relative dates as time passes
* *(frontend)* Scroll tall default modals instead of clipping their top
* *(frontend)* Zero seconds on api token custom expiry date
* *(frontend/kanban)* Honor server bucket redirect on drag (#2618)
* *(frontend/oidc)* Prefix frontend base to redirect URL
* *(frontend/vite)* Configure vite dev proxy to handle frontend path
* *(gantt)* Preserve horizontal scroll when focusing a task bar
* *(kanban)* Prevent task taps from leaking through the sticky add-task footer on touch devices
* *(kanban)* Count tasks in bucket, not filter total, for saved-filter bucket limits
* *(kanban)* Upsert race condition in kanban task bucket sync (#2938)
* *(kanban)* Authorize body task_id when moving a task into a bucket (GHSA-5pg6-m483-7vrg)
* *(kanban)* Prevent cross-tenant bucket relocation via project_view_id mass-assignment (GHSA-569v-q83c-3j3g)
* *(kanban)* Pin link-share task collection view to the share's project (GHSA-rj9j-8772-4h6c)
* *(keyvalue)* Treat undecodable cached values as a cache miss
* *(labels)* Report owner-level max_permission
* *(labels)* Explain why link-share users can't create labels (#3233)
* *(license)* Degrade to free when servers unreachable or key rejected
* *(link-sharing)* Resolve share read permission via project id so by-id reads work
* *(migration)* Reuse existing labels on re-import
* *(migration)* Tolerate non-numeric values in TickTick CSV exports
* *(migration)* Don't drop TickTick tasks sharing a malformed id
* *(migration)* Fail loudly if a deduplicated position pair has no row
* *(modal)* Open dialog reliably in electron desktop
* *(modal)* Clear stale data-closing flag when re-opened mid-close
* *(modal)* Skip showModal if enabled flipped false before mount
* *(modal)* Print full content of modal dialogs
* *(models)* Allow user-delete cascade to complete for disabled creators
* *(models)* Make API tokens work on /api/v2 routes
* *(models)* Validate API token permissions against v1+v2 route union
* *(notifications)* Pass lang to overdue reminder translation
* *(notifications)* Skip logo attachment for conversational mails
* *(notifications)* Strip remote images from notification emails
* *(notifications)* Refresh embedded users when reading notifications
* *(notifications)* Log unexpected user refresh failures
* *(notifications)* Use full user so notifications show display name
* *(notifications)* Queue mails only after the notification row is committed (#3150)
* *(notifications)* Render Markdown in plain-text emails (#3219)
* *(oauth2server)* Accept all loopback redirect forms
* *(postgres)* Resolve all statements against the configured schema (#3156)
* *(print)* Hide bucket select icon
* *(print)* Hide description editor when no description is present
* *(print)* Hide reaction create button
* *(project)* Replace CAST(... AS int) with CASE WHEN for MySQL 8 compat
* *(projects)* Enforce write permission on target parent when duplicating a project (GHSA-f27p-pw2p-9pr4)
* *(quick-add)* Don't abort task creation when a label can't be created (#3232)
* *(relations)* Correctly position quick add magic hint (#2766)
* *(routes)* Set Cache-Control: no-store on /api/v2 too
* *(routes)* Apply rate-limit and metrics middleware to /api/v2
* *(routes)* Generate request IDs at the start of the middleware chain
* *(search)* Mirror ParadeDB BM25 matching into the subtask parent search condition
* *(security)* Clear plaintext user tokens for reset/confirm/deletion (GHSA-r6w9-259g-gwrv)
* *(security)* Hash password-reset, email-confirm and deletion tokens at rest (GHSA-r6w9-259g-gwrv)
* *(security)* Require Admin to detach a project from its parent (GHSA-44v6-7fxq-vgf4)
* *(security)* Reject cross-project views in ProjectView Can{Delete,Update} (GHSA-gg93-x632-9ccv)
* *(static)* Correct the API_URL value to replace in index.html
* *(task)* Print styles
* *(task)* Don't drop the list-view done save during the check animation
* *(task)* Recurring tasks return to original bucket when no default is set (#2806)
* *(task-comments)* Derive update event doer from authenticated user
* *(tasks)* Let getCommentUrl handle frontendUrl including sub-path
* *(tasks)* Disable task glance tooltip on touch devices
* *(tasks)* Prevent duplicate task_positions rows and stale identifiers
* *(tasks)* Add labels sequentially when the backend db serializes writes
* *(tasks)* Reset description checklist when a recurring task recurs (#2941)
* *(tasks)* Show filter-matched subtasks whose parent is filtered out (#2952)
* *(tasks)* Prevent position race conditions with atomic upserts and locking (#3098)
* *(tasks)* Bump project and task updated times when task sub-entities change
* *(tasks)* Make subtask root condition NULL-safe and search-aware (#3197)
* *(time-tracking)* Reject inverted time-entry intervals
* *(time-tracking)* Cap smart-fill start at now so the range is never inverted
* *(tooltip)* Show tooltips in top layer when inside modal dialog
* *(ui)* Make code element background dark-mode aware and harden config store
* *(user)* Skip last-admin guard when target is already unreachable
* *(user)* Correct week_start validation range
* *(user)* Stop double-encoding FrontendSettings on UpdateUser (#2793)
* *(veans)* Preserve unsent task fields on update via PATCH (#2962)
* *(views)* Persist list/table sort across sidebar navigation (#2778)
* *(webhook)* Use same casing for basic auth fields (#2688)
* Fatal with clear message when keyvalue type is redis but redis is not enabled ([85cfadc](85cfadc5b0ffb3e00a560489905b8a9840503664))
* Prevent package postinstall hang when generating jwt secret ([9456223](94562235564e69cb20fe6196f690d6763d4daee8))
* Respect allow_icon_changes config on web and desktop ([fb6f16a](fb6f16addecc3ee4012aeabdec253a35b454926a))
* Dispatch pending events after user creation commits ([b867109](b86710903b89548d0b7f8a739360a56706ea2784))
* Blur quick add input on escape ([5edc7b5](5edc7b5160fc573be25a2611754e324ad1291c0f))
* Don't re-login after logout when OIDC auto-redirect is enabled ([e25ca7a](e25ca7ab9af5f50243e59b35e3ae50828bbcc46b))
* Use correct type for permission error ([e1afa03](e1afa039cb08f35cd5c100b1a8872ffe4e471af8))
* Adapt to sentry-go v0.47 API changes ([c7413a1](c7413a1d868734dc8afbe59d0983021916718769))
* Resolve golangci-lint v2.12 findings ([93f8808](93f88084de7b4a74f5c74d19de728318b040959e))
* GCS signing issue (#2920) ([7ae80c0](7ae80c073b367724ed7b361051adcf9c94c33e05))
* Create saved filter positions before the fetch query (#3084) ([f11c90c](f11c90ca6b37692fff701657e7bad564055819b2))
* Assign bot-created projects to the bot's owner ([61d74ee](61d74ee2efec4fea6cda0036436f72f84d693e92))
* Embed frontend assets with names starting with _ or . ([568b367](568b36716426ef819fa830c556dd945a5c6e7668))
* Dispatch pending events in admin handlers ([39bbf8d](39bbf8d006953addb34d4a49a2d1c0dc46947f11))
* Only audit denied admin access for confirmed non-admins ([7217604](72176040106152e83e58c9212ce719b52d5f9015))
* Use correct label for imported tasks 'project' ([d8b4b49](d8b4b49016eefe6cde8b0e9e77a1d58311884d5b))
* Hide license-gated routes from api token scope list (#3216) ([e2c09d5](e2c09d593ca92ab582ce605f711ce4e8e7ac063a))
* Interpolate dynamic values into translated error toasts ([f388015](f388015ddaa82915197183fbed35d6a31d5bc381))
* Disable echo group 404 auto-registration to keep pre-5.3.0 routing behavior ([f76e405](f76e405b6cf3a3399487b59a9b180fd9da454fca))

### Dependencies

* *(deps)* Bump axios from 1.13.5 to 1.15.0 in /frontend
* *(deps)* Update dependency wait-on to v9.0.5
* *(deps)* Update dependency stylelint to v17.7.0
* *(deps)* Update dev-dependencies
* *(deps)* Patch follow-redirects and basic-ftp security vulnerabilities
* *(deps)* Update dependency stylelint to v17.8.0
* *(deps)* Update dependency postcss to v8.5.10
* *(deps)* Update dependency electron to v40.9.1
* *(deps)* Bump dompurify from 3.3.2 to 3.4.0 in /frontend
* *(deps)* Update dev-dependencies to v8.59.0
* *(deps)* Update dev-dependencies to v4.2.3
* *(deps)* Pin dependency otplib to 12.0.1
* *(deps)* Update dependency caniuse-lite to v1.0.30001790
* *(deps)* Bump github.com/Azure/go-ntlmssp
* *(deps)* Bump go.opentelemetry.io/otel from 1.40.0 to 1.41.0
* *(deps)* Bump workbox-precaching to 7.4.1 to match workbox-cli
* *(deps)* Bump axios from 1.15.0 to 1.15.2 in /frontend
* *(deps)* Update dependency vite to v7.3.3
* *(deps)* Update dev-dependencies to v4.3.0
* *(deps)* Group node and pnpm updates across mise and version files
* *(deps)* Update dependency caniuse-lite to v1.0.30001793
* *(deps)* Bump brace-expansion from 5.0.5 to 5.0.6 in /frontend
* *(deps)* Update dependency vue-tsc to v3.3.0
* *(deps)* Update dev-dependencies to v8.59.4
* *(deps)* Bump @babel/plugin-transform-modules-systemjs to 7.29.4
* *(deps)* Bump fast-uri to 3.1.2
* *(deps)* Bump ip-address to 10.2.0
* *(deps)* Bump postcss to >=8.5.10 to fix XSS via unescaped </style>
* *(deps)* Bump @xmldom/xmldom to 0.8.13
* *(deps)* Bump js-cookie from 3.0.5 to 3.0.7 in /frontend
* *(deps)* Bump tmp to >=0.2.6 to fix path traversal vulnerability
* *(deps)* Bump qs to 6.15.2 in desktop
* *(deps)* Bump ip-address to >=10.1.1 in desktop workspace
* *(deps)* Bump axios from 1.15.2 to 1.16.0 in /frontend
* *(deps)* Update dependency vue-tsc to v3.3.3
* *(deps)* Add huma/v2 and align transitive deps
* *(deps)* Update dev-dependencies to v8.60.1
* *(deps)* Update dev-dependencies to v10.9.2
* *(deps)* Update dev-dependencies to v26.14.0
* *(deps)* Update devenv
* *(deps)* Update dev-dependencies to v8.61.0
* *(deps)* Update dev-dependencies to v40.10.3
* *(deps)* Update shell-quote to 1.8.4
* *(deps)* Bump tmp to >=0.2.7 to fix path traversal advisory
* *(deps)* Force esbuild >=0.28.1 to fix transitive advisories
* *(deps)* Bump dompurify to 3.4.9 to fix XSS advisories
* *(deps)* Force form-data >=4.0.6 to fix unsafe boundary advisory
* *(deps)* Tighten tar override to >=7.5.16
* *(deps)* Force markdown-it >=14.2.0 to fix ReDoS advisory
* *(deps)* Force launch-editor >=2.14.1
* *(deps)* Force @babel/core >=7.29.6
* *(deps)* Bump js-yaml to >=4.2.0 where possible
* *(deps)* Update dev-dependencies to v10.5.0
* *(deps)* Update dev-dependencies to v20.10.6
* *(deps)* Bump dompurify from 3.4.9 to 3.4.11 in /frontend
* *(deps)* Update dev-dependencies to v4.62.1
* *(deps)* Update dev-dependencies to v4.62.2
* *(deps)* Bump desktop undici to patched versions
* *(deps)* Pin dependencies
* *(deps)* Update docker/dockerfile:1 docker digest to 87999aa
* *(deps)* Update tiptap to v3.27.1
* *(deps)* Update actions/cache action to v6
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.25.x docker digest to 57c6285
* *(deps)* Update postgres:18 docker digest to 4aabea7
* *(deps)* Update node.js to cd6fb7e
* *(deps)* Update actions/checkout action to v7
* *(deps)* Update dependency @floating-ui/dom to v1.7.6
* *(deps)* Update dependency dayjs to v1.11.21
* *(deps)* Update dependency marked to v17.0.6
* *(deps)* Update dependency sortablejs to v1.15.7
* *(deps)* Update dependency nanoid to v5.1.16
* *(deps)* Update dependency ufo to v1.6.4
* *(deps)* Update module github.com/arran4/golang-ical to v0.3.5
* *(deps)* Update module github.com/coder/websocket to v1.8.15
* *(deps)* Update module github.com/go-ldap/ldap/v3 to v3.4.13
* *(deps)* Update actions/ai-inference action to v2.1.1
* *(deps)* Update module github.com/golang-jwt/jwt/v5 to v5.3.1
* *(deps)* Update module github.com/labstack/echo-jwt/v5 to v5.0.1
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.1.4
* *(deps)* Update module github.com/sahilm/fuzzy to v0.1.3
* *(deps)* Update node.js to v24.18.0
* *(deps)* Update playwright to v1.61.1
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v11.2.4
* *(deps)* Update go to 1.26.4 in all places
* *(deps)* Update dependency vue to v3.5.39
* *(deps)* Update module github.com/threedotslabs/watermill to v1.5.2
* *(deps)* Update module github.com/wneessen/go-mail to v0.7.3
* *(deps)* Update aws-sdk-go-v2 monorepo
* *(deps)* Update dependency axios to v1.18.1
* *(deps)* Update pnpm to v10.34.4
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.47
* *(deps)* Update module github.com/aws/smithy-go to v1.27.3
* *(deps)* Update dependency @sentry/vue to v10.62.0
* *(deps)* Update dependency vue-i18n to v11.4.6
* *(deps)* Update golangci/golangci-lint-action action to v9.3.0
* *(deps)* Update font awesome
* *(deps)* Update module github.com/bbrks/go-blurhash to v1.2.0
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.19.0
* *(deps)* Update module github.com/fatih/color to v1.19.0
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.21.0
* *(deps)* Update module github.com/labstack/echo/v5 to v5.2.1
* *(deps)* Update module golang.org/x/crypto to v0.53.0
* *(deps)* Update module github.com/magefile/mage to v1.17.2
* *(deps)* Update vueuse to v14.3.0
* *(deps)* Update module xorm.io/xorm to v1.4.1
* *(deps)* Update module github.com/danielgtaylor/huma/v2 to v2.38.0
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.10.0
* *(deps)* Update module github.com/hashicorp/go-version to v1.9.0
* *(deps)* Update module golang.org/x/term to v0.44.0
* *(deps)* Update module github.com/lib/pq to v1.12.3
* *(deps)* Update module golang.org/x/image to v0.43.0
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.26.x docker digest to 9887b39
* *(deps)* Update dependency undici@6 to v8
* *(deps)* Update actions/create-github-app-token action to v3
* *(deps)* Update dependency stylelint to v17.14.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.47.0
* *(deps)* Update module golang.org/x/net to v0.56.0
* *(deps)* Update dependency golangci/golangci-lint to v2.12.2
* *(deps)* Update module github.com/schollz/progressbar/v3 to v3.19.1
* *(deps)* Update dependency tar to v7.5.19
* *(deps)* Update eslint to v10
* *(deps)* Update github artifact actions
* *(deps)* Update docker/setup-buildx-action action to v4
* *(deps)* Update magefile/mage-action action to v4
* *(deps)* Update docker/metadata-action action to v6
* *(deps)* Update docker/login-action action to v4
* *(deps)* Update docker/build-push-action action to v7
* *(deps)* Update low-risk dev-dependency majors
* *(deps)* Update cachix/install-nix-action action to v31
* *(deps)* Update actions/stale action to v10
* *(deps)* Update dependency undici@7 to v8
* *(deps)* Update actions/github-script action to v9
* *(deps)* Update dependency postcss to v8.5.16
* *(deps)* Update dependency marked to v18
* *(deps)* Pin cachix/install-nix-action action to v31.10.6
* *(deps)* Update docker/login-action action to v4.3.0
* *(deps)* Update charmbracelet bubbletea and lipgloss to v2
* *(deps)* Update docker/metadata-action action to v6.2.0
* *(deps)* Update docker/setup-buildx-action action to v4.2.0
* *(deps)* Update softprops/action-gh-release action to v3
* *(deps)* Update pnpm/action-setup action to v6
* *(deps)* Update typescript to v6
* *(deps)* Update danielroe/provenance-action digest to 83ae780
* *(deps)* Update vite to v8
* *(deps)* Update module charm.land/bubbletea/v2 to v2.0.8
* *(deps)* Update module charm.land/lipgloss/v2 to v2.0.5
* *(deps)* Update dependency vue-router to v5
* *(deps)* Update dependency electron to v42
* *(deps)* Upgrade to pnpm 11 and migrate config to pnpm-workspace.yaml
* *(deps)* Update pnpm to 11 in devenv
* *(deps)* Lock file maintenance
* *(deps)* Update dependency js-yaml to v5.2.1
* *(deps)* Update dependency picomatch to v4.0.5
* *(deps)* Update dependency js-yaml@4 to v5.2.1
* *(deps)* Update dependency markdown-it to v14.3.0
* *(deps)* Update dependency serialize-javascript to v7.0.7
* *(deps)* Update docker/login-action action to v4.4.0
* *(deps)* Migrate rollup override to pnpm catalog
* *(deps)* Update dependency @sentry/vue to v10.63.0
* *(deps)* Update module github.com/wneessen/go-mail to v0.8.0
* *(deps)* Update dependency undici@6 to v8.6.0
* *(deps)* Update dependency undici@7 to v8.6.0
* *(deps)* Update dependency electron to v43
* *(deps)* Update module golang.org/x/text to v0.39.0
* *(deps)* Update module code.dny.dev/ssrf to v0.3.0
* *(deps)* Update pnpm to v11.10.0
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.26.x docker digest to b00957d
* *(deps)* Update danielroe/provenance-action digest to da28a90
* *(deps)* Update dependency go to v1.26.5
* *(deps)* Update postgres:18 docker digest to 3111367
* *(deps)* Update dependency undici@7 to v8.7.0
* *(deps)* Update module golang.org/x/sys to v0.47.0
* *(deps)* Update module golang.org/x/sync to v0.22.0
* *(deps)* Update postgres:18 docker digest to 22c89fe
* *(deps)* Update module golang.org/x/image to v0.44.0
* *(deps)* Update dependency undici@6 to v8.7.0
* *(deps)* Update module golang.org/x/term to v0.45.0
* *(deps)* Update tiptap to v3.27.2
* *(deps)* Update module golang.org/x/net to v0.57.0
* *(deps)* Update module github.com/wneessen/go-mail to v0.8.1
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.20.0
* *(deps)* Update cachix/install-nix-action action to v31.10.7
* *(deps)* Update actions/stale action to v10.4.0
* *(deps)* Update tiptap to v3.27.3
* *(deps)* Update dependency @sentry/vue to v10.64.0
* *(deps)* Update module github.com/yuin/goldmark to v1.8.4
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.3.1
* *(deps)* Update dependency vite to v8.1.4
* *(deps)* Update danielroe/provenance-action digest to 97ee003
* *(deps)* Update softprops/action-gh-release action to v3.0.2
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.48
* *(deps)* Update postgres:18 docker digest to b913fd5
* *(deps)* Update dependency postcss to v8.5.17
* *(deps)* Update dependency dompurify to v3.4.12
* *(deps)* Update cachix/install-nix-action action to v31.11.0
* *(deps)* Update dependency @sentry/vue to v10.65.0
* *(deps)* Update dependency @floating-ui/dom to v1.8.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.48.0
* *(deps)* Update dependency tar to v7.5.20
* *(deps)* Update postgres:18 docker digest to 32ca0af
* *(deps)* Update dependency postcss to v8.5.19
* *(deps)* Update pnpm to v11.11.0
* *(deps)* Update actions/setup-node action to v6.5.0
* *(deps)* Replace vendored humaecho5 with upstream humaecho adapter (#3205)
* *(deps)* Update dependency @sentry/vue to v10.66.0
* *(deps)* Update actions/setup-go action to v7
* *(deps)* Update actions/setup-node action to v7
* *(deps)* Update dependency vue-router to v5.2.0
* *(deps)* Update pnpm to v11.13.1
* *(deps)* Update tiptap to v3.27.4
* *(deps)* Update module github.com/go-ldap/ldap/v3 to v3.4.14
* *(deps)* Update module github.com/aws/smithy-go to v1.27.4
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.3.2
* *(deps)* Update module github.com/labstack/echo-jwt/v5 to v5.0.2
* *(deps)* Update dependency marked to v18.0.6
* *(deps)* Update module github.com/aws/aws-sdk-go-v2/service/s3 to v1.105.2
* *(deps)* Update dependency nanoid to v6
* *(deps)* Update dependency vue to v3.5.40
* *(deps)* Update crowdin/github-action action to v2.16.4
* *(deps)* Update dependency pinia to v4
* *(deps)* Update module github.com/labstack/echo/v5 to v5.3.0
* *(deps)* Update font awesome to v7.3.1
* *(deps)* Update tiptap to v3.28.0
* *(deps-dev)* Bump esbuild from 0.28.0 to 0.28.1 in /frontend

### Documentation

* *(agents)* Reference crudable and migration skills in AGENTS.md
* *(agents)* Add something about duplication [skip ci]
* *(agents)* Comments should document the why, not the what
* *(api/v2)* Add field and operation descriptions for labels
* *(api/v2)* Mark server-controlled label and user fields read-only
* *(api/v2)* Mark error code field read-only
* *(api/v2)* Keep registrar godoc attached; clarify registry concurrency + ordering
* *(api/v2)* Mark team external_id read-only
* *(api/v2)* Tag LinkSharing fields for the v2 schema
* *(api/v2)* Tag Webhook fields for the v2 schema
* *(api/v2)* Add doc/readOnly tags to notification model fields
* *(api/v2)* Tag project user share fields for the v2 schema
* *(api/v2)* Tag SavedFilter fields for the v2 schema
* *(api/v2)* Annotate TeamMember fields for the v2 schema
* *(api/v2)* Tag project team share fields for the v2 schema
* *(api/v2)* Tag bulk assignee fields for the v2 schema
* *(api/v2)* Tag task bucket fields for the v2 schema
* *(api/v2)* Tag project duplication fields for the v2 schema
* *(api/v2)* Tag bulk task fields for the v2 schema
* *(api/v2)* Tag task relation fields for the v2 schema
* *(api/v2)* Tag reaction fields for the v2 schema
* *(api/v2)* Tag task position fields for the v2 schema
* *(api/v2)* Tag bulk label fields for the v2 schema
* *(api/v2)* Tag task fields for the v2 schema
* *(api/v2)* Tag task attachment fields for the v2 schema
* *(api/v2)* Tag CalDAV token fields for the v2 schema
* *(api/v2)* Tag TOTP fields for the v2 schema
* *(audit)* Add package documentation
* *(frontend)* Document styles architecture and token system
* *(models)* Add doc and readOnly tags to Session fields for v2
* *(models)* Tag APIToken fields for v2 OpenAPI reflection
* *(models)* Tag TaskAssignee fields for the v2 schema
* *(search)* Describe the actual constant-score relevance semantics
* *(skills)* Hint at readOnly tags for server-controlled v2 fields
* *(skills)* Document v2 self-registration pattern
* *(skills)* Note v2 query params must be direct fields on the handler input
* *(task-comments)* Trim comments to the non-obvious why
* *(veans)* Add README with quick-start guide
* *(veans)* AGENTS.md cheat sheet for coding agents
* *(webhooks)* Version-qualify the events endpoint link in the events field doc
* Add api-v2-routes skill and freeze /api/v1 ([d2a3186](d2a3186b3ed40214b9c385284868d7f10e573811))
* Redirect translation requests to translation guide ([a35518a](a35518a099b3c5561a06e43af27608af5f93397b))
* Trim wordy comments to load-bearing whys ([fb4bca3](fb4bca34ddd9ce2ed55bc7c184255a6f418119d6))
* Trim wordy comments in v2 notifications ([604e585](604e5850bc32d95df22141083b44a83a53a290a5))
* Update contribution guidelines about AI generated code ([afbfda5](afbfda58d50ee8714dd920c2cdc504415f8ba256))
* Fix typo in autotls.enabled description ([123e480](123e4809f30433d71c986a3c8eab251af9dae894))
* Fix @Success 200 -> 201 on 5 PUT/Create endpoints ([44ed50d](44ed50d508d4da1c7bc46f73c8cd6ac01eafc7c4))

### Features

* *(a11y)* Add i18n keys for accessibility labels
* *(a11y)* Add skip navigation link and main landmark on auth pages
* *(a11y)* Add accessible names to icon-only buttons
* *(a11y)* Add aria-live region to toast notifications
* *(a11y)* Add accessible names to modal dialogs
* *(a11y)* Use autocomplete='new-password' on register form
* *(a11y)* Fix logo link accessible name to include 'Vikunja'
* *(a11y)* Associate form errors with input fields
* *(a11y)* Add labels to color picker and sort select
* *(a11y)* Fix heading hierarchy across pages
* *(a11y)* Add descriptive labels to task checkboxes
* *(a11y)* Associate errors with inputs in FormInput and FormSelect
* *(admin)* Add /admin route group and overview endpoint
* *(admin)* Add users/projects list endpoints and is_admin patch
* *(admin)* Add user status and delete endpoints with reassign owner
* *(admin)* Add create-user endpoint
* *(admin)* Add typed models for admin users and overview
* *(admin)* Add frontend admin shell, views, services, and routes
* *(admin)* Wire up /admin route group with all endpoints
* *(agents)* Add crudable skill for CRUDable + permissions guidance
* *(agents)* Add migration skill for DB migration safety
* *(api)* Add GET /projects/:project/tasks/by-index/:index endpoint
* *(api)* Bot token support via /tokens CRUD and bot_users_enabled flag
* *(api)* Accept project identifier in by-index task route
* *(api)* Lowercase project identifier before by-index lookup
* *(api)* Add v2 markdown conversion helpers
* *(api)* Exchange rich-text fields as markdown on v2
* *(api-v2)* Vendor scalar api docs bundle
* *(api/v2)* Declare JWTKeyAuth security scheme
* *(api/v2)* Enable AutoPatch for automatic JSON Merge Patch
* *(api/v2)* Port Label to per-operation Huma handlers
* *(api/v2)* Serve Scalar docs UI at /api/v2/docs
* *(api/v2)* Preserve Vikunja numeric error code in problem+json
* *(api/v2)* Add task duplicate action (#2815)
* *(api/v2)* Add project view routes
* *(api/v2)* Gate admin routes by feature + instance admin
* *(api/v2)* Serve user avatars
* *(api/v2)* Upload user avatar via multipart
* *(api/v2)* Add team CRUD endpoints
* *(api/v2)* Add nested task comment CRUD
* *(api/v2)* Add shared conditional read helper and document list params
* *(api/v2)* Report max_permission on label and project-view reads
* *(api/v2)* Add Project CRUD on /api/v2
* *(api/v2)* Report max_permission on task comment reads
* *(api/v2)* Report max_permission on team reads
* *(api/v2)* Add session list/delete on /api/v2
* *(api/v2)* Add task labels (create/list/delete) on /api/v2
* *(api/v2)* Add API token list/create/delete on /api/v2
* *(api/v2)* Add bot user CRUD on /api/v2
* *(api/v2)* Add link sharing (create/read/list/delete)
* *(api/v2)* Add task assignees (create/list/delete) on /api/v2
* *(api/v2)* Add project webhooks CRUD on /api/v2
* *(api/v2)* Enforce validation centrally in the Register wrapper
* *(api/v2)* Return 422 with invalid_fields for validation errors
* *(api/v2)* Add subscribe/unsubscribe on /api/v2
* *(api/v2)* Add notifications list/mark-read + mark-all on /api/v2
* *(api/v2)* Add project user shares CRUD on /api/v2
* *(api/v2)* Add saved filter CRUD on /api/v2
* *(api/v2)* Add team members (add/remove/admin-toggle) on /api/v2
* *(api/v2)* Add project team shares CRUD on /api/v2
* *(api/v2)* Add bulk assignee replacement on /api/v2
* *(api/v2)* Add task read-status marking on /api/v2
* *(api/v2)* Add kanban task-bucket moves on /api/v2
* *(api/v2)* Add project duplication on /api/v2
* *(api/v2)* Add bulk task updates on /api/v2
* *(api/v2)* Add task relations on /api/v2
* *(api/v2)* Add reactions on /api/v2
* *(api/v2)* Add task position updates on /api/v2
* *(api/v2)* Add bulk label replacement on /api/v2
* *(api/v2)* Add task CRUD on /api/v2
* *(api/v2)* Add task attachments on /api/v2
* *(api/v2)* Add CalDAV tokens on /api/v2
* *(api/v2)* Add TOTP 2FA on /api/v2
* *(api/v2)* Add user webhooks on /api/v2
* *(api/v2)* Add user account-deletion flow on /api/v2
* *(api/v2)* Add user account/settings on /api/v2
* *(api/v2)* Add task collection (task lists) on /api/v2
* *(api/v2)* Port OAuth migrators (Todoist, Trello, Microsoft To-Do)
* *(api/v2)* Add admin actions on /api/v2
* *(api/v2)* Add project background endpoints
* *(api/v2)* Add public instance info endpoint
* *(api/v2)* Add available webhook events endpoint
* *(api/v2)* Add user search endpoints
* *(api/v2)* Add public auth routes (register, password, confirm, link-share)
* *(api/v2)* Add OAuth 2.0 token and authorize endpoints
* *(api/v2)* Add token-check, token-routes and link-share renew endpoints
* *(api/v2)* Add project background upload on /api/v2
* *(api/v2)* Add file migrators (vikunja-file, ticktick, wekan) on /api/v2
* *(api/v2)* Add the generic CSV importer on /api/v2
* *(api/v2)* Add project background download and unsplash proxies
* *(api/v2)* Add e2e testing-support endpoints on /api/v2
* *(api/v2)* Add totp qr code endpoint
* *(api/v2)* Add user data export endpoints
* *(api/v2)* Add login and logout on /api/v2
* *(api/v2)* Add OpenID Connect callback on /api/v2
* *(api/v2)* Port refresh-token endpoint to /api/v2
* *(api/v2)* Expose healthcheck as a documented endpoint
* *(api/v2)* Expose notifications atom feed in the OpenAPI spec
* *(api/v2)* Expose websocket endpoint under /api/v2
* *(api/v2)* Add kanban bucket CRUD endpoints
* *(audit)* Add audit logging package
* *(audit)* Wire request-meta middleware and writer initialization
* *(audit)* Register the audited event surface
* *(audit)* Attribute failed logins to the originating request
* *(audit)* Emit the login event for the OAuth code exchange
* *(auth)* Include is_admin in JWT claims
* *(auth)* Reject password login for bot users
* *(auth)* Add GetAuthFromContext for Huma handlers
* *(auth)* Add OpenID provider availability monitoring and retry logic (#3145)
* *(avatar)* Use distinct marble palette for bot users
* *(build)* Add centralized release magefile module
* *(caldav)* Reject basic auth for bot users
* *(caldav)* Serialize task descriptions as markdown
* *(caldav)* Emit STATUS:NEEDS-ACTION for incomplete todos
* *(caldav)* Implement RFC 6578 sync-collection REPORT to sync task deletions
* *(ci)* Add multi-architecture support for OS package builds (#2610)
* *(ci)* Add publish-repos job for OS package repository metadata
* *(ci)* Sign RPM packages with GPG via nfpm
* *(ci)* Sign archlinux packages with GPG for pacman verification
* *(ci)* Add release-binaries and release-os-package composite actions
* *(cli)* Add user set-admin command (license-gated)
* *(client)* Add parent_project_id and position to Project wire type
* *(comments)* Treat quoted comment authors as implicit mentions
* *(comments)* Reply action with prefilled quote and jump-to-original chevron
* *(config)* Add license.key configuration option
* *(config)* Add service.enablebotusers flag
* *(config)* Add audit logging config keys
* *(date)* Show the matching preset name on the date-range button
* *(date)* Accept a null modelValue in DatepickerWithRange
* *(db)* Add license_status table migration
* *(db)* Add is_admin column to users
* *(editor)* Add lazy emoji data loader and filter
* *(editor)* Add EmojiList popup component
* *(editor)* Add emoji suggestion handler
* *(editor)* Add emoji TipTap extension
* *(editor)* Register emoji autocomplete extension
* *(editor)* Preserve comment-id on blockquotes
* *(editor)* Add focus style around the whole editor
* *(editor)* Allow setting image alt text (#3206)
* *(editor)* Prompt for alt text when inserting an image
* *(events)* Carry request metadata onto dispatched event messages
* *(events)* Add auth boundary events
* *(filters)* Add Tomorrow option to date range dropdown
* *(filters)* Generate open task saved filter on user creation
* *(filters)* Translate My Open Tasks title in frontend
* *(frontend)* Add FormInput primitive component
* *(frontend)* Add FormSelect primitive component
* *(frontend)* Add FormCheckbox primitive component
* *(frontend)* Expose isAdmin on current user and add config feature check
* *(frontend)* Introduce TimeDisplay component
* *(frontend)* Add bot user model support and badge
* *(frontend)* Add bot settings page and services
* *(frontend)* Apply quick add magic when creating related tasks
* *(frontend)* Add Atom feed settings page and notifications discovery (#2760)
* *(frontend)* Preload assignee list on click with current user first (#2704)
* *(i18n)* Add strings for quick add default reminders
* *(i18n)* Make Greek available in the language selector
* *(i18n)* Add persian to list of selectable languages
* *(init)* Integrate license validation into startup and shutdown
* *(init)* Use the hierarchical fuzzy picker for project selection
* *(input)* Add quick-select shortcuts to the Datepicker
* *(keyvalue)* Add RememberFor for TTL-cached values
* *(labels)* Let bot owners manage labels created by their bots
* *(license)* Add license key validation package
* *(license)* Expose enabled_pro_features on /info
* *(license)* Add runtime state snapshot and reload helpers
* *(logging)* Include user agent in HTTP access log
* *(mage)* Support existing branches in dev:prepare-worktree
* *(magefile)* Bidirectional translation key validation
* *(magefile)* Detect indirect api translation key references
* *(metrics)* Invalidate the user count cache on registration
* *(middleware)* Add RequireFeature and RequireSiteAdmin 404 gates
* *(middleware)* Normalize PHP-style array query params
* *(migration)* Add bot_owner_id column to users
* *(migration)* Import recurring tasks from todoist
* *(migration/wekan)* Import attachments from board export
* *(models)* Add BotUser CRUD wrapper
* *(models)* Accept v2 PATCH as alias for PUT in API token matcher
* *(models)* Let TaskCollection force a flat task list
* *(oauth2server)* Accept loopback redirect URIs
* *(packaging)* Add systemd security hardening to service
* *(permissions)* Site admins bypass all Can* checks (license-gated)
* *(picker)* Add hierarchical fuzzy project picker
* *(pro)* Admin password reset for existing users (#3085)
* *(project)* Add before-delete slot to ProjectSettingsDropdown
* *(projects)* Always store identifiers as uppercase (#2775)
* *(projects)* Make duplicating shares opt-in (#2932)
* *(projects)* Make gantt chart zoom in if there are space available
* *(reminders)* Add allowAbsolute prop to ReminderDetail
* *(richtext)* Add HTML to Markdown conversion
* *(richtext)* Add Markdown to HTML conversion with mention rebuild
* *(richtext)* Add markdown-domain change detection
* *(routes)* Scaffold /api/v2 Echo group
* *(search)* Rank ParadeDB search results by relevance
* *(search)* Add explicit relevance sort field
* *(search)* Boost title matches 1.5x over description matches
* *(settings)* Add quickAddDefaultReminders field to frontend settings
* *(settings)* Surface quick add default reminders in user settings
* *(sharing)* Sort team members by display name in UI and by ID in API (#2784)
* *(task)* Move new comment form to match sort order (#2789)
* *(tasks)* Add GetTaskByProjectAndIndex resolver
* *(tasks)* Enforce unique (project_id, index) via migration
* *(tasks)* Apply default reminders to quick-add tasks with due date
* *(tasks)* Soft-delete tasks with permanent deletion after 30 days (#3119)
* *(time-tracking)* Add the time_entries table migration
* *(time-tracking)* Add the time_entries model
* *(time-tracking)* Filter time entries with the task DSL
* *(time-tracking)* Expose time entries on the v2 API
* *(time-tracking)* Dispatch time-entry events
* *(time-tracking)* Count tracked time entries per task
* *(time-tracking)* Broadcast timer changes over websocket
* *(time-tracking)* Let clients subscribe to timer events
* *(time-tracking)* Add the v2 time-entry service
* *(time-tracking)* Add the time-tracking store
* *(time-tracking)* Extract the smart-fill start computation
* *(time-tracking)* Add the time-entry form
* *(time-tracking)* Add the time-entry list
* *(time-tracking)* Add the timer badge
* *(time-tracking)* Show a running-elsewhere badge in the header
* *(time-tracking)* Add the sidebar navigation entry
* *(time-tracking)* Add the task-detail time-tracking section
* *(time-tracking)* Add the time-tracking view
* *(time-tracking)* Configure the smart-fill start time in settings
* *(time-tracking)* Add favicon indicator for active time tracking sessions (#2937)
* *(user)* Add IsAdmin field to User struct
* *(user)* Extract last-admin guard and close invariant gaps
* *(user)* Support all weekdays as week start
* *(user)* Add BotOwnerID field and IsBot helper
* *(user)* Add bot-related error types
* *(user)* Reserve bot- username prefix for regular signup
* *(user)* Add CreateBotUser
* *(user)* Always include own bots in user search
* *(veans)* Scaffold Go module
* *(veans)* Add stable error envelope and code constants
* *(veans)* Add JSON HTTP client and wire types
* *(veans)* Add cobra root and version subcommand
* *(veans)* Add credential store with keychain, env, and file backends
* *(veans)* Add transient human auth flow
* *(veans)* Add .veans.yml schema and config helpers
* *(veans)* Add canonical status to bucket-title mapping
* *(veans)* Require APIToken.ExpiresAt with FarFuture sentinel
* *(veans)* Discover /routes for permission-group negotiation
* *(veans)* Orchestrate init bootstrap from probe to config write
* *(veans)* Wire init cobra command
* *(veans)* Add shared command runtime and git branch helper
* *(veans)* Add list command with filters and JSON output
* *(veans)* Add show command with PROJ-NN/#NN ID resolver
* *(veans)* Add label get-or-create helper
* *(veans)* Add create command with labels and relations
* *(veans)* Add update command with description and status transitions
* *(veans)* Add claim command for assigning and bucket transition
* *(veans)* Add prime command for agent prompt injection
* *(veans)* Add api passthrough command
* *(veans)* Add login command for token rotation
* *(veans)* Use OAuth 2.0 Authorization Code + PKCE as default auth
* *(veans)* Add browser launcher helpers for OAuth flow
* *(veans)* Switch OAuth handshake to a loopback HTTP server
* *(veans)* Reuse owned bot or prompt for fresh name on collision
* *(veans)* Match existing bucket titles via case-insensitive alias table
* *(veans)* Install agent hooks during init instead of just printing
* *(veans)* URL discovery on init, port of the frontend's heuristic
* *(veans)* Offer "create a new project" from init's picker
* *(veans)* Make the HTTP client timeout configurable via .veans.yml
* *(veans)* Warn when Chain.Set falls back past a failed backend
* *(veans)* Build and publish veans alongside vikunja
* Add Mage targets for OS package repository metadata ([8cc1a0b](8cc1a0b30f126268952dde1d1c0aaf477e8c2b1c))
* Add license comments for agents and humans ([35f1839](35f183979c00580bb0f0ed5606587e4cb8723249))
* Support filter_include_nulls in project view configuration ([e97b629](e97b629d6c35319bf46a8f1c8779a11a43e5d57d))
* Always enable bot users ([d9a5958](d9a5958bb872f03af378b0acad5774f039ec5440))
* Add Atom feed for user notifications with API token auth (#2758) ([70393f3](70393f38d21d6f2004cbf468c02e6fcf35c13ad2))
* Vendor humaecho adapter for echo/v5 ([5fa6d66](5fa6d66c41d29b8b47a97a184b33de9827a55d4e))
* Auto-redirect to OIDC provider on login when it's the only option ([18ee92f](18ee92f22782be62e914131bf76a577a4567215f))
* Audit admin user and project mutations ([6f21c57](6f21c57c78a5ce1058a93e73e3019d8979acdf16))
* Audit admin reads and denied admin access ([3a666da](3a666da860aa85f0bf954fd14d3aa2ede5c816a5))

### Miscellaneous Tasks

* *(a11y)* Add lint rule flagging icon-only buttons without accessible name
* *(agents)* Remove CRUSH.md
* *(ci)* Remove stale label from PR when there is activity
* *(ci)* Don't report duplicate dependencies
* *(ci)* Update ci service containers at most once a week
* *(config)* Disable icon changes by default
* *(dev)* Move devcontainer config to .devcontainer/ directory
* *(dev)* Remove leftover .envrc
* *(frontend)* Enable vue/multi-word-component-names with legacy allowlist
* *(i18n)* Update translations via Crowdin
* *(i18n)* Remove unused backend translation keys
* *(i18n)* Remove unused frontend translation keys
* *(lint)* Suppress contextcheck on OIDC provider init call sites
* *(mage)* Silence gosec on worktree branch-exists helpers
* *(search)* Consolidate scoring comments and deduplicate test helpers
* *(veans)* Add magefile build and lint targets
* *(veans)* Gitignore built binary
* *(veans)* Add veans-local golangci config
* *(veans)* Apply veans golangci pass across sources
* Update stale workflow ([12f0752](12f07529e567dc15ee660fb827f8fbd4e6bd283b))
* Add mise.toml to pin tool versions ([2b38c2a](2b38c2a19693bf514fd5ffcb4babb004cd366161))

### Other

* *(other)* Add AI-powered auto-labeling for new issues and PRs
* *(other)* Add tests using mysql-8
* *(other)* [skip ci] Updated swagger docs
* *(other)* Run frontend translation check as a hard failure
* *(other)* Improve modal responsive sizing with inline-size constraints (#2716)
* *(other)* Register custom actionlint runner labels
* *(other)* Prebuild static build/mage for repo metadata containers
* *(other)* Move build-mage prep job out of test.yml into release.yml
* *(other)* Reduce Preview docker build cache to mode=min to fit GHA cache budget
* *(other)* Stop Preview docker build from using GHA cache (fixes "failed to reserve cache")
* *(other)* Let stale bot close PRs waiting for reply
* *(other)* Extract golangci-lint setup into reusable action (#3142)
* *(time-tracking)* Add the time-tracking UI strings
* *(veans)* Add veans-e2e workflow
* *(veans)* Add veans-lint job to Test workflow
* *(veans)* Add fast veans-test job for unit tests

### Performance

* *(tasks)* Batch task position existence check into one query

### Refactor

* *(admin)* Extract shared admin overview, user-create and user-view helpers
* *(admin)* Share user-mutation logic between v1 and v2
* *(api/v2)* Register upload route as RegisterAvatarUploadRoutes
* *(api/v2)* Self-register resource routes via init() registry
* *(api/v2)* Align project max_permission to the shared embed pattern
* *(api/v2)* Dedup task collection query params via exported embed
* *(api/v2)* Dedup the admin user-mutation handlers
* *(api_tokens)* Preserve pre-set OwnerID in Create
* *(audit)* Move package docs into entry.go
* *(auth)* Extract shared auth/token business logic for v2 reuse
* *(auth)* Extract transport-agnostic login, logout and OIDC cores
* *(avatar)* Share avatar resolution between v1 and v2 handlers
* *(avatar)* Share avatar-upload logic between v1 and v2 handlers
* *(background)* Share upload validation between v1 and v2 handlers
* *(background)* Extract download + unsplash-proxy logic for reuse
* *(ci)* Split publish-repos into matrix with native containers
* *(ci)* Call release composite actions from release.yml
* *(ci)* Derive composite-action inputs from project name
* *(config)* Add PRO_FEATURE constants for licensed features
* *(events)* Pass context to DispatchPending directly
* *(events)* Use a concrete doer on project and team events
* *(feeds)* Extract atom feed builder + basic-auth validator for reuse
* *(files)* Extract WriteFileDownload shared by attachment download
* *(frontend)* Inline modal-card-head-padding in Card footer
* *(frontend)* Inline modal-content-spacing-tablet in PDF preview
* *(frontend)* Drop unused Bulma modal partial import
* *(frontend)* Drop unused Bulma form/file partial import
* *(frontend)* Replace for...in usages and forbid via lint rule
* *(frontend)* Replace reverse-index splice loops with findIndex/filter
* *(frontend)* Port is-pulled-right locally and drop Bulma float helper
* *(frontend)* Drop Bulma components/media import
* *(frontend)* Drop Bulma components/card import (#2639)
* *(frontend)* Migrate .box to Card and drop Bulma elements/box (#2640)
* *(frontend)* Drop Bulma components/navbar import
* *(frontend)* Support two-col layout on FormField
* *(frontend)* Use form primitives in user settings General view
* *(frontend)* Use form primitives in WebhookManager
* *(frontend)* Use FormCheckbox for remember-me on Login
* *(frontend)* Port pagination rules into BasePagination and drop Bulma import
* *(frontend)* Extract PaginationItem to own pagination-link styling
* *(frontend)* Extract SideNavShell for admin and user settings
* *(frontend)* Port checkbox-radio rules into FormCheckbox and drop Bulma import
* *(handler)* Extract DoCreate from CreateWeb
* *(handler)* Extract DoReadOne from ReadOneWeb
* *(handler)* Extract DoReadAll from ReadAllWeb
* *(handler)* Extract DoUpdate from UpdateWeb
* *(handler)* Extract DoDelete from DeleteWeb
* *(handler)* Return domain error for forbidden instead of echo.HTTPError
* *(license)* Return typed feature slice for JSON encoding
* *(magefile)* Consolidate api+frontend translation checks into one task
* *(metrics)* Count entities on demand with a TTL cache
* *(metrics)* Drop the user count listener
* *(metrics)* Drop the project/task/team/attachment count listeners
* *(metrics)* Drop inline file count tracking
* *(migration)* Extract file/CSV migrate orchestration into shared funcs
* *(models)* Remove *Arr helper fields now handled by normalizer
* *(notifications)* Refresh users via an explicit type switch
* *(projects)* Use getAllProjectsForUser in getProjectsToDelete (#2616)
* *(register)* Use models.RegisterUser helper
* *(reminders)* Make Reminders.vue take ITaskReminder[] directly
* *(task-attachment)* Share upload+download via pkg/web/files for v1+v2
* *(tasks)* Drop in-memory task dedup, rely on unique index
* *(testing)* Extract e2e fixture reset/truncate into shared package
* *(time-tracking)* Drop the now-redundant duration clamp in the entry list
* *(user)* Remove the now-empty listeners file
* *(user)* Extract shared account orchestration into models/user/shared for v1+v2
* *(user)* Share user-search logic between v1 and v2
* *(veans)* Migrate API client from v1 to v2
* *(webhooks)* Mask write-only credentials in the model so create/update never echo them
* Update reprepro-dist-conf for multi-arch with stable and unstable suites ([540beef](540beefabcc74f00b69bd23d455d765e390509fb))
* Drop Release.* from project magefiles and point Dockerfile at build/ ([304fe55](304fe55da70e1dfbae4f800b93e0307df390fa4a))
* Extract preprocessFilterString from task filter parsing ([26c067c](26c067cc3899ac77ea4bc3ba2250b71d4a5cb864))

### Testing

* *(admin)* Add webtests for /admin/* endpoints and share bypass
* *(admin)* Add e2e tests for admin panel
* *(api)* Cover positive project-identifier resolution
* *(api/v2)* Label round-trip, ETag, PATCH, error shapes
* *(api/v2)* Defer session close in admin webtest
* *(api/v2)* Defer license reset in admin webtest
* *(api/v2)* Assert admin project id via structured json
* *(api/v2)* Cover include_public team surfacing and its config gate
* *(api/v2)* Port full v1 team coverage (permission matrix, public discovery, exact cardinality, DB persistence)
* *(api/v2)* Port full v1 label coverage
* *(api/v2)* Port full v1 project view coverage
* *(api/v2)* Port full v1 admin projects coverage
* *(api/v2)* Prove author-only comment restriction with a writer non-author
* *(api/v2)* Port full v1 task comment coverage (permission matrix, IDOR, search)
* *(api/v2)* Port full v1 avatar coverage to TestAvatar
* *(api/v2)* Port full v1 TaskDuplicate coverage
* *(api/v2)* Port full v1 project coverage (permission matrix, archived)
* *(api/v2)* Isolate project tests per-handler, not via shared harness
* *(api/v2)* Strengthen project max_permission assertions
* *(api/v2)* Assert task comment max_permission and per-caller ETag
* *(api/v2)* Assert team max_permission + etag reflects permission
* *(api/v2)* Assert both ETags non-empty in team permission test
* *(api/v2)* Webhook CRUD permission matrix and config gate
* *(api/v2)* Cover central validation (422, invalid_fields, full-body webhook updates)
* *(api/v2)* Split the B1 webtests into per-route files
* *(api/v2)* Cover ported auth/token endpoints
* *(api/v2)* Cover the v2 file and CSV migrator endpoints
* *(api/v2)* Cover background download and unsplash proxy routes
* *(api/v2)* Use cross-engine datetime literals in testing webtest
* *(api/v2)* Cover v2 login, logout and OIDC gating
* *(audit)* Cover listener pipeline, license gating and rotation
* *(auth)* Cover env-var string booleans for oidc providers (#2599)
* *(e2e)* Mirror task id to index in TaskFactory
* *(e2e)* Cover quick add auto-attaching default reminders
* *(e2e)* Add user settings nav helper
* *(e2e)* Add SessionFactory with sha256 token hashing
* *(e2e)* Add WebhookFactory
* *(e2e)* Add TotpFactory with fixed seed
* *(e2e)* Add otplib dev dep for TOTP tests
* *(e2e)* Cover TOTP enrollment flow
* *(e2e)* Cover TOTP disable flow
* *(e2e)* Assert wrong TOTP passcode is rejected
* *(e2e)* Cover caldav token creation end-to-end
* *(e2e)* Cover caldav token deletion
* *(e2e)* Assert wrong password blocks email change
* *(e2e)* Cover sessions list with current marker
* *(e2e)* Assert session delete breaks refresh
* *(e2e)* Assert current session has no delete control
* *(e2e)* Cover account deletion request flow
* *(e2e)* Cover scheduled deletion cancel flow
* *(e2e)* Cover data export request flow
* *(e2e)* Validate webhook target url
* *(e2e)* Require at least one webhook event
* *(e2e)* Create and delete a webhook
* *(e2e)* Drop unused authenticatedPage from webhooks beforeEach
* *(e2e)* Cover attachment deletion
* *(e2e)* Assert readers cannot delete attachments
* *(e2e)* Cover recurrence preset buttons
* *(e2e)* Assert recurring task regenerates on complete
* *(e2e)* Cover monthly repeat mode UI
* *(e2e)* Drop unused authenticatedPage from recurrence beforeEach
* *(e2e)* Add TeamProjectFactory
* *(e2e)* Cover team READ permission boundary
* *(e2e)* Cover team READ_WRITE permission
* *(e2e)* Cover team share revocation
* *(e2e)* Cover link share password protection
* *(e2e)* Cover link share permission tiers
* *(e2e)* Widen recurrence due-date tolerance to 5s
* *(e2e)* Await DELETE in session revoke test to avoid race
* *(e2e)* Await DELETE in caldav token revoke test to avoid race
* *(e2e)* Use ISOString for date seeding to prevent timezone parsing errors
* *(e2e)* Cover comment replies end-to-end
* *(e2e)* Seed hashed user tokens in TokenFactory (GHSA-r6w9-259g-gwrv)
* *(e2e/kanban)* Cover recurring task drag to done bucket (#2618)
* *(e2e/kanban)* Seed the view only once with done_bucket_id
* *(editor)* Add e2e for emoji autocomplete
* *(frontend)* Update form primitive tests for admin input usage
* *(kanban)* Cover moveTaskToBucket
* *(keyvalue)* Cover RememberFor TTL caching
* *(metrics)* Verify counts are read from the right table
* *(middleware)* Lock in array-param order preservation
* *(modal)* Cover open race for #2590
* *(project)* Pin archived propagation aggregation in ReadAll CTE
* *(search)* Pin ParadeDB matching contract with a behavioral test suite
* *(tasks)* Pin subtask root placement for fuzzy search and multi-parent scopes
* *(time-tracking)* Cover the time_entries model
* *(time-tracking)* Cover the v2 time-entry routes
* *(time-tracking)* Add end-to-end coverage
* *(trello)* Serve testimage from local server instead of vikunja.io
* *(trello)* Drop redundant BackgroundImage assignment in getTestBoard
* *(user)* Add tests for updating week start day and verifying date picker behavior
* *(veans)* Add e2e suite covering init, tasks, claim, prime flows
* *(veans)* Pin runUpdate's call-order invariants
* *(veans)* Cover credential-store hardening invariants
* *(veans)* Cover the stable error-envelope contract
* *(veans)* Cover client error mapping, pagination, and 404→BOT_USERS_UNAVAILABLE
* *(veans)* Cover OAuth callback handler error paths
* *(veans)* Cover bootstrap validators and prompt UX
* Assert I18nParams keys against en.json translation placeholders ([c34972a](c34972a6baa86cb1f611436bbb66c5ea35ab31d0))
* Cover getErrorText interpolation of i18n_params ([f405fc5](f405fc5a7812f938eecf25728671ea8d9b69a2d4))

## [2.3.0] - 2026-04-09

### Bug Fixes

* *(auth)* Normalize API base URL to prevent refresh cookie path mismatch
* *(auth)* Add retry and logging for token refresh failures
* *(auth)* Enforce TOTP on OIDC callback for users with 2FA enabled
* *(background)* Use targeted column update when removing background
* *(caldav)* Add tags and sync token to collections (#2482)
* *(caldav)* Resolve lint issues in caldavtests package
* *(caldav)* Skip tests for known CalDAV bugs and fix timing issues
* *(caldav)* Escape user-controlled strings per RFC 5545 in VCALENDAR output
* *(caldav)* Enforce task read authorization on GetTasksByUIDs
* *(caldav)* Reject GetResource when URL project mismatches task project
* *(caldav)* Enforce URL project match in GetResourcesByList
* *(ci)* Use actual docker meta tags for preview comment SHA links
* *(desktop)* Use stored URL instead of window.API_URL in template
* *(e2e)* Truncate bucket data in bucket-select tests
* *(e2e)* Seed project in empty-tasks overview test
* *(files)* Derive file size from reader at creation boundary
* *(frontend)* Prevent drag handle from overlapping project color in sidebar
* *(gantt)* Ensure chart container fills viewport width for narrow date ranges
* *(gantt)* Isolate chart stacking context so date picker renders above it
* *(gantt)* Use reactive date range in Flatpickr config to prevent reset on task update
* *(gantt)* Preserve query parameters when closing task modal
* *(kanban)* Route repeating tasks to default bucket when dropped on done (#2573)
* *(kanban)* Skip upsert when repeating task already in default bucket (#2573)
* *(labels)* Correct broken access-control query for label reads (GHSA-hj5c-mhh2-g7jq)
* *(labels)* Derive label max permission from accessible tasks only
* *(mail)* Set RFC 5322 compliant Message-ID using public URL domain
* *(mail)* Fall back to os.Hostname() before hardcoded domain
* *(mail)* Guard log calls in GetMailDomain and fix hostname-dependent tests
* *(migration)* Center and style migrator logos on migration page
* *(migration)* Correct TickTick swagger annotation to PUT
* *(migration)* Delete all default buckets when migration provides its own
* *(migration)* Compute attachment size from content during import
* *(migration)* Bound per-entry zip cap by configured files.maxsize
* *(notifications)* Escape markdown in user-controlled strings in email lines
* *(overview)* Disable checkbox for read-only tasks on overview page
* *(project)* Remove non-existent columns from UpdateProject column list
* *(security)* Enforce HTTP method and path in scoped API token matcher
* *(security)* Validate link share JWTs against DB on every request
* *(security)* Persist TOTP lockout across login rollback
* *(security)* Move reparent Admin gate into UpdateProject
* *(tasks)* Include tasks with deleted parents in subtask-expanded queries
* *(tasks)* Route repeating tasks to default bucket when marked done (#2573)
* *(tasks)* Vertically center checkbox in project task row
* *(tasks)* Replace O(n) loop in repeating-task handler with arithmetic
* *(webhook)* Return error from sendWebhookPayload on non-2xx responses
* *(webhook)* Dispatch one delivery event per webhook (#2569)
* *(webhook)* Return error from delivery listener on nil payload
* *(webhook)* Order matching webhooks by id for deterministic fan-out
* Resolve TDZ error on password update settings page ([6d2bf1f](6d2bf1f0847fa61897f7c39f8c2d40d43df0d58d))
* Use custom TableName() for dump/restore table resolution ([1e0d29e](1e0d29e0908ac9ccb299ff9f2e91610645928b41))
* Ignore saved homepage filter when browsing by label ([fd4f7ac](fd4f7accc3fe216382da9bcf5a775674711d13e8))
* Propagate is_archived from parent to child projects in ReadAll CTE ([e3045df](e3045dfd00059145bede25274c1a9f42ba4f8f02))
* Support merge queue in issue-closed-comment workflow ([752ae42](752ae428790dfb060e5f29f7a6c884a9ada8830b))
* Sort TickTick tasks so parents come before children ([9b1c52e](9b1c52e9e30d89f9ebcc5f0cffa3934fada6db6a))
* Add ORDER BY to ListUsers query for deterministic ordering ([39e1665](39e16653aaa4aebcef76d11002b3b832c68bb7d2))
* Add proper autocomplete and name attributes to email update form ([cdd46c0](cdd46c0d6c31fd53b161a7a722dd5b8c8f7e7a55))
* Add position conflict resolution for batch-inserted positions ([c6e7992](c6e79926f00e36ea993bc7a8fa9317bb79159d79))
* Detect and resolve position conflicts during task creation ([0c3d010](0c3d01099f7927311e0a5b57691292f429eb6d4c))
* Use InDelta for float comparison in tests ([104c8ea](104c8eadaeec1c0df082ac09d0b83b51cc1da582))
* Show subtasks in saved filter views regardless of parent presence ([d895053](d895053d2eb9a14b344bb557bfd4ecf2fbe78089))
* Pass saved filter context to subtask visibility check ([841b458](841b458a5f59fc0b45d5851f23fbc5077a82e5ff))
* Move truncateAll to apiContext fixture and fix view ID conflicts ([4888b1d](4888b1d8ca3bbdd70e2c47dc8fd2dc856937e06a))
* Make apiContext auto-fixture and fix remaining view ID conflicts ([adcc74b](adcc74b056823f691039dafcfa2fdf995ec516e9))
* Use recursive CTE in accessibleProjectIDsSubquery for inherited project permissions ([ac76bce](ac76bce5cd0f99de8d96b1d67946685e0a6481dd))
* Derive workbox version from package.json at build time ([10e7d25](10e7d2532ea060606b30a69eb2a954a0fb8f645c))
* Register gob types and use RememberValue for avatar and unsplash cache ([59b047f](59b047f76a866824988fa28e260b82024bed22b4))
* Use RememberValue for task attachment preview cache ([0f54dc4](0f54dc43d0f4946b32c61c4915d05223bb238339))
* Update publiccode.yml to current version v2.2.2 ([f775f7d](f775f7de7946fea43f46954248ee23b70cbf5906))
* Reset SSO avatar provider to default when picture claim is removed ([a5fb01c](a5fb01cc3d00653ed61ec4b96bdc2b3e2d94d706))
* Use assert.Empty instead of assert.Equal for empty string check ([119d7df](119d7df79665f22b73f6a1af8777e077e998b37d))
* Update user list test expectations for new fixture user ([c5450fb](c5450fb55f5192508638cbb3a6956438452a712e))
* Catch ErrNeedsFullRecalculation in task creation position conflict resolution ([2014343](20143435579c4b3c3a1cf18337f2227848db963d))
* Batch delete conditions in filter view cron to avoid SQLite expression depth limit ([bfdcea6](bfdcea6bd2aa66dc9f35d2f12e6dfe0cf09b3408))
* Add timeouts to Gravatar, Unsplash, and SSRF-safe HTTP clients ([699c766](699c766049131eff16bce1c005d12cb7cba76de0))
* Reset checkAuth debounce in linkShareAuth to prevent redirect loop ([1d3a234](1d3a234b0537968076cb9eb4fdb61ce1b276b899))
* Skip refreshUserInfo for link share tokens to prevent logout loop ([2000732](2000732e350bd76f4f3b3da8919d09f23fb3875d))
* Include type in checkAuth's same-user skip check ([432c5f2](432c5f2817d9d6be28dfaec780d88cf48a6418b2))

### Dependencies

* *(deps)* Update dev-dependencies
* *(deps)* Update picomatch to fix ReDoS and method injection vulnerabilities
* *(deps)* Update yaml to fix stack overflow vulnerability
* *(deps)* Override picomatch in desktop to fix ReDoS and method injection vulnerabilities
* *(deps)* Bump serialize-javascript from 7.0.3 to 7.0.5 in /frontend
* *(deps)* Bump golang.org/x/image from 0.35.0 to 0.38.0
* *(deps)* Update dependency @typescript-eslint/eslint-plugin to v8.58.0
* *(deps)* Update dependency @typescript-eslint/parser to v8.58.0
* *(deps)* Update dependency browserslist to v4.28.2
* *(deps)* Update dependency caniuse-lite to v1.0.30001784
* *(deps)* Resolve dependabot security alerts
* *(deps)* Update dependency esbuild to v0.27.5
* *(deps)* Bump github.com/go-jose/go-jose/v4 from 4.1.3 to 4.1.4
* *(deps)* Pin dependencies
* *(deps)* Update dependency ws to v8.20.0
* *(deps)* Update dependency caniuse-lite to v1.0.30001785
* *(deps)* Update defu to 6.1.7
* *(deps)* Update lodash to 4.18.1
* *(deps)* Update brace-expansion to 5.0.5
* *(deps)* Update dependency vitest to v4.1.3
* *(deps)* Bump github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream
* *(deps)* Bump github.com/aws/aws-sdk-go-v2/service/s3
* *(deps)* Update dependency vitest to v4.1.4
* *(deps)* Bump basic-ftp override to 5.2.1 to patch CRLF injection

### Documentation

* *(helpers)* Explain djb2 seed constant in stringHash
* *(shortcuts)* Show platform-aware delete key in keyboard shortcuts panel
* Rewrite CONTRIBUTING.md with setup, workflow, and style guides ([58d086d](58d086d5532457cb35fa4bc9ac12674c849b6d8b))
* Correct task comment endpoint description and title (#2498) ([23415c5](23415c57aa7c56305e32ee1339c7766a494a4d2e))

### Features

* *(auth)* Enforce OpenID Connect issuer uniqueness across providers
* *(auth)* Add enforceTOTPIfRequired helper for OIDC flow
* *(auth)* Plumb totp passcode through openIdAuth action
* *(auth)* Prompt for TOTP code in the OIDC callback flow
* *(desktop)* Add preload script for quick entry window
* *(desktop)* Add quick entry window, global shortcut, and system tray
* *(desktop)* Open task in main window with Ctrl/Cmd+Enter
* *(desktop)* Configurable shortcut, --quick-entry CLI arg, show-main-window IPC
* *(frontend)* Add useQuickAddMode composable for quick-add detection
* *(frontend)* Add QuickAddOverlay component for quick-entry window
* *(frontend)* Route quick-add mode to QuickAddOverlay in App.vue
* *(frontend)* Adapt QuickActions for quick-add mode behavior
* *(frontend)* Listen for cross-window task creation via BroadcastChannel
* *(frontend)* Add configurable quick entry shortcut setting
* *(helpers)* Add deterministic stringHash for stable daily selection
* *(home)* Rotate greetings from a deterministic per-user daily pool
* *(mail)* Add GetMailDomain helper for RFC 5322 compliant email IDs
* *(migration)* Add WeKan board JSON import
* *(migration)* Register WeKan migration routes
* *(migration)* Add WeKan to migration page with logo
* *(migration)* Add generic CSV import with column mapping
* *(migration)* Add skip rows option to CSV import
* *(migration)* Flatten project hierarchy for single-project imports
* *(models)* Add ClearProjectBackground for scoped column update
* *(plugins)* Add plugin system interfaces and manager
* *(plugins)* Add plugin config options
* *(plugins)* Extract vikunja package symbols for yaegi
* *(plugins)* Extract third-party symbols for yaegi
* *(plugins)* Add yaegi interpreter-based plugin loader
* *(plugins)* Add example plugin
* *(sort)* Add sorting popup for list view
* *(sort)* Persist sort selection to URL query parameter
* *(task)* Allow changing bucket from task detail view (#2233)
* *(tasks)* Use platform-aware delete shortcut on task detail view
* *(tasks)* Cap repeat_after at 10 years to harden repeating-task handler
* *(user)* Add option to hide last viewed projects on overview page (#2429)
* *(webhook)* Add WebhookDeliveryEvent for per-webhook fan out
* *(webhook)* Add WebhookDeliveryListener for per-webhook delivery
* *(webhook)* Register WebhookDeliveryListener on startup
* *(websocket)* Add coder/websocket dependency
* *(websocket)* Add message types, connection hub, and connection handler
* *(websocket)* Add HTTP upgrade handler and /api/v1/ws route
* *(websocket)* Add notification event with XORM AfterInsert dispatch
* *(websocket)* Add frontend WebSocket support
* Use openid provider name instead of generic "OIDC" in synced team names ([121fd3c](121fd3c9f1449ddf8568227afc3deb71433f2c92))
* Add translation for saved filter ignored message ([7208c11](7208c11556591ad65a160b1891f5389338bb9240))
* Show info when saved homepage filter is ignored for label browsing ([dca0414](dca041459fae68735f1dc1164b58d396ca744d28))
* Add CI workflow to auto-update nixpkgs on release ([cb07b66](cb07b6608cfbc9e2486281f0dec9591c0086b292))
* Improve wording and UX around CalDAV tokens (#2476) ([b89b402](b89b402bc2d273d87b7a33db5001f3274e5ddfbc))
* Add OAuth 2.0 authorization code model and migration ([71282dc](71282dcffdbd2e68c1a261208924e3a41230557b))
* Add OAuth client validation and PKCE verification ([a6e7475](a6e74751539f5a9f0fa2d82a2d912009dbfe2d42))
* Add OAuth 2.0 authorize endpoint ([8b379b7](8b379b7466ea6a3cb2f9d91b28c16d450f6a5987))
* Add OAuth 2.0 token endpoint ([7827ff6](7827ff64b9e419b3d6febc840937b7141f21b909))
* Register OAuth authorize and token routes ([e5987ac](e5987acf806f5eb32a638d1c27af9c0e0d89c592))
* Add frontend OAuth authorize route and component ([0471f8a](0471f8a7291c7f7f65e4dfa560573f3dc56997de))
* Rename ServiceJWTSecret to ServiceSecret with deprecation (#2502) ([83bac15](83bac158411d9564840e536578986738782f22c0))
* Register caldav permission group for API tokens ([b0b7c52](b0b7c52b155568e7b7206219d936e64a967eaa4d))
* Add HasCaldavAccess method to APIToken ([ebec91b](ebec91b356f05e142c6532e725544f4d34b70e64))
* Accept API tokens for CalDAV basic auth ([6207705](620770592800a984010386be491d4fb6b3f92bcd))
* Add API token hint to CalDAV settings page ([c2cfcb4](c2cfcb4684774eae082072ee335f8481a0b2cce2))
* Add i18n keys for API token expiry notifications ([d3f9bb4](d3f9bb4ee852a6622c113928a238707e3f154745))
* Add API token expiry notification types ([8ea0dd1](8ea0dd1610b456b507351f25ae0139340d070447))
* Add cron job for API token expiry notifications ([f308584](f30858403385cf7aec30bb7e7894488ec88067cb))
* Register API token expiry check cron on startup ([04f94a5](04f94a5801410a65b2d424c36ac9afa19d37b946))
* Add AssertNotSent helper to notification testing ([6dc46c1](6dc46c1898dce728f0b16ab8156026dc99d20b4e))
* Add OAuth PKCE authentication flow to desktop app ([dd7532a](dd7532a57ac0b733f0e58256d4b0629397624e5c))
* Add server selection UI for desktop OAuth login ([a12002d](a12002de6dbd5e68dc3fe31b82b89c7887e80417))
* Show close-tab message after OAuth redirect ([495f34f](495f34f60e208234bbec582467b58de3a4bc6af2))
* Update application icons for desktop build (#2516) ([831e4f2](831e4f29d1e388f4f4191f5c20b38b6d8435b78b))
* Add tooltip to readonly checkbox explaining why it's not clickable ([a57cbd3](a57cbd3e51dd58d0534bbd470ca31b267b791fbc))
* Add inline PDF viewer for task attachments (#2541) ([f5752b9](f5752b97e9f1293696232f197bd8684f3e782d1e))
* Remove flexsearch dependency and replace with simple string filtering (#2542) ([0834d19](0834d19f9c5f22ed1d00bb68292c69e9566e6620))
* Add TruncateAllTables function for e2e test isolation ([6a3dd8b](6a3dd8b28132d17858171ff35adbcb7910761675))
* Add DELETE /test/all endpoint to truncate all tables ([e9a26b9](e9a26b908865587172fbd4be8ad7b047d1bef64f))
* Add Factory.truncateAll() helper for e2e tests ([f477da4](f477da48ecd23e5ff195a1b671575ae77c29b508))
* Truncate all tables before each e2e test for clean isolation ([2ee8ad4](2ee8ad4109bdbc40ba11b9d9b342a9aa7ca40858))
* Add generic RememberValue[T] for type-safe keyvalue caching ([e2de681](e2de681b71af23e595073fd2fda8e8a28eaa7954))
* Update publiccode.yml automatically during release ([415d5d2](415d5d23ad785fb71e2a32d7d004a31a9ebc56cc))

### Miscellaneous Tasks

* *(ci)* Update nix update PR message [skip ci]
* *(desktop)* Add dev command to build and copy
* *(frontend)* Deduplicate pnpm dependencies
* *(i18n)* Update translations via Crowdin
* Add .pnpm-store to .gitignore ([73eb827](73eb8279ae816cc8dface89c594b05e5fc6c1e3f))
* Add plans/ directory to .gitignore ([6566f98](6566f98103cb83bc955c38d6da4d2c4c42dba18a))
* Remove redundant truncate calls now that all tables are wiped before each test ([aa1202f](aa1202fea8cbf6024075cd77779e9c78aa49d448))

### Other

* *(other)* [skip ci] Updated swagger docs
* *(other)* Expand environment variables in some.config.value.path.file inputs for better secret management
* *(other)* Move caldav and e2e-api tests to dedicated CI jobs
* *(other)* Auto-close 'waiting for reply' issues after 30 days of inactivity
* *(other)* Add rotating home greeting variants

### Refactor

* *(auth)* Extract shared token validation into auth package
* *(auth)* Add TOTPPasscode to OIDC Callback payload
* *(files)* Derive attachment size from content in sibling callers
* *(mail)* Use CryptoRandomString for Message-ID generation
* *(models)* Use shared GetMailDomain in getThreadID
* *(tasks)* Add moveTaskToDefaultBuckets helper (#2573)
* Use xorm's TableInfo to resolve table names ([8567808](85678082f92bb4ed2ad3f1872e2461aadf11fa84))
* Rename parseTaskText module to quickAddMagic ([44d01a0](44d01a0f82eebc36b6299baefc912660e649e9ff))
* Extract shared RefreshSession helper ([7a258f6](7a258f67c7bc248ea2a8573553cef023b9bd3468))
* Extract shared API token validation into ValidateTokenAndGetOwner ([9884d93](9884d933fc543c7881b3d9be26bc932cd67001e3))
* Use embed fs for redoc UI and update to latest version ([111090d](111090d12c7319ab7124548f33c1cff013a36ae3))
* Replace Modal div-based implementation with native dialog element ([cef03cb](cef03cb2a02cbc6d2b0aec11de0e3aefe44e9eb3))
* Use nested map for position conflict tracking ([ce3e56f](ce3e56f1927273b6115dc6a09b248352919572ab))
* Move plan file instead of copying in prepare-worktree ([a7bc3d6](a7bc3d6497e5e3dfa2e6832d34bdeafe9c097af7))
* Use per-view IN clause for filter task deletion instead of batching ([17a97ca](17a97cacfabcfd0d2bf91e660f71c3b99158d566))

### Styling

* *(sort)* Position popup aligned to header right edge

### Testing

* *(auth)* Add failing unit tests for OIDC TOTP enforcement
* *(caldav)* Add caldavtests package with infrastructure, helpers, and mage target
* *(caldav)* Add PROPFIND tests (RFC 4918 §9.1)
* *(caldav)* Add discovery flow tests (RFC 6764, RFC 5397, RFC 4791)
* *(caldav)* Add REPORT query tests (RFC 4791 §7.8, §7.9)
* *(caldav)* Add CRUD operation tests (RFC 4791 §5.3.2)
* *(caldav)* Add authentication and permission tests
* *(caldav)* Add sync semantics tests (ETag, CTag, conditional requests)
* *(caldav)* Add client compatibility and bug reproduction tests
* *(caldav)* Add relation and subtask tests (RFC 5545 §3.8.4.5)
* *(caldav)* Add VTODO field round-trip tests (RFC 5545 §3.6.2)
* *(e2e)* Add test for read-only checkbox on overview page
* *(e2e)* Relax home greeting assertions for rotating pool
* *(fixtures)* Add child project for reparent escalation tests
* *(gantt)* Add e2e test for date range preservation after task modal close
* *(kanban)* Add failing test for repeating task bucket routing on done (#2573)
* *(migration)* Add WeKan migration tests and fixture
* *(migration)* Regression test for forged attachment size
* *(plugins)* Add yaegi plugin integration tests
* *(project)* Add regression tests for reparent privilege escalation
* *(project)* Fix ParadeDB search expectation for fixture child
* *(security)* Webtest that a deleted link share rejects its still-valid JWT
* *(tasks)* Add failing test for repeating task bucket routing via Task.Update (#2573)
* *(tasks)* Add DoS regression test for ancient repeating due dates
* *(todoist)* Serve attachment from local test server
* *(user)* Cover TOTP lockout persistence and password-reset unlock
* *(webhook)* Add failing test for #2569 sibling webhook blocking
* *(webhook)* Assert good webhook delivered once despite sibling retries
* *(webhook)* Assert flaky webhook is retried until it succeeds
* *(webhook)* Handle deleted webhook gracefully between fan-out and delivery
* *(webhook)* Assert bad webhook is retried in no-duplicate test
* *(webtests)* Add end-to-end TOTP lockout test
* Update expected results for archived project propagation ([13be01d](13be01de9f05e3992a9b2e222f00f896014147e0))
* Add failing test for TickTick child-before-parent CSV order ([c496364](c49636430f9da3ecb24626b1a2f9178bae28af05))
* Add test for deeply nested TickTick task ordering ([112e486](112e4863147ed35c1de9fab23cb014f64f032b0e))
* Add tests for OAuth 2.0 authorization flow ([649043a](649043aceb0efaf5575327b26829260a83087dfc))
* Add integration tests for CalDAV API token auth ([194bec8](194bec8b9ff12142ca57ef36fa034218e6f8f2b2))
* Verify caldav permission group appears in /routes ([390957b](390957b3f5d7790d0ecbe3dde68b388632da7118))
* Add tests for API token expiry notifications and cron ([6b225bb](6b225bb0bae1bda574c89c5fb0f597a8a112666a))
* Add WebSocket e2e tests ([4cd7908](4cd79088d1b971d974a44cd82b1542edde91682c))
* Assert position existence instead of conditional skip ([a628c99](a628c990062da7d76091ad11a432eef753d2804e))
* Add failing tests for subtask visibility in filtered views ([616ac8b](616ac8b95fdebd1884b73dc7c0af41a1af1afe9f))
* Remove obsolete invalid-cache-type test for avatar upload ([c166eff](c166eff95fca24852839a546d8314ac487e974db))
* Verify background removal preserves project title ([7679034](76790348f7282fab0a1d115151b9802f315725e8))
* Add tests for SSO avatar provider reset on empty picture URL ([1065bdd](1065bdd84ced09506f7fdc02405134ea58f8a29b))
* Wire up API URL for anonymous link share e2e tests ([91728c0](91728c0273b40a436ae8528f5b25c290bcb3acf9))
* Add e2e regression test for link share loop while logged in ([a574d62](a574d623b14d83928f2c1e42f381fc8d12054045))

## [2.2.2] - 2026-03-23

### Bug Fixes

* Require admin access to list link shares ([5cd5dc4](5cd5dc409bfc807f79dac5e4ef4aec54b6efd6e2))
* Hide link sharing section in UI for non-admin users ([74d1bdd](74d1bddb3ab32fc8983d778bb65e89b1d50227d6))

## [2.2.1] - 2026-03-23

### Bug Fixes

* *(auth)* Reject disabled/locked users in OIDC callback
* *(auth)* Reject disabled/locked users in API token middleware
* *(auth)* Return correct error type for locked users in OIDC callback
* *(auth)* Reject disabled/locked users in CheckUserCredentials
* *(auth)* Skip profile updates for disabled LDAP users
* *(caldav)* Replace href with pathname from parseURL for api base
* *(frontend)* OrigUrlToCheck references the same object as urlToCheck
* *(openid)* Merge VikunjaGroups and ExtraSettingsLinks from userinfo
* *(user)* Reject disabled/locked users in getUser by default
* *(user)* Handle status errors in pkg/user callers, remove redundant checks
* *(user)* Handle status errors across the codebase, remove redundant checks
* *(user)* Use getUser directly for uniqueness checks in UpdateUser
* *(user)* Use unique error code for ErrCodeAccountLocked
* Remove small class from preset label ([652eb9b](652eb9bba3701b72cbb26f5e60f7fc559c452eb7))
* Include kanban bucket move permission in tasks preset ([0085772](0085772b63b12747b804a7caac2ab4c846b664b3))
* Prevent TOTP passcode reuse within validity window ([5f06e1d](5f06e1dce56ca2b1845c9adb7aacab8777296e1f))
* Update TOTP reuse test to use user10 matching rebased fixture ([acafa6d](acafa6db10b238dae5b66851cc2c5dedbd51bbd1))
* Add TTL-based expiry and cleanup for used TOTP passcode entries ([0f98c19](0f98c19ab66215200facebd8fac58d5aedc8c0ef))
* Check child project's own IsArchived flag in CheckIsArchived ([d0606ea](d0606eadea06669326f9f39747d2fc49191c2e69))
* Update ParadeDB search test count for new fixture ([595002b](595002bf96556e9f1d16fb4e2016d16d7a2e2564))
* Filter related tasks by project access to prevent cross-project info disclosure ([67a4778](67a47787fa12ff61ff80be0c79032bec71e3e63d))
* Prevent attachment IDOR by validating task_id in ReadOne (GHSA-jfmm-mjcp-8wq2) ([b8edc8f](b8edc8f17f47222e439bbac8725758a02782e943))
* Prevent link share IDOR by validating project_id in Delete and ReadOne ([654d2c7](654d2c7042f912f662bb49e05b7f9bb74e6ae1b4))
* Prevent SSRF via OpenID Connect avatar download (GHSA-g9xj-752q-xh63) ([363aa66](363aa6642352b08fc8bc6aaff2f3a550393af1cf))
* Prevent SSRF via migration file attachment URLs (GHSA-g66v-54v9-52pr) ([9329774](93297742236e3d33af72c993e5da960db01d259e))
* Prevent SSRF via Microsoft Todo migration pagination links ([73edbb6](73edbb6d467bb1c01f928568c6f28f3d5eabe807))
* Prevent SSRF via Unsplash background image download ([a94109e](a94109e1beab683277fb1524514fcd7368cd071d))
* Block link share users from listing link shares in ReadAll ([9efe1fa](9efe1fadba817923c7c7f5953c3e9e9c5683bbf3))
* Correct error message assertion in linkshare ReadAll tests ([a0478a0](a0478a0d96befef4583fdf10ac7a02eff4d8e435))
* Strip BasicAuth credentials from project webhook API responses ([75c9b75](75c9b753a8e4feed8f681ad76fe8f125b0016366))
* Strip BasicAuth credentials from user webhook API responses ([6aef5af](6aef5aff62f58edd178d954e30981b18c2348bc2))
* Use MySQL-compatible CREATE INDEX in migration 20260224215050 ([867c527](867c52745f595f9fb00e868ed3a81a31e2c89672))
* Skip quick add magic parsing when text is wrapped in quotes ([07b9742](07b9742d98d8068ae14f752babfe2715f031fc0b))

### Dependencies

* *(deps)* Update dependency rollup to v4.60.0
* *(deps)* Update dependency caniuse-lite to v1.0.30001781
* *(deps)* Update flatted to 3.4.2 to fix prototype pollution vulnerability
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies to v8.57.2

### Documentation

* Mention mole proxy in outgoingrequests config docs ([701e3f9](701e3f952514cb12f4cec5b533b38ce81b1cc60f))

### Features

* *(user)* Add ErrAccountLocked error type
* Add quick presets for API token permission selection ([68097cf](68097cf7004f3d7f1d6e5ff57f7adf5b001f513d))
* Add outgoingrequests config keys for centralized SSRF protection ([f96b53f](f96b53fe998e9a7484507d4a31dd79f86dd556c6))
* Add shared SSRF-safe HTTP client utility ([0266fff](0266fffad2fcf9a81c2eb3d0466734633fdf7fb7))

### Miscellaneous Tasks

* *(ci)* Update golangci-lint to v2.10.1
* *(i18n)* Update translations via Crowdin
* *(lint)* Suppress known gosec false positives
* *(lint)* Suppress additional gosec false positives
* *(lint)* Suppress gosec false positives on SSRF-safe HTTP client calls

### Refactor

* *(user)* Export IsErrUserStatusError for use across packages
* Reorganize quick add magic into focused modules ([cb81cf1](cb81cf1aa83d006ac83f74556c1b195f22a1335f))
* Add accessibleProjectIDsSubquery helper for project-level authz filtering ([e2683bb](e2683bb2bcffa879054474e702ea8c2c405c8b8d))
* Use accessibleProjectIDsSubquery in addBucketsToTasks ([833f2ae](833f2aec006ac0f6643c41872e45dd79220b9174))
* Use shared SSRF-safe HTTP client in webhook code ([e5a1c05](e5a1c057719dd768e5101787830dce585aeaf460))

### Testing

* *(auth)* Add comprehensive disabled/locked user auth tests
* Add TOTP fixture and load it in user test bootstrap ([de58f63](de58f630ee41d8672c7a4c644edb8b0b8b9c97e8))
* Add failing test for TOTP passcode reuse prevention ([5591ca9](5591ca94baf8cdece3f5ca6a1968fa96886e7de1))
* Add API token fixture for disabled user ([198322c](198322c8e153d41b37ae761fb0ebe71059c87e12))
* Verify disabled user's API token is rejected ([e4379ef](e4379eff108b4061d39a63dbe7a60fd6ab2793a7))
* Verify disabled user is rejected via CalDAV auth ([8b614a4](8b614a4cb3226a9816da6ec46b81b2234e88760a))
* Verify GetUserByID rejects disabled users and returns user with error ([525f5ee](525f5ee407b74db31d0476882a89d359641f83a6))
* Add cross-project task relation fixture for authz test ([589d2a5](589d2a55561601d26c043db6c8b33893ce738ccc))
* Add failing test for cross-project task relation info disclosure ([50c3eeb](50c3eebd235896fce0984a242c97385bc77458c4))
* Add attachment fixture on inaccessible task for IDOR test ([b2c3c36](b2c3c36b6fdf05caefd223067ec7d1ebdf7d66fd))
* Add IDOR test for task attachment ReadOne (GHSA-jfmm-mjcp-8wq2) ([3111f3d](3111f3d70ce08764b18f887b1824205b9f133503))
* Use new outgoingrequests config keys in SSRF tests ([d4d88c0](d4d88c0f5935c51a8f9c0b205e9b517537792228))
* Remove redundant webhook SSRF tests ([848a4e7](848a4e7f0757bc6a18bcdbc0205f23fe226a1866))
* Add BasicAuth credentials to webhook fixture ([094ff5f](094ff5f1efe403df5c5e63ba99144cddff293059))
* Add failing test for webhook BasicAuth credential exposure ([751ab2c](751ab2c63505119d9c3b1f458100147d26f49b94))
* Update user count assertions for new locked user fixture ([c1418c1](c1418c1619b15fb9a9707ab4820528e087ddd354))
* Add failing tests for quote-escaped task text parsing ([8538b4c](8538b4c885d03789061161772233ea60be8bbe37))

## [2.2.0] - 2026-03-20

### Bug Fixes

* *(attachments)* Sync kanban store and task ref on attachment changes
* *(auth)* Use SameSite=None for refresh token cookie to fix desktop app
* *(auth)* Make SameSite=None conditional on HTTPS for refresh cookie
* *(caldav)* Eliminate nested db session in CalDAV auth
* *(caldav)* Parse timestamps in configured timezone
* *(caldav)* Use /dav/projects/ as home to make iOS/MacOS reminders work (#2417)
* *(ci)* Remove HTML comments inside table that break markdown rendering
* *(cli)* Make user deletion confirmation check Windows compatible (#2339)
* *(db)* Prevent SQLite "database is locked" errors under concurrent writes
* *(db)* Use immediate txlock for SQLite instead of MaxOpenConns(1)
* *(db)* Use WAL mode for SQLite and temp file for ephemeral databases
* *(desktop)* Disable nodeIntegration and enable contextIsolation/sandbox
* *(desktop)* Validate URL schemes before shell.openExternal
* *(desktop)* Block same-window navigation to external origins
* *(docker)* Remove COPY for deleted patches directory
* *(e2e)* Drain event handlers and stop browser between tests
* *(events)* Defer task event dispatch until after transaction commit
* *(events)* Defer event dispatch for task sub-entities
* *(events)* Defer event dispatch for project operations
* *(events)* Defer event dispatch for team operations
* *(events)* Defer event dispatch for user creation and task positions
* *(events)* Dispatch pending events in CalDAV handlers after commit
* *(events)* Dispatch pending events in migration and export handlers
* *(frontend)* Add horizontal overflow handling to tables on mobile
* *(frontend)* Use semantic class instead of targeting Tailwind utility
* *(frontend)* Use mbs-2 utility class instead of scoped CSS
* *(gantt)* Always show relation arrows and fix arrow Y positioning
* *(gantt)* Update relation arrows in real-time during drag and resize
* *(gantt)* Make relation arrows smaller and dash precedes lines
* *(gantt)* Spread overlapping relation arrows at shared endpoints
* *(gantt)* Improve parent task bar styling and visual grouping
* *(gantt)* Make collapse/expand triangle smaller
* *(gantt)* Move parent diamonds outward with stroke and remove hover effect
* *(gantt)* Only set hasDerivedDates when children have actual dates
* *(gantt)* Clamp collapse chevron x position to prevent negative offset
* *(gantt)* Remove unreachable hover rule on relation arrows
* *(gantt)* Render collapse chevron after bars for correct SVG paint order
* *(menu)* Prevent dropdown from closing when cursor crosses offset gap (#2367)
* *(menu)* Show all project menu items in sidebar dropdown
* *(migration)* Support space-separated date format in TickTick importer
* *(nav)* Project drag handle position
* *(shortcuts)* Resolve lint errors in shortcut module
* *(shortcuts)* Track active sequences explicitly to prevent misfires
* *(tasks)* Support both expand and expand[] query parameter formats (#2415)
* *(test)* Update mobile kanban test to use close button instead of back button
* *(views)* Assign default position when creating new project views
* Use MinPositionSpacing threshold in calculateNewPositionForTask (#2320) ([3ca4913](3ca4913fcb6dc287adec552dd62024a3b63f477a))
* Remove invalidateAvatarCache call that broke request deduplication (#2317) ([7297682](7297682cadae3e2c48f2a09d20a6191b561c1eeb))
* Add /tmp directory to Docker image to fix data export ([84d563c](84d563c51b6cd15000f4af6e058362c5e45c8dc2))
* Update old kolaente.dev URLs to code.vikunja.io (#2342) ([a160048](a160048cc3259773405654746117bf6dc0565eee))
* Validate default settings timezone on startup (#2345) ([40bcf2b](40bcf2b36f777c6338a40581a472333974770c93))
* Correct package.json indentation after dependency removal ([f8763d8](f8763d812e2a7c7f9b2d28ff3e502693419f859e))
* Remove duplicate close button on mobile task detail view ([8a4f3a9](8a4f3a916f2eae71f0106c42d257b5ee4dc77928))
* Prevent nil pointer panic in mention notification listeners ([18f1687](18f16878a84952cf5d0ddb583385dc340d1f5ff3))
* Only drop Vikunja-owned tables in WipeEverything ([14e2c95](14e2c95a830eb4206390a58f85b4bc49068f23cd))
* Only dump Vikunja-owned tables ([cd7d405](cd7d40583aaa43e1d9445e9f54ea81d14eb12232))
* Remove debug log statements from task duplicate ([6da0f68](6da0f685624c66806027070d537648be9b100e29))
* Close source file handle when duplicating attachments ([7aad96b](7aad96b1991a981245cc119bce189de327ea36ce))
* Preserve cover image when duplicating task ([9c23e19](9c23e196440830d0b94ca18bfb1002a0db27b54c))
* Allow browser caching for file downloads (#2349) ([54d9775](54d977532e9e9a99281bc56965583d07f3913b21))
* Handle deleted user in saved filter view event listener ([7288483](72884838790db52852c8643ab17be5f6fc0067f0))
* Include remote IP address in HTTP request logs ([f9cb0a2](f9cb0a2de1d7ed64aa04f74f4209f117ea60186f))
* Use ParadeDB v2 fuzzy prefix matching for search (#2346) ([0a38ec0](0a38ec08388c9d2716f9e41185af0bcfb0ed7f8d))
* Prefer working directory for service.rootpath default ([d3cbc4f](d3cbc4fc4fb7d7fe054c4c022656f2b4d5c42bde))
* Ensure /tmp is writable by container user in Docker image ([f497e8b](f497e8bb6d78f3b01c2a87540e28d7727e17676e))
* Remove debounce from color picker to prevent stale color on save ([d196af0](d196af0503053d00e05afb8d2585a67b229a5144))
* Send account deletion notification before deleting user row ([79a612a](79a612aa5d95f89cd84148295146a92ccddefa74))
* Register bulk label route correctly for API token permissions ([e19bea8](e19bea8e3a2804485479748b1c91dc58719dbe11))
* Prevent authenticated UI flash when server rejects JWT session (#2387) ([28cc9e0](28cc9e0571c98bb04d216e5fe47aaa503a1e887b))
* Preserve CalDAV inverse relations when parent has no RELATED-TO (#2389) ([ada2eba](ada2ebab9e1738bb145db1c498d2dda84d11c10b))
* Collapse view buttons into dropdown when overflowing (#2306) ([7b6b432](7b6b4323015239098a55adcb134d12dc9785f5cb))
* Invalidate all sessions when enabling TOTP ([3bc0093](3bc009368628fb286632b456f9bf2d575a8bfa43))
* Make mage fmt skip gitignored files ([e74265d](e74265d921b9b12bf89882e791743758b42f5f3d))
* Ensure frontend dist directory exists for lint and fmt commands ([c62b7e6](c62b7e680f82253d89f8cefbfe4bb4b4bb64c5e9))
* Handle S3 backend in user export download ([b0ede53](b0ede53c051d45a3e861450187e64c5342be5362))
* Use file mime type instead of hardcoded application/zip in S3 export ([4cd63f9](4cd63f93a48d784dd2566c26a0642ec0c69d3d8f))
* Configure Echo IPExtractor to prevent rate limit bypass via spoofed headers ([a498dd6](a498dd69915a006c07e9d82660a2185d7e8136ee))
* Block login for StatusAccountLocked users ([4c80932](4c80932b6475ad54a2e2a81541d89a3b8471a762))
* Prevent password reset from re-enabling admin-disabled accounts ([d8570c6](d8570c603da1f26635ce6048d6af85ede827abfb))
* Reject password reset token requests for disabled users ([708ccab](708ccab895a23ed59b330db4a58a441bf5fbfcb2))
* Prevent email confirmation from re-enabling admin-disabled accounts ([049f4a6](049f4a6be46f9460bd516f489ef9f569574bc70d))
* Update test expectations for new disabled user fixture ([89923eb](89923ebe7090038c57ee3ad23eca86858c9c2eca))
* Reject images exceeding 50M pixels before decode ([af61d0f](af61d0f1a0d6e9394546d2d64dff043cfbe641f7))
* Adapt image preview DoS protection to new FileStorage interface ([be0aaa7](be0aaa70601af919f68fa1153f76bcf6335bc0b5))
* Verify comment belongs to task in URL to prevent IDOR ([bc6d843](bc6d843ed4df82a6c89f10aa676a7a33d27bf2fd))
* Require CanUpdate for project background deletion ([f066eb3](f066eb3ea4d1648ef925a745836e48a71b600a5f))
* Only enforce task_id check when TaskID is provided ([4941961](49419619bd0052bdd7e727404a9284acd928a903))
* Use require.Error instead of assert.Error for error assertions ([b7a1408](b7a14080983d2781e1428be9b77fae319e7788e4))
* Reject CalDAV basic auth when TOTP is enabled ([cdf5d30](cdf5d30a425d032f749b78b98b828f25ad882615))
* Use user10 instead of user1 for TOTP fixture to avoid breaking login tests ([659e73a](659e73af05af154dda315d025e8b3a12705e4a7e))
* Update TOTP fixtures and tests to avoid conflicts with existing enrollment tests ([1ed813c](1ed813caf00224d90c3c89c5b8078788f5730f51))

### Dependencies

* *(deps)* Update dev-dependencies
* *(deps)* Upgrade serialize-javascript to 7.0.3
* *(deps)* Update dependency @vue/tsconfig to v0.9.0
* *(deps)* Use forked afero-s3 to fix S3 read performance regression (#2313)
* *(deps)* Update dependency flexsearch to v0.8.212
* *(deps)* Remove obsolete flexsearch 0.7.43 patch
* *(deps)* Remove @github/hotkey dependency
* *(deps)* Update dependency rollup-plugin-visualizer to v6.0.11
* *(deps)* Update dependency electron to v40.7.0
* *(deps)* Update immutable to 5.1.5
* *(deps)* Update svgo to 3.3.3
* *(deps)* Update tar to 7.5.10 and @tootallnate/once to 3.0.1 in desktop
* *(deps)* Update dependency vite-svg-loader to v5.1.1
* *(deps)* Bump dompurify from 3.3.1 to 3.3.2 in /frontend
* *(deps)* Update dependency eslint to v9.39.4
* *(deps)* Update dev-dependencies to v8.57.0
* *(deps)* Update dependency sass-embedded to v1.98.0
* *(deps)* Update dev-dependencies (#2395)
* *(deps)* Update dependency caniuse-lite to v1.0.30001779
* *(deps)* Override flatted to 3.4.1 to fix unbounded recursion DoS
* *(deps)* Update tar override to 7.5.11 to fix symlink path traversal
* *(deps)* Update dependency vue-tsc to v3.2.6
* *(deps)* Update dependency electron to v40.8.3
* *(deps)* Update dev-dependencies to v4.2.2
* *(deps)* Add daenney/ssrf for webhook SSRF protection
* *(deps)* Update dependency stylelint to v17.5.0

### Documentation

* Update user search endpoint description for external team bypass ([b5086fe](b5086febc71a80467302584b9d41e10459d9d77e))
* Update rootpath description to mention working directory default ([ddfc565](ddfc565c614761d3dda037902c8309bf5a27fdd1))
* Document database.schema config option for PostgreSQL ([8868b21](8868b214ca2f0b34a6506066af1c4c96e13ca40d))
* Document IP extraction and trusted proxy config options ([015a172](015a172c2a07d3fc3827645d9e1bfe986ee58a03))

### Features

* *(ci)* Post preview deployment comment on PRs
* *(ci)* Enable merge queue trigger
* *(config)* Add webhooks.allownonroutableips setting
* *(events)* Add DispatchOnCommit/DispatchPending for deferred event dispatch
* *(frontend)* Upgrade Tailwind CSS from v3 to v4
* *(frontend)* Highlight overdue tasks consistently (#958)
* *(gantt)* Add expand=subtasks to Gantt API params
* *(gantt)* Add task tree builder utility for hierarchy
* *(gantt)* Add dependency arrow data builder
* *(gantt)* Integrate task tree into Gantt rendering with collapse
* *(gantt)* Add collapse/expand chevron and indent indicators
* *(gantt)* Render parent summary bars with diamond endpoints
* *(gantt)* Create arrow SVG overlay component for relations
* *(gantt)* Wire relation arrows into GanttChart with toggle
* *(handlers)* Dispatch pending events after transaction commit
* *(release)* Update frontend package.json version on release
* *(shortcuts)* Add event.code-based shortcut module
* *(webhooks)* Add built-in SSRF protection using daenney/ssrf
* Ensure forms submit on Enter (#959) ([e1d1e7c](e1d1e7c848bb2f0062a5fa522c7a357a2d3c723f))
* Use offical vite plugin for sentry (#873) ([0a9586e](0a9586e8d4351e47edacb63fa6667193d99ff7ee))
* Mini tiptap improvements ([b92735b](b92735b0e907bf7613b106ea633b82efa7f1781a))
* Surface API validation errors to registration form fields (#1902) ([c6f0d8b](c6f0d8babe6f36e6d25d22a932c9f0a075a5a359))
* Add table registration to db package ([d26936f](d26936f869c8489b06b0d9377af489236765a9e1))
* Register Vikunja tables with db package at init ([3dd2ba4](3dd2ba4aa4309b589e809621de2ecee89ee54159))
* Add RegisteredTableNames helper to db package ([0a8534d](0a8534ded9fca162fb1721a86d835677b30f2cdb))
* Add task duplicate backend model and tests ([d8f3a96](d8f3a96b06fc40d4b30954cc71a3bb43890f8cfc))
* Register task duplicate API route ([77fdf1b](77fdf1b84b27f80f4f332a26e9d7cf1ad032f211))
* Add task duplicate frontend model and service ([52bee37](52bee379d417d37b21b3d6f0cac8e67f83716925))
* Add duplicateTask action to task store ([2014d50](2014d50b953f86fb5a66bf32c74035b8d42c2e7a))
* Add duplicate button to task detail view ([6c9407c](6c9407c58f4ed01c0eac37aa51e7939cd5a11a1d))
* Bypass discoverability settings for external team members ([28b913f](28b913f29f812ef51f3b8fe967d5560c1d8ed927))
* Add InitEventsForTesting and Unfake for real event dispatch in tests ([1b1e8e5](1b1e8e5b19e9dd32a0d6089759d18c81883f8ffc))
* Add mage test:e2e-api target for e2e API tests ([24b800d](24b800d48d27a90447bfb9765f23093e5b9bde41))
* Add conversational email template and rendering ([d4b0302](d4b03026f0b98734a95e9cc22d3e77e89a7d3f4f))
* Convert notifications to conversational email style ([b3572c5](b3572c5932ba9eb7159e48129c1e52f0333cf96e))
* Add translation keys for conversational emails ([def73e2](def73e2f8eeadf807c9b2e2a422e2335444280dd))
* Add user_id to webhooks and user-directed event infrastructure ([d4577c6](d4577c660f5550a59f1b90a2ef1f5fba49cb73c6))
* Extend WebhookListener for user-level webhooks ([dbbc80a](dbbc80aea613779d43b015479fef0f7301d8e7e2))
* Add API routes for user-level webhooks ([47a0775](47a0775c7378faf6c8b3af3cd1429d3be7c51e70))
* Add user-level webhooks settings page ([2e1648e](2e1648ef4c7b1d1a05542567cd2a682f1038b03c))
* Replace afero-s3 with minimal S3 afero.Fs implementation ([b065c62](b065c6200782bfd6e9eea889847e83f1dead906d))
* Add service.ipextractionmethod and service.trustedproxies config options ([26324a7](26324a740a73d19748eea3c745c74f91f60cc86b))
* Add StatusAccountLocked user status for TOTP lockouts ([f42a045](f42a045bdc175fbffee4f8ee9592fa8dfedbc8aa))

### Miscellaneous Tasks

* *(dev)* Update devenv
* *(i18n)* Update translations via Crowdin
* Remove feature request issue template ([06ead58](06ead58ea3bb366970473d587db82bb36db07887))

### Other

* *(other)* [skip ci] Updated swagger docs
* *(other)* Add e2e API tests to CI pipeline
* *(other)* Upgrade ParadeDB image to support v2 fuzzy search API

### Refactor

* *(attachments)* Read from task prop instead of global store
* *(attachments)* Return uploaded attachments instead of writing to store
* *(attachments)* Use local state instead of global attachment store
* *(attachments)* Remove global attachment store
* *(shortcuts)* Update directive to use new shortcut module
* *(shortcuts)* Update v-shortcut values to event.code format
* *(shortcuts)* Replace eventToHotkeyString with eventToShortcutString
* *(shortcuts)* Use event.code for raw keyboard handlers
* Batch label inserts during task duplication ([e07eeed](e07eeed21156ab2bdc6c02aceede9cbc91468a28))
* Use TaskRelation.Create for copy relation ([692357a](692357a648367f1beb9ba192e3ed3425f8648893))
* Move ListUsers tests from pkg/user to pkg/models ([54c7c4a](54c7c4aef2fbdf7d4c04630d75cd36a0d121daec))
* Enable golangci-lint on magefile, fix errors ([cea8c78](cea8c7807d060e0a187c37c80ba42d02d4aa7637))
* Fix contextcheck lint errors on magefile by passing mage context ([0a1104b](0a1104b75ce1a6fcadb0cd0678400cf3585a0eb1))
* Merge last unique build tag "tools" into go.mod tools section ([1b5f3f4](1b5f3f4ccd15a954d1b3ac4fa49a99c2f299deff))
* Add centralized ResolvePath for rootpath-relative paths ([2a7165a](2a7165aaba736c53be32bb8cf0cf77e6fb7cd501))
* Use config.ResolvePath for all rootpath-relative paths ([a043940](a043940e14f686faa15339ecc06f91dd191d22d1))
* Replace afero with FileStorage interface ([0e1f44e](0e1f44e57efe06d08a47d980fa49bdd260f5fac3))
* Use StatusAccountLocked for TOTP lockouts ([7792bf6](7792bf6cea36ede6c38b9966f587222b476176cb))
* Rename checkProjectBackgroundWriteRights to checkProjectBackgroundWritePermissions ([4b91e5e](4b91e5efa173c90346567d4b296ab6233a9cc093))

### Styling

* Fix alignment in config key declarations ([ddd9ef5](ddd9ef5f2206dc5936cc14d359c70312806de233))

### Testing

* *(shortcuts)* Add unit tests for shortcut parsing logic
* *(webhooks)* Add SSRF protection tests
* *(webhooks)* Allow non-routable IPs in E2E tests
* Update event assertions to work with deferred dispatch ([f516bbe](f516bbe560a7b2a0d348e71ecdab00229c5cf554))
* Add web integration tests for task duplication ([4d494ba](4d494ba442b7bc6b4d7d06a3a3919f8d1bc6e066))
* Add user 11 to external team 14 for discoverability tests ([64e455a](64e455a613134b74c5734570eef19f3631253738))
* Add tests for external team user discoverability bypass ([3a73016](3a730165bc15f0fa2593aa8961e27192e93fcafb))
* Verify email masking for external team name search ([0661789](06617891fafa7c73c1c7110d404cb0a76812842d))
* Add e2e API test package with webhook pipeline verification ([1f3509b](1f3509bf27a9102ac96578d441d3731fb444dfa9))
* Add fixture task with compound word for prefix search testing ([275f714](275f714224cc93f0f9cd7b4590ba2b07a79398e4))
* Add web tests for prefix/substring search (#2346) ([892b38b](892b38b3b696e024e673dba3c0e302d5afa714fe))
* Rewrite MultiFieldSearch tests with SQL output verification ([ee2723d](ee2723d9cf3c603bd22be9e5411d67f1c9f38799))
* Call real MultiFieldSearch function and branch on db engine ([e6cbd67](e6cbd67ab52e92afadeaf0e9b3dbd96de3b3e1c1))
* Add task #48 to expected results in feature tests ([3568aaa](3568aaacee6d102ec8b749409cb1c8ca73c096f8))
* Adjust ParadeDB search tests for fuzzy prefix match broadening ([6268c48](6268c48f15955d812c6a569edb9c2d56e454fc27))
* Fix lint and adjust project search test for ParadeDB fuzzy matching ([b69705e](b69705e64bc45b93a834f877936aea5a7886bd9a))
* Add result count assertions for ParadeDB search tests ([c7c63e8](c7c63e8eadb174d163516590ec5c7ed945670cd5))
* Fix non-ParadeDB project search count assertion ([df0e3a8](df0e3a84a9cdf94b8a3f581ab7bf1690d36a6fe9))
* Fix ParadeDB project search count to 27 ([d36ac9d](d36ac9ddda5ddbc781a06017ee6d45ff2f8a45d8))
* Add tests for conversational email system ([aacf650](aacf650ec2c2817447107043620989d1b4c72130))
* Add e2e tests for user-level webhooks ([05cc65f](05cc65fe9e4fa448cda437d58480a9f3f19d69ed))
* Add web tests for bulk label task endpoint ([675dfb3](675dfb3ea47dd882de7e49ab1b0ace79a5e8bb9b))
* Add failing test for bulk label API token route registration ([554593c](554593cdb6bc0d31a1809c4b969b4fda9423edc3))
* Add FileStat assertion to validate storage path in attachment test ([17eccd8](17eccd848fd8688cd18f5dd46d1beb2c6ce96442))
* Add tests for disabled user password reset prevention ([241b0e8](241b0e80b6d9e91cda1f03a9e3a6368710d1fe36))
* Add web test for disabled user password reset rejection ([2260d76](2260d763b56290fcf8bfe5a9acfdee1a4332a65e))
* Add failing test for image preview with oversized dimensions ([f7592e2](f7592e2cfdc11fb06441007a4fb1d2ca5a2f1c5a))
* Add failing test for task comment IDOR ([2da8925](2da89258e53068253dcf8ef17d4dad141dba7d31))
* Add failing test for project background delete with read-only access ([f60f3af](f60f3af70b6d8258dd342a9ac15b71f48326e9af))
* Add TOTP fixture data for user1 ([27ef92b](27ef92b9bf36f437b151df13f801a504e73bddc8))
* Add failing test for CalDAV 2FA bypass via basic auth ([bda16e7](bda16e770fa76f212d15b1faec5c83f9046a0bb3))
* Register totp fixture in test setup ([a66bda2](a66bda2f51d4f7df8d353066a100de2d8c0aab32))
* Verify CalDAV token auth bypasses TOTP check ([1f2aef7](1f2aef776ccdd0ac1405fc8bcbb47084091d42eb))

## [2.1.0] - 2026-02-27

### Bug Fixes

* *(auth)* Remove password reset token after use
* *(auth)* Correctly delete older password reset tokens in cron
* *(editor)* Use overflow-wrap instead of word-break for text wrapping
* *(filter)* Recover from datemath panic on malformed date filter values

### Dependencies

* *(deps)* Update dependency stylelint to v17.4.0
* *(deps)* Update dependency autoprefixer to v10.4.26
* *(deps)* Update dev-dependencies
* *(deps)* Override transitive rollup 2.x to use direct dependency version
* *(deps)* Upgrade transitive basic-ftp from 5.0.5 to 5.2.0
* *(deps)* Upgrade transitive minimatch from 10.2.1 to 10.2.3+

### Features

* *(checklist)* Show green progress circle when all checkboxes are done
* *(multiselect)* Add green plus icon and always-visible hint to create option

### Miscellaneous Tasks

* *(i18n)* Update translations via Crowdin
* Add opensourcefinder verification ([1eccb0e](1eccb0edb2e04ca2ba0b86eed3ba2b22510db385))

### Other

* *(other)* [skip ci] Updated swagger docs

## [2.0.0] - 2026-02-25

### Bug Fixes

* *(attachments)* Use mime.FormatMediaType for Content-Disposition header
* *(auth)* Use checked type assertions for all JWT claims
* *(build)* Add osusergo tag to plugin build
* *(build)* Use absolute path for zip output in release
* *(db)* Validate table names and quote identifiers in raw SQL
* *(gantt)* Render done tasks with strikethrough and reduced opacity
* *(gantt)* Sync task updates from detail view back to gantt chart
* *(gantt)* Only persist dates that actually exist on partial-date tasks
* *(migration)* Make migration from Microsoft Todo work for those with previously migrated wunderlist accounts (#2126)
* *(migration)* Reject zip entries with path traversal in vikunja-file import
* *(migration)* Limit zip entry read size to prevent decompression bombs
* *(migration)* Use checked type assertion for background file id
* *(release)* Skip upx compression for windows arm64 binaries
* *(restore)* Reject zip entries with path traversal sequences
* *(restore)* Sanitize config file path to prevent zip slip
* *(restore)* Validate database file names in zip archive
* *(restore)* Validate migration data before wiping database
* *(restore)* Limit zip entry read size to prevent decompression bombs
* *(restore)* Pre-validate all table data JSON before wiping database
* *(restore)* Extract preValidateTableData to reduce cyclomatic complexity
* *(task)* Require explicit confirmation before saving reminders
* *(task)* Disable Confirm button when no date is selected in absolute reminder picker
* *(tasks)* Show drag handle icon on mobile devices (#2286)
* *(test)* Update existing reminder tests to click Confirm after date selection
* *(tests)* Update web test assertions for new task47 fixture
* *(tests)* Properly assert sort order including task47 in web tests
* Use DelPrefix in upload avatar FlushCache to clear all cached sizes ([79d0942](79d0942780269ffe423ab1333453ab3e940de0a2))
* Reset group permission checkboxes when creating a new API token ([30e53db](30e53dbd9f6429cd3a6c7255cab0cef5ad422e1b))
* Wrap API tokens table rows in thead and tbody elements ([b66b75f](b66b75f5be8c836758a2a68feb70de9c41371392))
* Correct indentation in API tokens table after thead/tbody wrap ([17360a8](17360a820cfd662365dfa906f9e35241c6f9b7b6))
* Add missing error checks in filepath.Walk and defer Close locations ([8dbff21](8dbff21834e06d572abae52abf1cf09f66ebb959))
* Replace stray panic with return err ([122ba30](122ba303391ac1ee6fbba51707e08d491306cc1b))
* Prevent duplicated sql condition in filters (#1546) ([8779a28](8779a28d1d1fb3aeb787d1f7b5d0b23fdacdf11f))
* Merge AND-joined sub-table filters into single EXISTS subquery ([c034e43](c034e431cbdfb9c3bf0a99f7f025e2b30f6123c5))
* Only merge range comparators in sub-table filter grouping ([1943d69](1943d6993cac80d3f441ebccdea5613f4f60ca83))
* Don't show export ready message when no export exists ([7862651](7862651b125e37fff854f614eb839b8084c07122))
* Clamp gantt bar title position when task starts before visible range ([df05c51](df05c51457ed2fede2071358d5e3f2663581fc4f))
* Break long continuous strings in editor to prevent overflow ([bc2f7e5](bc2f7e5840b9a880b1a961c03cdf029dbf379f06))
* Fix API_URL trailing slash and remove CORS env var overrides in test:e2e ([51a9f9c](51a9f9c9f8b3a41b875a5c33ac7751cd28f2da7a))
* Use preview:dev for correct dist dir and kill process groups in test:e2e ([d008512](d00851292defebad0cc28defa603983cc7138550))
* Use in-memory SQLite and log temp directory cleanup in test:e2e ([fec1c03](fec1c038ffa650b58cf5aa0b2f89c3725d3d7e64))
* Correct broken throttle in checkAuth that never triggered ([a11cde1](a11cde1afca7f48c0ff146227d69878a98c75481))
* Don't overwrite user info with incomplete JWT data on navigation ([1d420dd](1d420dd1dc6be8315789f89f00b9462ac2d4bdb8))
* Keep token expiry in sync when skipping setUser from JWT ([65806df](65806df60577813dff0a6e1888d220e14a2249c0))
* Reset throttle on logout so checkAuth clears auth state ([4cee2cf](4cee2cf128aa9e99cb5f78a6ec19090df6155812))
* Detect and store mime type when creating file attachments ([519f66a](519f66a51f519a33751e88fc66be6f0cc5a9a436))
* Add Content-Disposition attachment header to task attachment downloads ([4915f53](4915f535d0a815698ce1af43491b13b6683ec527))
* Fall back to application/octet-stream when the file has no mime type stored ([c6370bb](c6370bb7396d3eb0b68a83728a1681985f1f8660))
* Escape attachment download filename ([d222d45](d222d4502acdf9d235880d3675d2dcf7f18e1d85))
* Load file content before generating attachment preview ([1ccc8dc](1ccc8dce3added764cda9eeec49359e1912ac0cd))
* Treat archived TickTick tasks as done during import ([249b651](249b651692dfe6ab1afd6097a380e0cc65b5519c))
* Prevent browser from caching API responses ([a13ecbd](a13ecbd3cc2caff7c4c5b9d5f2a74c6d95b51807))
* Show tasks spanning entire gantt date range ([56eb5d3](56eb5d3740eef6b067b539185af4844255305466))
* Prevent cursor reset when typing in filter input (#2287) ([f7a93e4](f7a93e4ca3c83a58fd037df6548be7c20c42aa09))
* Wait for router before dismissing loading screen ([7c04d44](7c04d44e2e0fb91c16c10d6a75f57f73cd70f011))
* Replace tx.Sync() with explicit ALTER TABLE in webhooks migration ([b1534f1](b1534f1cc827cd213d1f36372e010abe7e4ca886))
* Make teams oidc_id rename migration idempotent ([4acad97](4acad97688a6c837ecbc0a6f0c0fb51337ed6bfe))
* Add comprehensive catchup for bucket and filter format migrations ([99ac3e6](99ac3e65b82d880da8032228e8369ea39254648a))
* Cast bucket_configuration to text in postgres catchup query ([3d6c527](3d6c527b64f4904ebdae5a206a4aa8ffd074408d))
* Preserve teams external_id type when renaming on mysql ([0c7c07b](0c7c07b3b8a573399c62577c4a22c8a31129a7e5))
* Decouple webhook dispatch from email/mailer config ([6de82db](6de82db7e4d36a544b5d25c28dec7e00869ccd5a))
* Add transaction begin to db.NewSession() ([fd77e04](fd77e041a1ad96b17142690a5dba9ec3a62e244c))
* Add missing Commit() to write callers ([c9c250f](c9c250fb1c6ed878a1bfbad6947ab66cac9d14d5))
* Close leaked database sessions ([764d356](764d3569ce6584764b5f91e89e91a7623afd4f40))
* Eliminate nested database sessions to prevent table locks ([49bba7f](49bba7f830ba3f82bad8e2dc57d54495772e9be6))
* Handle Begin() error in db.NewSession() instead of ignoring it ([1167b08](1167b08e70b285b4293a6921a4ddb309b0c0be93))
* Remove transaction control from File.Delete to prevent premature commit/rollback ([312648d](312648d7d639e6e5966f16248f94338a1bb33915))
* Isolate deletion notifications into per-user transactions ([eea59c3](eea59c33c7fb132ece4a922d80186f4c64af5493))
* Add missing Commit() to event listeners and cron jobs ([2188c7a](2188c7a79dd3ecb454a10e33042ee2dd6fc24cc7))
* Pass pointer to xorm Update to avoid hash panic in transaction mode ([cbfd0e6](cbfd0e63edcc68691104040767db2e4d137a9b11))
* Use session-aware file creation to avoid nested transactions ([2a10b22](2a10b22c5c784c9aaf82618f78bb6e57ecb73a60))
* Prevent session leaks and visibility issues in model tests ([a7086e5](a7086e5e4918bd60e622959544bbe6561e9df936))
* Add TestMain to caldav tests and fix session conflicts ([2f71820](2f718206f9b35e7543cb6759b4ec1d403f2f8c49))
* Use caller's session in LDAP syncUserGroups to avoid nested transactions ([b3d8a56](b3d8a56364b1ddb9d564de1b1e901febc6918f5a))
* Address review comments on session lifecycle ([2f680d0](2f680d041c7fcb931126b8e33bd32c1183a4c9c1))
* Commit transaction in session cleanup cron ([107a92f](107a92f57304ab024b16898aae0345f9462f75dd))
* Prevent reflected HTML injection via filter URL parameter ([a42b4f3](a42b4f37bde58596a3b69482cd5a67641a94f62d))
* Prevent XSS via innerHTML injection in link edit prompt ([111ac9c](111ac9c7263294a9219cc7f991ae4a530982c2fc))
* Detect and fail on oversized zip entries instead of silent truncation ([39da47e](39da47e43546f3cfd66ea41d33c5a20f79a9603d))

### Dependencies

* *(deps)* Update dev-dependencies
* *(deps)* Update mcr.microsoft.com/playwright docker tag to v1.58.2
* *(deps)* Bump axios from 1.13.2 to 1.13.5 in /frontend
* *(deps)* Update dependency happy-dom to v20.5.1
* *(deps)* Update dependency electron to v40.4.1
* *(deps)* Update dependency eslint-plugin-vue to v10.8.0
* *(deps)* Update dependency caniuse-lite to v1.0.30001770
* *(deps)* Update dev-dependencies to v8.56.0
* *(deps)* Pin dependency eslint-plugin-depend to 1.4.0
* *(deps)* Update dependency @vue/eslint-config-typescript to v14.7.0
* *(deps)* Bump github.com/labstack/echo/v5 from 5.0.0 to 5.0.3 (#2252)
* *(deps)* Upgrade node-tar to 7.5.9
* *(deps)* Upgrade qs to 6.15.0
* *(deps)* Upgrade markdown-it to 14.1.1
* *(deps)* Update dependency electron-builder to v26.8.0 (#2253)
* *(deps)* Update dev-dependencies (#2257)
* *(deps)* Bump filippo.io/edwards25519 from 1.1.0 to 1.1.1
* *(deps)* Update minimatch to ^10.2.1 via pnpm overrides
* *(deps)* Update dependency rollup-plugin-visualizer to v6.0.8
* *(deps)* Update dependency caniuse-lite to v1.0.30001774
* *(deps)* Update dev-dependencies to v8.56.1
* *(deps)* Update ajv to 6.14.0
* *(deps)* Update dependency electron to v40.6.1

### Documentation

* Document mage test:e2e in AGENTS.md ([8f6f8f9](8f6f8f9e213dff07ab3b35869e8becc7b0c0c989))
* Instruct agents to save test output instead of re-running tests ([c8ea673](c8ea6736535bc8170eea1d5176d84fc4344ea6f7))

### Features

* *(api)* Enforce password validation on reset and update flows
* *(attachments)* Open file picker directly from sidebar button
* *(auth)* Allow LDAP authentication with anonymous bind (#2226)
* *(cli)* Reorganize repair commands under unified 'vikunja repair' parent (#2300)
* *(comments)* Support order_by query parameter in comments API
* *(comments)* Add sort order toggle for task comments
* *(dev)* Print commit statistics during tag-release
* *(frontend)* Make dev server port configurable via VIKUNJA_FRONTEND_PORT env var
* *(frontend)* Use Password component in password update settings
* *(gantt)* Add dateType field to GanttBarModel meta
* *(gantt)* Handle tasks with partial dates in transformation and filtering
* *(gantt)* Render partial-date bars with gradient fade effect
* *(gantt)* Update API filter to fetch tasks with due_date or end_date
* *(gantt)* Add i18n strings for partial-date accessibility
* *(gantt)* Update drag/resize to handle partial-date task updates
* *(gantt)* Right-align text for endOnly partial-date bars
* Use credentials when accessing PWA manifest (#2218) ([b196c98](b196c986cd110f286f318a86b6818c7e097c471d))
* Add eslint-plugin-depend to frontend ([2fe66c8](2fe66c89446c969d3c966b864224c787b6b797cd))
* Add dependency diff and provenance GitHub Action for PRs ([8f48b58](8f48b585b7d183bef539e04026c405f459b209e5))
* Add Swedish for language selection (#2248) ([e3695c1](e3695c17c66b4ea728244fd48ae16de22043f0de))
* Toggle test verbosity based on Mage verbose flag ([fc0e0f5](fc0e0f5ea07650c0db1d9e06cbcf4fd3ffee42cc))
* Add optional project column to table view (#2182) ([48074d2](48074d23584544869f5ccdbe62cf6203c6b08b57))
* Add discard and reload confirmation modal (#2154) ([bf8138e](bf8138ec3c08778006332063bee29459fec534a1))
* Clickable task notifications (#2258) ([8fd256a](8fd256a5d98838ac5a9c0f8ecc166901c4107de5))
* Add mage test:e2e for isolated end-to-end testing ([c5ae797](c5ae7974e1b4ed6138afd1a0fd6c97cce159511c))
* Add repair-file-mime-types CLI command ([55c122f](55c122fb42f4a8946b0a532fb98dcdbd152a973c))
* Add TaskReminderFiredEvent and TaskOverdueEvent types ([e04c1a3](e04c1a3d2e85f7ddb7b678c4ee80e2799200c10b))
* Register reminder and overdue events for webhooks ([83dc753](83dc7537c4f975c9cd873bdcd3a3ba235d33f7b2))
* Dispatch TaskReminderFiredEvent from reminder cron ([626e731](626e731ae4fe481188abc7d2c3475d0e995ecbe8))
* Dispatch TaskOverdueEvent from overdue cron ([54aacd3](54aacd370773e18fc2176bf3e85bc01c2b697459))
* Add sessions table migration ([04e6047](04e60472b78d0000a4ac2a41a846100ee6b095e0))
* Add jwtttlshort config key for session tokens ([a6bdeb6](a6bdeb67b01ee171cb0bef2fad3f489c94c6170d))
* Add Session model with CRUD, permissions, and cleanup cron ([b3d0b2f](b3d0b2f6971387bb202dd428b07b072172fbcaf2))
* Add session-based auth with refresh token rotation ([8ee069a](8ee069a2a360a73bb50c95431ed8e86804a6b208))
* Add frontend session management with refresh tokens ([be1db01](be1db018fe1c3768349808002ecdfa7fcf99749c))
* Add RepairOrphanedProjects function ([ad307a3](ad307a3499e9c8821c384c9842eb8dfab25f38b4))
* Add repair-projects CLI command ([71657fc](71657fce30cf43aae8f2b15a9bf949e2727ee328))

### Miscellaneous Tasks

* *(ci)* Update golangci-lint from v2.6.0 to v2.9.0
* *(dev)* Add sample config to gitignore
* *(i18n)* Update translations via Crowdin
* *(lint)* Ignore revive var-naming for stdlib-conflicting package names
* *(renovate)* Group playwright npm package and docker image together
* Downgrade depend/ban-dependencies to warning ([e6ae87d](e6ae87d7036e1b48d031b5843c1c58f9a4b16cb0))
* Fix lint issue from gantt partial dates feature ([2bf99cf](2bf99cf2d0bcd3dc29aba4dda116d256d1587b19))

### Other

* *(other)* [skip ci] Updated swagger docs

### Refactor

* *(gantt)* Extract GanttBarDateType as reusable type
* *(utils)* Extract ContainsPathTraversal to shared utils package
* Remove environment variable requirements for go test ([591a646](591a646f84eeb4f276a6c5d022d1a3344dc7eff1))
* Remove root path in favor of Magefile default directory ([e19a614](e19a61479ef467978f53592acd87c66ca9049281))
* Return errors to Mage instead of os.Exit and stream to stdout/stderr ([d8983b7](d8983b740afdb5c7fc665aa767770b720f5ce134))
* Switch to native filepath.Walk for gofmt file discovery ([c773e2e](c773e2e828d5a9f2b29d7d0434efb2f1110474b6))
* Use Go idioms for running tests ([b2715bb](b2715bb56ded3a2f34cce38319c3ef17f731f192))
* Remove redundant Begin() calls after NewSession auto-begins ([a6e6f25](a6e6f252db36a0649ec3db8c97b533c1e0d71cb8))
* Remove typesense support ([a5b1a90](a5b1a90c428ec21d7095e374c899f8f953b8a557))

### Styling

* Run gofmt -s to update octal literals ([65ef54f](65ef54f6232bb3b06057ee5283ac110d61d9372d))
* Fix doc comments to match godoc style ([cba5f6b](cba5f6b2f4af6166b4af980b9ccf28b92c84283e))
* Fix alignment in test case ([302b58d](302b58dac06fdc46023a5eba81097674a5181b8f))

### Testing

* *(api)* Add tests for password validation in reset and update flows
* *(comments)* Add e2e tests for comment sort order
* *(e2e)* Add Playwright test for avatar cache invalidation
* *(task)* Add e2e tests for reminder confirm-before-save behavior
* Add failing test for upload avatar FlushCache ([c93fa1b](c93fa1b4ae1e78537a21d7563534a571b43c86ea))
* Add task #47 with reminders outside window for bug #2245 ([6733ac4](6733ac4e225ec6b75f680c6a69c4ec8e8020236b))
* Add failing test for sub-table filter multi-row matching bug #2245 ([cd72231](cd722315025ed74f949d3fd53ec8d3447518570d))
* Update expected task index after adding task #47 fixture ([d1901f4](d1901f46c31ad9f88612c25a42f068648bb4d80d))
* Add OR-joined reminder filter regression test ([a93f6bf](a93f6bf1603bb4db7acdbdb3bb8f8358bec750bd))
* Add unit tests for getDisplayName ([1dc625f](1dc625f9e867f3469a4d602857c64f3f1ba6bc07))
* Add session lifecycle tests ([2ef693a](2ef693a7cf0280b70cc4fe8fa532241cdda0e86c))
* Add e2e tests for session refresh and retry interceptor ([cb091f9](cb091f981d2a09031ee81a57c0b365258cdbf05a))
* Add regression test for atomic parent project deletion ([23176bb](23176bb8e11130284bab1e70baa04556b86e5258))
* Add orphaned project fixture for repair-projects command ([9e050fe](9e050fe40eeabfdf4a06eb8d019c2bae5b60e9c4))
* Add failing tests for RepairOrphanedProjects ([963235c](963235c0ce3744c737344faa4a5597e63d85c03c))

## [1.1.0] - 2026-02-09

### Bug Fixes

* *(auth)* Remove unnecessary fields from JWT token payloads
* *(backgrounds)* Enforce max file size for unsplash downloads
* *(backgrounds)* Avoid integer overflow in max size calculation
* *(backgrounds)* Stream unsplash download to temp file instead of memory
* *(build)* Add osusergo tag to prevent SIGFPE crash under systemd
* *(build)* Normalize comma-separated TAGS to prevent build failure
* *(ci)* Move gpg setup to right before sign step
* *(dump)* Stream files during restore to avoid memory pressure
* *(dump)* Limit copy size to prevent decompression bombs
* *(files)* Require io.ReadSeeker for S3 uploads, remove temp file fallback
* *(files)* Update all callers to provide seekable readers for S3 uploads
* *(files)* Seek to start before writing for consistent behavior
* *(log)* Write each log category to its own file (#2206)
* *(nav)* Show shared sub-projects in sidebar when the parent is inaccessible (#2176)
* *(task)* Use DOMParser in task glance tooltip description preview
* Add touch CSS properties to list view for mobile drag-and-drop ([b741c2d](b741c2d8911c05506f4e30215b7a1b5a8d699476))
* Restrict numeric date regex matching to text boundaries (#2195) ([a82efa0](a82efa01b54df7cee4887ed8716d7ec6d897f2ce))
* Allow middle-of-text dates when followed by time expressions (#2195) ([3f0bf71](3f0bf71d30833b8800a0430d7780801badfd7be9))
* Iterate past rejected middle matches in matchDateAtBoundary() ([77b8403](77b8403c24e5dead6bde239256ea4ecac9b437c2))
* Redirect immediately after login to prevent form flash in app shell ([8bccf21](8bccf21a81d2dadff15c61a41691e7ff191d1776))
* Redirect immediately after registration to prevent form flash in app shell ([dcff454](dcff45475566f68f5717d67bb94a134ff7f1d2a7))
* Avoid clearing saved redirect in onBeforeMount to prevent race with submit ([0e2ea5c](0e2ea5c42ade932e8debd118ccd8c47415ed32ef))
* Prevent auth layout swap while still on login/register route ([5d9f62c](5d9f62cc93ec9d84024ee7ec4c6df2f615fe916b))
* Guard against undefined route.name in auth layout check ([cdca790](cdca79032526966cb248b72bddcf2a0f888c8a8f))
* Format attachment upload error messages as readable strings ([7256a14](7256a1419455f43fb1063495f147711cb1e89b49))
* Handle attachment upload errors with user-visible notifications ([eb369cf](eb369cf3ee4fe6d2bff05e539da7dd395cefe494))

### Dependencies

* *(deps)* Update @isaacs/brace-expansion to 5.0.1
* *(deps)* Update node-tar
* *(deps)* Update lodash to 4.17.23

### Documentation

* *(agents)* Include go tips [skip ci]
* Add caveat about running go tests to agent instructions [skip ci] ([ac3fd3e](ac3fd3e131c1c7c425eb5d2b2622b7045c3a4c77))

### Features

* *(doctor)* Add detailed file diagnostics for local storage (#2179)
* *(doctor)* Add user namespace detection and improved storage diagnostics (#2180)
* Add option to send Basic Auth header with webhook requests (#2137) ([cf029ce](cf029cef0cf2920735e1533950f84c6dcee6d09e))
* Add matchDateAtBoundary() helper for position-aware date matching (#2195) ([1013305](1013305fc616ae3276ffdac8de6fdd8a27ef02fe))
* Add UNSIGNED-PAYLOAD config option for S3-compatible stores (#2205) ([b6974ff](b6974ffcfd1147b7c1b1b2bc67c836172abda083))

### Miscellaneous Tasks

* *(ci)* Add debugging around release signing
* *(i18n)* Update translations via Crowdin

### Other

* *(other)* [skip ci] Updated swagger docs

### Refactor

* *(db)* Extract testable ResolveDatabasePath function (#2193)
* *(files)* Remove redundant seek operations in writeToStorage
* Remove unnecessary flags parameter from matchDateAtBoundary() ([61448bb](61448bb0289859b32c877b8944ae6f153aa8fd46))
* Remove unnecessary comment from getDateFromText() ([cee258e](cee258edc3b216bdf7d0e9241c263180f46a2f48))
* Extract auth route names into shared constant ([e9a6abf](e9a6abfe4434aeb4d267838d363850f466f56691))

### Testing

* *(files)* Update tests for io.ReadSeeker API
* Add failing tests for middle-of-text date false positives (#2195) ([e9b10e6](e9b10e67f3654bce00a9c96be44c4443504714a6))
* Add dot-separated middle-of-text date false positive test (#2195) ([829b10b](829b10bfd22afa429e742707b65dfedd42669258))
* Add positive boundary tests for date parsing (#2195) ([c544886](c544886524405542bfcbdb872ec501558a3171c6))
* Add E2E test for login form flash regression ([b3e95e9](b3e95e9f4e0a602b552c742c94c8b09978ea7139))

## [1.0.0] - 2026-01-27

### Bug Fixes

* *(editor)* Prevent crash when exiting edit mode in tiptap
* *(files)* Make sure base directory exists when using local file system (#2166)
* *(routes)* Restore SPA routing after Echo v5 upgrade
* Use dark shadows for email template in dark mode (#2155) ([28593e6](28593e6460e66b78c9bed4e401aa51b93bcfb8f9))

### Dependencies

* *(deps)* Update dependency sass-embedded to v1.97.3 (#2150)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.17.3 (#2153)
* *(deps)* Update dev-dependencies (major) (#1375)
* *(deps)* Update tiptap to v3.17.0

### Features

* Add required checkbox to confirm issue search before submission ([d61caab](d61caab168f8649598f21df438716e9257cefe59))
* Add vikunja doctor command for diagnostic checks (#2165) ([3aa1e90](3aa1e90d7f9b40be78e9b5aa047010d1558f7eb7))

### Miscellaneous Tasks

* Use correct repo and issue url ([72a928d](72a928dcce62699262fdbf6051abfd633633ea60))

## [1.0.0-rc4] - 2026-01-24

### Bug Fixes

* *(attachment)* Make sure long attachment names break the title
* *(auth)* Retry up to three times when an auth provider cannot be reached
* *(auth)* Scope query binding
* *(button)* Make sure button text color is always white
* *(button)* White color text for is-danger variant
* *(button)* Fix button text color to #ffffff
* *(caldav)* Init logger in tests
* *(caldav)* Do not assume the first element is the VTODO component
* *(ci)* Make docker build setup work
* *(ci)* Fix unstable suffix not renamed for desktop release builds
* *(docker)* Update xgo docker builder stage image to 1.25.x
* *(editor)* Link input appearing behind modals
* *(editor)* Url toolbar background color in dark mode
* *(editor)* Make url bar appear at the correct position when scrolling (#1963)
* *(editor)* Prevent TypeError when typing mentions in comments (#1997)
* *(editor)* Make sure checkbox lists are unique (#2007)
* *(editor)* Prevent file upload overlay when dragging text from editor (#2148)
* *(export)* Use os-level temp file to create user data export
* *(files)* Upload should work with vhost style (#1994)
* *(filter)* Ensure year is always within mysql allowed range
* *(filter)* Correct filter autocomplete for project names with spaces (#2012)
* *(filters)* Ensure saved filter views never have position=0 (#1996)
* *(filters)* Preserve IsFavorite for saved filters in ReadOne (#2031)
* *(frontend)* Require 1s press-and-hold to drag tasks on mobile (#1987)
* *(frontend)* Prevent parent project field from jumping back when cleared (#2071)
* *(frontend)* Make FormField value binding conditional
* *(frontend)* Make v-focus directive work with wrapper components
* *(frontend)* Restore loading state on FormField migrations
* *(frontend)* Expose focus method on FormField component
* *(frontend)* Preserve numeric type in FormField v-model
* *(kanban)* Move comment count right before assignees
* *(kanban)* Make sure only one task input field can be visible at the same time
* *(kanban)* Done label spacing
* *(mail)* Disable queue when mailer disabled (#2069)
* *(menu)* Alignment of projects and subprojects in sidebar (#1974)
* *(positions)* Detect and repair duplicate task positions automatically (#1998)
* *(project)* Do not access find on current project views when none are provided
* *(project)* Don't focus project identifier
* *(project)* Error `can't access property "isArchived", V.value is null` when opening list view of some projects
* *(quick-add-magic)* Prevent parsing partial keywords in words (#2140)
* *(reaction)* Use the actual button element to compute rect, not the vue component
* *(register)* Explicitely check for username valid === true
* *(reminders)* Only send reminders to active users
* *(task)* Done button styling
* *(tasks)* Make sure all users get overdue reminder mails (#1901)
* *(tasks)* Do not create label wrapper component when no labels are present
* *(test)* Include response body in error
* *(test)* Replace project creation in history test with for loop
* *(tests)* Unskip and fix Playwright E2E tests (#1973)
* *(unsplash)* Add utm parameters to author links
* *(webhooks)* Make sure events are initialized with false
* *(webhooks)* Make sure validation is re-triggered after selecting events when it was invalid the first time
* Handle MySQL 8 CREATE INDEX without IF NOT EXISTS support (#1903) ([166da97](166da9763dcce6024f69806e426c3b5a05e9b647))
* Clear error when duplicating project with uploaded background (#1926) ([7cf2a68](7cf2a6886ef4cd4030a9a1d405439fab0eeed7b5))
* Escape backticks and special chars in commit message for GitHub Action (#1928) ([30104fb](30104fb7495e913349a586c88af1d333101957ea))
* Deduplicate gravatar fetches to respect rate limits (#1955) ([542626f](542626fa7f1f2188b6b9085c77cf0867114923ec))
* Prevent emoji picker from closing when clicking search input (#1959) ([798ffc0](798ffc058270f007fe6689c281c628fa19d6ca39))
* Ensure API consistency for /tasks and empty array responses (#1988) ([0b3decd](0b3decd869a9368c8f780d5d00094373c3b23670))
* Validate coordinates before elementsFromPoint on Firefox mobile (#1992) ([9bc6703](9bc67032c3f4495b4de788134f557cc16bd0a1fb))
* Handle mixed-format bucket configurations in migration (#2033) ([6f0b685](6f0b685e383938faf709887c8e83e2ff3151acfc))
* Remove redundant button class ([672d92a](672d92a3e47c7d8ac330289d8f44a41f2aa1653a))
* Remove usage of .buttons ([6598042](65980423c9ea69029f221c394833d59e1e93d7df))
* Invisible spinner ([ed0c9a8](ed0c9a8006923a57a30291bb20b0abd5322cf7d6))
* Prevent saved filter error when viewing Favorites (#2065) ([1bb44b7](1bb44b70bf19d028f5e34d2fab08ab673e13bd10))
* Set log path before creating log handler (#2064) ([6c7a800](6c7a800bf48749257688288edaf81471ee326324))
* Multiselect clear button now properly clears the value (#2067) ([909b35e](909b35ea769d3e8c3fc34daffe319cdb904ad21b))
* Prevent timezone field from overflowing container on smaller viewports (#2066) ([745fde4](745fde41ca95be9a6ff6b1d2845685bcbccca4d9))
* Populate complete entity data in deletion event webhooks (#2135) ([0cd25f4](0cd25f47e53bffaebf08aecb20939ec01b49b244))
* Avoid mutating global http.DefaultClient in webhook proxy (#2145) ([731b7c3](731b7c3001bbbcda7f09ac05c5d3e74fd1a2294b))

### Dependencies

* *(deps)* Update module github.com/hashicorp/go-version to v1.8.0 (#1900)
* *(deps)* Update dev-dependencies (#1898)
* *(deps)* Update pnpm to v10.24.0 (#1912)
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.1.2 (#1911)
* *(deps)* Update vueuse to v14.1.0 (#1910)
* *(deps)* Update dev-dependencies (#1909)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.17.2 (#1917)
* *(deps)* Bump express from 5.1.0 to 5.2.0 in /desktop (#1919)
* *(deps)* Update softprops/action-gh-release digest to a06a81a (#1914)
* *(deps)* Update dependency vue-i18n to v11.2.2 (#1908)
* *(deps)* Update glob
* *(deps)* Update mdast-util-to-hast
* *(deps)* Update js-yaml
* *(deps)* Update crowdin/github-action digest to 60debf3 (#1920)
* *(deps)* Update dependency go to v1.25.5 (#1921)
* *(deps)* Update actions/setup-node digest to 395ad32 (#1925)
* *(deps)* Update golangci/golangci-lint-action digest to 1e7e51e (#1924)
* *(deps)* Update cypress/browsers:latest docker digest to ff79e75 (#1923)
* *(deps)* Update actions/checkout digest to 8e8c483 (#1922)
* *(deps)* Update module github.com/spf13/cobra to v1.10.2 (#1927)
* *(deps)* Update node.js to 682368d (#1931)
* *(deps)* Update dependency express to v5.2.1 (#1932)
* *(deps)* Update dev-dependencies (#1936)
* *(deps)* Update actions/create-github-app-token digest to 29824e6
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.9.1
* *(deps)* Update dependency @sentry/vue to v10.28.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v10.29.0
* *(deps)* Update dependency postcss-preset-env to v10.5.0
* *(deps)* Pin jlumbroso/free-disk-space action to 54081f1
* *(deps)* Update module golang.org/x/oauth2 to v0.34.0
* *(deps)* Update module golang.org/x/sync to v0.19.0
* *(deps)* Update module golang.org/x/sys to v0.39.0
* *(deps)* Update module golang.org/x/crypto to v0.46.0
* *(deps)* Update module golang.org/x/image to v0.34.0 (#1952)
* *(deps)* Update postgres:18 docker digest to 0033c19 (#1956)
* *(deps)* Update module golang.org/x/net to v0.48.0 (#1958)
* *(deps)* Update dependency vue-tsc to v3.1.6 (#1957)
* *(deps)* Update cypress/browsers:latest docker digest to c03803e (#1961)
* *(deps)* Update node.js to v24.12.0 (#1962)
* *(deps)* Update postgres:18 docker digest to 38d5c9d (#1964)
* *(deps)* Update pnpm to v10.25.0 (#1968)
* *(deps)* Update node.js to v24.12.0 (#1969)
* *(deps)* Update dependency dompurify to v3.3.1 (#1967)
* *(deps)* Update node.js to 7e0bd04 (#1970)
* *(deps)* Update actions/cache action to v5 (#1972)
* *(deps)* Update actions/cache digest to 9255dc7 (#1975)
* *(deps)* Update actions/upload-artifact action to v6 (#1977)
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.12 (#1979)
* *(deps)* Update dev-dependencies (#1978)
* *(deps)* Update dependency tailwindcss to v3.4.19 (#1980)
* *(deps)* Update dependency sass-embedded to v1.96.0 (#1981)
* *(deps)* Update dependency @sentry/vue to v10.30.0 (#1982)
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v11.0.3 (#1983)
* *(deps)* Update dependency vue-router to v4.6.4 (#1985)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.14.0 (#1971)
* *(deps)* Replace dev-dependencies (#1990)
* *(deps)* Update dev-dependencies (#1999)
* *(deps)* Pin ghcr.io/techknowlogick/xgo docker tag to 3c00822 (#2000)
* *(deps)* Update node.js to c921b97 (#2001)
* *(deps)* Update pnpm to v10.26.0 (#2004)
* *(deps)* Update docker/setup-buildx-action digest to 8d2750c (#2006)
* *(deps)* Update dev-dependencies (#2005)
* *(deps)* Update dependency @sentry/vue to v10.31.0 (#2009)
* *(deps)* Pin dependency nanoid to 5.1.6 (#2008)
* *(deps)* Update devenv
* *(deps)* Update dependency vue to v3.5.26 (#2014)
* *(deps)* Update dependency @sentry/vue to v10.32.0 (#2015)
* *(deps)* Update dependency esbuild to v0.27.2
* *(deps)* Update pnpm to v10.26.1
* *(deps)* Update dependency vue-i18n to v11.2.7
* *(deps)* Update dependency @sentry/vue to v10.32.1
* *(deps)* Update pnpm to v10.26.2
* *(deps)* Update dev-dependencies to v8.50.1
* *(deps)* Update postgres:18 docker digest to b870e6b (#2035)
* *(deps)* Update pnpm to v10.27.0
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.33
* *(deps)* Update module github.com/labstack/echo/v4 to v4.15.0
* *(deps)* Update postgres:18 docker digest to bfe50b2
* *(deps)* Update module github.com/yuin/goldmark to v1.7.14
* *(deps)* Update dependency vue-i18n to v11.2.8
* *(deps)* Update module github.com/yuin/goldmark to v1.7.15
* *(deps)* Update qs to 6.14.1
* *(deps)* Update module github.com/yuin/goldmark to v1.7.16 (#2054)
* *(deps)* Update dependency electron-builder to v26.4.0 (#2059)
* *(deps)* Update module golang.org/x/sys to v0.40.0 (#2068)
* *(deps)* Update dev-dependencies (#2073)
* *(deps)* Update dependency ufo to v1.6.2 (#2074)
* *(deps)* Update module golang.org/x/term to v0.39.0 (#2075)
* *(deps)* Update module golang.org/x/text to v0.33.0 (#2076)
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.1.3 (#2079)
* *(deps)* Update module golang.org/x/crypto to v0.47.0
* *(deps)* Update module golang.org/x/image to v0.35.0
* *(deps)* Update module golang.org/x/net to v0.49.0
* *(deps)* Update postgres:18 docker digest to fdd16e6
* *(deps)* Update actions/setup-go digest to 7a3fe6c
* *(deps)* Update pnpm to v10.28.0
* *(deps)* Update dependency @types/node to v22.19.5
* *(deps)* Update actions/setup-node digest to 6044e13
* *(deps)* Update postgres:18 docker digest to 2d417d4
* *(deps)* Update node.js to v24.13.0
* *(deps)* Update dependency @sentry/vue to v10.33.0
* *(deps)* Update module github.com/fclairamb/afero-s3 to v0.4.0 (#2087)
* *(deps)* Update dependency go to v1.25.6
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.25.x docker digest to 11ac5e6
* *(deps)* Update mariadb:12 docker digest to f54db0c
* *(deps)* Update dev-dependencies to v8.53.0
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.41.0
* *(deps)* Update postgres:18 docker digest to 5773fe7
* *(deps)* Update dependency @sentry/vue to v10.34.0
* *(deps)* Update dependency @types/node to v22.19.6
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.1.3
* *(deps)* Update actions/cache digest to 8b402f5
* *(deps)* Update dependency happy-dom to v20.3.0
* *(deps)* Update dependency ufo to v1.6.3
* *(deps)* Update dependency vue to v3.5.27
* *(deps)* Update crowdin/github-action digest to b4b468c
* *(deps)* Update module github.com/labstack/echo/v4 to v5
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v5
* *(deps)* Update dependency @sentry/vue to v10.35.0
* *(deps)* Update pnpm to v10.28.1
* *(deps)* Update dependency @sentry/vue to v10.36.0 (#2147)
* *(deps)* Update module github.com/labstack/echo/v4 to v5 (#2131)

### Features

* *(api-tokens)* Support title and scopes query parameters (#2143)
* *(caldav)* Add more error logging
* *(ci)* Use namespace runner for docker prod builds
* *(dev)* Add mage command to release
* *(files)* Validate file storage is writable on startup (#2053)
* *(filters)* Add UI for marking saved filters as favorites (#2055)
* *(frontend)* Add danger prop to XButton component (#2078)
* *(frontend)* Add FormField component for form field abstraction
* *(frontend)* Add disabled prop to FormField component
* *(frontend)* Add loading prop to FormField component
* *(frontend)* Expose id via scoped slot in FormField
* *(frontend)* Preserve Gantt date range when switching views (#2141)
* *(kanban)* Reorder items on kanban task card
* *(kanban)* Add setting to always show bucket task count (#1966)
* *(migration/todoist)* Migrate from Sync API v9 to API v1 (#2072)
* *(quick add magic)* Add more test cases
* *(tasks)* Move tasks between projects with drag and drop (#1945)
* *(tasks)* Scroll to bottom in task detail view when comments are available (#1995)
* Added background brightness setting (#1915) ([a0a8111](a0a8111acb3bafb20df3f9bdca66f47eae1f0a74))
* Add --preserve-config flag to restore command (#1939) ([0a78f76](0a78f7608a324ca2eb8cf56380bf92eab380aa82))
* Format user mentions with display names in email notifications (#1930) ([fb7764d](fb7764d9f1cbad72fe54fbe37ece042979076150))
* Make sidebar resizable (#1965) ([1288d0a](1288d0a99c72145c45a5a0c104c6d6c3995f60e6))
* Add shortcut to quickly copy task identifier, title and url to clipboard (#2028) ([6afb166](6afb166dd209193670bf114ae81631f22eb864c4))
* Merge duplicate notifications (#2056) ([0ebecb9](0ebecb99ba449f5bf8bf1e98be471185b3f695c6))
* Add configurable gravatar-compatible base URL (#2083) ([c5969d9](c5969d9898ba25ab32875a2784a397e7c6dadf08))

### Miscellaneous Tasks

* *(agents)* Clarify playwright for e2e tests
* *(agents)* Clarify dev server port [skip ci]
* *(ai)* Add prepare workspace skill
* *(dev)* Add conductor config
* *(dev)* Add claude settings
* *(dev)* Allow claude to execute playwright
* *(dev)* Add prepare worktree command to mage
* *(docker)* Cleanup space for docker preview build
* *(form)* Add autocomplete attributes to a few fields
* *(i18n)* Update translations via Crowdin
* *(task)* Do not try to cancel debounce handler
* *(team)* Add disabled prop to NewTeam checkbox
* *(tests)* Remove Cypress, use Playwright exclusively (#1976)
* Rename docker pr build to preview ([b47e201](b47e20159fa23c2f551a149f41e23d6ad4d4d98b))
* Remove redundant is-danger class ([c0ba721](c0ba7210f330cc7b1a058c14c1df8f2ee2809563))

### Other

* *(other)* [skip ci] Updated swagger docs
* *(pr-docker)* Add disk cleanup and support fork registries (#1942)

### Refactor

* *(frontend)* Migrate auth views to FormField component
* *(frontend)* Migrate user settings to FormField component
* *(frontend)* Migrate entity forms to FormField component
* *(frontend)* Migrate project settings to FormField component
* *(frontend)* Migrate LinkSharing to FormField component
* *(frontend)* Migrate view forms to FormField component
* *(frontend)* Use FormField disabled prop instead of class
* *(frontend)* Use FormField scoped slot id for select elements
* *(frontend)* Simplify event handlers in Register.vue
* *(kanban)* Use gap spacing in Kanban card footer (#1950)
* Centralize HTTP error handling (#2062) ([39b4568](39b4568bc5a63338544a04663a03c86cda6a9207))
* Move bulma button styles to button component ([40287a1](40287a15708f680efca402812da047b7daeaa072))

### Testing

* *(frontend)* Add regression test for FormField $attrs event forwarding
* *(frontend)* Verify FormField generates unique IDs across instances
* *(frontend)* Add test for @keyup.enter forwarding in FormField

## [1.0.0-rc-3] - 2025-11-27

### Bug Fixes

* *(attachments)* Extend upload file size to form data (#1577)
* *(caldav)* Remove METHOD:PUBLISH from caldav exports (#1576)
* *(ci)* Comment on closed issues when closed by commit or PR
* *(ci)* Download correct unstable binary during migration smoke test
* *(ci)* Use correct quotes for commit description
* *(ci)* Find closing PRs when they are not explicitly referenced
* *(ci)* Don't run cypress tests in parallel when started from a fork (#1631)
* *(ci)* Unxecpected token in issue close workflow
* *(ci)* Remove blacksmith docker builder
* *(ci)* Login to ghcr
* *(components)* Handle null values in DatepickerWithValues
* *(components)* Add generic constraints and null checks in AutocompleteDropdown
* *(components)* Add type guards and null checks in Multiselect
* *(components)* Add undefined checks in GanttChartPrimitive
* *(components)* Use undefined instead of empty object in ImportHint
* *(components)* Suppress complex union type error in Button.vue
* *(components)* Correct FontAwesome icon format in TipTap.vue
* *(components)* Add type guards and assertions in TipTap.vue
* *(components)* Fix clipboard data null checks in TipTap.vue
* *(components)* Use correct SetContentOptions in TipTap.vue
* *(components)* Add type annotations for event parameters in TipTap.vue
* *(components)* Add undefined checks in TipTap.vue
* *(components)* Add type annotations in commands.ts
* *(components)* Add type annotations in setLinkInEditor.ts
* *(components)* Add type annotations in suggestion.ts
* *(components)* Add type annotations in MentionList.vue
* *(components)* Add type assertions in MentionUser.vue
* *(components)* Use ts-expect-error in mentionSuggestion.ts
* *(components)* Fix all type errors in FilterAutocomplete.ts
* *(date parsing)* 12pm/12am edge case
* *(date picker)* Hide "this weekend" option on Sunday after 9pm (#1813)
* *(editor)* Prevent image insertion from triggering save (#1846)
* *(editor)* Don't convert text that's pasted into a code block to markdown
* *(editor)* Prevent upload overlay from intercepting text drag operations (#1890)
* *(editor)* Preserve consecutive whitespace in comments in TipTap (#1893)
* *(editor)* Close only editor when pressing escape
* *(events)* Only trigger task.updated once when marking task done
* *(filter)* Check date boundary after timezone conversion
* *(filter)* Don't duplicate subtasks in list view
* *(filter)* Restore cursor position when making changes
* *(filters)* Support project filter in parentheses (#1647)
* *(filters)* Handle multiple projects correctly in parsing, fixing autocomplete
* *(kanban)* Repeating tasks dates won't update when moved in done bucket (#1638)
* *(migration)* Add retry to migration request helper
* *(migration)* Return proper error message when request fails
* *(project)* Correctly set last project when navigating from a saved filter (#1642)
* *(reminders)* Refactor and check permissions when fetching task users
* *(rtl)* Put the menu to the correct side on rtl languages
* *(rtl)* Make sure modals are centered
* *(rtl)* Correct spacing for user avatar menu
* *(sharing)* Make editing link share comments work
* *(sharing)* Use the highest team sharing permission when sharing the same project with multiple teams (#1894)
* *(table)* Label spacing when wrapping
* *(task)* Go back to project or saved filter, depending on where the user came from
* *(task)* Slash menu appearing behind modals (#1752)
* *(test)* Prune leftover task duplicates
* *(test)* Set cypress api url when running tests locally
* *(test)* Correctly set fixed time in login test
* *(user)* Race condition during email confirmation (#1575)
* *(views)* Migrate filter bucket configuration
* *(webhook)* Actually fetch project before enriching details
* *(webhook)* Make sure the payload always contains a fully loaded project
* Fix(menu): make sure dropdown menu changes direction when screen is too small

Resolves https://github.com/go-vikunja/vikunja/issues/1523 ([32501bc](32501bc93b002951a2e7ab0048f64ceaa8424814))
* Lint ([8c4fc47](8c4fc4780ed1d10d667bb57f3c32ef472844254e))
* Position dropdown absolute, not fixed (#1552) ([a7eebaf](a7eebaffb07f96f50abd5c5b17d7e89fdce7aa6d))
* Process multiple reminders in the same time window (#1564) ([ff8e98e](ff8e98e6e2626450106d4e75dfaa94ed61a0dff8))
* Prevent keyboard events during IME composition (#1535) ([d7d3078](d7d3078de5a25a20c8938818dd5c4b675c71a3d4))
* Correct case-sensitivity in duedate time parsing (#1613) ([c2e224d](c2e224dbb19ece72e72711d069704eefa9eae124))
* Style lint ([28f9e5b](28f9e5b83b375aefd8a5a8cb9945a3c531dbad1c))
* Task.comment.deleted triggers panic in event listener which sends webhook (#1621) ([db6b82a](db6b82a002b61558fb9010b18f2d372a4f451576))
* Restore quick add magic modal close button on mobile (#1622) ([dd245cf](dd245cf35ef2b98dd9e80990710978a4cb4bb966))
* Preserve link share hash on task back navigation (#1623) ([0c602d1](0c602d10b82b3ca86acda7c6a8c1cbfbc908d7b7))
* Correctly set database path on windows (#1616) ([7da2942](7da2942ca6481995059dc194ea7ed1bfd1b91250))
* Cleanup team memberships, assignments and subscriptions when users lose access to a project ([9358954](9358954c9043d305c639fa76fb764c60b6da5e2d))
* Prevent duplicate CreateEdit submissions (#1541) ([4383948](438394827592d4a44d853779680db0bdca8ad512))
* Show cross-project subtasks in List view (#1649) ([2977a11](2977a11a2ca6e305a5d34d194575c995b6351498))
* 403 http error code on failed login (#1756) ([f83bd60](f83bd60915840d3241e18d9fd9b2cb6c0d6e8621))
* Properly quote email sender names containing @ symbols (#1768) ([4fe0763](4fe07630107e6653b9292f7b8da27a2e2a155cbe))
* Migrate Sentry integration to SDK v8 API (#1769) ([e424689](e424689ed9dc0760798c5a4d6018a15d67ab8d2e))
* Ignore filter_include_nulls from views ([22fc19c](22fc19cd246b178e92c13e5c1044c4517b4e596a))
* Downgrade tiptap to v3.8.0 to resolve editor crash (#1806) ([409edb8](409edb82c62399afd7acd47a551191cbda72615a))
* Prevent date picker from selecting past times at hour breakpoints (#1814) ([7cd3f69](7cd3f69096b5c4ce0c3e9d8566b61310a78258b8))
* Correctly store fetched task positions ([411cfbe](411cfbef92d6662b226f41b4b2e3b9a84138ea46))
* Lint ([14c7bd8](14c7bd88f2e76bf1975676e93e26ccfbe312b3a0))
* HTML entity double-escaping in email notifications (#1829) ([7729a3d](7729a3dcad2a512304dfd270a4b4092a5321a649))
* Always allow dropping files ([3f1f92c](3f1f92c410f549662b5c116d17680e2bbd438bff))
* Ensure project filters are retained correctly across views (#1643) ([2e3b2cb](2e3b2cb770cceeb5bb3969f9797a2e0abb9192aa))
* Self-assignment notification to use "themselves" instead of repeating username (#1836) ([5f795bb](5f795bb531eefb1ada2d4597a47074af0e8fbc90))
* Prevent panic in webhook listener when fetching project (#1848) ([9d06332](9d0633268a984733b23b345d354c18256d717aa1))
* Don't hide filter icon on hover ([a76ff31](a76ff31dbcbf8e09652fc022313a70593759478d))
* Remove empty style block from Label.vue ([e3ca310](e3ca310c056e466bfbf689baabe5b23bf8aa108b))
* Update mention format to use custom HTML element with usernames (#1843) ([cfab3ff](cfab3ff92270e6b0add6c3190e47f54ea2ddf141))
* Tycheck issues in Story ([6831f3c](6831f3c347d619f357ef2f6f589ab244fb9285a0))
* Add pagination type ([21d9724](21d9724572fc239ea65675cf0950e861d9aea7d9))
* Type issues with expandable ([a6d31da](a6d31dad0883f3c15b77cdb21cb3c00c1e6b307a))
* Service worker types ([5b38a82](5b38a825e3cee383e5ca23276f90fb9fd2b2c569))
* Event type ([3fadacb](3fadacbb76b334842a6c5cdcd69c514bafbb015f))
* Types for DatepickerInline ([db531ab](db531ab1c45f0c5cf869171fbc503c5dad699714))
* Types for Multiselect ([7543b3b](7543b3b5cdcd5f3f0c0a449cbb95811b759ef320))
* Default language in App.vue types ([a89855a](a89855a9d19c8b0652982fecb6004e4914789518))
* ContentAuth types ([4a2f961](4a2f961a778242d1ea98a0458bbea0af3b8ca4fb))
* Return undefined instead of null in ContentLinkShare getProjectRoute() ([75dafd1](75dafd18e3f41282dde23cf5a8c8b656434f2f3a))
* Add null checks and type assertion in ProjectsNavigation.vue ([8f062f2](8f062f21d8a7ee51b4ec95f94887d40242ce1682))
* Add null checks for project.maxPermission in ProjectsNavigationItem.vue ([cdb39c9](cdb39c945cc1b41466c0100266648fd8cf10a0b8))
* Add null/undefined checks for maxPermission in AppHeader.vue ([aadf0e4](aadf0e4c171a38c1e23b8ab6d4b2531d777518c5))
* Add undefined checks and null coalescing in Datepicker.vue ([575cf14](575cf149b0c95bc0bf336ea6611967aa5aaf14d0))
* Add comprehensive null/undefined checks in Reactions.vue ([3742234](3742234540e44bfd123596d58fdd334e91004b8e))
* Initialize date ref with null instead of undefined in Datepicker.vue ([508f91a](508f91a97be43379c49ca91d6fd212b620770d25))
* Use proper FontAwesome icon types in EditorToolbar.vue ([cc76b87](cc76b87b893f8d1eb3aa9b96f2da9cff3ae97fa3))
* Handle readonly arrays and type conversions in DatepickerWithRange.vue ([618c85a](618c85a0a77168d250e7ad92e55f7685da300a0a))
* Add null/undefined handling in GanttChart.vue ([83191eb](83191eb24d7100e6dab561a32f053b2fdc123ed4))
* Add proper type definitions for CommandItem in CommandsList.vue ([4cd53c2](4cd53c204d48b617e4a4279609da840888428c0f))
* Resolve readonly array type issue in Navigation.vue ([f67af55](f67af5520469c3b2cd639687b0b19b29a7d3d43e))
* Resolve readonly project type issue in AppHeader.vue ([658946b](658946b02999b6b1c7ed6ebbe8c778daf5a6bd45))
* Emit null ([4b46849](4b4684961baa31417886f722aacaa95cd355ab8c))
* TickTick import (#1871) ([a4aad79](a4aad79f53f6cd4c2118d8f33f5d692da7ea3c00))
* Don't try to switch to project 0 when reloading the page (#1855) ([f7acdf4](f7acdf4ac1fe41849bc2f9ec500ea7326c9e048c))
* Use shift+r for reminder shortcut on apple devices ([2976d6f](2976d6f6767559a48a9ceb1a1111a0fc0924c1c0))

### Dependencies

* *(deps)* Update dependency @sentry/vue to v10.11.0 (#1485)
* *(deps)* Update dependency axios to v1.12.0 [security] (#1487)
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v11.0.1 (#1488)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.35.2 (#1484)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.14.0 (#1493)
* *(deps)* Update dependency axios to v1.12.2 (#1495)
* *(deps)* Update dependency marked to v16.3.0 (#1500)
* *(deps)* Update pnpm to v10.16.1 (#1496)
* *(deps)* Update module github.com/wneessen/go-mail to v0.7.0 (#1497)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.35.3 (#1504)
* *(deps)* Update dev-dependencies (#1316)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.35.3 (#1505)
* *(deps)* Update tiptap to v3.4.3 (#1506)
* *(deps)* Update dependency @sentry/vue to v10.12.0 (#1515)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 046971a (#1514)
* *(deps)* Update mariadb:12 docker digest to 8a061ef (#1512)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 5713289 (#1511)
* *(deps)* Update dependency dompurify to v3.2.7 (#1517)
* *(deps)* Update tiptap to v3.4.4 (#1519)
* *(deps)* Update pnpm to v10.17.0 (#1521)
* *(deps)* Update dev-dependencies (#1522)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to e7771c3 (#1525)
* *(deps)* Update dev-dependencies (#1527)
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.1.0 (#1532)
* *(deps)* Update tar-fs to 3.1.1
* *(deps)* Update useblacksmith/build-push-action action to v2 (#1235)
* *(deps)* Update pnpm to v10.17.1 (#1537)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 7ba49d1 (#1539)
* *(deps)* Update tiptap to v3.4.5 (#1534)
* *(deps)* Update dependency go to v1.25.1 (#1403)
* *(deps)* Update dependency @sentry/vue to v10.13.0 (#1538)
* *(deps)* Update dependency vue to v3.5.22 (#1558)
* *(deps)* Update postgres:17 docker digest to cecd364 (#1557)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to e374904 (#1556)
* *(deps)* Update cypress/browsers:latest docker digest to 79a28dd (#1555)
* *(deps)* Update actions/cache digest to 0057852 (#1554)
* *(deps)* Pin useblacksmith/setup-docker-builder action to 80c45ee (#1553)
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.8.1 (#1559)
* *(deps)* Update module github.com/wneessen/go-mail to v0.7.1 (#1560)
* *(deps)* Update node.js to v22.20.0 (#1561)
* *(deps)* Update dev-dependencies (#1563)
* *(deps)* Update docker/login-action digest to 5e57cd1 (#1565)
* *(deps)* Update tiptap to v3.6.2 (#1566)
* *(deps)* Update module github.com/wneessen/go-mail to v0.7.2 (#1567)
* *(deps)* Update dependency @sentry/vue to v10.16.0 (#1568)
* *(deps)* Update dev-dependencies (#1569)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 738f7db (#1571)
* *(deps)* Update postgres docker tag to v18 (#1562)
* *(deps)* Update postgres:18 docker digest to ad98a3b (#1572)
* *(deps)* Update dependency @sentry/vue to v10.17.0 (#1574)
* *(deps)* Update dev-dependencies (#1578)
* *(deps)* Update postgres:18 docker digest to 67a7c38 (#1579)
* *(deps)* Update dev-dependencies (#1584)
* *(deps)* Update mariadb:12 docker digest to 03a03a6 (#1592)
* *(deps)* Update postgres:18 docker digest to 073e7c8 (#1583)
* *(deps)* Update useblacksmith/build-push-action digest to 30c7116 (#1593)
* *(deps)* Update useblacksmith/setup-docker-builder digest to 18cdb72 (#1594)
* *(deps)* Update dependency tailwindcss to v3.4.18 (#1585)
* *(deps)* Update module github.com/go-ldap/ldap/v3 to v3.4.12 (#1586)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 48d6b3f (#1582)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.16.0 (#1597)
* *(deps)* Update pnpm to v10.18.0 (#1596)
* *(deps)* Update tiptap to v3.6.5 (#1595)
* *(deps)* Update font awesome to v7.1.0 (#1587)
* *(deps)* Update pnpm to v10.18.1 (#1598)
* *(deps)* Update dependency marked to v16.4.0 (#1603)
* *(deps)* Update softprops/action-gh-release digest to aec2ec5 (#1602)
* *(deps)* Update dev-dependencies (#1601)
* *(deps)* Update useblacksmith/setup-docker-builder digest to 6679018 (#1600)
* *(deps)* Update dependency @sentry/vue to v10.18.0 (#1606)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to d401c06 (#1604)
* *(deps)* Update dependency go to v1.25.2 (#1607)
* *(deps)* Update pnpm/action-setup digest to 41ff726 (#1609)
* *(deps)* Update cypress/browsers:latest docker digest to 1f1adf3 (#1608)
* *(deps)* Update module golang.org/x/oauth2 to v0.32.0 (#1611)
* *(deps)* Update module golang.org/x/sys to v0.37.0 (#1612)
* *(deps)* Update useblacksmith/setup-docker-builder digest to 78f4168 (#1617)
* *(deps)* Update module golang.org/x/crypto to v0.43.0 (#1618)
* *(deps)* Update module golang.org/x/image to v0.32.0 (#1619)
* *(deps)* Update node.js to 605dc0b (#1626)
* *(deps)* Update docker/dockerfile:1 docker digest to b6afd42 (#1624)
* *(deps)* Update dev-dependencies (#1625)
* *(deps)* Update node.js to dbcedd8 (#1627)
* *(deps)* Update dependency @sentry/vue to v10.19.0 (#1632)
* *(deps)* Update tiptap to v3.6.6 (#1633)
* *(deps)* Update mariadb:12 docker digest to 5b6a1ea (#1634)
* *(deps)* Update dependency @types/node to v22.18.9 (#1635)
* *(deps)* Update pnpm to v10.18.2 (#1636)
* *(deps)* Update dependency happy-dom to v20 [security] (#1640)
* *(deps)* Update softprops/action-gh-release digest to 6da8fa9 (#1641)
* *(deps)* Update actions/setup-node action to v6 (#1654)
* *(deps)* Update pnpm to v10.18.3 (#1655)
* *(deps)* Update dependency go to v1.25.3 (#1653)
* *(deps)* Update dev-dependencies (#1644)
* *(deps)* Update tiptap to v3.6.7 (#1656)
* *(deps)* Update dependency dompurify to v3.3.0 (#1651)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.36.0 (#1658)
* *(deps)* Update tiptap to v3.7.0 (#1660)
* *(deps)* Update dependency vue-router to v4.6.0 (#1657)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.36.0 (#1659)
* *(deps)* Update dependency @sentry/vue to v10.20.0 (#1666)
* *(deps)* Update dependency vue-router to v4.6.2 (#1665)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 11e1827 (#1661)
* *(deps)* Update dependency happy-dom to v20.0.2 [security] (#1668)
* *(deps)* Update dev-dependencies (#1662)
* *(deps)* Update dependency marked to v16.4.1 (#1677)
* *(deps)* Update dev-dependencies (#1676)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 4f5d59a (#1675)
* *(deps)* Update dependency vue-router to v4.6.3 (#1671)
* *(deps)* Update tiptap to v3.7.2 (#1669)
* *(deps)* Update cypress/browsers:latest docker digest to f47e21d (#1674)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 842e7ed (#1678)
* *(deps)* Update cypress/browsers:latest docker digest to b7d45cd (#1680)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.14.1 (#1681)
* *(deps)* Update dev-dependencies (#1682)
* *(deps)* Pin docker/build-push-action action to 2634353 (#1683)
* *(deps)* Update dev-dependencies (#1686)
* *(deps)* Update crowdin/github-action digest to 08713f0 (#1687)
* *(deps)* Update module xorm.io/xorm to v1.3.11 (#1689)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 741010e (#1691)
* *(deps)* Update node.js to v22.21.0 (#1693)
* *(deps)* Update dev-dependencies (#1692)
* *(deps)* Update module github.com/cweill/gotests to v1.8.0 (#1694)
* *(deps)* Update dev-dependencies (#1700)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.36.1 (#1701)
* *(deps)* Pin docker/login-action action to 5e57cd1 (#1698)
* *(deps)* Update postgres:18 docker digest to b5b154c (#1695)
* *(deps)* Update postgres:18 docker digest to 33d0aae (#1705)
* *(deps)* Update dependency @sentry/vue to v10.21.0 (#1706)
* *(deps)* Update pnpm to v10.19.0 (#1704)
* *(deps)* Update node.js to v22.21.0 (#1703)
* *(deps)* Update vueuse to v14 (major) (#1707)
* *(deps)* Update postgres:18 docker digest to 7499fa0 (#1709)
* *(deps)* Update postgres:18 docker digest to 1ffc019 (#1715)
* *(deps)* Update tiptap to v3.8.0 (#1713)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.16.0 (#1710)
* *(deps)* Update dev-dependencies (#1708)
* *(deps)* Update cypress/browsers:latest docker digest to 1b0e8df (#1697)
* *(deps)* Update github artifact actions (major) (#1719)
* *(deps)* Update dependency axios to v1.13.0 (#1720)
* *(deps)* Update tiptap to v3.9.0 (#1723)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.36.2 (#1722)
* *(deps)* Update node.js to v24 (#1721)
* *(deps)* Update dependency @sentry/vue to v10.22.0 (#1712)
* *(deps)* Update dependency @kyvg/vue3-notification to v3.4.2 (#1726)
* *(deps)* Update dependency axios to v1.13.1 (#1727)
* *(deps)* Update pnpm to v10.20.0 (#1732)
* *(deps)* Update tiptap to v3.9.1 (#1731)
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.11 (#1730)
* *(deps)* Update dependency dayjs to v1.11.19 (#1736)
* *(deps)* Update cypress/browsers:latest docker digest to 368e300 (#1734)
* *(deps)* Update golangci-lint to 2.6.0 (#1737)
* *(deps)* Update dev-dependencies (#1740)
* *(deps)* Update postgres:18 docker digest to 6f3e42a (#1742)
* *(deps)* Update dependency axios to v1.13.2 (#1748)
* *(deps)* Update dependency @cypress/vite-dev-server to v7.0.1 (#1750)
* *(deps)* Update cypress/browsers:latest docker digest to 33dbe61 (#1749)
* *(deps)* Update dependency pinia to v3.0.4 (#1753)
* *(deps)* Update dependency @sentry/vue to v10.23.0 (#1755)
* *(deps)* Update docker/setup-qemu-action digest to c7c5346 (#1757)
* *(deps)* Update tiptap to v3.10.2 (#1735)
* *(deps)* Update dependency go to v1.25.4 (#1758)
* *(deps)* Pin bitnamilegacy/minio docker tag to 451fe68 (#1759)
* *(deps)* Update dependency vue to v3.5.23 (#1760)
* *(deps)* Update dependency marked to v16.4.2 (#1767)
* *(deps)* Update actions/download-artifact action to v6 (#1764)
* *(deps)* Update postgres:18 docker digest to 41fc534 (#1751)
* *(deps)* Update mariadb:12 docker digest to 439d77b (#1776)
* *(deps)* Update docker/metadata-action digest to 318604b (#1744)
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.1.1 (#1778)
* *(deps)* Update softprops/action-gh-release digest to 5be0e66 (#1777)
* *(deps)* Update tiptap to v3.10.5 (#1773)
* *(deps)* Update dependency vue to v3.5.24 (#1772)
* *(deps)* Update pnpm to v10.21.0 (#1779)
* *(deps)* Update module golang.org/x/sync to v0.18.0 (#1784)
* *(deps)* Update node.js to v24.11.1 (#1787)
* *(deps)* Update module golang.org/x/oauth2 to v0.33.0 (#1782)
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.19.0 (#1718)
* *(deps)* Update module golang.org/x/crypto to v0.44.0 (#1789)
* *(deps)* Update golangci/golangci-lint-action action to v9 (#1796)
* *(deps)* Update module golang.org/x/image to v0.33.0 (#1791)
* *(deps)* Update dev-dependencies (#1790)
* *(deps)* Update module github.com/cweill/gotests to v1.9.0 (#1733)
* *(deps)* Update cypress/browsers:latest docker digest to e85371f (#1798)
* *(deps)* Update module golang.org/x/net to v0.47.0 (#1792)
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.9.0 (#1783)
* *(deps)* Update pnpm to v10.22.0 (#1800)
* *(deps)* Update dependency @sentry/vue to v10.25.0 (#1780)
* *(deps)* Pin actions/create-github-app-token action to d72941d (#1801)
* *(deps)* Update node.js to v24.11.1 (#1804)
* *(deps)* Update actions/create-github-app-token action to v2 (#1809)
* *(deps)* Update node.js to 54dfcc1 (#1811)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.37.0 (#1818)
* *(deps)* Update mariadb:12 docker digest to 607835c (#1817)
* *(deps)* Update postgres:18 docker digest to 28bda6d (#1816)
* *(deps)* Update node.js to 2867d55 (#1815)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.37.0 (#1819)
* *(deps)* Update dev-dependencies (#1822)
* *(deps)* Update postgres:18 docker digest to 435fe97 (#1821)
* *(deps)* Update dev-dependencies (#1830)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.38.0 (#1835)
* *(deps)* Update postgres:18 docker digest to 41bfa2e (#1824)
* *(deps)* Update dev-dependencies (#1832)
* *(deps)* Update actions/checkout digest to 93cb6ef (#1838)
* *(deps)* Update postgres:18 docker digest to 5ec39c1 (#1842)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.17.0 (#1850)
* *(deps)* Update module golang.org/x/crypto to v0.45.0 (#1851)
* *(deps)* Update mariadb:12 docker digest to e1bcd6f (#1856)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.17.0 (#1859)
* *(deps)* Update golangci/golangci-lint-action digest to e7fa5ac (#1860)
* *(deps)* Update actions/checkout action to v6 (#1854)
* *(deps)* Update cypress/browsers:latest docker digest to 7331c59 (#1852)
* *(deps)* Update actions/setup-go digest to 4dc6199 (#1853)
* *(deps)* Update actions/create-github-app-token digest to 7e473ef (#1862)
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.17.1 (#1881)
* *(deps)* Update dependency workbox-precaching to v7.4.0 (#1879)
* *(deps)* Update actions/checkout digest to 93cb6ef (#1885)
* *(deps)* Pin mcr.microsoft.com/playwright docker tag to 6aca677 (#1884)
* *(deps)* Update pnpm to v10.23.0 (#1877)
* *(deps)* Update dependency marked to v17 (#1797)
* *(deps)* Update docker/metadata-action digest to c299e40 (#1887)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.40.0 (#1892)
* *(deps)* Update dependency vue-i18n to v11.2.1 (#1891)
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.4.0 (#1896)
* *(deps)* Update dependency vue to v3.5.25 (#1888)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.40.0 (#1895)
* *(deps)* Update actions/checkout action to v6 (#1897)
* *(deps)* Update dependency @sentry/vue to v10.26.0 (#1878)

### Documentation

* Fix sticker link ([869bb6e](869bb6e014ca15fee60ead33e6d65ace78369ac8))
* Update AI instructions about plans ([4de4951](4de49512b068141c9b3989d930618ca8659ab173))

### Features

* *(ci)* Change s3 service
* *(ci)* Publish docker images to ghcr as well
* *(ci)* Run database docker images only when needed (#1696)
* *(ci)* Update Docker PR push build strategy for forked PRs (#1812)
* *(editor)* Automatically save draft comments locally (#1868)
* Add S3 file storage support (#1688) ([bc1368a](bc1368abcc2c2e4aaf8bad50d080dc622299cafe))
* Enable user mentions in task description & comments (#1754) ([43a5ae1](43a5ae13096fa454889d48698abfd429572f4d5f))
* Show avatar for mentioned users ([435d029](435d029f33e4b0d38c72b378288abc81a56d5f64))
* Add comment count to tasks (#1771) ([01a84dd](01a84dd2d5de8548ddaec9d3236e0ccd61aadf68))
* Allow setting dark custom logo ([dcfd096](dcfd0965889e2c6a92d617c6c05c15aec4d3646b))
* Replace PNG-based initials avatar with SVG generation (#1802) ([9c81afb](9c81afb7b29833e4fa4a025df06d3d3b3c312137))
* Add PR Docker image builds for x86_64 (#1810) ([cf8ad52](cf8ad52a27485655bb79453e6dc361e89abb9faf))
* Add time display with configurable format (12h/24h) to non-relative date formats (#1807) ([650fb94](650fb949782fd9d5256d6a8d994e5389d767b0ca))
* Add clickable labels on Labels page for task filtering (#1825) ([6903bb6](6903bb67c71c3cc865d5af3ea885f23a8bf51e1a))
* Add thread IDs to task notification emails for client-side threading (#1826) ([f2a1348](f2a1348c5182c0c96ff9c8695b0450da85ef3d9e))
* Hide link share creation form by default in sharing dialogue (#1827) ([25827f4](25827f432ea36286ee0f7768750b06047dd90570))
* Display assignee names on mobile for accessibility (#1828) ([d057afb](d057afb7810266472abbd3fe303b0172d8de0d7d))
* Restrict attachment drop to files ([85fc8ff](85fc8fffd4b4210ff1f709cf99ebabdaa3ee9ee9))
* Show task card preview when hovering over task title in list and table view (#1863) ([2bc2311](2bc2311212a2d3b1c8497c202ed96cda2b326136))
* Task unread tracking (#1857) ([7dddc5d](7dddc5dfa2ea82e883da8daa4deaf5eb3d4aa382))
* Migrate cypress e2e tests to playwright (#1739) ([51512c1](51512c1cb41111496912e80c4cb64618dcc1d108))

### Miscellaneous Tasks

* *(ci)* Use github app to handle issue closed comments
* *(ci)* Add debug log
* *(i18n)* Update translations via Crowdin
* *(i18n)* Add Traditional Chinese locale and translations (#1839)
* *(i18n)* Update translations via Crowdin
* Make condition simpler ([d33e742](d33e742961479e5f07f0cdb2e1969d3b32c4d48d))
* Reorganize mention setup ([0d83a56](0d83a568ce6dd5382a97d227660253ecd7bdccf9))
* Copy useDropZone from vueuse ([abbf2ce](abbf2ce1838dbb4114e5ea3bf0ba5c78762834de))
* Delete frontend/package-lock.json ([d5a4631](d5a46310a7b84c4ff9add156994d9f5e213d566e))
* Add TYPECHECK_ISSUES.md to .gitignore ([8e089f5](8e089f578934e1a44d8a213787f622f65310887b))
* Update devenv ([8bcd7ec](8bcd7ec5f5d0c039834c4c77a9dac27971263c23))

### Other

* *(other)* [skip ci] Updated swagger docs
* *(other)* Use Cmd+K for quick actions on macOS instead of Ctrl+K (#1837)

## [1.0.0-rc2] - 2025-09-12

### Bug Fixes

* *(auth)* Do not panic with invalid openid provider configuration (#1354)
* *(avatar)* Recover gracefully from broken avatar cache (#1379)
* *(editor)* Do not apply filter input styles to all editor instances
* *(filter)* Don't crash when filtering for labels in (#1333)
* *(filter)* Add close button for filter popup on mobile with accurate spacing (#1466)
* *(filter)* Ensure filter query param is added to the page correctly (#1471)
* *(filters)* Initialize task positions for saved filters (#1477)
* *(filters)* Persist url filter query across views (#1482)
* *(frontend)* Add missing permission translation keys (#1320)
* *(frontend)* Hide drag handle for fixed project lists (#1421)
* *(kanban)* Update task on board when changing details
* *(kanban)* Guard task modal race conditions (#1472)
* *(link share)* Add better error handling, ensure projects are shown  (#1481)
* *(multiselect)* Do not try getting label when value is undefined
* *(task)* Set project after loading task details
* *(task)* Priority label task link spacing (#1322)
* *(task)* Default to medium priority when none is configured
* *(task)* Only load first comments page when loading comments with task
* *(task)* Update task comment when switching between related tasks
* *(task)* Autosave description when closing task modal
* *(task)* Ensure done_at can never be set by user (#1461)
* *(task)* Only save description when clicking away if it actually changed
* *(task)* Preserve done timestamp when moving tasks between projects (#1470)
* *(task)* Provide back button when opening task detail (#1475)
* *(user)* Do not reject 2fa for local users
* Set test fixture in e2e test ([c1ce330](c1ce33019c5e8bdfb7d07c657799255b3a53c41e))
* Use correct filepath ([fd8a36c](fd8a36c9bb89b1510906cad805ca782956a42e9e))
* Require publicurl when cors enabled (#1351) ([e29561e](e29561e49c3cedfdac18d0301019863bb50ceced))
* Stop event propagation for clicks inside the DeferTask popup (#1338) ([07d6630](07d66308910dc53f597a5f8b197eef49cb269d0e))
* Prevent null history.state errors in modal routing and task navigation (#1368) ([14e1bd2](14e1bd2f55f28407482120af8e675fa8566f3cb3))
* Fix(task): do not parse task comment reactions so that they actually appear([3baf6cd](3baf6cd477f62eccb43854f20fa1dfeab05c454d))
* Mobile device  minimum width (#1337) ([fda440b](fda440bd0818c58996160bda4bca08a8195dbc1f))
* Show error when user list filter is empty (#1372) ([bd310f5](bd310f50ad05fe4263b44853e9a8721dd93ba346))
* Bypass Typesense in user export (#1385) ([15ea381](15ea38183cc99b87006dd8767abcefe78fe1d0cd))
* Remove leftover console.log ([12842a5](12842a5e3573b7279cbe52697e86e106d8b938fb))
* Show pagination controls for task comments (#1413) ([bd74733](bd7473363226720cb7d1778e78082f1f8ea86166))
* Reload list view when marking recurring task done (#1457) ([6914bad](6914badeb7cfa2cdef1ebfb620d303ab396de32d))
* Guard saved filter requests (#1462) ([4353b1e](4353b1e9c7dde177308ca2dfea436adfbacbac0e))

### Dependencies

* *(deps)* Bump github.com/go-viper/mapstructure/v2 from 2.3.0 to 2.4.0 (#1331)
* *(deps)* Update actions/github-script action to v8 (#1417)
* *(deps)* Update actions/setup-go action to v6 (#1407)
* *(deps)* Update actions/setup-node action to v5 (#1408)
* *(deps)* Update crowdin/github-action digest to 0749939 (#1396)
* *(deps)* Update crowdin/github-action digest to 9787f4f (#1347)
* *(deps)* Update cypress/browsers:latest docker digest to 34cbe59 (#1454)
* *(deps)* Update cypress/browsers:latest docker digest to 4e0a347 (#1297)
* *(deps)* Update cypress/browsers:latest docker digest to eeb9b35 (#1352)
* *(deps)* Update dependency @floating-ui/dom to v1.7.4 (#1332)
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.1.2 (#1474)
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v11 (#1418)
* *(deps)* Update dependency @sentry/vue to v10.10.0 (#1416)
* *(deps)* Update dependency @sentry/vue to v10.8.0 (#1361)
* *(deps)* Update dependency @sentry/vue to v10.9.0 (#1400)
* *(deps)* Update dependency dayjs to v1.11.15 (#1349)
* *(deps)* Update dependency dayjs to v1.11.17 (#1355)
* *(deps)* Update dependency dayjs to v1.11.18 (#1360)
* *(deps)* Update dependency electron to v37.3.1 [security] (#1404)
* *(deps)* Update dependency marked to v16.2.0 (#1304)
* *(deps)* Update dependency marked to v16.2.1 (#1350)
* *(deps)* Update dependency vite to v7.1.5 [security] (#1451)
* *(deps)* Update dependency vue to v3.5.20 (#1327)
* *(deps)* Update dependency vue to v3.5.21 (#1382)
* *(deps)* Update dependency vue-i18n to v11.1.12 (#1420)
* *(deps)* Update dev-dependencies (#1298)
* *(deps)* Update dev-dependencies (#1310)
* *(deps)* Update devenv
* *(deps)* Update docker/dockerfile:1 docker digest to dabfc09 (#1479)
* *(deps)* Update font awesome to v7.0.1 (#1394)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 10cc6d5 (#1377)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 3877bee (#1348)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 408e999 (#1444)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 4abbc4f (#1312)
* *(deps)* Update mariadb:12 docker digest to a5af517 (#1376)
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.10 (#1353)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.35.2 (#1480)
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.18.0 (#1362)
* *(deps)* Update module github.com/prometheus/client_golang to v1.23.1 (#1411)
* *(deps)* Update module github.com/prometheus/client_golang to v1.23.2 (#1426)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.13.0 (#1401)
* *(deps)* Update module github.com/spf13/afero to v1.15.0 (#1441)
* *(deps)* Update module github.com/spf13/cobra to v1.10.1 (#1373)
* *(deps)* Update module github.com/spf13/viper to v1.21.0 (#1442)
* *(deps)* Update module github.com/stretchr/testify to v1.11.1 (#1363)
* *(deps)* Update module github.com/threedotslabs/watermill to v1.5.0 (#1365)
* *(deps)* Update module github.com/threedotslabs/watermill to v1.5.1 (#1391)
* *(deps)* Update module golang.org/x/crypto to v0.42.0 (#1438)
* *(deps)* Update module golang.org/x/image to v0.31.0 (#1439)
* *(deps)* Update module golang.org/x/oauth2 to v0.31.0 (#1429)
* *(deps)* Update module golang.org/x/sync to v0.17.0 (#1430)
* *(deps)* Update module golang.org/x/sys to v0.36.0 (#1432)
* *(deps)* Update module golang.org/x/term to v0.35.0 (#1434)
* *(deps)* Update module golang.org/x/text to v0.29.0 (#1435)
* *(deps)* Update node.js to v22.19.0 (#1356)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 12f4078 (#1308)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 5d3cc02 (#1370)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 646cd3f (#1405)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 6c9cd0a (#1309)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 744e637 (#1325)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to aaa1861 (#1425)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to cdad8f0 (#1473)
* *(deps)* Update pnpm to v10.15.0 (#1314)
* *(deps)* Update pnpm to v10.15.1 (#1371)
* *(deps)* Update postgres:17 docker digest to 5250e61 (#1433)
* *(deps)* Update postgres:17 docker digest to ab24d83 (#1443)
* *(deps)* Update postgres:17 docker digest to d17be73 (#1427)
* *(deps)* Update postgres:17 docker digest to feff5b2 (#1445)
* *(deps)* Update softprops/action-gh-release digest to 6cbd405 (#1428)
* *(deps)* Update tiptap to v3.3.0 (#1366)
* *(deps)* Update tiptap to v3.3.1 (#1386)
* *(deps)* Update tiptap to v3.4.0 (#1406)
* *(deps)* Update tiptap to v3.4.1 (#1412)
* *(deps)* Update tiptap to v3.4.2 (#1446)
* *(deps)* Update vueuse to v13.7.0 (#1305)
* *(deps)* Update vueuse to v13.8.0 (#1367)
* *(deps)* Update vueuse to v13.9.0 (#1374)
* *(deps-dev)* Bump electron from 37.3.0 to 37.3.1 in /desktop (#1415)

### Documentation

* Add GitHub actions status badge to readme ([5a385ac](5a385aca1c104a8494cdaf85c54627d42c5756f2))
* Clarify publicurl requirements ([ea4f7f2](ea4f7f2c8751f14eda3ea877e0792b4acbf29150))

### Features

* *(auth)* Add oauth require availability configuration on startup (#1358)
* *(config)* Validate publicurl
* *(gantt)* Natural day-boundary rounding in Gantt chart (#1476)
* *(i18n)* Add pluralization rules for Russian (#1334)
* *(kanban)* Allow folding done column by clicking green checkmarks in Kanban view (#1393)
* *(task)* Make default project relation configurable
* Use variable fonts ([f01f2af](f01f2af4cf5a7862803349c1990e326e95b01f09))
* Add subsets for all supported languages ([eb676ae](eb676aebef4864e12827c4e9c51f3d561cd29cdf))
* Share logic for bulk update (#1456) ([db12367](db123674a7ece09022e4e1f4d48e72c5b5539b85))

### Miscellaneous Tasks

* *(dev)* Update devenv
* *(i18n)* Update translations via Crowdin
* *(i18n)* Improve wording
* *(i18n)* Clarify wording
* *(i18n)* Update translations via Crowdin
* Add feature issue template ([523dad5](523dad5134454e42321116426e0189c94d515402))
* Update magefile to reference up to date golangci lint ([74189b6](74189b6cf9d58b8d6eba1c56c2109f0409b9e535))

### Other

* *(other)* [skip ci] Updated swagger docs

### Refactor

* Use helper function to check user local ([1b5a9db](1b5a9dbdeadf476dc2fee19326508f956d3b79d0))

## [1.0.0-rc1] - 2025-08-17

### Bug Fixes

* *(desktop)* Correctly parse release rename flag
* *(desktop)* Do not try to publish release artifacts on tag

## [1.0.0-rc0] - 2025-08-17

### Breaking Changes

* **BREAKING**: *config*: read all env variables into config store explicitly
* **BREAKING**: disable 368 releases
* **BREAKING**: config for auth providers now use a map instead of an array
* **BREAKING**: remove echo log options - unify with general http logging
* **BREAKING**: rename right to permission (#1277)
* **BREAKING**: store sqlite file relative to rootpath (#934)
* **BREAKING**: remove deprecated config settings

### Bug Fixes

* *(a11y)* Add inline task labels
* *(a11y)* Add keyboard shortcuts button label
* *(a11y)* Add labels menu items
* *(a11y)* Add labels to comment interactions
* *(a11y)* Add labels to editor buttons
* *(a11y)* Add labels to logo
* *(a11y)* Add labels to project description label
* *(a11y)* Add labels to reaction button
* *(a11y)* Add notification icon label
* *(a11y)* Add task input label
* *(a11y)* Hide unfocusable buttons
* *(api)* Allow api tokens to retrieve the user who created the token
* *(api)* Return 404 response when using a token and the route does not exist
* *(attachments)* Add .jpeg to previewable image (#2770)
* *(attachments)* Always show dropzone
* *(attachments)* Check permissions when accessing all attachments
* *(attachments)* Left align attachment title
* *(attachments)* Return error message when attachment upload is not multipart form request
* *(auth)* Check for dot in username during validation
* *(auth)* Check for existence of field before casting
* *(auth)* Convert to int when failed password value is not int
* *(auth)* Do not allow commas in usernames
* *(auth)* Do not load login an openid auth components async
* *(auth)* Don't try to find openid provider when none are configured
* *(auth)* Fail when link share token is not parsable
* *(auth)* Fix regex in JWT decoding causing login issues for Chinese/Japanese user names (#809)
* *(auth)* Hide two factor authentication when using non-local user
* *(auth)* Jwt token decoding
* *(auth)* Load oidc provider before trying to use it
* *(auth)* Make sure routes from the "other" group work as intended
* *(auth)* Make text always white on image
* *(auth)* Move read all notifications to notification group
* *(auth)* Only use query parameters instead of local storage for password reset token (#770)
* *(auth)* Redirect to logout url after logging out
* *(auth)* Restrict max password length to 72 bytes
* *(auth)* Return correct error when trying to do a user action as a link share
* *(auth)* Return ldap as auth provider name when using it
* *(auth)* Return proper error when a jwt claim contains wrong data
* *(auth)* Set default data to empty when initializing password reset
* *(auth)* Size of password reset request button
* *(avatar)* Fallback to username when no name is set
* *(avatar)* Use keyvalue store to cache gravatar instead of map
* *(avatars)* Always return correct mime type for cached avatar
* *(background)* Validate unsupported formats and show error message (#1123)
* *(build)* Always use git tag for version number
* *(build)* Do not use our own goproxy
* *(build)* Prepare xgo once during release
* *(build)* Set correct frontend version in Docker builds (#1114)
* *(build)* Update corepack before using it
* *(caldav)* Do not crash with error 400 when fetching the list of all projects
* *(caldav)* Fetch saved filter
* *(caldav)* Make CalDAV REPORT request properly respond with VTODO objects (#1116)
* *(caldav)* Make sure colors are correctly saved and returned
* *(caldav)* Reject invalid project id with error 400
* *(caldav)* Return other status codes than 500 when projects are not found (#3065)
* *(caldav)* Use subpath for caldav url in frontend
* *(checkbox)* Use sibling css selector instead of has
* *(ci)* Correctly pass build args
* *(ci)* Correctly update translations from crowdin
* *(ci)* Crowdin download
* *(ci)* Do not build linuxx 368 docker images
* *(ci)* Do not build mage again in release
* *(ci)* Do not use pnpm during node js setup
* *(ci)* Embed release version in frontend (#999)
* *(ci)* Format desktop build script
* *(ci)* Improve cypress parallelization
* *(ci)* Login
* *(ci)* Move describe output to own job
* *(ci)* Move replacing version in desktop release to action
* *(ci)* Pin node setup to v4
* *(ci)* Push swagger docs changes via ssh
* *(ci)* Replace unstable version in filename
* *(ci)* Reuse frontend built in test
* *(ci)* Setup go when testing so that go compile steps are cached
* *(ci)* Smoke test database connection
* *(ci)* Sync translations from crowdin
* *(ci)* Syntax error
* *(ci)* Update before installing dependencies
* *(ci)* Update rate limit for unauthenticated routes
* *(ci)* Use correct host for migration tests
* *(ci)* Use correct version string for golangci-lint
* *(ci)* Use correct xgo cache path
* *(ci)* Use deploy key to push crowdin changes
* *(ci)* Use latest version for docker buildx setup
* *(ci)* Wait for database (#604)
* *(cmd)* Report error when the connection to the mail server failed
* *(colors)* Truncate longer hex color values
* *(comment)* Add validation check for the max comment length
* *(config)* Do not attempt to parse config values from env when they contain an invalid data type
* *(config)* Log fatal when timezone parse fails (#1077)
* *(config)* Set value when env variable contains string value
* *(cypress)* Assert visibility to make the test less flakey (#1138)
* *(date)* Do not format time values using dayjs for use in date pickers
* *(datepicker)* Set correct date ranges (#1021)
* *(datepickr)* Reset styles
* *(db)* Refactor filtering with subqueries (#701)
* *(desktop)* Use app.use to serve frontend files
* *(desktop)* Use pnpm in ci
* *(dev)* Enable go hardening workaround
* *(dev)* Ensure frontend assets before compile in magefile (#992)
* *(dev)* Ignore utils lint case
* *(dev)* Zed frontend task
* *(docker)* Use pnpm install directly
* *(docs)* Clarify team member username instead of id
* *(docs)* Improve swagger output by setting swaggertype and enums (#705)
* *(docs)* Remove invalid comma
* *(editor)* Add rounded edges to code highlight
* *(editor)* Make bubbling changes from outside work
* *(editor)* Make pasting a file work again
* *(editor)* Pasted link capturing trailing text (#912)
* *(editor)* Prevent links from extending after space (#1059)
* *(editor)* Restore the current value, not the one from a previous task
* *(editor)* Upload image via toolbar button
* *(events)* Do not crash filter event handler when triggered by a link share user
* *(events)* Report async errors via Sentry
* *(export)* Update only current user export file id
* *(favorites)* Do not return subtasks on favorites page
* *(files)* Configure the files path in files init instead of globally
* *(files)* Only use service rootpath for files when the files path is not absolute
* *(files)* Use absolute path everywhere
* *(filter)* Correctly create task positions during filter creation
* *(filter)* Correctly replace quoted values
* *(filter)* Correctly use user time zone when filtering for date fields
* *(filter)* Do not override filter include nulls query
* *(filter)* Do not replace labels keyword when the value is 'label'
* *(filter)* Do not show tasks in filter results when they are filtered out by labels
* *(filter)* Do not try to set timezone when doer does not exist
* *(filter)* Don't treat ' ' as label value
* *(filter)* Don't treat word value in filter value as operator
* *(filter)* Highlight multiple labels multiple times
* *(filter)* Make sure tasks are in a correct bucket and position when they are part of a date filter
* *(filter)* Use correct syntax for not in query in typesense
* *(filter)* Validate fields before using them
* *(filters)* Change assertion based on the environment
* *(filters)* Clarify usage of reminders in filters
* *(filters)* Correctly replace the same filter input part when it occurs multiple times
* *(filters)* Correctly transform and populate saved filter when creating and editing
* *(filters)* Do not crash when a filter is invalid
* *(filters)* Do not crash when paginating bucket with empty filter
* *(filters)* Do not replace filter or project values when the id value resolves to undefined
* *(filters)* Explicitly search in json when using postgres
* *(filters)* Ignore invalid task fields when recomputing task positions
* *(filters)* Immediately propagate changes
* *(filters)* Increase year value when using mysql and year < 1
* *(filters)* Make sure year is always at least 1
* *(filters)* Prevent position and bucket ID overriding position of existing tasks
* *(filters)* Return more details when the provided filter time zone is invalid
* *(filters)* Use correct filter string instead of object
* *(filters)* Validate filter expression when creating or updating filter
* *(frontend)* Mark only clicked task item (#891)
* *(gantt)* Reload the gantt chart when switching between projects
* *(home)* Explicitly use filter for tasks on home page when one is set
* *(i18n)* Add hr-HR to dayjs import languages
* *(i18n)* Add missing translations
* *(i18n)* Add translation for favorite project description
* *(i18n)* Adjust task strings
* *(i18n)* Capitalize Bulgarian label (#2784)
* *(i18n)* Change casing of Ukrainian language in selector
* *(i18n)* Make notification settings link translatable
* *(i18n)* Pass language to notification mail function
* *(i18n)* Remove duplicate api strings
* *(i18n)* Return proper error when language is empty
* *(i18n)* Translate all parts of reminder notifications
* *(i18n)* Translations json
* *(i18n)* Use actually set language for dates
* *(i18n)* Use correct Norwegian dialect for dayjs locales
* *(i18n)* Use only one function to get translations
* *(i18n)* Use same casing for all dayjs languages
* *(kanban)* Always make cover image full width
* *(kanban)* Correctly check bucket limit for saved filters or view filters
* *(kanban)* Correctly paginate filtered kanban buckets
* *(kanban)* Correctly set default bucket id when duplicating project
* *(kanban)* Disable create button when bucket limit is reached
* *(kanban)* Do not allow creating tasks in full bucket
* *(kanban)* Do not allow creating tasks in full bucket in frontend
* *(kanban)* Do not close task input after creating tasks
* *(kanban)* Do not mark first bucked as done bucket in filter bucket mode
* *(kanban)* Do not set bucket when it is null
* *(kanban)* Do not set filter by default
* *(kanban)* Increase dates when moving a task into the done bucket
* *(kanban)* Load full task when moving task between buckets
* *(kanban)* Make bucket query fixed per-view (#1007)
* *(kanban)* Make kanban full width on mobile
* *(kanban)* Make loading tasks for a bucket work
* *(kanban)* Make task creation loading spinner actually visible
* *(kanban)* Mark tasks done when creating them in the done bucket
* *(kanban)* Only stop adding tasks when a limit is set
* *(kanban)* Save updated position to store
* *(kanban)* Set new bucket id on task after moving it
* *(kanban)* Use full updated kanban bucket when moving task
* *(label)* Ignore existing ID during creation
* *(labels)* Correctly fall back to variable colors when no label color is set (#1124)
* *(labels)* Only show each label once
* *(labels)* Remove input interactivity when label edit is disabled
* *(labels)* Test error assertion
* *(labels)* Trigger task updated for bulk label task update
* *(labels)* Trigger task.updated event when removing a label from a task
* *(ldap)* Crop avatar when syncing
* *(ldap)* Return meaningful error when providing wrong credentials
* *(ldap)* Update user name and email during login
* *(link share)* Use selected view when opening link share
* *(mage)* Actually pass the cli parameter to the function
* *(mage)* Do not check files in hidden directories
* *(mail)* Do not fail testmail command when the connection could not be closed.
* *(migration)* Add more debug logging
* *(migration)* Cast to text
* *(migration)* Check if the provided file is a valid csv before importing
* *(migration)* Check if uploaded csv is empty
* *(migration)* Detect header lines in csv file when importing from TickTick (#937)
* *(migration)* Do not crash when relating a task to itself
* *(migration)* Do not fail when an attachment is too large
* *(migration)* Ensure project background gets exported and imported
* *(migration)* Fetch members when they do not exist
* *(migration)* Handle file errors in frontend
* *(migration)* Make sure tasks are associated to the correct view and bucket for data imported from Vikunja dump
* *(migration)* Reset buckets before creating related tasks so that they are actually created (#1015)
* *(migration)* Return proper error when uploaded file is not a zip file
* *(modal)* Do not prevent scrolling on mobile
* *(modal)* Make scrolling on iOS Safari work
* *(modal)* Make sure modal and its content scrolls properly on mobile
* *(modal)* Make sure multiple modals are stacked on top of each other
* *(multiselect)* Make selectPlaceholder optional
* *(notifications)* Handle user mentioned notification
* *(notifications)* Only add project subscription as task subscription when the user is not already subscribed to the task
* *(notifications)* Test assertion
* *(openid)* Check different provider types
* *(openid)* Lint
* *(openid)* Log error when config is still using array value
* *(openid)* Manually fetch providers
* *(password)* Validate password before sending request to api
* *(positions)* Directly look in the database to fetch tasks when recalculating their position
* *(project)* Add position in test fixtures
* *(project)* Correctly handle invalid project id error
* *(project)* Correctly migrate old project view filters
* *(project)* Correctly set done bucket after duplicating project
* *(project)* Make order stable in duplicate test
* *(project)* Only show create task cta when the user has permission to write to the project
* *(project)* Permission query on mysql
* *(project)* Reset id before creating
* *(project)* Restructure project drag handle
* *(project)* Set correct right after duplicating
* *(project)* Show description in title attribute without html
* *(project)* Transfer ownership after deleting a user
* *(projects)* (un-)archive child projects when archiving parent (#775)
* *(projects)* Adjust test assumptions
* *(projects)* Check with the current user if they have access to the project
* *(projects)* Correctly calculate the number of tasks and projects to delete
* *(projects)* Correctly check inherited permissions
* *(projects)* Description not visible on mobile
* *(projects)* Do not hide 6th project on project overview
* *(projects)* Do not try to fetch project permissions when no projects exist
* *(projects)* Only add conditions to query when they are non-empty
* *(projects)* Remove unnecessary join
* *(projects)* Return 0 if no parent project exists
* *(projects)* Return list of projects when accessing as link share
* *(projects)* Trigger only single mutation
* *(quick actions)* Add close button on mobile
* *(quick actions)* Always allow creating a new project or task, regardless of context
* *(quick actions)* Do not space between elements on mobile
* *(quick actions)* Quote label when it contains spaces (#1013)
* *(quick actions)* Show saved filters in search results
* *(quick actions)* Use default project when creating a new task via quick add magic without specifying a project
* *(release)* Use openrc for alpine (#1016)
* *(reminders)* Notify subscribed users as well
* *(restore)* Make sure all json columns are properly restored
* *(restore)* Restore encoded float values properly
* *(rtl)* Content list spacing
* *(rtl)* Don't convert logical properties to absolute
* *(rtl)* Icon button
* *(rtl)* Keyboard shortcuts trigger position
* *(rtl)* Make header work
* *(rtl)* Modal positioning
* *(rtl)* Task add input layout
* *(rtl)* User dropdown spacing
* *(saved filters)* Check permissions when accessing tasks of a filter
* *(service worker)* Use correct workbox version
* *(settings)* Move time zone selection to dropdown
* *(settings)* Properly align checkboxes
* *(settings)* Space input and label evenly
* *(settings)* Use correct test assertion (#1217)
* *(subscription)* Always return task subscription when subscribed to task and project
* *(subscriptions)* Cleanup and simplify fetching subscribers for tasks and projects logic
* *(subscriptions)* Correctly inherit subscriptions
* *(subscriptions)* Do not panic when a task does not have a subscription
* *(subscriptions)* Ignore task subscription when the user is subscribed to the project
* *(table)* Make sorting for two-word properties work
* *(task)* Add task to filter view after it was updated
* *(task)* Add tasks table prefix for sort order (#1003)
* *(task)* Align task title on mobile popup
* *(task)* Ambiguous description search (#1032)
* *(task)* Cleanup old task positions and task buckets when adding an updated or created task to filter
* *(task)* Correctly validate all task fields
* *(task)* Cyclomatic complexity
* *(task)* Do not allow moving a task to the project the task already belongs to
* *(task)* Do not allow saving an empty description
* *(task)* Do not show close button when the task was not opened via modal
* *(task)* Do not update all project_view ids
* *(task)* Dragging and dropping on mobile
* *(task)* Improve task delete modal on mobile
* *(task)* Make print styles work when printing task detail view from kanban
* *(task)* Make sure task comment url only contains one slash
* *(task)* Mark related task as done from the task detail view
* *(task)* Move task into new kanban bucket when moving between projects
* *(task)* Multiple overlapping defer due date popups
* *(task)* Open focused task when pressing enter
* *(task)* Open related task in popup when the other task was opened in a popup
* *(task)* Paginate task comments
* *(task)* Set current project after moving a task
* *(task)* Set done at date when moving a task to the done bucket
* *(task)* Show new due date immediately after deferring in list view
* *(task)* Specify task index when creating multiple tasks at once
* *(tasks)* Add new task only once to list when added
* *(tasks)* Also delete corresponding task positions (#2840)
* *(tasks)* Ambiguous done column in task sorting (#1011)
* *(tasks)* Creating subtasks with quick add magic should show up once
* *(tasks)* Default reminder to current date
* *(tasks)* Do not show import hint when using a filter as home tasks and already imported
* *(tasks)* Hide add button text on tablet
* *(tasks)* Prefix created and updated columns when sorting by them
* *(tasks)* Subtasks missing in list view (#1000)
* *(team)* Do not allow leaving exernal teams
* *(test)* Cypress test selector
* *(test)* Formatting
* *(test)* Set language in test
* *(test)* Use a date different from today as due date
* *(test)* Use correct assertion
* *(test)* Use correct selector for modal header
* *(test)* Use fixed date in due date test
* *(test)* Wait for project to be loaded
* *(test)* Wait for redirect
* *(tests)* Faker usage
* *(types)* Readd DOM.Iterable types
* *(typesense)* Add new tasks to typesense properly
* *(typesense)* Fetch task comments without permission check
* *(typesense)* Force position to always be float instead of auto-inferring
* *(typesense)* Index tasks one by one
* *(typesense)* Make sure task positions are recreated properly when updating them
* *(typesense)* Only fail silently when a project was not found during indexing
* *(typesense)* Use emplace instead of upsert to update documents
* *(typesense)* Use typesense bulk insert, log all errors
* *(typesense)* Use upsert instead of emplace when updating tasks in typesense
* *(typing)* Ensure HTMLElement refs (#918)
* *(typo)* Simpl -> Simple -> GetProjectsMapSimpleByTaskIDs (#2906)
* *(user)* Do not allow changing name in settings when the user originates from an external auth provider
* *(user)* Do not create user with existing id
* *(user)* Ensure deletion tokens can only be used by the user who created them
* *(user)* Persist status on email updates (#1084)
* *(user)* Show medium priority by default
* *(user)* Use correct link for user deletion
* *(users)* Refresh initials avatar refresh after name change (#1047)
* *(view)* Add unique index for task buckets (#1005)
* *(view)* Correctly get paginated task results
* *(view)* Correctly resolve bucket filter when paginating
* *(view)* Correctly resolve label for filtered views or buckets
* *(view)* Do not crash when saving a view
* *(views)* Add migration for filtered kanban buckets
* *(views)* Delete task buckets and task positions as well when deleting a view
* *(views)* Do not create task bucket and task position entries when duplicating a project
* *(views)* Enable search in bucket filters
* *(views)* Make searching in view filters work
* *(webhook)* Do not fail to send webhook when loading the project fails
* *config*: read all env variables into config store explicitly
* Add \n between scoped and unscoped commits in git cliff config ([9b85f3b](9b85f3bd0c8ce1d6123970b84386006b3c425de7))
* Add canRemove prop ([9d985f7](9d985f7e962b44ec0f8c8fe41e9c3653a198fe81))
* Add close button to keyboard shortcut button ([adaafaf](adaafafe9000b0acb1063dd8de5b026340af12f8))
* Add greater unicode range to font subset ([aea2f70](aea2f708d34ef0b0a87caefaeb842a1c0bbf1b83))
* Add migration for non-unique task buckets ([159961b](159961b5e0461d784eb91b73fe4ab91649d7f410))
* Add missing error messages to translations ([398d0c7](398d0c7ab500fa5027c013da9201d6b640173f38))
* Add newline at end of line (#827) ([bb9dc03](bb9dc03351acbc763d25dfb3d241c8a88c98cb98))
* Add test:e2e-nix command to make running cypress in devenv work ([2395c22](2395c22ad8baae19792d208b00bd6caa8f7a2b69))
* Adjust benchmark so that it only checks the task fetching ([e7f5142](e7f5142e3d890b4c63d5e48d896f9f713e824f5b))
* Adjust test for project view ([3ada7b6](3ada7b657b2721b40272ae63c159f0fb28de7da7))
* Allow setting task/project color to black ([12eb913](12eb91365ac1a0f80f371bee4eb44866c7dbda2a))
* Always add public url to allowed cors origins ([842e7f5](842e7f524b37218a4a24b05da094daf3bcb2dcb5))
* Ambiguous title column in task search (#1012) ([f9b31ab](f9b31ab4bf0aff0daa30235528129911eb8e4f77))
* Check if all required keys are available when parsing openid configuration ([4512045](4512045cbfccbf872dfa8ab322aa62a86ccf5ca0))
* Close modals by pressing escape (#932) ([5823688](58236884ddf4531ed3ce7f441c665d2f6e9030f8))
* Comment typo and misspellings ([d48d88d](d48d88d4423f1d19eb85c2f58f2c9baeef641bd4))
* Convert all css properties to logical ([16f7fa0](16f7fa087a7fa80dbb92a02c329facc9ef8a8288))
* Correct Team.createdBy type (#965) ([a2ac4bd](a2ac4bdc7f0deaa0df0c46fac6c065e87f376779))
* Correct comments ([342bbd6](342bbd6192284059c18f45a8229d78a926efc638))
* Correct license header references (#882) ([296577a](296577a875bbe9ebae4fe4fd699bd62d0673b86f))
* Correct trailing comma in tsconfig (#970) ([06d5791](06d5791568a28835244616d43dc8fd7f60f8752f))
* Correct unknown subscription entity typo (#883) ([62f0487](62f048767cce0c55f40efa706db133a6861e4a10))
* Correctly cache unsplash background ([a5591c1](a5591c16032f5746a7d84a383a6d6d114565561c))
* Correctly return cached intitals avatar ([c3fd659](c3fd659851e66160eeaf435afd70bbf27deb944c))
* Correctly return cached provider ([566657c](566657c54a4f37a61ff96b9c03a8924d239e2425))
* Correctly set default props in UserTeam ([3f4bf59](3f4bf592836f4744ec6cc4c22e3aeeb7566b870e))
* Create missing indexes on postgres ([a70c472](a70c472aa3ebe4a50fa1c241f848e0a3d2b270af))
* Cypress selector (#753) ([4937127](4937127898403e38e28e825f95ce25dd71294224))
* Demo banner positioning ([63732a3](63732a37c010fdb67c0cf001fd3e0df76e0393ef))
* Deprecated import in useTitle ([c7e708c](c7e708cf7d0f485fafc2cdca6bf7884f20bda72c))
* Disable 368 releases ([6fe22ab](6fe22aba395fa3ee7dde241014addf3d51c062d2))
* Do not fail to load projects without views via link share ([9eb5c62](9eb5c62b0122e4ab0f8e5d12480b248712ebf64e))
* Do not prefix tasks all the time ([3ad5797](3ad57973077a7e2143d3c0c820b0aae3c48a07dc))
* Do not try to reindex tasks into typesense when it is not set up ([8ab3873](8ab387396d2337fdc1ea54851dbcfbb0721c910b))
* Don't panic when using api token when not correctly put into context (#1119) ([42534cd](42534cdd79c02ff7d73ff023c3b681ac810c5730))
* Download badge in readme ([4238a5f](4238a5f6a3324ff26b86c893c09dcc38c7089c10))
* Emit for DatepickerWithValues ([fb91e73](fb91e73a3c9d0324b1c9fd6559a47190de5e8b58))
* Error message check on mysql ([29107e9](29107e9865a4a2aeaf3818b09c6a5639704117db))
* Error reporting ([9219f70](9219f7032ef41b6832c9a8f5e7d717fa53cc7be2))
* Fix "null" in project views (#1158)
* Fix(tasks): do not return subtasks multiple times when they are related to multiple tasks
* Gantt reset button ([4532cdf](4532cdfa006d86f25ffaacbfe8833bacdb5b172c))
* Generate config in ci ([8776465](8776465fa20b3d9892f1914637a8ee577e351bcb))
* Git ignore all dist folders ([8bada3e](8bada3e96710f30aff55b336b4bf79b3ad4b4e89))
* Global component types ([b5cb984](b5cb98498a40cbd166ee7a5ec0ce240a06b46af5))
* Guard invalid user lookups (#1034) ([a8025a9](a8025a9e364871619c331a533dfb563f9eb051e3))
* Guard null access in composables (#951) ([78fa574](78fa5742c34490bb1f045a244b36ef87879081ec))
* Hide empty sidebar navs ([7736440](773644050f68338d69459f3505fbfa02b48c97ea))
* Hide icon if description is missing ([abb4126](abb4126bce69ef55cf1cd139f745f48a5780f283))
* I18n missing translation key ([cbbc4c0](cbbc4c0372e54a2a381d02957aa4f53f3ed432a3))
* Improve ldap sanitization (#1155) ([ad0cf7a](ad0cf7a13cad1d7e9b9922651c42c6d407aa2370))
* Improve markdown paste detection (#939) ([a9714f6](a9714f6a4ae6274cb6dc88a1c38ddbdf35de6460))
* Include diacritics characters in generated font files ([3b8258d](3b8258d57ed011a00bb057ed9394f13418246da6))
* LinkSharing race condition (#2932) ([6a2a8c1](6a2a8c106bcf6eb12c52f41fc5772d10350f8cc4))
* Lint ([16c9d2f](16c9d2f6f97a35572262209e75695d52fd126cd8))
* Lint ([2394d1f](2394d1f8e0c999e66d58463134b7a3fdd98b535c))
* Lint ([302424b](302424b0477fca797d933130e0bf27094af8a71e))
* Lint ([32bdef8](32bdef841f9ff2875fb0da385d1f1a64b3ddb3b3))
* Lint ([61333c9](61333c9b7f7bd8865b521c5b2cf03f2387577dd4))
* Lint ([703a88e](703a88e99f536a696d56eeac8af9928b09f8859f))
* Lint ([acdb45a](acdb45a92c15bb2858088eeef1f3ae1a110f5918))
* Lint ([bf5cafc](bf5cafc03f661bc534f47adfff4b92f06ca2ab57))
* Lint issues ([703c641](703c641aeb586e8158ad619827d432574ec28fcf))
* Log correct response status ([388af80](388af80ece203a3f5d2cdcbb5ca73fa9fb219270))
* Lowlight imports for v3 ([a61e2d0](a61e2d064d18c99c298d3a84b9de39fd24ce3638))
* Make search in saved filter work ([624907a](624907ad6a8a4aff771051eef428dcfd317c8e22))
* Make sure task text items are flex ([0c5c385](0c5c385a862d6154a441214fdaf166e1da704d14))
* Make user data export download return 404 for nonexistent files  (#1227) ([7762d77](7762d7746e2a1815e9c7c30fd4525e970265ecbb))
* Markdown spelling ([d79a601](d79a60183d7b2e3692314557b30192d2e66105e4))
* Method name ([47538ca](47538ca8103ede8f7b686cfa61b3e312c76eff3a))
* MySQL constraint violations returning HTTP 500 instead of 400 for task bucket duplicates (#1154) ([9712dbe](9712dbe2ab53ad0021f7d9373c032ab1f11b32ab))
* Normalize frontend version string (#1289) ([7371f77](7371f7729edd9f2b7b07d4c84c01af758ff828e4))
* Only pass filter string from view to popup ([85823b3](85823b3e9747d4ab1c60b8b3b76220a1d8030e4f))
* Open keyboard shortcuts by pressing ? (#928) ([3e7c009](3e7c0099c88212f48285ec6a5ff75323f35854b9))
* Panic on restoring with numeric position fields (#1089) ([ecc95e9](ecc95e9139aec70a6f483457b1d6cf46a2998b26))
* Param type (#895) ([508cdf0](508cdf027cdc1c3e65f4442d1337bfd900f642a9))
* Partial fix to allow list tasks in ios reminders app (#2717) ([84dbc5f](84dbc5fd8467418be6390f4fe9eee9abdc50bf45))
* Pass pointer when fetching provider ([2b497e6](2b497e62650c925db98f6d27791989c265575ae7))
* Pin xgo to 1.22.x ([de1eac5](de1eac5d368b17b22cc649476e866f0ecbf94c92))
* Postcss-easing-gradient types ([6d3a30c](6d3a30c799ac8db3ee0e3de83560ebd39b354517))
* Prevent login screen flash when already authenticated (#933) ([eac6c98](eac6c98bf15435250d819cbedcefe2c1476e2702))
* Reactive ancestor projects ([90951d4](90951d4003d1ae46f4913785aae3a2d8a4867edb))
* Release bucket name ([af11a65](af11a6527f3813f1049f6bed2640f6e7eade50f7))
* Remove @types/lodash.clonedeep ([98c10ac](98c10acb50e13755ec53c900a95d570e7b1acc8d))
* Remove babel vscode extension ([e3793bc](e3793bcfbd70510418247a5c1872f81b2cca51f5))
* Remove console log ([413798b](413798b3211ee53e0e1c70a8b616979906c70635))
* Remove date-fns (#3039) ([021d71b](021d71b90e62237b1faf6d8eac51f0429cf8586f))
* Remove defineProps ([f3e77eb](f3e77eb1f076489617fc8d1bc9e56418a61ad4e1))
* Remove dompurify stub types ([13d52c7](13d52c721df576c7a507f71967644887a37e4f52))
* Remove fmt output in token check ([efff695](efff6955c5ec267cd3ce3e7821285b8e364b785f))
* Remove postcss-easings type ([c52b7ef](c52b7efc970e88a2bb8009da90118e5fc3c669a3))
* Remove second notification on undo task update (#1060) ([4090b13](4090b1377237367f064c8580e51f7171ff631409))
* Remove unused import ([3e46457](3e46457c03d1496141ceb66aa505979e9fa4e8f0))
* Reset id before creating ([c252c8f](c252c8f0cd1c09a74b564e67a855cca4cd436585))
* ResetEmptyTitleError (#2889) ([07df606](07df606c68e486d430ee835625e9a2946734dc6a))
* Return correct mimetype for openapi docs.json ([44b3e46](44b3e463255765ef85f35385aa4b42069b3af9d8))
* Return meaningful error message when selecting an invalid timezone ([65df9e5](65df9e5ef9c25619dae96f039b7b78f7a703f193))
* Show 404 on task detail page when the task does not exist (#1014) ([0f3da11](0f3da11bc43d7cc3432d6ac25bb295c141d909a0))
* Show close button on mobile popups ([ce57d85](ce57d85f04eca3ee1f797deff37d730ff18ed6fc))
* Specify cols when upgrading ([942c2e4](942c2e4af6eb6040e287d34d92061a40c3dbffa3))
* Start server when listening on socket ([b85befb](b85befb86abd6dc5bfb09d9ebaee8a736d1688e6))
* Strip label syntax with parentheses from task title (#1300) ([fc55563](fc55563dddb160a30ebbe69e9058a2f357483060))
* Style issues ([63319e1](63319e19adb5f82675d2c4d46747a95055eb8a9b))
* Subscription should only be visible for the user who subscribed  (#1183) ([e108374](e10837476ae2d7d8653eba7d6de22fd98302eea1))
* Swagger docs ([9aa197b](9aa197b196fdbbb5787494dd87c490ce23010866))
* Switch to wine electron builder ([2693419](26934199594f33e24f62462d9beeb8dde3c4d09b))
* TOTP account lock notification typo (#858) ([8632bd2](8632bd2063daecad205e63766d43791c3fc4e464))
* Task overdue at the same time as the notification ([8d8406d](8d8406df0582e7347517a8ea251abcde40c55b3d))
* TaskCollection types (#754) ([a62ac80](a62ac800c4a52aeb0407a0d2a4dceb7ffbd75247))
* Test selector ([c5b82fc](c5b82fc591c9056758eafeeae7f23c9652e8fb7f))
* Textarea autosize for LanguageTool ([7ef1e0a](7ef1e0a3e564ae245efc56b0b2764d2561d2929a))
* TipTap reactive prop destructuring ([30daf08](30daf08b54c9f2612a0c33bd06c65a41d5bd7f83))
* Typing reactive in ProjectSearch ([9814ff9](9814ff966776717281eb819a5b02a87ca2f99ed8))
* Upgrade xgo ([f826fb9](f826fb9a91007d22082af3421cf8b2876c3bb036))
* Upgrade xgo docker image everywhere ([d6194b8](d6194b8f1003e1e85708db7b0f9502a875292b80))
* Upload avatar caching ([45e7f6e](45e7f6e316d4167910de70a10010fdaf3d935679))
* Use @tsconfig/node22 ([64ffba2](64ffba28130aa4a66a7fa65c520bc584e14e38d8))
* Use assertions which are more specific ([7985a65](7985a6500a70ec498005fd7a9f999257496902d5))
* Use modern-compiler for sass files as well ([452cc66](452cc66b329149d2f3b5daf6b6ee07788c8109e5))
* Vite config linting ([a24c64d](a24c64da8ffa5f7de5ec1f05615895c0da4dc668))
* Vue/no-boolean-default NoAuthWrapper ([460d6ac](460d6ac8a48f89fbc6e66a0c6ca977c7fcc8ed8d))
* Workbox outDir for build:test ([c118e78](c118e788b8d180413923eb2e631dc8cb2d9cf4b9))

### Dependencies

* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.11.0
* *(deps)* Update flake
* *(deps)* Update go toolchain to 1.22.5
* *(deps)* Update dependency node to v20.16.0
* *(deps)* Update golangci
* *(deps)* Update tiptap to 2.6.6
* *(deps)* Update github.com/wneessen/go-mail to v0.4.4
* *(deps)* Update dependency dayjs to v1.11.13
* *(deps)* Update module github.com/typesense/typesense-go to v2
* *(deps)* Update module golang.org/x/term to v0.24.0
* *(deps)* Update module golang.org/x/text to v0.18.0
* *(deps)* Update dependency vue-i18n to v9.14.0
* *(deps)* Update dependency pinia to v2.2.2
* *(deps)* Update dependency @sentry/vue to v8.28.0
* *(deps)* Update dependency @kyvg/vue3-notification to v3.3.0
* *(deps)* Update module github.com/threedotslabs/watermill to v1.3.7
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.23
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.5
* *(deps)* Update dependency sortablejs to v1.15.3
* *(deps)* Update dependency axios to v1.7.7
* *(deps)* Update dependency tailwindcss to v3.4.10
* *(deps)* Update vueuse to v11
* *(deps)* Update module golang.org/x/oauth2 to v0.23.0
* *(deps)* Update module golang.org/x/crypto to v0.27.0
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.6.1
* *(deps)* Update module dario.cat/mergo to v1.0.1
* *(deps)* Update dependency vue to v3.5.3
* *(deps)* Update module github.com/prometheus/client_golang to v1.20.3
* *(deps)* Update module golang.org/x/image to v0.20.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency go to v1.23.1
* *(deps)* Update dependency vue-router to v4.4.3
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v9.10.0
* *(deps)* Update dependency @sentry/vue to v8.29.0
* *(deps)* Update dependency vue to v3.5.4
* *(deps)* Update dependency express to v4.20.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.29.0
* *(deps)* Update dependency @sentry/vue to v8.30.0
* *(deps)* Update dependency vue-i18n to v10
* *(deps)* Update dependency tailwindcss to v3.4.11
* *(deps)* Update dependency vue-i18n to v10.0.1
* *(deps)* Update dependency vue-router to v4.4.4
* *(deps)* Update dependency express to v4.21.0
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5
* *(deps)* Update dependency vue to v3.5.5
* *(deps)* Update dependency vue-router to v4.4.5
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency date-fns to v4
* *(deps)* Update dev-dependencies
* *(deps)* Update vueuse to v11.1.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.20.4
* *(deps)* Update tiptap to v2.7.0
* *(deps)* Update dev-dependencies
* *(deps)* Update tiptap to v2.7.1
* *(deps)* Update dependency tailwindcss to v3.4.12
* *(deps)* Update dependency vue to v3.5.6
* *(deps)* Update tiptap to v2.7.2
* *(deps)* Update module github.com/typesense/typesense-go to v2
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vuemoji-picker to v0.3.1
* *(deps)* Update pnpm to v9.11.0
* *(deps)* Update desktop lockfile
* *(deps)* Update dependency vue to v3.5.7
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue-i18n to v10.0.2
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.5.8
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5.1.0
* *(deps)* Update dependency vue-i18n to v10.0.3
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5.2.0
* *(deps)* Update dependency @sentry/vue to v8.31.0
* *(deps)* Update dependency tailwindcss to v3.4.13
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.32.0
* *(deps)* Update tiptap to v2.7.3
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.5.9
* *(deps)* Update dependency dompurify to v3.1.7
* *(deps)* Update tiptap to v2.7.4
* *(deps)* Update dependency vue to v3.5.10
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency pinia to v2.2.3
* *(deps)* Update tiptap to v2.8.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency pinia to v2.2.4
* *(deps)* Update dependency go to v1.23.2
* *(deps)* Update pnpm to v9.12.0
* *(deps)* Update dependency @sentry/vue to v8.33.0
* *(deps)* Update dependency rollup to v4.24.0
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.24
* *(deps)* Update module golang.org/x/text to v0.19.0
* *(deps)* Update module golang.org/x/image to v0.21.0
* *(deps)* Update module golang.org/x/sys to v0.26.0
* *(deps)* Update dependency vue to v3.5.11
* *(deps)* Update dependency @sentry/vue to v8.33.1
* *(deps)* Update module golang.org/x/term to v0.25.0
* *(deps)* Update dependency vue-i18n to v10.0.4
* *(deps)* Update module golang.org/x/crypto to v0.28.0
* *(deps)* Update dependency caniuse-lite to v1.0.30001667
* *(deps)* Update pnpm to v9.12.1
* *(deps)* Update dependency @kyvg/vue3-notification to v3.4.0
* *(deps)* Update dependency @types/node to v20.16.11
* *(deps)* Update dependency express to v4.21.1
* *(deps)* Update dependency typescript to v5.6.3
* *(deps)* Update dependency @sentry/vue to v8.34.0
* *(deps)* Update dependency vue to v3.5.12
* *(deps)* Update module github.com/yuin/goldmark to v1.7.5
* *(deps)* Update module github.com/yuin/goldmark to v1.7.6
* *(deps)* Update module github.com/getsentry/sentry-go to v0.29.1
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.6.2
* *(deps)* Update module github.com/prometheus/client_golang to v1.20.5
* *(deps)* Update dependency tailwindcss to v3.4.14
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.6
* *(deps)* Update module github.com/yuin/goldmark to v1.7.7
* *(deps)* Update module github.com/yuin/goldmark to v1.7.8
* *(deps)* Update pnpm to v9.12.2
* *(deps)* Update module github.com/wneessen/go-mail to v0.5.1
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.7.0
* *(deps)* Update dependency @sentry/vue to v8.35.0
* *(deps)* Update tiptap to v2.9.0
* *(deps)* Update tiptap to v2.9.1
* *(deps)* Update dependency caniuse-lite to v1.0.30001672
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v9.12.3
* *(deps)* Update dependency @kyvg/vue3-notification to v3.4.1
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/swaggo/swag to v1.16.4
* *(deps)* Update dev-dependencies
* *(deps)* Update devenv
* *(deps)* Update module github.com/threedotslabs/watermill to v1.4.0
* *(deps)* Update dependency workbox-precaching to v7.3.0
* *(deps)* Update dependency node to v22
* *(deps)* Update dependency pinia to v2.2.5
* *(deps)* Update dev-dependencies
* *(deps)* Set workbox version to 7.3.0
* *(deps)* Update node.js to v22.11.0
* *(deps)* Update vueuse to v11.2.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.36.0
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/threedotslabs/watermill to v1.4.1
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency pinia to v2.2.6
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.37.1
* *(deps)* Update dependency go to v1.23.3
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/wneessen/go-mail to v0.5.2
* *(deps)* Update module golang.org/x/sync to v0.9.0
* *(deps)* Update dev-dependencies
* *(deps)* Update module golang.org/x/image to v0.22.0
* *(deps)* Update module golang.org/x/sys to v0.27.0
* *(deps)* Update module golang.org/x/crypto to v0.29.0
* *(deps)* Update module golang.org/x/oauth2 to v0.24.0
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5.3.0
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5.3.1
* *(deps)* Update dependency rollup to v4.25.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency dompurify to v3.2.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.38.0
* *(deps)* Update pnpm to v9.13.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency tailwindcss to v3.4.15
* *(deps)* Update pnpm to v9.13.1
* *(deps)* Update pnpm to v9.13.2
* *(deps)* Update dependency sass-embedded to v1.81.0
* *(deps)* Update dependency vue to v3.5.13
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v6
* *(deps)* Update vulnerable dependencies of dependencies
* *(deps)* Update font awesome to v6.7.0
* *(deps)* Update pnpm to v9.14.1
* *(deps)* Update dependency @sentry/vue to v8.39.0
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.7
* *(deps)* Update tiptap to v2.10.0
* *(deps)* Update dependency dompurify to v3.2.1
* *(deps)* Update pnpm to v9.14.2
* *(deps)* Update font awesome to v6.7.1
* *(deps)* Update vueuse to v11.3.0
* *(deps)* Update tiptap to v2.10.2
* *(deps)* Update dependency @sentry/vue to v8.40.0
* *(deps)* Update module github.com/stretchr/testify to v1.10.0
* *(deps)* Update dependency sortablejs to v1.15.4
* *(deps)* Update dependency vue-router to v4.5.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @types/node to v22.9.4
* *(deps)* Update dependency axios to v1.7.8
* *(deps)* Update tiptap to v2.10.3
* *(deps)* Update dev-dependencies to v6
* *(deps)* Update dev-dependencies
* *(deps)* Update vueuse to v12
* *(deps)* Update dependency pinia to v2.2.7
* *(deps)* Update dependency vue-i18n to v10.0.5
* *(deps)* Update dependency sortablejs to v1.15.5
* *(deps)* Update dependency sortablejs to v1.15.6
* *(deps)* Update pnpm to v9.14.3
* *(deps)* Update dependency pinia to v2.2.8
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.41.0
* *(deps)* Update dependency dompurify to v3.2.2
* *(deps)* Update pnpm to v9.14.4
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.42.0
* *(deps)* Update dependency tailwindcss to v3.4.16
* *(deps)* Update dependency axios to v1.7.9
* *(deps)* Update dependency pinia to v2.3.0
* *(deps)* Update module golang.org/x/sync to v0.10.0
* *(deps)* Update dependency sass-embedded to v1.82.0
* *(deps)* Update dependency go to v1.23.4
* *(deps)* Update module github.com/getsentry/sentry-go to v0.30.0
* *(deps)* Update module golang.org/x/sys to v0.28.0
* *(deps)* Update module golang.org/x/text to v0.21.0
* *(deps)* Update module golang.org/x/image to v0.23.0
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.2.1
* *(deps)* Update dependency cypress to v13.16.1
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.3.0
* *(deps)* Update dependency vuemoji-picker to v0.3.2
* *(deps)* Update dependency express to v4.21.2
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v6.0.1
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v9.15.0
* *(deps)* Update dependency rollup to v4.28.1
* *(deps)* Update dependency dompurify to v3.2.3
* *(deps)* Update dev-dependencies to v8.18.0
* *(deps)* Update dependency @sentry/vue to v8.43.0
* *(deps)* Update module github.com/labstack/echo/v4 to v4.13.1
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/labstack/echo/v4 to v4.13.2
* *(deps)* Update dependency sass-embedded to v1.83.0
* *(deps)* Update dependency @sentry/vue to v8.45.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.45.1
* *(deps)* Update font awesome to v6.7.2
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.46.0
* *(deps)* Update dependency tailwindcss to v3.4.17
* *(deps)* Update dependency cypress to v13.17.0
* *(deps)* Update dependency @sentry/vue to v8.47.0
* *(deps)* Update module github.com/labstack/echo/v4 to v4.13.3
* *(deps)* Update tiptap to v2.10.4
* *(deps)* Update pnpm to v9.15.1
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency node to v22.12.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v6.0.2
* *(deps)* Update vueuse to v12.1.0
* *(deps)* Update vueuse to v12.2.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency happy-dom to v16
* *(deps)* Update dependency vue-i18n to v11
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v9.15.2
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v6.0.3
* *(deps)* Update vueuse to v12.3.0
* *(deps)* Update tiptap to v2.11.0
* *(deps)* Update dev-dependencies
* *(deps)* Update module golang.org/x/sys to v0.29.0
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.12.0
* *(deps)* Update module golang.org/x/oauth2 to v0.25.0
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.8
* *(deps)* Update pnpm to v9.15.3
* *(deps)* Update dev-dependencies
* *(deps)* Update module golang.org/x/crypto to v0.32.0
* *(deps)* Update dependency @sentry/vue to v8.48.0
* *(deps)* Update dependency node to v22.13.0
* *(deps)* Update dev-dependencies
* *(deps)* Update node.js to v22.13.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.31.1
* *(deps)* Update module mvdan.cc/xurls/v2 to v2.6.0
* *(deps)* Update module github.com/threedotslabs/watermill to v1.4.2
* *(deps)* Update dependency @cypress/vite-dev-server to v6
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/spf13/afero to v1.12.0
* *(deps)* Update dependency @sentry/tracing to v7.120.3
* *(deps)* Update vueuse to v12.4.0
* *(deps)* Update dependency wait-on to v8.0.2
* *(deps)* Update module github.com/wneessen/go-mail to v0.6.0
* *(deps)* Update tiptap to v2.11.1
* *(deps)* Update tiptap to v2.11.2
* *(deps)* Update dependency eslint to v9.18.0
* *(deps)* Update pnpm to v9.15.4
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/threedotslabs/watermill to v1.4.3
* *(deps)* Update goreleaser/nfpm docker tag to v2.41.2
* *(deps)* Pin dependency @tiptap/starter-kit to 2.11.2
* *(deps)* Update dependency electron to v34
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.49.0
* *(deps)* Update dependency @sentry/vue to v8.50.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency lowlight to v3
* *(deps)* Update module github.com/threedotslabs/watermill to v1.4.4
* *(deps)* Update dependency go to v1.23.5
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vitest to v3.0.2
* *(deps)* Update dependency caniuse-lite to v1.0.30001695
* *(deps)* Update module github.com/wneessen/go-mail to v0.6.1
* *(deps)* Update dependency rollup to v4.31.0
* *(deps)* Update dependency pinia to v2.3.1
* *(deps)* Update dev-dependencies
* *(deps)* Update ws, vulnerable dependencies of dependencies
* *(deps)* Update dependency node to v22.13.1
* *(deps)* Update dev-dependencies
* *(deps)* Update vueuse to v12.5.0
* *(deps)* Update tiptap to v2.11.3
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.51.0
* *(deps)* Update node.js to v22.13.1
* *(deps)* Update dev-dependencies
* *(deps)* Upgrade cypress docker image in ci
* *(deps)* Upgrade vitest to 3.0.5
* *(deps)* Bump esbuild from 0.24.2 to 0.25.0
* *(deps)* Update dompurify to 3.2.4
* *(deps)* Update oauth2 and go-jose
* *(deps)* Update devenv
* *(deps)* Update golangci-lint
* *(deps)* Bump vue-i18n from 11.0.1 to 11.1.2
* *(deps)* Bump @babel/helpers to 7.26.10
* *(deps)* Bump axios to 1.8.2
* *(deps)* Bump github.com/redis/go-redis/v9 from 9.7.0 to 9.7.3
* *(deps)* Bump github.com/golang-jwt/jwt/v5 from 5.2.1 to 5.2.2
* *(deps)* Update go.sum
* *(deps)* Update golang.org/x/net to 0.38.0
* *(deps)* Update pnpm to v9.15.9 (#436)
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v6.0.5 (#439)
* *(deps)* Update dependency axios to v1.8.4 (#440)
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.3.1 (#441)
* *(deps)* Update module github.com/wneessen/go-mail to v0.6.2 (#443)
* *(deps)* Update dev-dependencies (#447)
* *(deps)* Update node.js to v22.14.0 (#449)
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.9.1 (#452)
* *(deps)* Update module github.com/spf13/afero to v1.14.0 (#454)
* *(deps)* Update module golang.org/x/image to v0.25.0 (#457)
* *(deps)* Update vueuse to v12.8.2 (#459)
* *(deps)* Update module github.com/spf13/cobra to v1.9.1 (#455)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.13.0 (#451)
* *(deps)* Update module github.com/spf13/viper to v1.20.1 (#456)
* *(deps)* Update module github.com/threedotslabs/watermill to v1.4.6 (#442)
* *(deps)* Update tiptap to v2.11.7 (#444)
* *(deps)* Update dev-dependencies (#460)
* *(deps)* Pin dependencies (#435)
* *(deps)* Update dependency go to v1.24.1 (#446)
* *(deps)* Update module github.com/prometheus/client_golang to v1.21.1 (#453)
* *(deps)* Update dependency marked to v15.0.7 (#464)
* *(deps)* Update vueuse to v13 (major) (#463)
* *(deps)* Update dependency express to v5 (#466)
* *(deps)* Update dependency pinia to v3 (#467)
* *(deps)* Update dependency vite to v6.2.4 [security] (#469)
* *(deps)* Update dev-dependencies (#472)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.25 (#598)
* *(deps)* Update module github.com/typesense/typesense-go/v2 to v3 (#599)
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.23.x docker digest to 770db5a (#602)
* *(deps)* Update golangci/golangci-lint-action action to v7 (#462)
* *(deps)* Update module github.com/arran4/golang-ical to v0.3.2 (#605)
* *(deps)* Update postgres docker tag to v17 (#607)
* *(deps)* Update dependency go to v1.24.2 (#603)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.26 (#611)
* *(deps)* Update module github.com/ganigeorgiev/fexpr to v0.5.0 (#615)
* *(deps)* Pin useblacksmith/setup-go action to 647ac64
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.27
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency dompurify to v3.2.5
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.14.1
* *(deps)* Update dev-dependencies
* *(deps)* Pin actions/setup-node action to cdca736
* *(deps)* Update dev-dependencies
* *(deps)* Pin kolaente/s3-action action to f154255
* *(deps)* Update module golang.org/x/sync to v0.13.0
* *(deps)* Update module golang.org/x/oauth2 to v0.29.0
* *(deps)* Update module golang.org/x/sys to v0.32.0
* *(deps)* Update kolaente/s3-action action to v1.2.1
* *(deps)* Update dependency vue-i18n to v11.1.3
* *(deps)* Update histoire to 1.0.0-alpha-2
* *(deps)* Update dev-dependencies
* *(deps)* Update module golang.org/x/text to v0.24.0
* *(deps)* Update module golang.org/x/image to v0.26.0
* *(deps)* Update postgres:17 docker digest to fe3f571
* *(deps)* Update module golang.org/x/term to v0.31.0
* *(deps)* Update module golang.org/x/crypto to v0.37.0
* *(deps)* Update dependency marked to v15.0.8
* *(deps)* Update dependency ufo to v1.6.1
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.9.2
* *(deps)* Update vueuse to v13.1.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.22.0
* *(deps)* Update dependency cypress to v14.3.0 (#650)
* *(deps)* Update pnpm to v10.8.0 (#649)
* *(deps)* Update mariadb:11 docker digest to 81e8930 (#651)
* *(deps)* Update dependency pinia to v3.0.2 (#653)
* *(deps)* Update dependency electron to v35.1.5 (#654)
* *(deps)* Update dependency @sentry/vue to v9 (#461)
* *(deps)* Update pnpm to v10 (#636)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.32.0 (#658)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.32.0 (#657)
* *(deps)* Update dev-dependencies (#659)
* *(deps)* Update dependency @types/node to v22.14.1 (#665)
* *(deps)* Update dependency rollup to v4.40.0 (#666)
* *(deps)* Update actions/setup-node digest to 49933ea (#668)
* *(deps)* Update dependency @faker-js/faker to v9.7.0 (#667)
* *(deps)* Update pnpm to v10.8.1 (#669)
* *(deps)* Update dev-dependencies to v8.30.1 (#672)
* *(deps)* Update module github.com/yuin/goldmark to v1.7.9 (#671)
* *(deps)* Update module github.com/go-ldap/ldap/v3 to v3.4.11 (#670)
* *(deps)* Update module github.com/yuin/goldmark to v1.7.10 (#674)
* *(deps)* Update dev-dependencies (#676)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.28 (#675)
* *(deps)* Update dependency @sentry/vue to v9.13.0 (#450)
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.23.x docker digest to 46a3479 (#679)
* *(deps)* Update dev-dependencies (#680)
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.9 (#681)
* *(deps)* Update dev-dependencies (#683)
* *(deps)* Update dev-dependencies (#684)
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v6.0.8 (#685)
* *(deps)* Update pnpm to v10.9.0 (#686)
* *(deps)* Update dependency marked to v15.0.9 (#688)
* *(deps)* Update dev-dependencies (#689)
* *(deps)* Update dev-dependencies (#690)
* *(deps)* Update node.js to v22.15.0 (#692)
* *(deps)* Update node.js to v22.15.0 (#693)
* *(deps)* Update dependency @sentry/vue to v9.14.0 (#694)
* *(deps)* Update dev-dependencies (#695)
* *(deps)* Update dependency marked to v15.0.10 (#696)
* *(deps)* Update docker/build-push-action digest to 14487ce (#698)
* *(deps)* Update dev-dependencies (#703)
* *(deps)* Update dependency marked to v15.0.11 (#702)
* *(deps)* Update dependency axios to v1.9.0 (#700)
* *(deps)* Update actions/download-artifact digest to d3f86a1 (#699)
* *(deps)* Update dependency @types/node to v22.15.2 (#707)
* *(deps)* Update dependency vue-router to v4.5.1 (#706)
* *(deps)* Update pnpm to v10.10.0 (#709)
* *(deps)* Update module github.com/yuin/goldmark to v1.7.11 (#708)
* *(deps)* Update dev-dependencies (#713)
* *(deps)* Update dependency vite to v6.3.4 [security] (#722)
* *(deps)* Update dev-dependencies (#723)
* *(deps)* Update dependency electron to v36 (#718)
* *(deps)* Update dev-dependencies (#725)
* *(deps)* Update golangci/golangci-lint-action digest to 9fae48a (#727)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.8.0 (#720)
* *(deps)* Update tiptap to v2.12.0 (#717)
* *(deps)* Update module github.com/huandu/go-clone/generic to v1.7.3 (#715)
* *(deps)* Update mariadb:11 docker digest to 11706a6 (#730)
* *(deps)* Update dependency @sentry/vue to v9.15.0 (#716)
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.23.x docker digest to d45f463 (#729)
* *(deps)* Update dependency @sentry/vue to v9.16.0 (#732)
* *(deps)* Update dependency go to v1.24.3 (#731)
* *(deps)* Update module golang.org/x/crypto to v0.38.0 (#735)
* *(deps)* Update dependency @sentry/vue to v9.16.1 (#734)
* *(deps)* Update module golang.org/x/oauth2 to v0.30.0 (#737)
* *(deps)* Update module golang.org/x/image to v0.27.0 (#736)
* *(deps)* Update module dario.cat/mergo to v1.0.2 (#739)
* *(deps)* Pin useblacksmith/build-push-action action to 5646913 (#733)
* *(deps)* Update dev-dependencies (#741)
* *(deps)* Update actions/setup-go digest to d35c59a (#742)
* *(deps)* Update docker/dockerfile:1 docker digest to 9857836 (#745)
* *(deps)* Update dependency @sentry/vue to v9.17.0 (#746)
* *(deps)* Update dependency @types/node to v22.15.17 (#747)
* *(deps)* Update dependency @vitejs/plugin-vue to v5.2.4 (#749)
* *(deps)* Update dev-dependencies (#751)
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.15.0 (#752)
* *(deps)* Update dev-dependencies (#759)
* *(deps)* Update dependency @sentry/vue to v9.18.0 (#760)
* *(deps)* Update postgres:17 docker digest to 8648313 (#712)
* *(deps)* Pin useblacksmith/build-push-action action to 5646913 (#762)
* *(deps)* Update pnpm to v10.11.0 (#764)
* *(deps)* Update vueuse to v13.2.0 (#766)
* *(deps)* Update dependency @sentry/vue to v9.19.0 (#767)
* *(deps)* Update useblacksmith/build-push-action digest to 5501e3f (#768)
* *(deps)* Pin useblacksmith/cache action to c5fe29e (#763)
* *(deps)* Update useblacksmith/build-push-action digest to f0d8aee (#769)
* *(deps)* Update node.js to v22.15.1 (#771)
* *(deps)* Update dev-dependencies (#772)
* *(deps)* Update dependency vue to v3.5.14 (#773)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.33.0 (#779)
* *(deps)* Update node.js to v22.15.1 (#783)
* *(deps)* Update dev-dependencies (#785)
* *(deps)* Update go-testfixtures/testfixtures to latest main
* *(deps)* Pin cypress/browsers docker tag to 05d30b9 (#789)
* *(deps)* Update module github.com/pquerna/otp to v1.5.0 (#790)
* *(deps)* Update node.js to 152270c (#784)
* *(deps)* Update golangci/golangci-lint-action action to v8 (#738)
* *(deps)* Update dependency eslint to v9.27.0 (#793)
* *(deps)* Update module github.com/yuin/goldmark to v1.7.12 (#795)
* *(deps)* Update useblacksmith/build-push-action digest to e09a088 (#792)
* *(deps)* Update dev-dependencies (#796)
* *(deps)* Update dependency @sentry/vue to v9.20.0 (#798)
* *(deps)* Update dependency dompurify to v3.2.6 (#799)
* *(deps)* Update dev-dependencies (#800)
* *(deps)* Update dependency marked to v15.0.12 (#801)
* *(deps)* Update dependency @sentry/vue to v9.21.0 (#802)
* *(deps)* Update dependency @sentry/vue to v9.22.0 (#805)
* *(deps)* Update cypress/browsers:latest docker digest to 753c6dd (#804)
* *(deps)* Update dev-dependencies (#806)
* *(deps)* Update node.js to v22.16.0 (#810)
* *(deps)* Update node.js to v22.16.0 (#811)
* *(deps)* Update postgres:17 docker digest to 2718f68 (#814)
* *(deps)* Update node.js to 9f3ae04 (#812)
* *(deps)* Update postgres:17 docker digest to bbdcc04 (#815)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.13.4 (#820)
* *(deps)* Update postgres:17 docker digest to ea51edb (#822)
* *(deps)* Update postgres:17 docker digest to 6efd0df (#823)
* *(deps)* Update module github.com/olekukonko/tablewriter to v1 (#750)
* *(deps)* Update cypress/browsers:latest docker digest to ceabc12 (#824)
* *(deps)* Update dev-dependencies (#825)
* *(deps)* Update dependency vue-i18n to v11.1.4 (#826)
* *(deps)* Update dependency rollup-plugin-visualizer to v6 (#828)
* *(deps)* Update dependency vue to v3.5.15 (#829)
* *(deps)* Update github.com/go-testfixtures/testfixtures/v3 to v3.16.0
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.9.0 (#831)
* *(deps)* Update dependency vue-i18n to v11.1.5 (#830)
* *(deps)* Update vueuse to v13.3.0 (#832)
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.0.7 (#835)
* *(deps)* Update dependency @sentry/vue to v9.23.0
* *(deps)* Update dependency vue to v3.5.16
* *(deps)* Update dev-dependencies
* *(deps)* Update node.js to 41e4389
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.23.x docker digest to 229c595
* *(deps)* Update dependency @sentry/vue to v9.24.0
* *(deps)* Update cypress/browsers:latest docker digest to d74c0a3
* *(deps)* Update pnpm to v10.11.1
* *(deps)* Update mariadb:11 docker digest to fcc7fcd
* *(deps)* Update dependency @sentry/vue to v9.25.0
* *(deps)* Update dependency @sentry/vue to v9.25.1
* *(deps)* Update cypress/browsers:latest docker digest to 201bee8
* *(deps)* Update dependency @sentry/vue to v9.26.0
* *(deps)* Update dependency pinia to v3.0.3
* *(deps)* Update tiptap to v2.13.0
* *(deps)* Update module golang.org/x/sync to v0.15.0 (#874)
* *(deps)* Update module golang.org/x/crypto to v0.39.0 (#890)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.10.0 (#889)
* *(deps)* Update dependency go to v1.24.4 (#886)
* *(deps)* Update dependency @sentry/vue to v9.27.0 (#888)
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.23.x docker digest to a56d0c3 (#885)
* *(deps)* Update crowdin/github-action digest to f214c87 (#876)
* *(deps)* Update postgres:17 docker digest to 30a7233 (#901)
* *(deps)* Update pnpm to v10.12.1 (#902)
* *(deps)* Update tiptap to v2.14.0 (#906)
* *(deps)* Update module golang.org/x/image to v0.28.0 (#905)
* *(deps)* Update devenv
* *(deps)* Update dev-dependencies (#840)
* *(deps)* Update dependency @sentry/vue to v9.28.0 (#910)
* *(deps)* Update mariadb:11 docker digest to 1e66902 (#914)
* *(deps)* Update postgres:17 docker digest to b562fd5 (#915)
* *(deps)* Update dependency @sentry/vue to v9.28.1 (#922)
* *(deps)* Update postgres:17 docker digest to cb51e9f (#921)
* *(deps)* Do not update services as often
* *(deps)* Update useblacksmith/build-push-action digest to 574eb0e (#924)
* *(deps)* Update postgres:17 docker digest to 6cf6142 (#923)
* *(deps)* Update dev-dependencies (#925)
* *(deps)* Update dependency happy-dom to v18 (#926)
* *(deps)* Update dependency @sentry/vue to v9.29.0 (#936)
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.9.3 (#935)
* *(deps)* Update dev-dependencies (#941)
* *(deps)* Update dependency axios to v1.10.0 (#942)
* *(deps)* Update dependency vite-plugin-vue-devtools to v7.7.7 (#946)
* *(deps)* Update docker/setup-buildx-action digest to 18ce135 (#949)
* *(deps)* Update brace-expansion to 2.0.2 and 1.1.12
* *(deps)* Update brace-expansion to 2.0.2 and 1.1.12
* *(deps)* Update dev-dependencies (#967)
* *(deps)* Update dependency vue-i18n to v11.1.6 (#968)
* *(deps)* Update dependency @sentry/vue to v9.30.0 (#972)
* *(deps)* Update cypress/browsers:latest docker digest to b290f97 (#976)
* *(deps)* Update dev-dependencies (#977)
* *(deps)* Update docker/setup-buildx-action digest to e468171 (#978)
* *(deps)* Update dependency vue to v3.5.17 (#979)
* *(deps)* Update dependency electron to v36.5.0 (#980)
* *(deps)* Update vueuse to v13.4.0 (#982)
* *(deps)* Update dependency rollup to v4.44.0 (#986)
* *(deps)* Update tiptap to v2.14.1 (#985)
* *(deps)* Update tiptap to v2.22.0 (#987)
* *(deps)* Update dependency caniuse-lite to v1.0.30001724 (#989)
* *(deps)* Update tiptap to v2.22.3 (#990)
* *(deps)* Bump github.com/go-chi/chi/v5 from 5.1.0 to 5.2.2 (#988)
* *(deps)* Update dependency vue-i18n to v11.1.7 (#991)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.34.0 (#996)
* *(deps)* Update dependency @sentry/vue to v9.31.0 (#995)
* *(deps)* Update pnpm to v10.12.2 (#994)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.34.0 (#997)
* *(deps)* Update dev-dependencies to v8.35.0 (#998)
* *(deps)* Update pnpm to v10.12.3 (#1006)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.11.0 (#1008)
* *(deps)* Update dependency @types/node to v22.15.33 (#1017)
* *(deps)* Update node.js to v22.17.0 (#1018)
* *(deps)* Update crowdin/github-action digest to 297234b (#1020)
* *(deps)* Update dependency @sentry/vue to v9.32.0 (#1022)
* *(deps)* Update node.js to v22.17.0 (#1027)
* *(deps)* Update node.js to 9f3f2c6 (#1028)
* *(deps)* Update dev-dependencies (#1030)
* *(deps)* Update node.js to 5340cbf (#1029)
* *(deps)* Update pnpm to v10.12.4 (#1033)
* *(deps)* Update dependency postcss-preset-env to v10.2.4 (#1035)
* *(deps)* Update tiptap to v2.23.0 (#1036)
* *(deps)* Update dependency marked to v16 (#1037)
* *(deps)* Update dependency @sentry/vue to v9.33.0 (#1039)
* *(deps)* Bump github.com/go-viper/mapstructure/v2 from 2.2.1 to 2.3.0 (#1043)
* *(deps)* Update dev-dependencies (major) (#1045)
* *(deps)* Update dev-dependencies (#1044)
* *(deps)* Update postgres:17 docker digest to 45518b2 (#1052)
* *(deps)* Update dev-dependencies (#1050)
* *(deps)* Update tiptap to v2.23.1 (#1051)
* *(deps)* Update pnpm to v10.12.4 (#1042)
* *(deps)* Update dependency @sentry/vue to v9.34.0 (#1062)
* *(deps)* Update postgres:17 docker digest to 3962158 (#1061)
* *(deps)* Update cypress/browsers:latest docker digest to 95587c1 (#1026)
* *(deps)* Update dev-dependencies (#1064)
* *(deps)* Update mariadb:11 docker digest to 1e4ec03 (#1066)
* *(deps)* Update dependency vue-tsc to v3 (#1065)
* *(deps)* Update vueuse to v13.5.0 (#1067)
* *(deps)* Update dependency vue-i18n to v11.1.8 (#1070)
* *(deps)* Update tiptap to v2.24.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue-i18n to v11.1.9
* *(deps)* Update module github.com/threedotslabs/watermill to v1.4.7
* *(deps)* Update tiptap to v2.24.1 (#1087)
* *(deps)* Update dependency vite to v7.0.2 (#1088)
* *(deps)* Update node.js to 10962e8 (#1096)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.34.1 (#1095)
* *(deps)* Update tiptap to v2.25.0 (#1091)
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.0.8 (#1090)
* *(deps)* Update dependency @sentry/vue to v9.35.0 (#1092)
* *(deps)* Update dev-dependencies (#1093)
* *(deps)* Update dependency go to v1.24.5 (#1099)
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.23.x docker digest to 55a8e62 (#1098)
* *(deps)* Update pnpm to v10.13.1 (#1100)
* *(deps)* Update dependency @sentry/vue to v9.36.0 (#1101)
* *(deps)* Update crowdin/github-action digest to 9fd07c1 (#1108)
* *(deps)* Update dependency @sentry/vue to v9.38.0 (#1109)
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.6.0 (#1110)
* *(deps)* Update module golang.org/x/text to v0.27.0 (#1107)
* *(deps)* Update module golang.org/x/image to v0.29.0 (#1105)
* *(deps)* Update module golang.org/x/sync to v0.16.0 (#1103)
* *(deps)* Update useblacksmith/cache digest to 71c7c91 (#1102)
* *(deps)* Update module golang.org/x/term to v0.33.0 (#1106)
* *(deps)* Update module golang.org/x/crypto to v0.40.0 (#1111)
* *(deps)* Update tiptap to v2.26.1 (#1112)
* *(deps)* Update dev-dependencies (#1115)
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.17.0 (#1120)
* *(deps)* Update module github.com/golang-jwt/jwt/v5 to v5.2.3 (#1125)
* *(deps)* Update dependency @sentry/vue to v9.39.0 (#1126)
* *(deps)* Update cypress/browsers:latest docker digest to d5ae1a6 (#1127)
* *(deps)* Update node.js to 9db789c (#1129)
* *(deps)* Update node.js to fc3e945 (#1130)
* *(deps)* Update node.js to v22.17.1 (#1131)
* *(deps)* Update mariadb:11 docker digest to acf55e2 (#1128)
* *(deps)* Update dependency vue-i18n to v11.1.10 (#1132)
* *(deps)* Update dev-dependencies (#1136)
* *(deps)* Update module github.com/swaggo/swag to v1.16.5 (#1137)
* *(deps)* Update node.js to v22.17.1 (#1135)
* *(deps)* Update mariadb:11 docker digest to 2bcbaec (#1134)
* *(deps)* Update cypress/browsers:latest docker digest to 30192f4 (#1133)
* *(deps)* Update dependency @sentry/vue to v9.40.0 (#1141)
* *(deps)* Update dependency marked to v16.1.0 (#1143)
* *(deps)* Update dependency vue-tsc to v3.0.2 (#1144)
* *(deps)* Update dependency marked to v16.1.1 (#1145)
* *(deps)* Pin paradedb/paradedb docker tag to 9627c2a (#1147)
* *(deps)* Update dev-dependencies (#1148)
* *(deps)* Update dependency esbuild to v0.25.8 (#1151)
* *(deps)* Update module xorm.io/xorm to v1.3.10 (#1156)
* *(deps)* Update form-data to 4.0.4
* *(deps)* Update form-data to 4.0.4 in desktop
* *(deps)* Update @eslint/plugin-kit to 0.3.4
* *(deps)* Update postgres:17 docker digest to 378ef4a (#1157)
* *(deps)* Update postgres:17 docker digest to 4d89c90 (#1159)
* *(deps)* Update font awesome to v7 (major) (#1160)
* *(deps)* Update dependency vue to v3.5.18 (#1163)
* *(deps)* Update dev-dependencies to v8.38.0 (#1164)
* *(deps)* Update module github.com/yuin/goldmark to v1.7.13 (#1161)
* *(deps)* Update dependency axios to v1.11.0 (#1167)
* *(deps)* Update dependency vue-i18n to v11.1.11 (#1166)
* *(deps)* Pin actions/github-script action to 60a0d83 (#1168)
* *(deps)* Update dev-dependencies (#1169)
* *(deps)* Update golangci lint to 2.2.2
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to c19d4ec (#1171)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.29 (#1172)
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.1.0 (#1162)
* *(deps)* Update dependency @sentry/vue to v9.41.0 (#1173)
* *(deps)* Update dev-dependencies (#1174)
* *(deps)* Update dependency @sentry/vue to v9.42.0 (#1176)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to e641c93 (#1179)
* *(deps)* Update dev-dependencies (#1180)
* *(deps)* Update dependency rollup to v4.45.3 (#1182)
* *(deps)* Update dependency vite-plugin-vue-devtools to v8 (#1185)
* *(deps)* Update dev-dependencies (#1184)
* *(deps)* Update vueuse to v13.6.0 (#1187)
* *(deps)* Update dependency @sentry/vue to v9.42.1 (#1188)
* *(deps)* Update module github.com/olekukonko/tablewriter to v1.0.9 (#1189)
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.6.1 (#1191)
* *(deps)* Pin ghcr.io/go-vikunja/dex-testing docker tag to 7440cd3 (#1190)
* *(deps)* Update module github.com/swaggo/swag to v1.16.6 (#1194)
* *(deps)* Update sentry-javascript monorepo (#1195)
* *(deps)* Update linkifyjs to 4.3.2
* *(deps)* Update dev-dependencies (#1196)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.15.0 (#1197)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 7a582d4 (#1199)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.30 (#1202)
* *(deps)* Update module github.com/golang-jwt/jwt/v5 to v5.3.0 (#1203)
* *(deps)* Update dev-dependencies to v1.0.0-alpha.3 (#1204)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to cdcb86c (#1205)
* *(deps)* Update module github.com/prometheus/client_golang to v1.23.0 (#1206)
* *(deps)* Update pnpm to v10.14.0 (#1207)
* *(deps)* Update dependency @sentry/vue to v9.44.0 (#1208)
* *(deps)* Update node.js to v22.18.0 (#1210)
* *(deps)* Update dev-dependencies (#1212)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.35.0 (#1211)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to bc9b660 (#1214)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.35.0 (#1213)
* *(deps)* Update dependency @sentry/vue to v10 (#1209)
* *(deps)* Update crowdin/github-action digest to 590c05e (#1215)
* *(deps)* Update docker/metadata-action digest to c1e5197 (#1216)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 9cdd39c (#1219)
* *(deps)* Update cypress/browsers:latest docker digest to a0f4875 (#1218)
* *(deps)* Update dependency vue-tsc to v3.0.5 (#1220)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to 99008f7 (#1228)
* *(deps)* Update dependency marked to v16.1.2 (#1229)
* *(deps)* Update node.js to v22.18.0 (#1231)
* *(deps)* Update dependency @sentry/vue to v10.1.0 (#1232)
* *(deps)* Update docker/login-action digest to 184bdaa (#1234)
* *(deps)* Update node.js to 1b2479d (#1236)
* *(deps)* Update dev-dependencies (#1237)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 76ba260 (#1238)
* *(deps)* Update docker/dockerfile:1 docker digest to 3838752 (#1239)
* *(deps)* Update tiptap to v3 (#1241)
* *(deps)* Pin dependency @floating-ui/dom to 1.7.3 (#1243)
* *(deps)* Pin dependencies (#1242)
* *(deps)* Update paradedb/paradedb:latest-pg17 docker digest to df0a755 (#1244)
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.7.0 (#1245)
* *(deps)* Update dependency sass-embedded to v1.90.0 (#1246)
* *(deps)* Update actions/download-artifact action to v5 (#1247)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.12.0 (#1240)
* *(deps)* Update dependency @sentry/vue to v10.2.0 (#1249)
* *(deps)* Update ghcr.io/techknowlogick/xgo:go-1.23.x docker digest to 37bfe9d (#1250)
* *(deps)* Update dependency go to v1.24.6 (#1251)
* *(deps)* Update dev-dependencies (#1252)
* *(deps)* Update module github.com/jaswdr/faker/v2 to v2.8.0 (#1253)
* *(deps)* Update actions/cache digest to 0400d5f (#1255)
* *(deps)* Update module golang.org/x/sys to v0.35.0 (#1256)
* *(deps)* Update module golang.org/x/term to v0.34.0 (#1257)
* *(deps)* Update module golang.org/x/text to v0.28.0 (#1258)
* *(deps)* Update cypress/browsers:latest docker digest to 2c4e104 (#1259)
* *(deps)* Update module golang.org/x/crypto to v0.41.0 (#1260)
* *(deps)* Update module golang.org/x/image to v0.30.0 (#1262)
* *(deps)* Update dev-dependencies (#1261)
* *(deps)* Update dependency @sentry/vue to v10.3.0 (#1263)
* *(deps)* Update dev-dependencies (#1264)
* *(deps)* Update dependency @cypress/vite-dev-server to v7 (#1265)
* *(deps)* Update dependency browserslist to v4.25.2 (#1266)
* *(deps)* Update tiptap to v3.1.0 (#1267)
* *(deps)* Update actions/checkout digest to 08eba0b (#1268)
* *(deps)* Update dependency @sentry/vue to v10.4.0 (#1269)
* *(deps)* Update actions/checkout action to v5 (#1271)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.31 (#1270)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.12.1 (#1272)
* *(deps)* Update ghcr.io/go-vikunja/dex-testing:main docker digest to 7de4780 (#1273)
* *(deps)* Update tmp to 0.2.5
* *(deps)* Pin softprops/action-gh-release action to 72f2c25 (#1274)
* *(deps)* Update mariadb:11 docker digest to 5d71ac3 (#1275)
* *(deps)* Update mariadb:11 docker digest to 272084c (#1278)
* *(deps)* Update postgres:17 docker digest to 0d5b8e3 (#1279)
* *(deps)* Update dependency @sentry/vue to v10.5.0 (#1280)
* *(deps)* Update postgres:17 docker digest to aef2e62 (#1283)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.35.1 (#1286)
* *(deps)* Update postgres:17 docker digest to 0f9d52b (#1288)
* *(deps)* Update module github.com/getsentry/sentry-go/echo to v0.35.1 (#1287)
* *(deps)* Update dev-dependencies (#1290)
* *(deps)* Update golangci-lint to 2.4.0 (#1291)
* *(deps)* Update tiptap to v3.2.0 (#1292)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.32 (#1294)
* *(deps)* Update postgres:17 docker digest to 19ad070 (#1293)
* *(deps)* Update dependency go to v1.25.0 (#1276)
* *(deps)* Update mariadb docker tag to v12 (#1281)
* *(deps)* Update dev-dependencies (#1295)
* *(deps)* Update postgres:17 docker digest to 29e0bb0 (#1301)
* *(deps-dev)* Bump vite from 6.0.11 to 6.0.12
* *(dev)* Add required deps to run font scripts in devenv
* *(deps)*: update goreleaser/nfpm docker tag to v2.40.0 (#2647)
* *deps)*: update dependency flexsearch to v0.7.43 (#2095)
* *(deps)*: update golangci/golangci-lint docker tag to v1.61.0 (#2678)
* *(deps)*: update dev-dependencies (#2754)
* *(deps)*: update node.js to v22 (#2783)
* *(deps)*: update goreleaser/nfpm docker tag to v2.41.0 (#2776)
* *(deps)*: update module github.com/go-testfixtures/testfixtures/v3 to v3.14.0 (#2615)
* *(deps)*: bump golang.org/x/net from 0.33.0 to 0.36.0 ([7a9fed4](7a9fed4581417784081aaa6eb079c80942345c17))

### Documentation

* *(api)* Use correct return type for the /user endpoint
* *(desktop)* Adjust dev instructions
* *(desktop)* Fix release version instruction
* *(filters)* Fix typos with filter query docs
* *(frontend)* Fix dialog typo
* *(frontend)* Fix env file example name
* *(plugins)* Add new config variables to docs
* *(web)* Fix typos
* Add AGENTS.md file with instructions for AI coding agents ([3813a3b](3813a3b35ce3254cdd60fc659b488fa35690ed7b))
* Add link for crus coding agent instructions ([813bdb5](813bdb58ff4224114bff184f8ee7af6f71c50f54))
* Adjust frontend readme ([77d1616](77d1616feacc89d7af768f6dba9bad3bbc835794))
* Clarify Todoist redirect url ([bf2d56c](bf2d56c9d42d6beb023ac6ea4cc10c0db7e58a6c))
* Clarify enabled providers ([003db05](003db05b66c086b42001e27269de3ac4e9593144))
* Clarify licensing (#894) ([bcfe6d2](bcfe6d241d3ad5c38cf7361839d7013a58f421e0))
* Clarify migrators ([b9cdc9f](b9cdc9fbe516493ea976b935eea9877f7c59adfe))
* Clarify return value of /tasks ([debdcd4](debdcd4dd3fa6a9da847562a11e73e7510f2671d))
* Clarify typesense url protocol ([d046599](d0465991928c49c219e7c7d9e97582e5e7e3d61b))
* Correctly document providers in config ([c5a97ef](c5a97ef0a353e7f9a2da7521e36e31108274f99b))
* Delete caldav token uses DELETE instead of GET ([9efdde8](9efdde8f1a325666ae70cdab87d2cb1fccbf5227))
* Fix comments in web package ([ef80fa7](ef80fa77b4f775f6c0d5bcec4e5cbb07105b2ff4))
* Fix typo (#1122) ([5ee3077](5ee3077f5d00a67cea4cd11c220b56bb0a063679))
* Fix typo in contributing section ([07e96e9](07e96e94b2fddad0a7d3326b1a7d468c9d65d368))
* Fix typos ([cab303f](cab303fe64399cb06f160f0c49872f06682d1816))
* Fix typos in models services guide ([75e43ab](75e43ab3f2aedd7ebe936d4cdf16b290dc755993))
* Format config json ([dea123d](dea123dbeafe4cd2a425b1c667067983815c7a84))
* Intro for migrators ([5643027](56430274543f7f8e4f41821b13f60885ebae7f1f))
* Mention AGPL-3.0-or-later in CLI help (#893) ([4146e91](4146e91616a33bafa03a74d9967be88551f35398))
* Update code agent instructions ([8864d04](8864d043906f316dd1c87d8ca0c00d4996972d11))

### Features

* *(auth)* Add ForceUserInfo option to OpenID provider (#797)
* *(auth)* Add ldap config variables to docs
* *(auth)* Allow automatic sso login from param (#3071)
* *(auth)* Allow passing custom settings links to user account via openid claims
* *(auth)* Authenticate users via ldap
* *(auth)* Ldap group sync
* *(auth)* Make ldap user filter configurable
* *(auth)* Make sure local auth and ldap can both work when configured at the same time
* *(auth)* Refactor group sync
* *(auth)* Rename oidc_id to external_id
* *(auth)* Require auth to fetch avatars (#930)
* *(auth)* Show login form when only ldap is enabled
* *(auth)* Sso fallback mapping (#3068)
* *(auth)* Sync avatar from OpenID providers (#821)
* *(auth)* Test ldap in ci
* *(auth)* Use config variable to check if we should verify tls
* *(auth)* Verify ldap config before trying to connect
* *(build)* Add RELEASE_VERSION argument to be able to pass release version via env
* *(caldav)* Return proper caldav intervals instead of FREQ=SECONDLY (#1230)
* *(ci)* Add build docker image gh action
* *(ci)* Add desktop release to GitHub actions
* *(ci)* Add tests for paradedb
* *(ci)* Build desktop app natively
* *(ci)* Build frontend before test
* *(ci)* Comment on closed issues when closed by commit or PR
* *(ci)* Create draft release when tagging
* *(ci)* Disable postgres durability features when testing
* *(ci)* Migrate some workflows to Blacksmith (#617)
* *(ci)* Pass cypress ci build id (#848)
* *(ci)* Publish desktop releases with GitHub actions only
* *(ci)* Run cypress tests in parallel
* *(ci)* Store desktop release files as artifact
* *(ci)* Use blacksmith docker action
* *(ci)* Use blacksmith docker in favor of github docker build cache
* *(ci)* Use docker image when testing with cypress parallel
* *(ci)* Use slightly smaller runner to build binaries
* *(ci)* Use xgo cache between binary builds
* *(cli)* Add cli command to delete orphan task positions
* *(cmd)* Allow to specify custom filename for dump command (#2775)
* *(config)* Only read file sub-keys from files
* *(dev)* Add devcontainers configuration
* *(dev)* Add frontend and api to launch config
* *(dev)* Add mailpit to devenv services
* *(dev)* Adjust devcontainer definition
* *(dev)* Allow passing struct name to dev:make-migration mage command (#931)
* *(dev)* Use proxy server in dev mode (#3069)
* *(docker)* Add opencontainer labels
* *(dump)* Add flag to allow specifying dump path
* *(editor)* Add message to list of allowed link protocols (#1284)
* *(editor)* Support custom protocol for links
* *(event)* Simplify dispatching task updated event from only a task id
* *(filter)* Allow dragging tasks in saved filter
* *(filter)* Automatically focus filter input when opening filter popup
* *(filter)* Rebuild filter input component
* *(filter)* Use new filter input component in view edit
* *(filters)* Add "not in" operator for filters
* *(filters)* Allow filtering by created and updated task fields
* *(filters)* Show when the current view has a filter as well and both will be used
* *(frontend)* Balance heading text (#952)
* *(frontend)* Improve generics in multiselect dropdown (#920)
* *(frontend)* Improve route filter generics (#953)
* *(gantt)* Rebuild the gantt chart (#1001)
* *(home)* Correctly check if tasks exist before showing import hint
* *(i18n)* Add Bulgarian for language selection
* *(i18n)* Add Finnish translation for selection
* *(i18n)* Add Hebrew translation for selection
* *(i18n)* Add Lithuanian translation for selection
* *(i18n)* Add Turkish as language for selection
* *(i18n)* Add params replacement to translation functions
* *(i18n)* Add pluralization function for translation strings
* *(i18n)* Add translations for migration notifications
* *(i18n)* Automatically set language during registration
* *(i18n)* Make overdue reminder translations more explicit (#761)
* *(i18n)* Use plural translations in humanize duration
* *(kanban)* Add debug option to show task position on card
* *(kanban)* Create To-Do, Doing, Done buckets when creating a new kanban view
* *(kanban)* Show project on kanban card if it's not the same as the current one
* *(labels)* Show priority labels based on minimum priority setting (#3075)
* *(labels)* Sort labels alphabetically
* *(ldap)* Add tests
* *(ldap)* Also look for username only when checking group membership
* *(ldap)* Do not allow changing user avatar when synced from ldap
* *(ldap)* Make group sync configurable
* *(ldap)* Make member id attribute configurable
* *(ldap)* Sync avatar from ldap
* *(link share)* Add feature test for link share avatar access (#944)
* *(list)* Add j/k keyboard navigation (#1040)
* *(navigation)* Use focus-visible for nav items
* *(notifications)* Include link to settings in notifications
* *(plugins)* Add rudimentary plugin system
* *(plugins)* Allow plugins to register routes
* *(positions)* Add more debug logs
* *(projects)* Add support for ParadeDB when searching for project
* *(projects)* Optionally return max right when querying all projects
* *(rtl)* Basic rtl layout for rtl languages
* *(rtl)* Mirror task description icon
* *(settings)* Restructure general settings view
* *(settings)* Show extra settings links on user settings page
* *(settings)* Show save button only when something was changed
* *(sharing)* Add config so that users only find members of their teams
* *(table view)* Require ctrl-click to sort by multiple task properties (#950)
* *(task)* Always insert new tasks at the top
* *(task)* Autosave description on route leave (#1140)
* *(task)* Cancel editing task title with escape (#2730)
* *(task)* Expand reactions via parameter
* *(task)* Use focus-visible for task focus styles
* *(tasks)* Add parameter to expand comments on a task
* *(tasks)* Add support for ParadeDB when searching tasks
* *(tasks)* Fetch comments with the task
* *(test)* Add benchmark for task search (#963)
* *(test)* Add e2e tests for openid (#1178)
* *(ts)* Improve module declarations (#957)
* *(user)* Add avatar cache flushing (#1041)
* *(user)* Use name for initals avatar, not username
* *(webhooks)* Expand buckets in webhooks
* *config*: store sqlite file relative to rootpath (#934)
* Add /token/test route ([ca98b7d](ca98b7da73e641db023af03b943acdad8d7b822b))
* Add Korean translation for selection ([6ee6b2f](6ee6b2ffeec4b38d5eff827990e80c39e5c8fd9a))
* Add display setting for dates (#1192) ([b444cf8](b444cf8d4310d833bd00afee3814174496251b9c))
* Add email filter to user list command (#973) ([34a5196](34a5196a05ee2b16019a032fe7535a9f6a8f8c1e))
* Add expand property to read one task ([333e35e](333e35e648fb49ed74002a4f6ce50293c20fdebd))
* Add generic types to multiselect (#2618) ([b7fc293](b7fc29327a5bfe8c69b99e10e8f91b0afed67235))
* Add install-e2e-binaries input flag for frontend setup composite action (#878) ([7d954cd](7d954cd5bf451c8cfcba6da99252fc30774e3a52))
* Add keyboard shortcut to open project from task detail (#940) ([9bab44d](9bab44d5ded326abc25009621cbe1169fcd456a3))
* Add keyvalue.Remember function ([c7a9838](c7a98386c2b18b77264c0f76cdca3dde717e50f7))
* Add logical utils ([d290f2e](d290f2e99c74962263e19b71faa844c7339366e1))
* Add logo change toggle setting (#1031) ([bddba86](bddba8646db5077f9771e89d86bc5f8960564b94))
* Add missing peer dependency ([ad28703](ad2870335d4fe183e08840622c480fb0251e6211))
* Add prefix key support to keyvalue store (#1038) ([ae92822](ae92822ee0a5159a1049fb6a24b20d2860765e2e))
* Add tailwind with prefix (#2513) ([bbfd527](bbfd5270db78f800a6940e73e36b525b4724c582))
* Add team member with enter (#711) ([a21430d](a21430d88a1388d624af2ef67ebe19e07e3473fa))
* Add tonight as a quick add date option (#2866) ([8dfb34c](8dfb34c863dce9f908038f0ac3667eb7b8a284ea))
* Add utm tag to powered by link ([204dccf](204dccf08b435fa677f411fda76db59bc33eb368))
* Add vite-plugin-vue-devtools ([e8a07fc](e8a07fc8e0a4c93790ada72cd7e1bcfd785bba02))
* Align caching and node version (#608) ([a245405](a2454057aef1816c8bac9cad807a000c418a8dda))
* Allow setting schema for connection in postgres (#2777) ([28d5cd7](28d5cd7b287c75508f01af35a1fa361dfa67f6c4))
* Allow to write date via Quick Add Magic in DMY format with dots (#744) ([fbec58a](fbec58a50bf91cf1d80731173be470dc840c9c2b))
* Always add project to webhook payload ([70e1fda](70e1fdae91ef9b28c15a4d932d237c8e992179ec))
* Arm 'vue/no-setup-props-reactivity-loss' rule ([522f1cb](522f1cb5962482773cacfaa3a2b23c01d326d944))
* Auto tls ([daa7ad0](daa7ad053c35a97933ca79aee007c388538bab5d))
* Cache docker (#758) ([3e540cf](3e540cff5f943ecd6c284af2ed11e4e8d75b7d69))
* Check configured default timezone on startup (#903) ([f070268](f070268c30738639e6ddbfdbc03ffe1434c05c20))
* Ci env do not track (#859) ([91f8df3](91f8df34fc923578bfafba556cec39ac52500ff8))
* Composite action for frontend setup ([1deb674](1deb674da156b359b525ada895d1381b66dbeb15))
* Config for auth providers now use a map instead of an array ([05349dd](05349ddb5c9d62a59ab1b997984d0b97f24df247))
* Consistent sorting ([ed5d983](ed5d983d18ba2e88e62dfea60b46d67132c32248))
* Convert pasted markdown to html so that it is correctly rendered (#3041) ([f52a321](f52a321acf19b8925a5285abf09ae3ed51ea4ca8))
* Do not load notifications while in the background ([c35c70e](c35c70e71ff378b6b877d0422ca66277f6e3f59a))
* Docker layer cache (#808) ([865a764](865a7640da809378abc6a02190d6d43e29d1e183))
* Don't log all headers when debug log is enabled ([ea42fef](ea42fef2dad3cb88f54b2fdc8be7d984a5e2d254))
* Downscaled image previews for task attachments (#2541) ([75ce261](75ce261f740051f6feb30dc200066f945e88ce95))
* Enable cors by default for desktop app (#904) ([433b8b9](433b8b9115e81aac364ea7261ccfdfaa5652c948))
* Expand buckets ([7f6cb1e](7f6cb1e06e846aa41fd810ea2d370a3b3e1e374e))
* Explicit pnpm ci args (#755) ([ac244d3](ac244d3915197168ea8c7ca7e9688971e2a7cf91))
* Generate yml config from json ([3c70bd6](3c70bd630dfebeda77183982173ac548ea6b77fc))
* HasAttachments as store computed ([1f55e3f](1f55e3f866e89577c599f7eec26e66933909f4d2))
* Improve ProjectSettingsDelete ([e57f04e](e57f04ec23e9ff8aa9877d2ea7d571c2a44790b0))
* Improve ProjectSettingsViews ([e8be657](e8be657d9775a592987b684250809eb3d170a6f1))
* Improve clean-translations script (#964) ([9fcede5](9fcede5729d3b1e4c99d48a41a1eb87b69f347d0))
* Improve docker layers (#803) ([75db483](75db48348a2d4c8354c9b9003c619b2312f31487))
* Improve label store ([2a6ba7e](2a6ba7e7f0162bb050575908e7ca80f4b0292398))
* Improve priority visibility ([d35454c](d35454c099f1f4aceb513634b7c531272fa8d550))
* Improve project edit form ([9c115b7](9c115b7f5c6d779124090e300fef27c8ad453714))
* Improve projects store ([1e523a1](1e523a1a39810ffd578f15fbefe034c70ed5a066))
* Inline dynamic component definitions in routes (#2812) ([a899933](a8999336f7c20c21075a8c309203ffde101cf09f))
* Install stylelint ([504e201](504e201da215156c2ff9885e98c43431b9670568))
* Introduce shared health check logic (#1073) ([4d36771](4d367713628023903d2f900758d1c3c28ab8e6e8))
* Load any config value from file ([c7914bc](c7914bc2452b8d7e3cc343d4d0413926fb86d3de))
* Load project in project view ([4c972e1](4c972e1bc480d484a22cc2eea09b20e965a92ce7))
* Log request headers when debug logs are enabled ([9fc6cdd](9fc6cdd07632a95d7136e4f82dbac10809dd8e98))
* Make time reactive (#2627) ([cb8fd09](cb8fd098248613195c881b305908bcb8dabbe738))
* Make used bcrypt rounds configurable ([a88124c](a88124cfce29e187d5b44049c82a95b95aedcfaa))
* Move loading logic from ready to base store ([a6644d9](a6644d9c89664d97882c231a34363fed1869e8f5))
* Move to slog for logging ([ca83ad1](ca83ad1f984fe5177e76f1822caed4789a7ed66b))
* Move useProjectBackground to composables ([44c659a](44c659aa34e80a16af38e232894e32f42ef2270f))
* Only build sourcemaps for sentry ([cf6836f](cf6836f8570f2d13c12d764d1940a64d661f582a))
* Permalinks for task comments (#2442) ([5f9d0fe](5f9d0fe763dcbee3273e0f90b84aa35dca091f9d))
* Preferably award admin access to project users with write access on user deletion (#2772) ([1f76a8b](1f76a8bb641024bd0c5722976ec7fd0f6dafce49))
* Reactive flatpicker language (#2628) ([79071a1](79071a19096650348ce580c787fb6db12d31ef3b))
* Remove 'frontend-dependencies' step ([1c2cdf9](1c2cdf9240556b1acb7dfc8f54b32ec03de19936))
* Remove @vitejs/plugin-legacy (#2921) ([cff602c](cff602c2462dc088ebf388da5034e3045f3176e0))
* Remove cypress install ([2aeff57](2aeff579fb1b9b8e8da419af0cc67cdfb86c790d))
* Remove cypress install v2 (#664) ([59e2d7e](59e2d7e650440359179ecbe7dd9df58bdcfea4b3))
* Remove dedicated test build and preview script (#661) ([43c80a6](43c80a6b9971a4a90c85af55cb0b289c98304611))
* Remove echo log options - unify with general http logging ([62200f6](62200f6e0ffbc598750a1acbafa1bc529782b811))
* Remove flexsearch stub types (#756) ([ed3b7e1](ed3b7e14986d7ed6417f3413939df0efe7c67d20))
* Remove postcss-easings ([194a323](194a3239afccb002906c1597509f98a1652415ff))
* Rename right to permission (#1277) ([a81a3ee](a81a3ee0e5a371773ba2fc12c058f4eb46b3dbcb))
* Renovate – use best-practices ([3e0e981](3e0e981da1e0d5f8d73b4f16b8b020540dc6c13b))
* Replace absolute left position with inset-inline-start ([a25a4a0](a25a4a00c9e36e2f630e39b14eaf86ff4272ec4d))
* Replace border-bottom with logical properties ([5cd256c](5cd256c4856cf72d539a4f26453a5f0e58ed3383))
* Replace border-bottom with logical properties ([cdd4e46](cdd4e46daa028ee616086d2508a3d3e09e9fbdbb))
* Replace border-left with logical properties ([55180b6](55180b60a11bb704f20ccd493aabfcd1e2d75732))
* Replace border-top with logical properties ([21943b6](21943b61ebb5cdaff0d60f8040a6e591d7fe318b))
* Replace border-top with logical properties ([dd199c4](dd199c4ddeecc70ec46b26b427daa604d90420ad))
* Replace bottom with logical properties ([a992488](a9924881c2c7f2c644bbfc89b9d2519101e87fae))
* Replace right with logical properties ([0f5e001](0f5e0019aef45d5a8e4f61dde6708cb2187f1bdf))
* Replace top with logical properties ([0159ddc](0159ddc31366482866cb402086e948996fc34826))
* Show frontend version separately if different (#974) ([16e1449](16e14490a60daa5c964d70e9823e330a93ecb472))
* Show user export status in settings (#1200) ([4042f66](4042f66efa05dc41cc55bb7ad03917e39a06685a))
* Simplify ProjectView ([144571e](144571e4485b6d5c071c2ed2ab79017039844f93))
* Switch from nix flakes to devenv ([ad3c5fc](ad3c5fcee5648d942512a31faf3cab4f15272d85))
* Translate notifications ([e11a302](e11a3026b94fd502f61b1e984d096f0a838ec1b0))
* Unify component name ([1f56b36](1f56b3615cef23e755454e8ce9647c7db4c40e13))
* Update no auth image ([a5e71ea](a5e71ea6ce2d5235789051ead2e4785f3661e23e))
* Upgrade to pnpm 10 (#616) ([b7c9770](b7c977003a8788f37bff5d524b1872d485d99489))
* Use GitHub actions for build and release ([34d6023](34d60232481aab2aa749603406178fd90d1c73b5))
* Use TipTap starter-kit ([140765a](140765ad20f658f8a26bc79c1d2d375e30c5d085))
* Use hetzner object storage for releases ([0472aca](0472acac980d31c37863d34a8eed988ee1dc6523))
* Use implicit naming for project title ([d6772a3](d6772a3d59d4e4f5e063ef663640ef9023895298))
* Use keyvalue.Remember where it makes sense ([fcdcdcf](fcdcdcf46a2d59ad635c4dda9797889822321c56))
* Use pnpm dedupe (#757) ([80f23c6](80f23c6a4c4c5fdddae2d5194174153eadc54bbb))
* Use position sticky for demo bar ([49fa32a](49fa32aad6f1b677cb5703dab78791274a90a31a))
* Use radio button for configMode change ([b0b8262](b0b8262aac77e9d4dc8c2be478fcc5a4fa58802a))
* Use sass-embedded ([e8bf5e3](e8bf5e33f77ad1e471d312f2903569701cc6b22e))
* Use withDefaults for AssigneeList ([811a933](811a933cd380207ea8abf23757fd1fe620dd118d))
* Use withDefaults for Reminders ([6990be7](6990be705c6d47047147dea2930196246f1e2885))
* Use withDefaults in Description (#2453) ([e9a932e](e9a932e0f04de9a9ecda22410a1d7507c6d09d83))
* Validate expand api parameter ([bc0c0b1](bc0c0b103fe183d948816f722efec606452ca401))
* WithDefaults for Flatpickr ([289bb73](289bb73e9ec7e63b04cb2e903c1296c15b7b7639))
* WithDefaults for RelatedTasks ([70e027a](70e027a84e50e4586afc75cf7222097692aa282f))

### Miscellaneous Tasks


* *(attachments)* Refactor building image preview
* *(auth)* Refactor creating users in openid and ldap
* *(auth)* Refactor registration enabled setting in /info
* *(auth)* Rename error
* *(auth)* Rename external team id find methods
* *(avatar)* Decouple upload from web handler
* *(caldav)* Refactor fetching projects
* *(ci)* Debug crowdin
* *(ci)* Debug crowdin
* *(ci)* Debug crowdin
* *(ci)* Remove drone config
* *(ci)* Rename frontend-build step for better naming consistency
* *(ci)* Sign drone config
* *(ci)* Update s3-action
* *(ci)* Use correct git email for automated commits
* *(ci)* Use latest s3 action
* *(ci)* Use main of s3 action
* *(config)* Append .file to config values when reading
* *(config)* Migrate config renovate.json (#437)
* *(db)* Simplify MultiFieldSearch
* *(desktop)* Remove unused connect-history-api-fallback (#948)
* *(dev)* Add sass-embedded patchelf script alias to devenv
* *(dev)* Add test:all mage command
* *(dev)* Add zed tasks
* *(dev)* Insert final newline
* *(dev)* Replace old fonts when updating
* *(dev)* Update devenv
* *(dev)* Update gitignore for AI tools
* *(dev)* Use latest devenv docker container for devcontainer
* *(dev)* Use unstable devenv image for devcontainer (#993)
* *(devenv)* Do not install cypress on darwin
* *(docker)* Add more files and folders to dockerignore
* *(docker)* Use new env format
* *(docs)* Clarify usage of related model creation
* *(errors)* Always add internal error to echo error
* *(files)* Use absolute file path to retrieve and save files
* *(filter)* Move FilterInputDocs component
* *(filter)* Remove old filter input component
* *(frontend)* Enforce tab indentation
* *(frontend)* Migrate vue component options (#917)
* *(i18n)* Improve overdue task emails translation
* *(i18n)* Update translations via Crowdin
* *(logging)* Simplify log template string
* *(magefile)* Use tx.Sync instead of Sync2
* *(openid)* Add more debug logging when retrieving token
* *(openid)* Move openid team struct to openid package
* *(openid)* Use general external team sync
* *(plugins)* Ignore plugins dev folder
* *(project)* Do not use fmt.Sprintf directly
* *(projects)* Only pass users to checks
* *(renovate)* Update github actions only once a month
* *(subscription)* Return subscription entity type using json Marshaler
* *(tasks)* Add more details to error message
* *(tasks)* Add more details to error message
* *(tasks)* Move drag options to direct attributes instead of v-bind
* *(test)* Cleanup and improve e2e tests
* *(typesense)* Add more debug logging
* *(user)* Refactor invalidating upload avatar cache
* *(utils)* Remove deprecated MakeRandomString function
* *(web)* Always set internal error
* *(web)* Directly use new db session
* *(web)* Move web handler package to Vikunja
* *(web)* Remove redundant use of fmt.Sprintf
* *(web)* Remove unused echo context
* *(web)* Use config directly
* *(web)* Use errors.As instead of type assertion
* *(web)* Use logger directly
* *(web)* Use web auth factory directly
* *(webhook)* Refactor reloading event data
* 0.24.2 release preperations ([b031c97](b031c9772fbbe4c3d7b25f556bbb6776e734df57))
* 0.24.3 release preperation ([7329029](732902919ba531174e8479ce03a80cd9e7d99420))
* 0.24.4 release preperation ([ca048d0](ca048d07f9a1cc66215b771e0cc0e2c848c84e93))
* 0.24.5 release preperation ([3c13d3b](3c13d3b63536d0735da450a61cb09c6b527bc457))
* Add Bug type to bug issue template ([9cef2c4](9cef2c4c97098bf187bd5eb11abb710993d2cbb5))
* Add dateFrom and dateTo props with undefined defaults in ShowTasks component ([0a1a67f](0a1a67f2486d203c0e24ddee05b355efe8b3121b))
* Add debug logging around provider failure ([bbd3567](bbd3567e43a18c05730fbe260c4bd5cb8f9ce72b))
* Add go and direnv to recommended vscode extensions ([89f78cd](89f78cd36970fb38df4e6e6ebffcc62d7c63968a))
* Add missing eof newlines (#969) ([5b9d4fc](5b9d4fcc720fe65548ab6c3f7c974c12b28d13af))
* Add more debug logging when returning error ([4ea3c01](4ea3c01b5f4903db62b7e32c9a5bef68a8b12ed8))
* Adjust comment about bucketless tasks (#1004) ([57dfdc5](57dfdc5168f53a094c24505966303a6d0c60ea9a))
* Allow v-html in FilterInput ([1830695](18306956ae829afa6db54a11f5db02f522029d4b))
* Cleanup ([e1893ff](e1893ff5732275986871bf6d9a53415157182ce3))
* Cleanup unused helper ([22579df](22579dffae4f7adf9b7a5f5405b9e74da387b5c2))
* Correctly set default for prop in ReminderDetail ([1be0c96](1be0c96b65ae594c498ecaf6bea2469a970ca387))
* Dedupe pnpm packages (#877) ([51044a9](51044a9c52bd98e62ed63076027ac5f2e0116e94))
* Disable eslint rule for v-html in ProjectInfo component ([12e1a90](12e1a90f79ff65714fde0ddc16388bb67f7c3c07))
* Disable vue/no-boolean-default lint rule ([7368f5c](7368f5c323c9f4d9c5d3162f3020a5fbdfbdbf47))
* Do not set default for required prop in EditAssignees ([cd9e5bd](cd9e5bddd93f55eeb7f4965380519005d36e355a))
* Do not set default for required prop in EditLabels ([7fe17b1](7fe17b1eb80ce7ceb321b2ecf9ea9e638b34b3f0))
* Do not set default for required value in Attachments ([80a54ec](80a54ecb824d564c07f820f25c0f2ed75bd40aec))
* Do not set default for required value in DatePickerWithValues ([a50fa13](a50fa13d7e429b9829cc78db28b46e22a54da93b))
* Do not set default for required value in Datepicker ([10161c0](10161c033a60c792bf6812d0aa660fd3414136b9))
* Do not set default for required value in DatepickerInline ([9d1750f](9d1750f1dbb27e791b3fb3607f84e10c184c4bd1))
* Do not set default for required value in FancyCheckbox ([886ab6b](886ab6b1d771d7a93c8a69f01c24c5013e3805b3))
* Do not set default for required value in Multiselect ([9edabb8](9edabb800f437d5d393be5bef3aaa21fe8801386))
* Do not set default for required value in PriorityLabel ([c71084d](c71084d64a23d622c7c7a571e5e5d58cfd5e4d58))
* Do not set default for required value in ProjectCardGrid ([b6435ad](b6435ad23f11f002cab3a96cec246a68dc70a4a8))
* Do not set default for required value in Subscription ([4e6a272](4e6a272a0f2b77993480328d125b3c7c36755c41))
* Do not set defaults for required props in Heading ([93d2021](93d20216e266097ade38d3d70f23cd7f76e52824))
* Do not set defaults for required props in RelatedTasks ([a71b6b6](a71b6b6ab3a68d7938e4e86ba61dac049caaa715))
* Enable debugging workaround in devenv ([92c58ab](92c58ab32faee4c2821a1161158c2d4cb3ddce57))
* Explicit function origin (#2945) ([f76970b](f76970b5a33c100d89f990a09482b68242c5d533))
* Fix comment ([1f3eb8f](1f3eb8f2a319e49cfb94fe6957950749040cbcf6))
* Fix indentation ([454418e](454418ee6360756a6be4a3c6690368643c5b84aa))
* Improve cypress factory types ([59aca9f](59aca9fd5dc016509c17228b64a3f5e7b0757064))
* Improve debug logging ([e9d9f04](e9d9f04763be7681c0cfb05b85f0da176c9f7df5))
* Improve error message ([bc5fd38](bc5fd380e55252f360059d90b894ddbe60688d94))
* Increase healthcheck interval ([675985b](675985b26c8ca192ced44ece32adfe5a1c11ce5f))
* Make disabled prop optional in RepeatAfter component ([7beec2e](7beec2ef5a54f3d133d2981f4c96cfb58ee3eaf3))
* Make prop optional in Comments ([60fcc67](60fcc67fbe1528b10216c02ff7bd72a1fc406514))
* Make prop optional in Datepicker ([fcaf5ab](fcaf5abbf473f0b10e6fe9148f822595e218ed5b))
* Make prop optional in Flatpickr ([22c1fa2](22c1fa2be1d3b34b3bb881326b009f453b485790))
* Make prop optional in PaginationEmit ([359b75f](359b75feacf4ec313a6902865cb415551f7b40fc))
* Make prop with default value optional in KanbanCard ([a8d60a4](a8d60a423a2beba6e2f5b0940a7b5c1c908457db))
* Migrate eslint config ([b601671](b601671395bd04cd279fd3a4054198188a9cd0ce))
* Rearrange cron registers ([4b2b8e3](4b2b8e3b83caad72bd9a1574f9967bed8e06d3d7))
* Refactor searching for link shares ([a571d42](a571d42f46aac8d6df4a95f6a928890e4e76e75f))
* Release preparation ([f16cd8d](f16cd8d81338340a8c76924ffe6e78243f22b522))
* Remove SelectProject component since it is not used ([6c85d12](6c85d12ee07ff159f77f78909ba7d5fae5a9b3ed))
* Remove browserslist:update script (#660) ([027240f](027240f08c72d8088da299c6a69514157ecde08a))
* Remove bulma spacing utiltities ([9e1ae2c](9e1ae2ce9c9cfe1a8f879ebcde5fc1640bb2e1c8))
* Remove console.log ([76f7797](76f7797e568e7a170cf78ecd973f3b256786f4a7))
* Remove console.log ([a110543](a1105434bff981e721640f31bc7f7cf3d1f34859))
* Remove default healthcheck in docker ([e56a01f](e56a01f42d9418a3cfff3b0622a33fad497b874c))
* Remove default value for prop in Description ([edc60c7](edc60c7c08d79a5cf8b72cb8074bdedf56119995))
* Remove deprecated config settings ([3509f1b](3509f1beb3d56145f51869635e0d5c47335c25d1))
* Remove lodash.debounce ([bcd306b](bcd306b84d189f7e0d4426121b428eec2637de78))
* Remove obsolete prop ([866a179](866a1791dad987ff2daaff4bd3c2b7543661e7a1))
* Remove the option modern-compiler ([8f5be72](8f5be7210482d8eaff208e7c044c52569767f37e))
* Remove unnecessary type prop from user share components in ProjectSettingsShare ([2f671ac](2f671ac187ac4ef332352aee4aa927127b3d98f6))
* Remove unused component ([5539591](5539591d9786cb351ad1ddc3f1dbcd57ed4d7f3f))
* Remove unused rushstack eslint patch ([d4a5d1e](d4a5d1ecdf255150d84060fbbd2a13fff17eb076))
* Rename API test suites (#938) ([6671ce3](6671ce38a807936e49334489f331c1822433f491))
* Rename user_id field to username ([2fd3046](2fd3046accfaf6a4e161ba978f940aa20d069bac))
* Replace all uses of bucket_id with the const ([d81f2db](d81f2db6ef3d34a7e20d2f4e05d2fe39f6538038))
* Set default prop value for Filters ([15530fc](15530fcb0a715e5de144c4daccc0ff4a4913c8b1))
* Set default values for optional props in Multiselect ([de26f32](de26f32758d9f3828fc1ccccd2c1c810c4559811))
* Set default values for optional props in Password ([ae0e893](ae0e8939edf1b082389a07c4cfc3ddb96b61a88b))
* Simplify sentry code ([8732837](8732837596dc60cf6c95949e9303e3c4baaaa18c))
* Use bulma sr-only styles instead of tailwind's ([5a406b2](5a406b2eccad77da168cf295dd171864d2606b31))
* Use nixpkgs unstable for more recent packages ([1d62461](1d624612ee5dc81f9fbaa00ef3bcfe7d0ebbe608))
* Use ref for new comment value ([a99518c](a99518c2b9d155a3e9dafa2f4cb78cacab5be4a6))

### Other

* *(other)* "feat: remove cypress install"
* *(other)* Add Issuer and Subject to user list command (#3063)
* *(other)* Add healthcheck command (#2856)
* *(other)* Allow filtering tests from mage (#1072)
* *(other)* Fixes typo in config comment: wheter --> whether (#673)
* *(other)* Remove concurrency from test workflow (#863)
* *(other)* Revert "feat: improve docker layers (#803)"
* *(other)* [skip ci] Updated swagger docs

### Refactor

* Use query parameter only when looking for password reset token ([3658cde](3658cde42fa73bf0982f757c2cf4ead1e55cb94a))
* Move test ([510b1f2](510b1f246ab00b6b65a077121d94e148d2856e96))
* Schedule user deletion ([9acba7a](9acba7a24544af32c62819f77cf8fb76ef04fc9a))
 
## [0.24.6] - 2024-12-22

### Bug Fixes

* *(export)* Update only current user export file id

## [0.24.5] - 2024-11-21

### Bug Fixes

* *(attachments)* Check permissions when accessing all attachments
* *(saved filters)* Check permissions when accessing tasks of a filter
* Pin xgo to 1.22.x ([87b2aac](87b2aaccb8cdcbe1ecb6092951a0bfe224ad7006))
* Upgrade xgo ([19b63c8](19b63c86c51f67614b867c75a58cda1774685edd))
* Upgrade xgo docker image everywhere ([04b40f8](04b40f8a7dcd01a86ddb8b27596073d1e50f9e97))
* *(ci)* Do not build linux 368 docker images
* Disable 368 releases ([73db10f](73db10fb02268e07d29842493df55f4d645ac503))
  - **BREAKING**: disable 368 releases

### Miscellaneous Tasks

* Sign drone config ([17c4878](17c487875b5771c0971ee8bf030807171de2dddc))
* Go mod tidy ([9639025](96390257e0911089ae33a9565e8be7fa954c772c))

## [0.24.4] - 2024-09-29

### Bug Fixes

* *(attachment)* Do not use image previews
* *(checkbox)* Use sibling css selector instead of has
* *(files)* Only use service rootpath for files when the files path is not absolute
* *(filters)* Explicitly search in json when using postgres
* *(task)* Paginate task comments
* *(task)* Do not show close button when the task was not opened via modal
* *(task)* Improve task delete modal on mobile
* *(test)* Use correct selector for modal header
* Partial fix to allow list tasks in ios reminders app (#2717)
* *(attachments)* Revert "chore(attachments): refactor building image preview"

### Dependencies

* *(deps)* Update desktop lockfile
* *(deps)* Update dependency vue to v3.5.7
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue-i18n to v10.0.2
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.5.8
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5.1.0
* *(deps)* Update dependency vue-i18n to v10.0.3
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5.2.0
* *(deps)* Update dependency @sentry/vue to v8.31.0
* *(deps)* Update dependency tailwindcss to v3.4.13
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @sentry/vue to v8.32.0
* *(deps)* Update tiptap to v2.7.3
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.5.9
* *(deps)* Update dependency dompurify to v3.1.7
* *(deps)* Update tiptap to v2.7.4
* *(deps)* Update dependency vue to v3.5.10
* *(deps)* Update dev-dependencies

## [0.24.3] - 2024-09-20

### Bug Fixes

* *(a11y)* Hide unfocusable buttons
* *(api)* Return 404 response when using a token and the route does not exist
* *(auth)* Restrict max password length to 72 bytes
* *(caldav)* Make sure colors are correctly saved and returned
* *(caldav)* Reject invalid project id with error 400
* *(editor)* Restore the current value, not the one from a previous task
* *(files)* Use absolute path everywhere
* *(filter)* Do not replace labels keyword when the value is 'label'
* *(filter)* Make sure tasks are in a correct bucket and position when they are part of a date filter
* *(filters)* Immediately propagate changes
* *(filters)* Do not replace filter or project values when the id value resolves to undefined
* *(filters)* Correctly transform and populate saved filter when creating and editing
* *(home)* Explicitly use filter for tasks on home page when one is set
* *(kanban)* Save updated position to store
* *(kanban)* Make task creation loading spinner actually visible
* *(kanban)* Make kanban full width on mobile
* *(kanban)* Do not mark first bucked as done bucket in filter bucket mode
* *(kanban)* Correctly paginate filtered kanban buckets
* *(label)* Ignore existing ID during creation
* *(labels)* Trigger task.updated event when removing a label from a task
* *(labels)* Test error assertion
* *(labels)* Remove input interactivity when label edit is disabled
* *(labels)* Trigger task updated for bulk label task update
* *(modal)* Make sure modal and its content scrolls properly on mobile
* *(modal)* Do not prevent scrolling on mobile
* *(modal)* Make scrolling on iOS Safari work
* *(multiselect)* Make selectPlaceholder optional
* *(notifications)* Only add project subscription as task subscription when the user is not already subscribed to the task
* *(password)* Validate password before sending request to api
* *(project)* Show description in title attribute without html
* *(project)* Reset id before creating
* *(projects)* Do not hide 6th project on project overview
* *(projects)* Description not visible on mobile
* *(reminders)* Notify subscribed users as well
* *(service worker)* Use correct workbox version
* *(subscription)* Always return task subscription when subscribed to task and project
* *(subscriptions)* Ignore task subscription when the user is subscribed to the project
* *(subscriptions)* Correctly inherit subscriptions
* *(subscriptions)* Cleanup and simplify fetching subscribers for tasks and projects logic
* *(subscriptions)* Do not panic when a task does not have a subscription
* *(table)* Make sorting for two-word properties work
* *(task)* Set done at date when moving a task to the done bucket
* *(task)* Specify task index when creating multiple tasks at once
* *(task)* Cyclomatic complexity
* *(task)* Make print styles work when printing task detail view from kanban
* *(task)* Multiple overlapping defer due date popups
* *(task)* Align task title on mobile popup
* *(task)* Dragging and dropping on mobile
* *(task)* Add task to filter view after it was updated
* *(task)* Cleanup old task positions and task buckets when adding an updated or created task to filter
* *(task)* Mark related task as done from the task detail view
* *(task)* Open focused task when pressing enter
* *(test)* Cypress test selector
* *(typesense)* Only fail silently when a project was not found during indexing
* *(typesense)* Add new tasks to typesense properly
* *(typesense)* Make sure task positions are recreated properly when updating them
* *(typesense)* Use emplace instead of upsert to update documents
* *(typesense)* Index tasks one by one
* *(typesense)* Force position to always be float instead of auto-inferring
* *(typesense)* Use typesense bulk insert, log all errors
* *(user)* Do not create user with existing id
* *(view)* Do not crash when saving a view
* *(view)* Correctly resolve label for filtered views or buckets
* *(view)* Correctly resolve bucket filter when paginating
* *(view)* Correctly get paginated task results
* *(views)* Add migration for filtered kanban buckets* Lint ([53d62d3](53d62d35f4488940a96d755de93ded64b8ac34a3))
* Reset id before creating ([93f7dd6](93f7dd611ad288a149f5da5463867d224334815f))
* Test selector ([063aa7a](063aa7afec717c3ed05be9d2ca73bde3d0bd8d35))

### Dependencies

* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v5
* *(deps)* Update dependency @kyvg/vue3-notification to v3.3.0
* *(deps)* Update dependency @sentry/vue to v8.28.0
* *(deps)* Update dependency @sentry/vue to v8.29.0
* *(deps)* Update dependency @sentry/vue to v8.30.0
* *(deps)* Update dependency axios to v1.7.7
* *(deps)* Update dependency date-fns to v4
* *(deps)* Update dependency dayjs to v1.11.13
* *(deps)* Update dependency express to v4.20.0
* *(deps)* Update dependency express to v4.21.0
* *(deps)* Update dependency go to v1.23.1
* *(deps)* Update dependency pinia to v2.2.2
* *(deps)* Update dependency sortablejs to v1.15.3
* *(deps)* Update dependency tailwindcss to v3.4.10
* *(deps)* Update dependency tailwindcss to v3.4.11
* *(deps)* Update dependency tailwindcss to v3.4.12
* *(deps)* Update dependency vue to v3.5.3
* *(deps)* Update dependency vue to v3.5.4
* *(deps)* Update dependency vue to v3.5.5
* *(deps)* Update dependency vue to v3.5.6
* *(deps)* Update dependency vue-i18n to v10
* *(deps)* Update dependency vue-i18n to v10.0.1
* *(deps)* Update dependency vue-i18n to v9.14.0
* *(deps)* Update dependency vue-router to v4.4.3
* *(deps)* Update dependency vue-router to v4.4.4
* *(deps)* Update dependency vue-router to v4.4.5
* *(deps)* Update dependency vuemoji-picker to v0.3.1* Chore(deps): update goreleaser/nfpm docker tag to v2.40.0 (#2647)
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update github.com/wneessen/go-mail to v0.4.4
* *(deps)* Update golangci
* *(deps)* Update module dario.cat/mergo to v1.0.1
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.5
* *(deps)* Update module github.com/getsentry/sentry-go to v0.29.0
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.23
* *(deps)* Update module github.com/prometheus/client_golang to v1.20.3
* *(deps)* Update module github.com/prometheus/client_golang to v1.20.4
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.6.1
* *(deps)* Update module github.com/threedotslabs/watermill to v1.3.7
* *(deps)* Update module github.com/typesense/typesense-go to v2
* *(deps)* Update module github.com/typesense/typesense-go to v2
* *(deps)* Update module golang.org/x/crypto to v0.27.0
* *(deps)* Update module golang.org/x/image to v0.20.0
* *(deps)* Update module golang.org/x/oauth2 to v0.23.0
* *(deps)* Update module golang.org/x/term to v0.24.0
* *(deps)* Update module golang.org/x/text to v0.18.0
* *(deps)* Update pnpm to v9.10.0
* *(deps)* Update tiptap to 2.6.6
* *(deps)* Update tiptap to v2.7.0
* *(deps)* Update tiptap to v2.7.1
* *(deps)* Update tiptap to v2.7.2
* *(deps)* Update vueuse to v11
* *(deps)* Update vueuse to v11.1.0
* *(deps)*: update dependency flexsearch to v0.7.43 (#2095)
* *(deps)*: update golangci/golangci-lint docker tag to v1.61.0 (#2678)

### Documentation

* *(api)* Use correct return type for the /user endpoint

### Features

* *(event)* Simplify dispatching task updated event from only a task id
* *(navigation)* Use focus-visible for nav items
* *(task)* Use focus-visible for task focus styles

### Miscellaneous Tasks

* *(attachments)* Refactor building image preview
* *(devenv)* Do not install cypress on darwin
* *(docker)* Use new env format
* *(docs)* Clarify usage of related model creation
* *(errors)* Always add internal error to echo error
* *(files)* Use absolute file path to retrieve and save files
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(logging)* Simplify log template string
* *(magefile)* Use tx.Sync instead of Sync2
* *(subscription)* Return subscription entity type using json Marshaler
* *(tasks)* Move drag options to direct attributes instead of v-bind
* *(typesense)* Add more debug logging
* *(web)* Move web handler package to Vikunja
* *(web)* Remove unused echo context
* *(web)* Use errors.As instead of type assertion
* *(web)* Remove redundant use of fmt.Sprintf
* *(web)* Directly use new db session
* *(web)* Use config directly
* *(web)* Use web auth factory directly
* *(web)* Use logger directly
* *(web)* Always set internal error* Remove console.log ([40105ee](40105ee4ced980f52565baec4c3219b0ddd4f6ec))
* Fix comment ([1df4a4e](1df4a4ea2e2ca4332347468e8973a2dcbab06ed7))
* Add go and direnv to recommended vscode extensions ([6ab12b9](6ab12b9dd133b52ed7267b6e9334081c2f9719ca))
* Remove console.log ([1e7d9c9](1e7d9c982d3d472e9b4082991b41e6567556f2b2))
* Rearrange cron registers ([4857bfb](4857bfbbdb8401b6ef02b1dc8de93f2a09e8bc3a))

### Other

* *(other)* [skip ci] Updated swagger docs

## [0.24.2] - 2024-08-12

### Bug Fixes

* *(i18n)* Change casing of Ukrainian language in selector
* *(kanban)* Always make cover image full width
* *(mail)* Do not fail testmail command when the connection could not be closed.
* *(migration)* Make sure tasks are associated to the correct view and bucket for data imported from Vikunja dump
* *(migration)* Ensure project background gets exported and imported
* *(projects)* Trigger only single mutation
* *(task)* Do not allow moving a task to the project the task already belongs to
* *(task)* Set current project after moving a task
* *(task)* Move task into new kanban bucket when moving between projects
* *(views)* Do not create task bucket and task position entries when duplicating a project* Emit for DatepickerWithValues ([3aaf363](3aaf3634134a6989337bad02ac99a9329d33b17f))
* Textarea autosize for LanguageTool ([d9f5555](d9f555554e5ecfa9d1243c565e2f42c77f7a7597))
* Remove console log ([0ca43dc](0ca43dc147acd04d9f9b566325ccde0a5782680f))

### Dependencies

* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.11.0
* *(deps)* Update flake
* *(deps)* Update go toolchain to 1.22.5
* *(deps)* Update dependency node to v20.16.0

### Documentation

* Clarify Todoist redirect url ([7117303](7117303d5705199bb39fb6661b20deebea96959f))

### Features

* *(editor)* Support custom protocol for links* Use withDefaults for Reminders ([8729c24](8729c24e1d2bdc783e750dc1166a8ab31a716107))
* Improve projects store ([d707e15](d707e1576a006baa73c529b432e694dee237db76))
* Improve label store ([a0e3efe](a0e3efe2d12521e773334a19ac985a2011575c3c))
* Improve priority visibility ([dddba4d](dddba4d64a9ddddd6f442c8180661d2d498de994))
* Add tailwind with prefix (#2513) ([d7c5451](d7c54517297e750d92618376f52045b11da6e82c))
* Improve ProjectSettingsViews ([811ccc1](811ccc1baa2fe1fb9fcc8b5515c8c3f3b591e96a))
* Add missing peer dependency ([d586f69](d586f691b7a245bbffd5df4e7a4937f0527047e0))
* Switch from nix flakes to devenv ([73f923b](73f923bc47d32a6a9a689e461901295b07646ebf))


### Miscellaneous Tasks

* *(i18n)* Update translations via Crowdin
* Remove lodash.debounce ([fc780a9](fc780a90ae856038db73d3ad63fcdd5627211c36))
* Improve error message ([6e38bcf](6e38bcf3498a15a1dc1f6fbef254c08513b408b3))
* Use nixpkgs unstable for more recent packages ([f5040ad](f5040ad2f4996fe1ccf03172b1a1ee6007068ee7))

### Other

* *(other)* [skip ci] Updated swagger docs

## [0.24.1] - 2024-07-18

### Bug Fixes

* *(api tokens)* Show error message when the user tries to create an api token without at least one permission selected
* *(filter)* Make sure filter values are properly escaped before executing them
* *(filters)* Add task to buckets of saved filters when creating the task
* *(filters)* Add tasks to filter buckets when updating the filter
* *(filters)* Do not create a default filter for list view when creating a saved filter
* *(filters)* Immediately emit filter query when editing saved filter
* *(filters)* Make sure filters are replaced case-insensitively before filtering on the server
* *(filters)* Only insert task buckets and positions when there are any
* *(filters)* Reload tasks silently when marking one done in the list
* *(filters)* Show actual error message from api when the filter query is invalid
* *(filters)* Trim spaces when parsing filter values
* *(kanban)* Dispatch task updated event when task is moved between buckets
* *(kanban)* Dispatch task updated event when task position is updated
* *(kanban)* Do not allow to create new tasks in saved filter
* *(kanban)* Do not move repeating task into a different bucket
* *(kanban)* Make sure tasks which changed their done status are moved around in buckets
* *(kanban)* Move repeating task back to old bucket when moved to the done bucket
* *(kanban)* Move task to done bucket in all views when moved to done bucket in one view
* *(kanban)* Move task to done bucket when it was marked done from the task detail view
* *(kanban)* Put task into correct bucket when creating via kanban board
* *(kanban)* Update task done status after moving it into done bucket
* *(kanban)* Use correct assertion in the test
* *(kanban)* Use correct text color for deletion button
* *(migration)* Correctly set bucket for related tasks
* *(migration)* Failed migration typo
* *(migration)* Revert to old path for migration routing
* *(project)* Do not use project id of nil project in error
* *(projects)* Do not create backlog bucket when duplicating views
* *(projects)* Do not create buckets in the original project when duplicating a project
* *(quick add magic)* Create the task even when it only contains quick add magic keywords
* *(settings)* Overflow of select on mobile
* *(task)* Use backdropView prop
* *(tasks)* Do not use typesense modified options to search with database
* *(tasks)* Explicitly add task position to select statement when looking up tasks with Typesense
* *(tasks)* Limit to max 250 entries when using typesense
* *(translation)* TOTP casing
* *(typesense)* Do not crash after creating a project when tasks are not yet indexed
* *(typesense)* Do not use modified opts for db fallback search
* *(typesense)* Reindex tasks when their position changed
* *(vscode)* I18n-ally locales path* ProjectSearch default value ([f08039b](f08039b23c1ff8ca208f5c5911f788780ecc80ee))
* Add info log message when starting to run migrations ([5e36bf7](5e36bf797e99d99f83cb084f8c1707d994d0559f))
* Add missing disabled prop ([ed0ef38](ed0ef385e9ba34524d3309bec87eeb44d9dba471))
* App bottom padding ([51660f7](51660f76779e189bca2a24f1e4fca34b8a1a2898))
* Disable button if loading ([a721d92](a721d9286bbb26e0a182992af6b2128e03d5670f))
* Dropdown item disabled prop ([3317280](3317280062c8506d092d5121b92eb4992177f9c2))
* Gitignore dist path ([7ef6ddf](7ef6ddf8f7630e6370bed762779b4ebabbf8962b))
* Lint ([7c42fb5](7c42fb5d75fd9a5aa01abaa852452875f07a1f61))
* Missing error handling ([744b40e](744b40e7f780851d5ce8a288271f78acc462ed14))
* Muliselect optional props ([0a81855](0a81855bc1b403233dec18f036c80f3cad70edee))
* Reorder mail options (#2533) ([136ef58](136ef58820b8e2d27ad0ca50bdd9adabd8e4a95d))
* Scss deprecation warning ([db81701](db81701d3841e12c39b751e919d70fdafc1869d6))
* Spelling mail ([2dc5415](2dc541571cbecc02a178182217d1e4596e4a62aa))
* Wrapped button ([af639a1](af639a180cf56519e9a3a31710da6fee5b305735))

### Dependencies

* *(deps)* Update dependency @github/hotkey to v3.1.1 (#2329)
* *(deps)* Update dependency @sentry/vue to v8.14.0
* *(deps)* Update dependency @sentry/vue to v8.15.0
* *(deps)* Update dependency @sentry/vue to v8.17.0
* *(deps)* Update dependency @sentry/vue to v8.18.0
* *(deps)* Update dependency dayjs to v1.11.12
* *(deps)* Update dependency dompurify to v3.1.6
* *(deps)* Update dependency ufo to v1.5.4
* *(deps)* Update dependency vue to v3.4.32
* *(deps)* Update dependency vue-tsc to v2.0.26
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update flake
* *(deps)* Update font awesome to v6.6.0
* *(deps)* Update goreleaser/nfpm docker tag to v2.38.0
* *(deps)* Update module github.com/arran4/golang-ical to v0.3.1 (#2606)
* *(deps)* Update module github.com/microcosm-cc/bluemonday to v1.0.27
* *(deps)* Update module golang.org/x/crypto to v0.25.0
* *(deps)* Update module golang.org/x/term to v0.22.0
* *(deps)* Update pnpm to v9.5.0
* *(deps)* Update tiptap to v2.5.4

### Features

* *(Multiselect)* Hide multiselect during loading
* *(project)* Add " - duplicate" suffix to duplicated projects title* Move powered by to bottom ([f9e0b43](f9e0b4370700b4cc9c8e99923737bb5aa022a1d0))
* Add withDefaults and emit types to PrioritySelect ([aaa2abc](aaa2abced4258645a9a47b228cece21741bfea25))
* Add withDefaults, defineEmits and defineSlots types for Dropdown ([5545b0e](5545b0e447d406837324186c765cf2e8c8ed47c4))
* Define prop and emit types DatepickerWithRange ([daeefeb](daeefeb487966bfc6535b3d5c8e1dd07ec8a0951))
* Define prop and emit types for FilterPopup ([9d2e79f](9d2e79f7253006d504bd916ab8d820187d50700b))
* DefineModel and withDefaults for PercentDoneSelect ([8ac0eb4](8ac0eb4aa4fbe5a3b147e7f31a29aa2c2f84a1ca))
* Improve BaseButtonEmits type ([c37fe49](c37fe4989015ee18b38bd89b9470c14484759cc8))
* Improve main nav spacing and open speed ([faa797f](faa797f461a57e8a9e115b760af92ab0024f6eed))
* Improve settings label casing ([20efacf](20efacfa59a7f7ff81fd17c2c3b3c9a1d5528e5d))
* Remove PropTypes helper from FilePreview ([0bc1832](0bc18320509e6db7ae484f7336282b7e8e5e841e))
* Remove PropTypes helper from ProjectInfo ([8ad7e7c](8ad7e7c9055e50768ea5b0ad5798d395bb5d3514))
* Remove PropTypes helper from ProjectSettingsEdit ([85889ff](85889fff5603f0b7c7a0f833cae7c32610eeede4))
* Remove eslint rule vue/no-required-prop-with-default ([df1f805](df1f805294e34f8bfaaf60ea65f18cabbd932d9c))
* Remove props destructuring ProjectSettingsViews ([20bdb01](20bdb011877fe17fe5c266eafe77b96dce1646d9))
* Remove props destructuring for DeferTask ([46aa2ff](46aa2fff0f01bf233e4edd39e6675c358c488794))
* Remove props destructuring for Filters ([3ff56d7](3ff56d79874d013ad97c8635fd580edf95290b39))
* Remove props destructuring for ProjectView ([553a97f](553a97f03de3e16593c006ca4a9043fadf5d6a6f))
* Remove props destructuring for ProjectWrapper ([38744df](38744dfd5db0acb53ae03db5e2021265876df2f7))
* Remove props destructuring from Attachments ([07130bd](07130bdc3a65bfb4ed1775e61312b68c62521a4a))
* Remove props destructuring from ColorPicker ([eb07be1](eb07be1a62a9af377b044a7e0268d9d7a8bab77c))
* Remove props destructuring from FilterDelete ([825d1ad](825d1add49595184593ff6fb3ab228cf3fbde9cb))
* Remove props destructuring from FilterEdit ([449e9a9](449e9a911c2fcca7712479cd78dbfe80d5a4bde2))
* Remove props destructuring from FilterInput ([fd6692e](fd6692ea1afce3950c2295a4e8fb551af80e52aa))
* Remove props destructuring from KanbanCard ([ddc18aa](ddc18aa17739963afa5d156241aa07b7100374f4))
* Remove props destructuring from NoAuthWrapper ([c9591fe](c9591fe464e24f38126d5562ef7d0e6060f14b39))
* Remove props destructuring from ProjectKanban ([5af908b](5af908b2e5508712004ee1c702915e4def0ca007))
* Remove props destructuring from ProjectList ([0c70aed](0c70aedeb1a5ca05db3cc2b87138d28427eac959))
* Remove props destructuring from ProjectTable ([99e90c0](99e90c0b02561f1c7b8f49b93ece11b878137e48))
* Remove props destructuring from ShowTasks ([d02c349](d02c349231f29326511755dcae5003d3b3c01ca0))
* Remove props destructuring from SingleTaskInProject ([a15831e](a15831eb33b5104e19f0b85b882dd8ec5336ba62))
* Remove props destructuring from TaskDetailView ([a10f9ca](a10f9ca22580f6fcc435f152776867b380d5be6c))
* Remove props destructuring from ViewEditForm ([2f92e40](2f92e407ccf42892675dc1583dfa057474cb2489))
* Remove unnecessary prop from Card ([1eb1aa2](1eb1aa257574733894f865913a4bb173e22774ea))
* Rename TheNavigation to AppHeader ([43e38fa](43e38fae17d987d96820dcdfd936fcf8d11899ff))
* Simplify playPopSound setting check ([42c458a](42c458a736d88bf4b0f18fa23c08273ddf9c7ca5))
* Type defineEmits for ApiConfig ([1966cc3](1966cc3c0e7a590651db2a5bd0acdcd83e948aa7))
* Type defineEmits for Card ([043a6dd](043a6dd049ba22fa1c87ed88aa0b2f8dba4f2593))
* Type defineEmits for CreateEdit ([098c99f](098c99fd2ede44ddf231e1b504b9cf6d8c0ed17b))
* Type defineEmits for Heading ([fd3f1de](fd3f1de861ac593c0f780c3f341a4b0c5d7b2f1b))
* Type defineEmits for ProjectSearch ([f38a5c9](f38a5c9220c6404152e261a78e4829e52cef5d1b))
* Use withDefaults for Comments ([f19f19b](f19f19bb75a457dc2073d8a06f064eae04a3b772))
* Use withDefaults for DateTableCell ([f586e51](f586e51aad5194043fec37e3b0af94a30c95f3a3))
* Use withDefaults for Datepicker ([78811d9](78811d916aeaa105560c5b7c091290f3b2e38683))
* Use withDefaults for DatepickerInline ([df6a9b6](df6a9b67fd2a462e5027538e521da174ecd24bc6))
* Use withDefaults for DatepickerWithValues ([cb70641](cb706416c61ba31d1fd54d8b9bd8549cc9a33528))
* Use withDefaults for EditLabels ([6e72606](6e72606d7454fbb3b17302d3ef1d2cdf186873ae))
* Use withDefaults for FancyCheckbox ([b4e9d94](b4e9d9437e4fb4b8e5e56c633fc4c74ee45a6225))
* Use withDefaults for Heading ([5cf57a5](5cf57a520cd7048aba0656ce00333cc7cfcc14f9))
* Use withDefaults for Pagination ([1083216](10832165c3798bef63590c292426feb67e178f15))
* Use withDefaults for Password ([577f5ae](577f5ae69a31e14cdff6e0aed5f3091d07484faa))
* Use withDefaults for PriorityLabel ([871e0ac](871e0acd8aa8ba6a9ad7fb08bda8badf20104f94))
* Use withDefaults for ProgressBar ([2f63384](2f6338484bda4670133f3db6c122dbaa6a231c15))
* Use withDefaults for ProjectCardGrid ([479b786](479b786761948b0a0427676c42e082e75579029c))
* Use withDefaults for Reactions ([d6c3b5a](d6c3b5a9a10a04c8fac47ad998ebf434e93dfa71))
* Use withDefaults for ReminderPeriod ([4b9b9da](4b9b9da122a2d085dcff8fbb8dd2693062689fd4))
* Use withDefaults for RepeatAfter ([c8585d1](c8585d1a691403e6331cd9aff852873c0f7771d3))
* Use withDefaults for SelectProject ([fd12c87](fd12c8705ea9b28db6947fd98f2d34ce46fc15b2))
* Use withDefaults for SelectUser ([b500981](b50098143474be8d86e0ae0543bab1787585dfe7))
* Use withDefaults for Subscription ([30769fb](30769fb6eadb21d45629dcf2c67cc1174d26e828))
* Use withDefaults for UserTeam ([f2fdbad](f2fdbad7d4bde5880694a611a4f9d68fe2017367))
* Use withDefaults in ReminderDetail ([a56331d](a56331d39d12c65838b13987fe2096c4ca2a703f))
* WithDefaults for EditAssignees ([f1481d7](f1481d702cc426cddfeda0edae6a6cd06d9f3380))
* WithDefaults for Multiselect ([413d1f9](413d1f9ad7e9ba0234d81a1564745cd03d9f1044))

### Miscellaneous Tasks

* *(i18n)* Update translations via Crowdin
* *(popup)* Trigger close function directly
* *(project)* Rename receiver
* 0.24.0 release preparations ([0b14c31](0b14c311b4d344aecf974489eee19ab939c676ad))
* Go mod tidy ([e640149](e640149a23c931838a93b737804287a9ed570268))
* Update golangci lint config ([d2602a7](d2602a7629ee3d8cd67beb8ef1a44ca3cd2dd7f9))
* *(other)* [skip ci] Updated swagger docs

## [0.24.0] - 2024-07-02

### Bug Fixes

* *(BaseButton)* Comment spelling (#2348)
* *(assignees)* Spacing of users
* *(attachment)* Correct spacing around creation date
* *(auth)* Test assertion
* *(auth)* Use (issuer, name) to check for uniqueness of oidc teams (#2152)
* *(auth)* Log user out when the current account does not exist
* *(backgrounds)* Return full project after uploading image
* *(buckets)* Return correct task count for tasks in buckets
* *(caldav)* Return more than 1000 tasks
* *(caldav)* Check if vtodo contains any components
* *(caldav)* Do not crash for wrong parameters
* *(ci)* Enable cors for api testing
* *(ci)* Use correct docker image for frontend testing
* *(ci)* Use correct docker image
* *(ci)* Use correct docker image for desktop rename
* *(ci)* Correctly set shell for rename command
* *(ci)* Escape bash script for drone variable substitution
* *(ci)* Run test db in memory
* *(ci)* Sign drone config
* *(ci)* Exclude tasks from cron runs
* *(comments)* Order comments by created timestamp instead of id
* *(comments)* Do not use whitespace as gap
* *(datepicker)* Emit date value changes as soon as they happen
* *(datepicker)* Make the date format in the picker consistent with the input field
* *(db migration)* Do not try to create a unique index
* *(docker)* Don't install cypress in docker image
* *(docs)* Openid docs whitespace formatting (#2186)
* *(docs)* Typos
* *(docs)* Correctly document filter query usage
* *(dump)* Do not export files which do not exist in storage
* *(dump)* Only allow imports from the same version they were dumped on
* *(editor)* Ensure task list clicks are only fired once
* *(editor)* Set default id of tasklist items
* *(editor)* Revert task list dependence on ids
* *(editor)* Don't allow image upload when it's not possible to do it
* *(editor)* Do not use Tiptap to open links when clicking on them, use the browser native attributes instead
* *(editor)* Do not prevent shift+enter to add a line break in text
* *(editor)* Use colors from color scheme to render table cells
* *(export)* Make export work with project views and new task positions
* *(extensions)* Remove typescript-vue-plugin from recommendations (#2353)
* *(favorites)* Make favorites work with configurable views
* *(favorites)* Allow marking favorite tasks as done from favorites pseudo project
* *(filter)* Make sure single filter condition works
* *(filter)* Don't crash on empty filter
* *(filter)* Allow filtering on "in" condition
* *(filter)* Allow filtering for "project"
* *(filter)* Translate all tests
* *(filter)* Correctly filter for buckets
* *(filter)* Add role=search to filter card
* *(filter)* Correctly pass down options
* *(filter)* Bubble filter query changes up on blur only
* *(filter)* Don't transform anything when input is empty
* *(filter)* Correctly replace project title in filter query
* *(filter)* Do not match join operator
* *(filter)* Do not show filter footer when creating a filter
* *(filter)* Add white background to filter input
* *(filter)* Make sure highlight works for doneAt attribute
* *(filter)* Move spaces out of button to after the matched filter value to prevent removal of spaces
* *(filter)* Clarify `in` filter syntax
* *(filter)* Trim search term before searching
* *(filter)* Do not add enter in input field
* *(filters)* Lint
* *(filters)* Use readable colors for dark and light mode
* *(filters)* Date filter value not populated
* *(filters)* Make the button look less like a button to avoid spacing problems
* *(filters)* Color
* *(filters)* Make sure spaces before and after are not removed
* *(filters)* Pass correct filter query to kanban and gantt loading
* *(filters)* Swagger docs for kanban buckets
* *(filters)* Correctly use filter in saved filter
* *(filters)* Remove footer when editing a saved filter
* *(filters)* Layout problems with assignee user avatar
* *(filters)* Lint
* *(filters)* Close filter popup when clicking on show results
* *(filters)* Test fixture
* *(filters)* Correctly use date filters in gantt chart
* *(filters)* Do not require string for in comparator
* *(filters)* Parse labels and projects correctly when using `in` filter operator
* *(filters)* Label highlighting and autocomplete fields now work with in operator
* *(filters)* Don't escape valid escaped in queries
* *(filters)* Invalid filter range when converting dates to strings
* *(filters)* Replace project titles at the match position, not anywhere in the filter string
* *(filters)* Set default filter value to only undone tasks
* *(filters)* Rework filter popup button
* *(filters)* Lint
* *(filters)* Persist filters in url
* *(filters)* Do not fire filter change immediately
* *(filters)* Do not watch debounced
* *(filters)* Correctly return project from filter
* *(filters)* Correctly replace values when clicking on an autocomplete result
* *(filters)* Clear autocomplete results when starting the next character
* *(filters)* Make sure the same filter attribute is transformed in all instances
* *(filters)* Enclose values with a slash in them as strings so that date math values work
* *(filters)* Always show filter values in a readable color
* *(filters)* Always persist filter or search in query path and load it correctly into filter query input when loading the page
* *(filters)* Explicitly use `tasks.id` as task id filter column
* *(filters)* Do not match partial labels
* *(filters)* Allow managing views for saved filters
* *(gantt)* Use color variables for gantt header so that it works in dark mode
* *(gantt)* Correctly show day in chart
* *(i18n)* Use correct title for background settings menu
* *(i18n)* Clarify from current date string
* *(i18n)* Typo
* *(i18n)* Adjust tests from 34780daab0af0c088d6484d5fa0ddfba01471e8b
* *(i18n)* Remove duplicate key
* *(kanban)* Pass active filters down to task lazy loading
* *(kanban)* Reset done and default bucket when the bucket itself is deleted
* *(kanban)* Do not use the bucket id saved on the task
* *(kanban)* Remove unused function
* *(kanban)* Make sure all saved taskBucket positions are saved with their project view id
* *(kanban)* Save done and default bucket on the view and not on the project
* *(kanban)* Do not focus kanban board
* *(kanban)* Do not add bottom spacing to view
* *(kanban)* Do not focus on task list in bucket when clicking on a task
* *(kanban)* Fetch project and view when checking permissions
* *(kanban)* Remove leftovers of kanban_position property
* *(labels)* Make sure labels are aligned in the middle
* *(labels)* Allow link shares to add existing labels to a task
* *(logo)* Use correct month for pride logo change
* *(logo)* Add width and height to pride logo svg
* *(metrics)* Typo
* *(migration)* Make sure to correctly check if a migration was already running
* *(migration)* Do not halt the whole migration when copying a background file failed
* *(migration)* Show correct help message when a migration was started
* *(migration)* Do not expire trello token
* *(migration)* Convert trello card descriptions from markdown to html
* *(migration)* Trello checklists (#2140)
* *(migration)* Updated Trello color map to import all labels (#2178)
* *(migration)* Import card covers when migrating from Trello
* *(migration)* Only download uploaded attachments
* *(migration)* Show correct message after starting a migration
* *(migration)* Trello: only fetch attachments when the card actually has attachments
* *(migration)* Import card comments from Trello when migrating
* *(migration)* Invalid field in organization struct
* *(migration)* Import task comments with original timestamps
* *(migration)* Remove buckets table name when dropping index
* *(migration)* Ensure tasks are put into the correct bucket when migrating from todoist
* *(migration)* Put "Import from other services" in settings
* *(modal)* Do not set p in modal card as flex
* *(navigation)* Do not hide shadows of dropdown menu
* *(navigation)* Scrolling when many projects are present
* *(notifications)* Only sanitze html content in notifications, do not convert it to markdown
* *(notifications)* Rendering of plaintext mails
* *(openid)* OIDC teams should not have admins (#2161)
* *(password)* Don't validate password min length on login page
* *(pnpm)* Remove obsolete settings
* *(project)* Don't allow archival or deletion of default projects in UI
* *(project)* Check for project nesting cycles with a single recursive cte instead of a loop
* *(project)* Typo in table name
* *(project)* Correctly show the number of tasks and projects when deleting a project
* *(project)* Load full project after creating a project
* *(project)* Save the last 6 projects in history, show only 5 on desktop
* *(project)* Return the full project when setting a background
* *(project)* Remove child projects from state when deleting a project
* *(project)* Do not crash when views were not loaded yet
* *(project)* Delete all related entities when deleting a project
* *(project)* Do not crash when duplicating a project with no tasks
* *(project)* Return full project after duplicating it
* *(project)* Add more spacing between filter button and view switcher on mobile
* *(project)* Bottom spacing in list view
* *(project)* Make sure gantt and kanban views shared with link share are full width
* *(project)* Do not remove project from navigation after removing background image
* *(project)* Show "remove background" button only when the project has a background set
* *(projects)* Return correct project pagination count
* *(projects)* Load all projects when first opening Vikunja
* *(projects)* Load projects only one when fetching subscriptions for a bunch of projects at once
* *(projects)* Remove done bucket id field from projects struct
* *(projects)* Allow arbitrary nesting of new projects
* *(projects)* Do not return parent project id of parents where the user does not have access
* *(projects)* Do not return parent project id when authenticating as link share
* *(quick actions)* Do not allow creating a task when the current project is a saved filter
* *(quick add magic)* Parse full month name as month, do not replace only the abbreviation
* *(quick add magic)* Assume today when no date was specified with time
* *(reactions)* Do not enable reaction picker when the current user does not have write access
* *(reminder)* Do not close the popup directly after changing the value
* *(reminders)* Emit reminder changes at the correct time (and make sure they are actually emitted)
* *(reminders)* Make debounce logic actually work
* *(reminders)* Do not fall back to hours when the reminder interval is minutes
* *(reminders)* Do not show relative reminders as minutes when they round to hours
* *(restore)* Transform json fields during restore
* *(semver)* Fix produced version number (#2378)
* *(sentry)* Send unwrapped error to sentry instead of http error
* *(sentry)* Do not send api errors to sentry
* *(sharing)* Show user display name and avatar when displaying search results
* *(table view)* Do not sort table column fields when the field in question is hidden
* *(task)* Move done tasks to the done bucket when they are moved between projects and the new project has a done bucket
* *(task)* Navigate back to project when the project was the last page in the history the user visited
* *(task)* Clear timeout for description save when closing the task detail
* *(task)* Do not crash when loading a task if parent projects are not loaded
* *(task)* Show repeating indicator in task list for monthly repeating tasks
* *(task)* Only count unique tasks in a bucket when checking bucket limit
* *(task)* Do not require admin permission to move tasks between buckets
* *(task)* Do not try to set bucket for filtered bucket configuration
* *(task)* Show correct success message when marking a repeating task as done
* *(task)* Do not move task dates when undoing a repeated task
* *(tasklist)* Migrate old tasklist format
* *(tasks)* Sort done tasks last in relations
* *(tasks)* Correctly show different project in related tasks
* *(tasks)* Use correct filter query when filtering
* *(tasks)* Index and order by task position when using typesense
* *(tasks)* Make fetching tasks in buckets via typesense work
* *(tasks)* Ambiguous column name error when fetching favorite tasks
* *(tasks)* Do not crash when order by id and position
* *(tasks)* Tests
* *(tasks)* Clarify usage of repeating modes available in quick add magic.
* *(teams)* Use the same color for border between teams in list
* *(teams)* Do not show leave button for OIDC teams (#2181)
* *(teams)* Fix duplicate teams being shown when new public team visibility feature is enabled (#2187)
* *(test)* Use correct selector in Cypress test
* *(test)* Correctly mock localstorage in unit tests
* *(test)* Visit one more project in project history test
* *(test)* Add task to bucket in test
* *(test)* Cast result before comparing
* *(tests)* Make filter tests work again
* *(tests)* Do not try to create tasks with bucket_id
* *(ts)* Align with create-vue setup
* *(typesense)* Fix reindexing views and positions in typesense
* *(typesense)* Make fetching task positions per view more efficient
* *(typesense)* Correctly incorporate existing filter when it is empty
* *(typesense)* Only return distinct tasks once
* *(typesense)* Correctly join task position table when sorting by it
* *(typesense)* Do not try to sort by position when searching in a saved filter
* *(typesense)* Correctly index assignee changes on tasks
* *(views)* Correctly fetch project when fetching tasks
* *(views)* Do not break filters when combining them with view filters
* *(views)* Make gantt view load tasks again
* *(views)* Make table view load tasks again
* *(views)* Make fetching tasks in kanban buckets through view actually work
* *(views)* Fetch buckets through view
* *(views)* Return tasks in their buckets
* *(views)* Return buckets when fetching tasks via kanban view
* *(views)* Return tasks directly or in buckets, no matter if accessing via user or link share
* *(views)* Make no initial view work in the frontend
* *(views)* Move to new project view when moving tasks
* *(views)* Do not load views async
* *(views)* Get tasks in saved filter
* *(views)* Make setting task position in saved filters work
* *(views)* Make bucket creation work again
* *(views)* Make bucket edit work
* *(views)* Do not return kanban tasks multiple times
* *(views)* Make parsing work
* *(views)* View deletion
* *(views)* Create view
* *(views)* Set correct default view
* *(views)* Set current project after modifying views
* *(views)* Make kanban tests work again
* *(views)* Move all tasks to the default bucket when deleting a bucket
* *(views)* Duplicate all views and related entities when duplicating a project
* *(views)* Update test fixtures for new structure
* *(views)* Test assertions
* *(views)* Count task buckets
* *(views)* Return correct error
* *(views)* Integration tests
* *(views)* Import
* *(views)* Lint
* *(views)* Lint
* *(views)* Make tests for project history kind of work again
* *(views)* Tests for kanban and gantt views
* *(views)* Correctly pass project id when loading more tasks in kanban views
* *(views)* Return only tasks when the bucket id was already specified
* *(views)* Reset bucket when moving tasks between projects
* *(views)* Make kanban cypress tests work again
* *(views)* Make list cypress tests work again
* *(views)* Always redirect to the first view when none was specified
* *(views)* Make table view cypress tests work again
* *(views)* Correctly save and retrieve last accessed project views
* *(views)* Make link share cypress tests work again
* *(views)* Make overview cypress tests work again
* *(views)* Make task cypress tests work again
* *(views)* Kanban test assertions
* *(views)* Update done status of recurring tasks
* *(views)* Include order by fields in distinct clause when sorting by task position
* *(views)* Stable assertion for bucket in tests
* *(views)* Redirect to project after authenticating with a link share
* *(views)* Intercept request
* *(views)* Create bucket in test
* *(views)* Create default bucket
* *(views)* Do not map bucket id from xorm
* *(views)* Add bottom spacing
* *(views)* Update all fields when updating a view
* *(views)* Use correct assertion in test
* *(views)* Correctly pass view id to wrapper when gantt view is active
* *(views)* Transform view filter before and after loading it from the api
* *(views)* Refactor filter button slot in wrapper
* *(views)* Remove default filter from frontend, apply by default to new list views instead (#2240)
* *(views)* Check if bucket index already exists before creating new index
* *(views)* Make sure the view is saved properly in localStorage
* *(views)* Make sure view changes are reflected in switcher
* *(views)* Only allow project admins to manage views
* *(views)* Transform bucket configurations
* *(views)* Edit views with filters
* *(views)* Do not allow moving tasks or editing board when bucket mode is filter
* *(views)* Move bucket update to extra endpoint
	- **BREAKING**: The bucket id of the task model is now only used internally and will not trigger a change in buckets when updating the task.
* *(vue)* ToValue instead of unref
* *(webhook)* Log errors in webhook response
* *(webhooks)* Fire webhooks set on parent projects as well* Never return frontend on routes starting with /api ([641fec1](641fec12157504b8ed2935ba9943828662a725f9))
* Do not send etag when serving the frontend index file ([a12c169](a12c169ce88c5cf6711a3239f1687a1dad24a241))
* Lint ([162741e](162741e94064ee199cd5ff021d1ed05f7f5d5ff1))
* Lint ([cc5f48e](cc5f48eb7411f2afa1b0bfb0fc975356b330399a))
* Lint ([ff1730e](ff1730e323b61c8c5ab6f9955bb067bc04e72c8f))
* Clarify preview deployment text and fix typo ([1ffb93b](1ffb93b63c6a57202c7154d09c1db749779b2fbd))
* Lint ([1275dfc](1275dfc260cfd3be98ebed652ef449f182ca42ff))
* Usage of limit and order by usage in recursive cte ([5b70609](5b70609ba760ea68b43f6d42a69a1b32eeb2abec))
* Open external migration service in current tab ([178cd8c](178cd8c3927759a5ca553b3ae76be5ff23e23d83))
* Add root ca to final docker image ([e42a605](e42a605597335507c71ac038f51a775df2775ebd))
* Lint ([6fc3d1e](6fc3d1e98fe28d7e561a4ebe1d00938f8346fae1))
* Lint ([49ab90f](49ab90fc19f9da7d1308c923d6dd99b8a6a355ef))
* Lint ([5e9edef](5e9edef3b36f6a4be5002b8aef4bc02c7649f7b6))
* Lint ([6f51b56](6f51b565895edd75ca26d96c08af26d85ce38f3a))
* Pick first available view if currently configured view got deleted (#2235) ([c4d3d99](c4d3d99cd49aa65d602327abcc5f848d81d6da4e))
* Do not try to fetch nonexistent bucket ([037022e](037022e8570f9b7b0d3053e2b20057b8f5630803))
* Update task in typesense when adding a label or assignee to them ([5213006](521300613f24f2ed585ca7da49a02b58f7d77fb8))
* Lint ([1cd5dd2](1cd5dd2b2fc06731c70721a42ca93966449fa3d2))
* Drop bucket index before recreating it ([ca33c0b](ca33c0b2bcaf9de018cecca1051bc4c3b176ce61))
* Lint ([af3b0bb](af3b0bbea1f31725910011a57bf8db81b8d73e43))
* Lint ([7d755fc](7d755fcb89bbdbbb4f5fe7f329903f1ffba96a29))
* License in cmd help text ([9a16f6f](9a16f6f817157316ce40c8c76f83a8e0d8c0e669))
* Do not push nil errors to sentry ([1460d21](1460d212ee4a0e2baddb297d52d91af69d58c881))
* Correctly return error and bubble up when the api could not be reached ([84197dd](84197dd9c14b7f016bad452f8d529b32f593683c))
* Do not remove empty openid teams when none are present ([66e9632](66e96322eabf009b25a1f7b9c4b2750b9cb47817))
* Use correct project title in project card ([d3a7d79](d3a7d79eb95595f7154b9fbf05e369941189cf5c))
* Ignore casing to check if file extensions can be previewed (#2341) ([81bdad4](81bdad4bebdc8ee19c01d8b44012e89daef6930b))
* Recommended vitest extension (#2351) ([d3d5df5](d3d5df5f62cbb61dd8bb9166500203b212173f28))
* Remove obsolete vscode plugin settings (#2354) ([666eef2](666eef248b5b328f51bda430098d4a6fa625e9db))
* Throw in warnHandler ([81bb49f](81bb49f83aa7878963bb21a436f96d766464188c))
* Use node20 typescript types ([abf912f](abf912f93f86f98855fd141d8c9e4deb447390c1))
* Remove jsxTemplates ([9fa8c54](9fa8c5429b1191e9705caf06d113ec196755e0ae))
* Remove wrong expression ([fe2c390](fe2c3906cabce98fe4dbe1bb7240424fc58e6a05))
* Remove obsolete types ([97a11d2](97a11d2e120f7819be8eed31765ab152fd69da35))
* UseTitle types (#2369) ([9fd17ac](9fd17aca1813087e98b4d5e5a758b7e62482d3d9))
* Remove obsolete vite reactivityTransform option (#2349) ([3718d09](3718d09f3573cfd122ccff92576ee4e03abdd0b6))
* Missing required prop BackgroundColor ([47143af](47143af9d1716dac8b75c29c5c26066a96ddc2e6))
* Use button icon prop ([18e23bf](18e23bf371ef2a6067bde0a976ddc546d0a7d73a))
* Remove uppercase transformation from username (#2445) ([ff5ee51](ff5ee515f9da78b506f8be124b9e803b494df49c))
* Disable vetur in case it's installed ([abdec17](abdec17d366b7dbfc2565a6e354e065256a7451e))
* Import PeriodUnit as type ([baaf612](baaf612239e4e53631c9148f2f3735d8a10ca1b4))
* Reset drag.value ([c90ee01](c90ee0142a959135546d5821f03f4615b5020f07))
* Import type in EditorToolbar ([9f375ec](9f375ecd7d8fb36ac74e4d45af19a271b4272551))
* Remove props prefix from template ([b224b33](b224b331f5df94a9a976bccd18d9a905298b9e54))
* Move types to dev dependencies ([7979884](79798847b2a095c3c89931cb3d0354441bee80d4))
* Typecheck ([142443c](142443c0a757968a9c8b2caeb7fddb6c6bc6dc76))
* Align spelling in config.yml.sample (#2499) ([6d79eb0](6d79eb00885c7f597e681ab2af339cdd4a11b807))

### Dependencies

* *(deps)* Update dependency vue to v3.4.18
* *(deps)* Update module golang.org/x/sys to v0.17.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.27.0
* *(deps)* Update module xorm.io/xorm to v1.3.8
* *(deps)* Pin dependencies
* *(deps)* Update module golang.org/x/oauth2 to v0.17.0
* *(deps)* Update tiptap to v2.2.2
* *(deps)* Update dev-dependencies to v7
* *(deps)* Update pnpm to v8.15.2
* *(deps)* Update dependency vue to v3.4.19
* *(deps)* Update sentry-javascript monorepo to v7.101.0
* *(deps)* Update module github.com/arran4/golang-ical to v0.2.5
* *(deps)* Update pnpm to v8.15.3
* *(deps)* Update module github.com/arran4/golang-ical to v0.2.6
* *(deps)* Update dependency vue-flatpickr-component to v11.0.4
* *(deps)* Update sentry-javascript monorepo to v7.101.1
* *(deps)* Update dependency @kyvg/vue3-notification to v3.2.0
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.10.0
* *(deps)* Update tiptap to v2.2.3
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.5.0
* *(deps)* Update vueuse to v10.8.0
* *(deps)* Update sentry-javascript monorepo to v7.102.0
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.5.1
* *(deps)* Update dependency electron to v29
* *(deps)* Update dependency dompurify to v3.0.9
* *(deps)* Update dependency vue-router to v4.3.0
* *(deps)* Update tiptap to v2.2.4
* *(deps)* Update pnpm to v8.15.4
* *(deps)* Update sentry-javascript monorepo to v7.102.1
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.4.21
* *(deps)* Update module github.com/prometheus/client_golang to v1.19.0
* *(deps)* Update module golang.org/x/crypto to v0.20.0
* *(deps)* Update sentry-javascript monorepo to v7.103.0
* *(deps)* Update vueuse to v10.9.0
* *(deps)* Update dependency express to v4.18.3
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue-tsc to v2
* *(deps)* Update sentry-javascript monorepo to v7.105.0
* *(deps)* Update module github.com/stretchr/testify to v1.9.0
* *(deps)* Update dependency vue-i18n to v9.10.1
* *(deps)* Update module golang.org/x/sys to v0.18.0
* *(deps)* Update module github.com/arran4/golang-ical to v0.2.7
* *(deps)* Update module golang.org/x/term to v0.18.0
* *(deps)* Update module golang.org/x/crypto to v0.21.0
* *(deps)* Update dependency vue-flatpickr-component to v11.0.5
* *(deps)* Update module golang.org/x/oauth2 to v0.18.0
* *(deps)* Update dev-dependencies
* *(deps)* Update src.techknowlogick.com/xgo digest to 770b8ea
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v3
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v3.0.1
* *(deps)* Update dependency electron to v29.1.1
* *(deps)* Update github.com/go-jose/go-jose to 3.0.3
* *(deps)* Update sentry-javascript monorepo to v7.106.0
* *(deps)* Update module github.com/golang-jwt/jwt/v5 to v5.2.1
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @vue/eslint-config-typescript to v13
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.8.0
* *(deps)* Update dependency happy-dom to v13.7.1
* *(deps)* Go mod tidy
* *(deps)* Update dependency node to v20.11.1
* *(deps)* Sign drone config
* *(deps)* Update golangci/golangci-lint docker tag to v1.56.2 (#2099)
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency date-fns to v3.4.0
* *(deps)* Update sentry-javascript monorepo to v7.106.1
* *(deps)* Pin dependency vuemoji-picker to 0.2.1
* *(deps)* Update dependency happy-dom to v13.8.2
* *(deps)* Update dev-dependencies
* *(deps)* Update google.golang.org/protobuf from 1.32.0 to 1.33.0
* *(deps)* Update dev-dependencies
* *(deps)* Update sentry-javascript monorepo to v7.107.0
* *(deps)* Update dependency axios to v1.6.8
* *(deps)* Update dependency ufo to v1.5.0
* *(deps)* Update dependency vue-i18n to v9.10.2
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency ufo to v1.5.1
* *(deps)* Update dependency date-fns to v3.5.0
* *(deps)* Update module github.com/adlio/trello to v1.11.0
* *(deps)* Update dependency date-fns to v3.6.0
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v8.15.5
* *(deps)* Update module xorm.io/xorm to v1.3.9
* *(deps)* Update dependency happy-dom to v14
* *(deps)* Update dependency ufo to v1.5.2
* *(deps)* Update dependency @kyvg/vue3-notification to v3.2.1
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency dompurify to v3.0.10
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.10.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @infectoone/vue-ganttastic to v2.3.1
* *(deps)* Update dependency express to v4.19.0
* *(deps)* Update dependency ufo to v1.5.3
* *(deps)* Update sentry-javascript monorepo to v7.108.0
* *(deps)* Update dependency dompurify to v3.0.11
* *(deps)* Update dependency express to v4.19.2
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.8.1
* *(deps)* Sign drone config
* *(deps)* Update sentry-javascript monorepo to v7.109.0
* *(deps)* Update dev-dependencies (#2229)
* *(deps)* Update dev-dependencies
* *(deps)* Update src.techknowlogick.com/xgo digest to e01c4fb
* *(deps)* Update golangci/golangci-lint docker tag to v1.57.2 (#2225)
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v8.15.6
* *(deps)* Update dependency @infectoone/vue-ganttastic to v2.3.2
* *(deps)* Update goreleaser/nfpm docker tag to v2.36.1
* *(deps)* Update font awesome to v6.5.2
* *(deps)* Update module github.com/yuin/goldmark to v1.7.1
* *(deps)* Update tiptap to v2.2.6
* *(deps)* Update dependency dompurify to v3.1.0
* *(deps)* Update dependency vue-i18n to v9.11.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue-i18n to v9.11.1
* *(deps)* Update tiptap to v2.3.0
* *(deps)* Update dev-dependencies
* *(deps)* Update module github.com/arran4/golang-ical to v0.2.8
* *(deps)* Update github.com/adlio/trello to v1.12.0
* *(deps)* Update sentry-javascript monorepo to v7.110.1
* *(deps)* Update pnpm to v8.15.7
* *(deps)* Update dependency vue to v3.4.23
* *(deps)* Update dependency @intlify/unplugin-vue-i18n to v4
* *(deps)* Update module golang.org/x/sync to v0.7.0 (#2258)
* *(deps)* Update dependency vue-router to v4.3.2
* *(deps)* Update module github.com/tkuchiki/go-timezone to v0.2.3
* *(deps)* Update module golang.org/x/oauth2 to v0.19.0
* *(deps)* Update sentry-javascript monorepo to v7.111.0
* *(deps)* Update module github.com/labstack/echo/v4 to v4.12.0
* *(deps)* Update dependency vue-i18n to v9.13.0
* *(deps)* Update pnpm to v9
* *(deps)* Update dependency node to v20.12.2 (#2238)
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v9.0.4
* *(deps)* Update dev-dependencies
* *(deps)* Update pnpm to v9.0.5
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.4.24
* *(deps)* Update dependency vue-i18n to v9.13.1
* *(deps)* Update github.com/dustinkirkland/golang-petname digest to 76c06c4
* *(deps)* Update dev-dependencies
* *(deps)* Update sentry-javascript monorepo to v7.112.0
* *(deps)* Update sentry-javascript monorepo to v7.112.1
* *(deps)* Update dependency workbox-precaching to v7.1.0
* *(deps)* Update dev-dependencies
* *(deps)* Update sentry-javascript monorepo to v7.112.2
* *(deps)* Update dependency vue to v3.4.25
* *(deps)* Update dependency vitest to v1.5.1
* *(deps)* Update pnpm to v9.0.6
* *(deps)* Update dependency vitest to v1.5.2
* *(deps)* Update dependency dompurify to v3.1.1
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency dayjs to v1.11.11
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.4.26
* *(deps)* Update tiptap to v2.3.1
* *(deps)* Update dependency dompurify to v3.1.2
* *(deps)* Update dev-dependencies
* *(deps)* Update sentry-javascript monorepo to v7.113.0
* *(deps)* Update dependency vite to v5.2.11
* *(deps)* Update dev-dependencies
* *(deps)* Update module golang.org/x/oauth2 to v0.20.0
* *(deps)* Update module golang.org/x/sys to v0.20.0
* *(deps)* Update module golang.org/x/text to v0.15.0
* *(deps)* Update dev-dependencies
* *(deps)* Update module golang.org/x/term to v0.20.0
* *(deps)* Update module golang.org/x/image to v0.16.0
* *(deps)* Update pnpm to v9.1.0
* *(deps)* Update module golang.org/x/crypto to v0.23.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.4.27
* *(deps)* Update dependency node to v20.13.0
* *(deps)* Update dependency go to v1.22.3
* *(deps)* Update dev-dependencies
* *(deps)* Update sentry-javascript monorepo to v7.114.0
* *(deps)* Update tiptap to v2.3.2
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency node to v20.14.0 (#2334)
* *(deps)* Update dependency go to v1.22.4
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.0.8
* *(deps)* Update dependency dompurify to v3.1.5
* *(deps)* Update dependency vue-advanced-cropper to v2.8.9
* *(deps)* Update dependency vue-router to v4.3.3
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.4
* *(deps)* Update module github.com/ganigeorgiev/fexpr to v0.4.1
* *(deps)* Update module github.com/prometheus/client_golang to v1.19.1
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.5.3
* *(deps)* Update pnpm to v9.3.0
* *(deps)* Update dev-dependencies
* *(deps)* Update tiptap to v2.4.0
* *(deps)* Update vueuse to v10.10.1
* *(deps)* Update dependency @sentry/vue to v7.117.0
* *(deps)* Update dependency axios to v1.7.2
* *(deps)* Update module github.com/arran4/golang-ical to v0.3.0
* *(deps)* Update module github.com/hashicorp/go-version to v1.7.0
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.11.0
* *(deps)* Update module golang.org/x/oauth2 to v0.21.0
* *(deps)* Update module golang.org/x/sys to v0.21.0
* *(deps)* Update module github.com/spf13/viper to v1.19.0
* *(deps)* Update module golang.org/x/text to v0.16.0
* *(deps)* Update module golang.org/x/image to v0.17.0
* *(deps)* Update dependency @sentry/vue to v8
* *(deps)* Update module github.com/getsentry/sentry-go to v0.28.1
* *(deps)* Update dependency snake-case to v4
* *(deps)* Update flake
* *(deps)* Update dev-dependencies
* *(deps)* Update module golang.org/x/term to v0.21.0
* *(deps)* Update vueuse to v10.11.0
* *(deps)* Update dependency camel-case to v5
* *(deps)* Update dependency vue to v3.4.29
* *(deps)* Update module golang.org/x/crypto to v0.24.0
* *(deps)* Update module github.com/typesense/typesense-go to v1.1.0
* *(deps)* Update module github.com/yuin/goldmark to v1.7.2
* *(deps)* Update module github.com/spf13/cobra to v1.8.1
* *(deps)* Update pnpm to v9.4.0
* *(deps)* Update dev-dependencies
* *(deps)* Update goreleaser/nfpm docker tag to v2.37.1
* *(deps)* Update golangci-lint to 1.59.1
* *(deps)* Update module github.com/wneessen/go-mail to v0.4.1
* *(deps)* Update dependency @sentry/vue to v8.10.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency @types/node to v20.14.6
* *(deps)* Update dependency node to v20.15.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue-router to v4.4.0
* *(deps)* Update dependency @sentry/vue to v8.11.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency vue to v3.4.30
* *(deps)* Update module github.com/yuin/goldmark to v1.7.3
* *(deps)* Update dev-dependencies to v7.14.1
* *(deps)* Update dependency @sentry/vue to v8.12.0
* *(deps)* Update module github.com/yuin/goldmark to v1.7.4
* *(deps)* Update module golang.org/x/image to v0.18.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dependency caniuse-lite to v1.0.30001638
* *(deps)* Update module github.com/wneessen/go-mail to v0.4.2
* *(deps)* Update dependency vue to v3.4.31
* *(deps)* Update dependency @sentry/vue to v8.13.0
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies
* *(deps)* Update dev-dependencies

### Documentation

* *(filter)* Add filter query explanation* Mention installation of rpm packages ([eec53e8](eec53e8a5451143eefc53c861a26e601aed3e636))
* Add missing traefik label ([99856b2](99856b2031b8811ac08acfc773e1df294465cd9e))
* Add desktop packages ([1255bdc](1255bdc4abc57aa2a30eb6ced138a70ea94fcd08))
* Add healthcheck to docker compose examples ([001268a](001268a33eefa7dd2b14f401d6fb7bfbee04c21c))
* Fix healthcheck and mariadb password ([18374c2](18374c2e52a78d48698945981fb59ea3a86eff12))
* Fix database healthcheck command ([89e349f](89e349f2fd3c57674b3645ac682582b52e5c398f))
* Fix postgres example healthcheck ([7ae38c5](7ae38c5ac1e3eaa845753cfcbd2d06fd83418070))
* Remove outdated information ([5ab720d](5ab720d7093d14f1b57bf7317e16131e8ec766c0))
* Clarify public url usage in installation ([e532979](e532979101287eda13a479382432129bba85bf43))
* Mention how to support the project in readme ([4d11dd0](4d11dd0383ef4e4e0dc78d01eb24febee7661f96))
* Update publiccode.yml [skip ci] ([2e5c193](2e5c19352ec5abdf0c7281637066e96243f413ff))
* Update config docs ([09d4467](09d446765d9bb287084322b8a22977fe4355aaca))
* Add missing front matter ([6db8728](6db8728420296f2c76320b3efe71c38e848cefc9))
* Improve OpenID documentation (#2151) ([92d9c31](92d9c31101e5d3bc0d9d726c5075f0ca6b99f2d2))
* Clarify what to use for authurl ([6e52db7](6e52db76dcc020f4492731f1823bf7a94b4cb951))
* Add migrations setup doc (#2183) ([1d5517b](1d5517b53a4649bbe2e6aec8ae07687b0288cfd4))
* Fix broken link in migration docs (#2185) ([4b4a7f3](4b4a7f3c0afa2344e72e695918fdad20d97ddb2d))
* Add details about supported and required OIDC claims (#2201) ([be54a36](be54a361fd680e7bd63309db5338980badea86de))
* Add Korganizer to supported caldav clients ([e0417c8](e0417c8bdaa398f718f1f16522ff512276753201))
* Fix build-from-sources docs mistake (#2251) ([1adaa73](1adaa7314172e6c8dfa239a328c5899d58a842cf))
* Clarify transitioning from unstable to release ([0557d4b](0557d4b5bba1a111ed70a484f88cec1636e29371))
* Clarify automatic openid team creation ([4e49ec9](4e49ec9e16ba5176ce8596e88f96d4a8983922f9))
* Clarify vikunja cli usage in docker ([75fd17c](75fd17c7503b6a1189a3ede1c45be03a69b1fd72))
* Clarify version checkout when building from source ([73bf119](73bf119409acdd474999fe9a513691da61bbe429))
* Fix typo in README.md (#2271) ([aceaccb](aceaccbf117216a5127d88f78add575cd6ed6dcd))
* Clarify where to file issues ([8d1fc08](8d1fc08de628d721234cb22a230e04e3d037fb44))
* Remove superfluous yaml code block (#2342) ([8bc23b3](8bc23b3a54068da2d3cdd1aa7ace0d9e21bb72b4))
* Remove docs files ([7a29011](7a290116e86f73149f22a1443d4867a363c96580))

### Features

* *(FilterInput)* Use expandable
* *(XButton)* Merge script blocks
* *(api)* All usable routes behind authentication now have permissions
* *(api)* Add bulk endpoints to api tokens
* *(api tokens)* Add task attachment to api scopes
* *(auth)* Update team name in Vikunja when it was changed in the openid provider
* *(backgrounds)* Resize images to a maximum of 4K
* *(ci)* Rename unstable desktop packages
* *(ci)* Automatically create a gitea release when tagging
* *(components)* Align component name casing datemath (#2405)
* *(components)* Align component name casing ContentAuth
* *(components)* Align component name casing multiselect
* *(components)* Align component name casing apiconfig
* *(components)* Align component name casing CreateEdit
* *(components)* Align component name casing password
* *(components)* Align component name casing card
* *(components)* Align component name casing color-bubble
* *(components)* Align component name casing Error
* *(components)* Align component name casing Pagination
* *(components)* Align component name casing Dropdown
* *(components)* Align component name casing ContentLinkShare
* *(components)* Align component name casing Navigation
* *(components)* Align component name casing fancycheckbox
* *(components)* Align component name casing Legal
* *(components)* Align component name casing Loading
* *(components)* Align component name casing Message
* *(components)* Align component name casing NoAuthWrapper
* *(components)* Align component name casing Nothing
* *(components)* Align component name casing Button
* *(components)* Align component name casing Modal
* *(components)* Align component name casing Notification
* *(components)* Align component name casing Popup
* *(components)* Align component name casing Ready
* *(components)* Align component name casing Shortcut
* *(components)* Align component name casing Subscription
* *(components)* Align component name casing User
* *(components)* Align component name casing Notifications
* *(components)* Align component name casing FilterPopup
* *(components)* Align component name casing Filter
* *(components)* Align component name casing ViewEditForm
* *(components)* Align component name casing ProjectSettingsDropdown
* *(components)* Align component name casing QuickActions
* *(components)* Align component name casing LinkSharing
* *(components)* Align component name casing UserTeam
* *(components)* Align component name casing AssigneeList
* *(components)* Align component name casing Attachments
* *(components)* Align component name casing ChecklistSummary
* *(components)* Align component name casing Comments
* *(components)* Align component name casing CreatedUpdated
* *(components)* Align component name casing DateTableCell
* *(components)* Align component name casing DeferTask
* *(components)* Align component name casing Description
* *(components)* Align component name casing EditAssignees
* *(components)* Align component name casing EditLabels
* *(components)* Align component name casing FilePreview
* *(components)* Align component name casing Heading
* *(components)* Align component name casing KanbanCard
* *(components)* Align component name casing Label
* *(components)* Align component name casing Labels
* *(components)* Align component name casing PercentDoneSelect
* *(components)* Align component name casing PriorityLabel
* *(components)* Align component name casing PrioritySelect
* *(components)* Align component name casing ProjectSearch
* *(components)* Align component name casing QuickAddMagic
* *(components)* Align component name casing RelatedTasks
* *(components)* Align component name casing ReminderDetail
* *(components)* Align component name casing ReminderPeriod
* *(components)* Align component name casing Reminders
* *(components)* Align component name casing RepeatAfter
* *(components)* Align component name casing SingleTaskInlineReadonly
* *(components)* Align component name casing SingleTaskInProject
* *(components)* Align component name casing AddTask
* *(components)* Align component name casing ProjectSettings
* *(docker)* Use scratch as base image
	- **BREAKING**: use scratch as base image
* *(editor)* Checklist visual improvements (#2264)
* *(editor)* Add hotkeys to quickly edit and discard (#2265)
* *(filter)* More tests
* *(filter)* Nesting
* *(filter)* Migrate existing saved filters
* *(filter)* Add better error message when passing an invalid filter expression
* *(filter)* Add in keyword
* *(filter)* Add basic highlighting filter query component
* *(filter)* Add auto resize for filter query input
* *(filter)* Add autocompletion poc for labels
* *(filter)* Make the autocomplete look pretty
* *(filter)* Add actual label search when autocompleting
* *(filter)* Autocomplete for assignees
* *(filter)* Autocomplete for projects
* *(filter)* Emit filter query
* *(filter)* Remove now unused code
* *(filter)* Add button to show filter results
* *(filter)* Resolve labels and projects to ids before filtering
* *(filter)* Resolve label and project ids back to titles when loading a filter
* *(filter)* Fall back to simple search when filter query does not contain any filter inputs
* *(filter)* Make filter input label configurable
* *(filter)* Add unique id to filter input
* *(filters)* Very basic filter parsing
* *(filters)* Basic text filter works now
* *(filters)* Make new filter syntax work with Typesense
* *(filters)* Parse date properties to enable datepicker button
* *(filters)* Make date values in filter query editable
* *(filters)* Add date values
* *(filters)* Show user name and avatar for assignee filters
* *(filters)* Add basic autocomplete component
* *(filters)* Highlight label colors in filter
* *(filters)* Query-based filter logic (#2177)
* *(filters)* Pass timezone down when filtering with relative date math
* *(filters)* Make clear filters button less obvious
* *(i18n)* Add pt-br as selectable language in the frontend
* *(i18n)* Add Croatian to selectable languages
* *(i18n)* Add Ukrainian for language selection in UI
* *(kanban)* Debounce bucket limit setting
* *(kanban)* Do not remove focus from the input after creating a new bucket
* *(kanban)* Set task position to 0 (top) when it is moved into the done bucket automatically after marking it done
* *(migration)* Notify the user when a migration failed
* *(migration)* Trello organization based migration (#2211)
* *(migration)* Include non upload attachments from Trello (#2261)
* *(navigation)* Persist project open state in navigation
* *(registration)* Improve username and password validation
* *(subscription)* Use a recursive cte to fetch subscriptions of parent projects
* *(task)* Show attachment preview for image attachments (#2266)
* *(tasks)* Make done at column available for selection in table view
* *(tasks)* Expand subtasks (#2345)
* *(tasks)* Add tests for moving a task out of the done bucket
* *(teams)* Add public flags to teams to allow easier sharing with other teams (#2179)
* *(typesense)* Move partial reindex to a flag instead of a separate command
* *(views)* Add new model and migration
* *(views)* Add crud handlers and routes for views
* *(views)* Add new default views for filters
* *(views)* Return views with their projects
* *(views)* Create default 4 default view for projects
* *(views)* Return tasks in a view
* *(views)* Create default views when creating a filter
* *(views)* Do not override filters in view
* *(views)* Use project id when fetching views
* *(views)* Add bucket configuration mode
* *(views)* (un)marshal custom project view mode types
* *(views)* Return tasks in buckets by view
	- **BREAKING**: tasks in their bucket are now only retrievable via their view. The /project/:id/buckets endpoint now only returns the buckets for that project, which is more in line with the other endpoints
* *(views)* Move task position handling to its own crud entity
	- **BREAKING**: the position of tasks now can't be updated anymore via the task update endpoint. Instead, there is a new endpoint which takes the project view into account as well.
* *(views)* Sort tasks by their position relative to the view they're in
* *(views)* Decouple buckets from projects
* *(views)* Decouple bucket CRUD from projects
	- **BREAKING**: decouple bucket CRUD from projects
* *(views)* Move done and default bucket setting to view
	- **BREAKING**: move done and default bucket setting to view
* *(views)* Decouple bucket <-> task relationship
	- **BREAKING**: decouple bucket <-> task relationship
* *(views)* Make updating a bucket work again
	- **BREAKING**: make updating a bucket work again
* *(views)* Only update the bucket when necessary
* *(views)* Recalculate all positions when updating
* *(views)* Set default position
* *(views)* Save position in Typesense
* *(views)* Save view and position in Typesense
* *(views)* Sort by position
* *(views)* Fetch tasks via view context when accessing them through views
* *(views)* Generate swagger docs
* *(views)* Save task position
* *(views)* Return position when retrieving tasks
* *(views)* Save task position in list view
* *(views)* Load views when navigating with link share
* *(views)* Create task bucket relation when creating a new bucket
* *(views)* Show tasks on kanban board in saved filter
* *(views)* Crud in frontend
* *(views)* Hide view switcher when there is only one view
* *(views)* Lint
* *(views)* Allow reordering views
* *(views)* Add filter syntax docs to filter input in views* Allow using sqlite in memory database ([2dab2cc](2dab2ccedde96b2363e69ed14d026922c8883705))
* *(other)* Enter edit mode when double clicking
* Run frontend tests with api build from the same branch (#2137) ([5d127c2](5d127c28973fa58dfd97db055dcd215c4c9e30ed))
* Fetch all projects with a recursive cte instead of recursive query ([6b1e674](6b1e67485bda84e9229fc57bac3782aa598240ef))
* Assign users to teams via OIDC claims (#1393) ([ed4da96](ed4da96ab15fe11ced9383f7e7a25329207472ab))
* Nest api token permissions under their parents ([67f5551](67f55510bf70afbd0c82477004428549dfc35df9))
* Emoji reactions for tasks and comments (#2196) ([a5c51d4](a5c51d4b1ebf0a6bde33c0004c00eca5e0321038))
* Decouple views from projects (#2217) ([7230db1](7230db160355c6b67c3586bf7bf6da57444c76cb))
* New login image ([2d084c0](2d084c091ef759964ad31b19fc4bc7ac17b12d60))
* Do not save language on the server when in demo mode ([e1dcf2e](e1dcf2e8591c3a7482ba35b243ef1b2c88505420))
* Default view setting (#2306) ([aac01c7](aac01c7a35836421c17882b4f77334fc14bfeaec))
* Add pluralization rules for Russian (#2344) ([73780e4](73780e4b5007d3dfbd3b4f92d9cb1c38d603fe27))
* Update pnpm (#2355) ([50cf952](50cf952b011d97c792fe296b4b54888c13555e2e))
* Remove polyfills ([19a7605](19a760506cdd19eb465a202d2d4cb149e0ef4da7))
* Update packages (#2367) ([0523350](0523350f395067ca26ebd4cd920ec9e12d10f53b))
* Migrate to unplugin-inject-preload (#2357) ([50d6987](50d698794b1f4f9c55d7f9f00a80a87fe56ae400))
* Improve types (#2368) ([bc897a4](bc897a45037e1834adefba56bab229cf03238f57))
* Reduce eslint warnings (#2396) ([2004d12](2004d129c39b9d84abf79806822a1dbfb451eca5))
* Align sort icon color ([0061ec0](0061ec03f57b10ec83970c46f79d8e9b247e4d1a))
* Improve shortcut types ([6c113ea](6c113eaca1add681b8bcad74dbb4a537f29458e8))
* Improve popup ([92f2e0e](92f2e0e214e7d611820354e107ba6411e549d959))
* Improve user component ([fe21a2c](fe21a2c3daf193ac0381d6c84dd271cac835a8e2))
* Use withDefaults and defineOptions in Modal ([b1a8bbe](b1a8bbe760026d135baf8a84b054bfdde4381660))
* Improve subscription ([341b8d2](341b8d20450a339fc31f916e565084941821eb61))
* Eslint enforce vue/component-name-in-template-casing ([23707fc](23707fc493b0a335b0ddb4d3737b9be67fc0242d))
* Switch to change-case lib ([1268145](1268145f713dcb8b94bde5462382366c3913a623))
* Use withDefaults in CreateEdit ([5e4b9e3](5e4b9e38a64a73b44e9d4c5dc80931898b39e63f))
* Add default to custom transition ([1977a7b](1977a7bee0837b3c3c8b89055cebb255fcc16708))
* Camelcase global components ([f361158](f36115871c52ed6a9b733df06f530968cea94251))
* Add root tsconfig ([4546bd6](4546bd6986e360edc8eb222ad7ed28a8e8e58d5d))
* Set add tsconfigRootDir option ([9b43c13](9b43c130616ac1e08fc74bdda4b9d6e1e377c15d))
* Improve message types ([4c5bb3f](4c5bb3f114084b2ab14ef06da1893e5d1f92b4e2))
* Improve gantt filter label ([66be016](66be016a7f3737e6b8130a18464950cb38b96727))
* Use withDefaults for BaseCheckbox ([94a907b](94a907b009b2b78c6a1942380ab7f4e3cf9090a5))
* Remove props destructuring ProjectsNavigationItem ([4bd9c79](4bd9c79912dea02a2766134ad763e48106784e7d))
* Use defineOptions for Loadings.vue ([ff2644d](ff2644d1c516c31b3a90c95f3b71d25394ae2c13))
* Use withDefaults for ProjectSearch ([bd32f7a](bd32f7aef58fddedd7cffb864719c51038f94ea3))
* Remove props destructuring from SingleTaskInlineReadonly ([7c9f0b8](7c9f0b8ada6aeb3a06e5a7a6ccc754cffbe13f0b))
* Use withDefaults for Card ([5b0ce4e](5b0ce4e01c98feff5636a0fbad1b5c6457b31493))
* Use defineProps types for ProjectSettingsDropdown ([9e266f1](9e266f1e36dc1dab7ecab684f15177378bbb888b))
* Use defineProps types for ChecklistSummary ([1dbd8b6](1dbd8b6c3748fe4684f8ed716fb5e51f47e0108c))
* Use withDefaults for Labels ([dea0510](dea051010d724614a7f5568d0645397ffc3f431f))
* Use defineProps types in CreatedUpdated ([c81649c](c81649c139b310e31206d62aef7c2c24d7dab788))
* Use withDefaults for Done ([01a4ad9](01a4ad99ab5234530fdf15f8982f201f81992fad))
* Add getter support to useProjectBackground ([914fe09](914fe092e5858fdaaa7002b70b6e91f7c0143be3))
* Improve ProjectSettingsEdit reactivity ([fb449d7](fb449d7b29de9b5281368beab6f12d57b7f74901))
* Remove props destructuring EditorToolbar ([516f507](516f507ac42ec831189cd5b367ccd22c676401ae))
* Remove props destructuring from ProjectCard ([8a2c74a](8a2c74a702492d496d331f3bb8f9e2e1161667d4))
* Use withDefaults for AddTask ([7db9e64](7db9e64053d27de408a307637986e41ed6359508))


### Miscellaneous Tasks

* *(auth)* Refactor openid team creation
* *(auth)* Add oidc suffix to openid team name in db
* *(auth)* Refactor removing empty openid teams to cron job
* *(auth)* Show registration disabled message when registration is disabled
* *(desktop)* Switch from yarn to pnpm
* *(desktop)* Only build zip in ci to speed up smoke test builds
* *(dev)* Move nix flake to top level, add api tooling
* *(filter)* Cleanup
* *(filters)* Cleanup old variables
* *(filters)* Add histoire story file
* *(filters)* Copy datepicker
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Remove "new" from creation strings
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(i18n)* Update translations via Crowdin
* *(magefile)* Add aliases for lint
* *(mail)* Update logger to new interface
* *(views)* Add fixme
* *(views)* Remove old view routes
* *(views)* Use view id instead of passing whole view object
* *(views)* Move actual project views into their own folder* Don't send http errors with a status < 500 to sentry ([d4a3892](d4a389279c24dfdd860a0a90af5778bde64cb66c))
* Add publiccode.yml ([837360f](837360f1226bd63234eb8b0a51465ff68c180863))
* Remove unused docker entrypoint script ([f18cde2](f18cde269b8b2beaa99645517bf18b7ec550a62f))
* Update lockfile ([3548709](35487093c6ac7372f1a37195a0233f0d1b9c5016))
* Format ([356399f](356399f8539da43cedf085a7917a40705f9d2d09))
* Generate swagger docs ([32e1a20](32e1a2018a9607e13efbd55a91b463e041c65520))
* Cleanup leftover console.log ([cf6b476](cf6b476b7d750265026fde462128eb65a8cbff78))
* Remove old saved views migration ([337d289](337d289a396cea592e25f6118fea4e91df53e0cc))
* Do not import message dynamically ([6ad83c0](6ad83c06858bf7c1e115d82dd69f538418026738))
* UseDefineOptions for inheritAttrs in Error.vue ([2d358a5](2d358a57cc23ed0f188fe418de4cdc4a4fc4ecc7))

### Other

* *(other)* Cancel current edits and exit edit mode with escape
* *(other)* Add discardShortcutEnabled setting to opt into this feature
* *(other)* Use if to conditionally add escape hotkey
* *(other)* Merge import
* *(other)* Rename discardShortcutEnabled to enableDiscardShortcut
* *(other)* Rename discardShortcutEnabled to enableDiscardShortcut
* *(other)* Proof of concept for image preview
* *(other)* Extract img to FilePreview component
* *(other)* Replace table with grid
* *(other)* Adjust file preview style
* *(other)* Replace px with rem
* *(other)* Move object-fit to styles
* *(other)* Rename grid-item class to attachment
* *(other)* Attempt to fix attachment verification
* *(other)* Change attachment div to button
* *(other)* Fix test again
* *(other)* Add width: 100%
* *(other)* File name and cover label styling improvement
* *(other)* Add file image as fallback preview
* *(other)* Replace cover text links with icons
* *(other)* Only allow cover if a preview is available
* *(other)* Make fallback icon grey
* *(other)* Use file fallback icon
* *(other)* Add cover tooltips
* *(other)* Improve preview spacing
* *(other)* Set attachment width to 100%
* *(other)* [skip ci] Updated swagger docs

## [0.23.0] - 2024-02-10

### Bug Fixes

* *(assignees)* Use correct amount of spacing in assignee selection
* *(ci)* cd to frontend in frontend pipelines
* *(ci)* Deploy packages into the correct directory
* *(ci)* Swagger docs generate should use the correct url
* *(ci)* Typo
* *(ci)* Update shasum
* *(docs)* Old install pages redirect
* *(editor)* Don't set editor content initially
* *(export)* Don't crash when an exported file does not exist
* *(filters)* Add explicit check for string slice filter
* *(gantt)* Correctly import languages from dayjs
* *(kanban)* Assignee spacing
* *(kanban)* Bottom spacing of labels
* *(notifications)* Mark all notifications as read in ui directly when marking as read on the server
* *(progress)* Cleanup unused css
* *(progress)* Less rounding
* *(reminders)* Set reminder date on datepicker when editing a reminder
* *(task)* Make sure the drag handle is shown as intended
* *(task)* Move cover image setter to store
* *(task)* Remove default task color
* *(tasks)* Check for cycles during creation of task relations and prevent them
* *(tasks)* Show any errors happening during task load
* *(tests)* Adjust gantt rows identifier
* *(webhook)* Fetch all event details before sending the webhook

### Features
 
* Merge API, Frontend and Desktop repos
* *(ci)* Combine api and frontend drone configs
* *(ci)* Merge desktop ci config
* *(ci)* Save .tags file to generate release tags
* *(ci)* Run desktop build without waiting on the frontend when not doing release builds
* *(ci)* Run desktop pipeline only on PRs
* *(editor)* Use primary color for currently selected node
* *(filters)* Log type if unknown filter type
* *(progress)* Move customizations into progress bar component

### Dependencies

* *(deps)* Update dependency @4tw/cypress-drag-drop to v1.8.1 (#693)
* *(deps)* Update dependency @fortawesome/vue-fontawesome to v3.0.6
* *(deps)* Update dependency @kyvg/vue3-notification to v3.1.4
* *(deps)* Update dependency @types/node to v20.11.10
* *(deps)* Update dependency autoprefixer to v10.3.3 (#684)
* *(deps)* Update dependency autoprefixer to v10.3.4 (#697)
* *(deps)* Update dependency axios to v0.21.2 (#698)
* *(deps)* Update dependency axios to v0.21.3 (#700)
* *(deps)* Update dependency cypress to v8.3.1 (#689)
* *(deps)* Update dependency electron to v28.2.1 (#186)
* *(deps)* Update dependency electron to v28.2.2 (#187)
* *(deps)* Update dependency esbuild to v0.12.23 (#683)
* *(deps)* Update dependency esbuild to v0.12.24 (#688)
* *(deps)* Update dependency esbuild to v0.12.25 (#696)
* *(deps)* Update dependency esbuild to v0.14.53 (#2217)
* *(deps)* Update dependency eslint-plugin-vue to v7.17.0 (#686)
* *(deps)* Update dependency floating-vue to v5.2.1
* *(deps)* Update dependency floating-vue to v5.2.2
* *(deps)* Update dependency jest to v27.1.0 (#687)
* *(deps)* Update dependency marked to v3.0.1 (#677)
* *(deps)* Update dependency marked to v3.0.2 (#682)
* *(deps)* Update dependency postcss to v8.4.19 (#2673)
* *(deps)* Update dependency sass to v1.38.1 (#679)
* *(deps)* Update dependency sass to v1.38.2 (#690)
* *(deps)* Update dependency sass to v1.39.0 (#695)
* *(deps)* Update dependency typescript to v4.4.2 (#685)
* *(deps)* Update dependency ufo to v1.4.0
* *(deps)* Update dependency vite to v2.5.1 (#680)
* *(deps)* Update dependency vite to v2.5.2 (#692)
* *(deps)* Update dependency vite to v2.5.3 (#694)
* *(deps)* Update dependency vite-plugin-pwa to v0.11.2 (#681)
* *(deps)* Update dependency vue to v3.2.45
* *(deps)* Update dependency vue-i18n to v9.9.1
* *(deps)* Update goreleaser/nfpm docker tag to v2.35.3 (#1692)
* *(deps)* Update module github.com/arran4/golang-ical to v0.2.4
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.21
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.22
* *(deps)* Update module github.com/swaggo/swag to v1.16.3
* *(deps)* Update module github.com/yuin/goldmark to v1.7.0
* *(deps)* Update pnpm to v8.15.0
* *(deps)* Update pnpm to v8.15.1
* *(deps)* Update sentry-javascript monorepo to v7.100.1
* *(deps)* Update sentry-javascript monorepo to v7.17.2 (#2587)
* *(deps)* Update sentry-javascript monorepo to v7.19.0 (#2670)
* *(deps)* Update sentry-javascript monorepo to v7.99.0
* *(deps)* Update src.techknowlogick.com/xgo digest to 45b9ea6
* *(deps)* Update src.techknowlogick.com/xgo digest to 5aae655
* *(deps)* Update tiptap to v2.2.0
* *(deps)* Update tiptap to v2.2.1
* *(deps)* Update typescript-eslint monorepo to v4.29.3 (#676)
* *(deps)* Update typescript-eslint monorepo to v4.30.0 (#691)

### Miscellaneous Tasks

* *(Expandable)* Spelling ⛈
* *(deps)* Move renovate config
* *(deps)* Remove redundant renovate config
* *(quick actions)* Format

## [0.22.1] - 2024-01-28

### Bug Fixes

* *(api)* Make sure permission to read all tasks work for reading all tasks per project
* *(assignees)* Improve wording for assignee emails
* *(assignees)* Prevent double notifications for assignees
* *(assignees)* Subscribe assigned users directly to the task, not async
* *(assignees)* Make sure task assignee created event contains the full task
* *(auth)* Don't reset user settings when updating name or email from external auth provider
* *(migration)* Ignore tasks with empty titles
* *(openid)* Use the calculated redirect url when authenticating with openid providers
* *(projects)* Don't remove parent project id if the parent project is available in the same run
* *(relations)* Don't allow creating relations which already exist
* *(subscriptions)* Don't crash when a project is already deleted
* *(task)* Delete the task after all related attributes to prevent task not found errors
* *(typesense)* Update tasks in Typesense directly when the change happened
* *(user)* Make disable command actually work
* *(webhooks)* Make sure all events with tasks have the full task* Create webhooks table for fresh installation ([09696ae](09696aec1bea647a5bfc7be16b31054626d721e4))
* Lint ([2c84688](2c84688a4013a816eca02caabba8c634a03d3d57))
* Convert everything which looks like an url to a <a href html element ([27a5f68](27a5f6862b1748ec10ca9282e0fe1a64f9ccf910))
* Update function signatures ([4d48d81](4d48d814c95244f21454219c1004b6298744e076))
* Tests ([1630e4f](1630e4fc08bc5fccff191a6cc4afe936543635d8))
* Lint ([30a2dcd](30a2dcd04c8379291a2ae5068ec0cab07bc9a7fb))

### Dependencies

* *(deps)* Update dessant/repo-lockdown action to v4
* *(deps)* Update alpine docker tag to v3.19
* *(deps)* Update module github.com/arran4/golang-ical to v0.2.3 (#1669)
* *(deps)* Update module github.com/labstack/gommon to v0.4.2
* *(deps)* Update module xorm.io/xorm to v1.3.6
* *(deps)* Update module golang.org/x/term to v0.16.0
* *(deps)* Update module golang.org/x/image to v0.15.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.18.0
* *(deps)* Update module github.com/typesense/typesense-go to v1
* *(deps)* Update module golang.org/x/oauth2 to v0.16.0
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.4.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.26.0
* *(deps)* Update goreleaser/nfpm docker tag to v2.35.2
* *(deps)* Update module github.com/labstack/echo/v4 to v4.11.4
* *(deps)* Update module golang.org/x/sync to v0.6.0
* *(deps)* Update module xorm.io/xorm to v1.3.7
* *(deps)* Update module github.com/google/uuid to v1.6.0
* *(deps)* Update src.techknowlogick.com/xgo digest to 77ac23f
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.20

### Features

* *(reminders)* Persist reminders in the db

### Miscellaneous Tasks

* Check if import zip contains a VERSION file ([ec6e3e9](ec6e3e99e0d6f2d8a9c889c7261e0d16b4ebea7d))
* Rename function ([0d24ba1](0d24ba12bb85078afd8c821bae61926fd81f163e))

## [0.22.0] - 2023-12-19

### Bug Fixes

* *(api tokens)* Make sure read one routes show up in routes endpoint
* *(api tokens)* Test
* *(api tokens)* Lint
* *(api tokens)* Make sure task create routes are available to use with the api
  - **BREAKING**: The api route to create a new task is now /projects/:project/tasks instead of /projects/:project
* *(build)* Don't run go mod commands when generating swagger docs
* *(build)* Don't generate swagger files when building
* *(build)* Don't require swagger to build
* *(build)* Don't remove swagger files when running build:clean step
* *(caldav)* Check for related tasks synced back from a caldav client
* *(caldav)* Do not update dates of tasks when repositioning them (#1605)
* *(ci)* Don't generate swagger docs in ci
* *(ci)* Use the same go image for everything
* *(ci)* Don't try to install when linting
* *(cmd)* Do not initialize async operations when running certain cli commands
* *(comments)* Make sure comment sort order is stable
* *(docs)* Add empty swagger file so that the package exists
* *(docs)* Remove duplicate paths (params) in swagger docs
* *(files)* Keyvalue init in tests
* *(filter)* Assignee search by partial username test
* *(filters)* Make "in" filter comparator work with Typesense
* *(import)* Don't fail when importing from dev exports
* *(import)* Ignore duplicate project identifier
* *(import)* Resolve task relations by old task ids
* *(import)* Correctly set child project relations
* *(import)* Create related tasks without an id
* *(import)* Make sure importing works if parent / child projects are created in a different order
* *(kanban)* Don't prevent setting a different bucket as done bucket
* *(kanban)* Create missing kanban buckets (#1601)
* *(kanban)* Filter for tasks in buckets by assignee should not modify the filter directly
* *(labels)* Make sure labels of shared sub projects are usable
* *(migration)* Use string for todoist project note id
* *(migration)* Make sub project hierarchy work when importing from other services
* *(openid)* Make sure usernames with spaces work
* *(project)* Duplicating a project should not create two backlog buckets
* *(project background)* Add more checks for whether a background file exists when duplicating or deleting a project
* *(projects)* Save done and default bucket when updating project
* *(projects)* Don't limit results to top-level projects when searching
* *(projects)* Don't return child projects multiple times
* *(projects)* Correctly set project's archived state if their parent was archived
* *(projects)* Delete child projects when deleting a project
* *(reminders)* Make sure reminders are only sent once per user
* *(swagger)* Add generated swagger docs to repo
* *(task)* Remove task relation in the other direction as well
* *(test)* Don't check for error
* *(tests)* Use string IDs in Todoist test
* *(tests)* Remove duplicate projects from assertions
* *(tests)* Pass the map
* *(typesense)* Upsert one document at a time
* *(typesense)* Add more error logging
* *(typesense)* Add more error logging
* *(typesense)* Pass the correct user when fetching task comments
* *(typesense)* Upsert all documents at once
* *(typesense)* Explicitly create typesense sync table
* *(typesense)* Don't try to index tasks if there are none
* *(typesense)* Add typesense sync to initial structs
* *(typesense)* Make sure searching works when no task has a comment at index time
* *(typesense)* Getting all data from typesense
* *(typesense)* Correctly convert date values for typesense
* *(user)* Don't crash when attempting to change a user's password
* *(user)* Allow deleting a user if they have a default project
* *(user)* Don't prevent deleting a user if their default project was shared
* *(user)* Allow openid users to request their deletion
* *(webhooks)* Routes should use the common schema used for other routes already
* *(webhooks)* Don't send the proxy auth header to the webhook target
* *(webhooks)* Lint
* *(webhooks)* Lint
* *(webhooks)* Add created by user object when creating a webhook
* *(webhooks)* Send application/json header* Typo ([49d8713](49d87133885b4fa660c300fc38768bd91f56340e))
* Lint ([29317b9](29317b980e68b7e10b127e7e93afff1dd56ace3e))
* Order by clause in task comments ([5811d2a](5811d2a13b5a1017cdd0b393599ffe01db95e836))
* Lint ([e4c7112](e4c71123ef91480d41284288bee38939cd17ae39))
* Validate usernames on registration ([11810c9](11810c9b3e1a4bb4c5fc1f4a3ac44e8552f6a937))
* Lint ([d6db498](d6db49885383ed3e4f98acf649dc302ed1411ccd))
* Lint ([b8e73f4](b8e73f4fa5821ce07b42667cf84c1ff9b87e0888))
* Lint ([424bf76](424bf7647baa34e0fa594c2c36eec542ebea531b))
* Lint ([e34f503](e34f503674c2aab06c7215cba9e2133037e96b6a))
* Lint ([56625b0](56625b0b90d659bd49fc95749691d0100e964dcd))
* Properly tag bucket-related operations ([a375223](a3752238729d50b38a5cf0b811e050c3d9f8985f))
* Lint ([6ef1bc3](6ef1bc3944980588238fb44295b520695a4ed19a))


### Dependencies

* *(deps)* Update module github.com/wneessen/go-mail to v0.4.0
* *(deps)* Update src.techknowlogick.com/xgo digest to 617d3b6
* *(deps)* Update module github.com/iancoleman/strcase to v0.3.0
* *(deps)* Update module github.com/labstack/echo/v4 to v4.11.0
* *(deps)* Update module github.com/labstack/echo/v4 to v4.11.1
* *(deps)* Update module xorm.io/builder to v0.3.13
* *(deps)* Update module golang.org/x/image to v0.11.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.23.0
* *(deps)* Update module github.com/arran4/golang-ical to v0.1.0
* *(deps)* Update src.techknowlogick.com/xgo digest to 1510ee0
* *(deps)* Update module github.com/yuin/goldmark to v1.5.6
* *(deps)* Update module xorm.io/xorm to v1.3.3
* *(deps)* Update module github.com/jinzhu/copier to v0.4.0
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.2.1
* *(deps)* Update module github.com/threedotslabs/watermill to v1.3.5
* *(deps)* Update module golang.org/x/oauth2 to v0.13.0
* *(deps)* Update lockfile
* *(deps)* Update lockfile
* *(deps)* Update github.com/dustinkirkland/golang-petname digest to 6a283f1
* *(deps)* Update module github.com/prometheus/client_golang to v1.17.0
* *(deps)* Update src.techknowlogick.com/xgo digest to 6fc6b16
* *(deps)* Update module github.com/getsentry/sentry-go to v0.25.0
* *(deps)* Update lockfile
* *(deps)* Update module github.com/spf13/viper to v1.17.0
* *(deps)* Update module github.com/spf13/afero to v1.10.0
* *(deps)* Update lockfile
* *(deps)* Update module github.com/swaggo/swag to v1.16.2
* *(deps)* Update module golang.org/x/image to v0.13.0
* *(deps)* Update module golang.org/x/sync to v0.4.0
* *(deps)* Update module github.com/labstack/echo/v4 to v4.11.2
* *(deps)* Update lockfile
* *(deps)* Update postgres docker tag to v16 (#1618)
* *(deps)* Update goreleaser/nfpm docker tag to v2.33.1 (#1560)
* *(deps)* Update mariadb docker tag to v11 (#1544)
* *(deps)* Update xgo to go 1.21
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.3
* *(deps)* Update lockfile
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.7.0
* *(deps)* Update src.techknowlogick.com/xgo digest to ecfba3d
* *(deps)* Update lockfile
* *(deps)* Update module src.techknowlogick.com/xormigrate to v1.6.0 (#1627)
* *(deps)* Update module github.com/google/uuid to v1.4.0
* *(deps)* Update module src.techknowlogick.com/xormigrate to v1.7.0
* *(deps)* Update lockfile
* *(deps)* Update module xorm.io/xorm to v1.3.4 (#1630)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.3.0
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.18
* *(deps)* Update module golang.org/x/sync to v0.5.0
* *(deps)* Update module golang.org/x/sys to v0.14.0
* *(deps)* Update module github.com/spf13/cobra to v1.8.0
* *(deps)* Update module src.techknowlogick.com/xormigrate to v1.7.1
* *(deps)* Update module github.com/yuin/goldmark to v1.6.0
* *(deps)* Update lockfile
* *(deps)* Update github.com/go-jose/go-jose/v3
* *(deps)* Update module golang.org/x/text to v0.14.0
* *(deps)* Update module golang.org/x/oauth2 to v0.15.0
* *(deps)* Update module golang.org/x/crypto to v0.17.0
* *(deps)* Update module golang.org/x/term to v0.15.0
* *(deps)* Update module golang.org/x/image to v0.14.0
* *(deps)* Update module github.com/golang-jwt/jwt/v5 to v5.2.0
* *(deps)* Update src.techknowlogick.com/xgo digest to c7ed783
* *(deps)* Update module github.com/labstack/echo/v4 to v4.11.3
* *(deps)* Update golangci/golangci-lint docker tag to v1.55.2
* *(deps)* Update goreleaser/nfpm docker tag to v2.34.0
* *(deps)* Update lockfile
* *(deps)* Update golangci-lint rules
* *(deps)* Update sqlite bindings
* *(deps)* Update deps

### Documentation

* *(webhooks)* Add general docs about webhooks
* *(webhooks)* Add swagger docs for all webhook endpoints* Add Caddyfile to reverse proxies setup (#1580) ([665c046](665c04671739fd08e5b24e59749707ce5de83daa))
* *(webhooks)* Add webhook config to sample config
* Add Authentik example config (#1660) ([4615b4d](4615b4dbfbbf8514d9c41176e6e68a8ba3a453ce))
* Add config guide for NGINX Proxy Manager ([a1d0541](a1d0541a7a6926127ba0bac4df03ce62b74f0c84))
* Add n8n docs ([6a7aec2](6a7aec2e9ded619b074ef27f360c96c313e4449c))
* Add typesense setup ([70d1903](70d1903dcac67e33bdfdf54d0ba561af76dbf927))
* Clarify minimum required go version ([a2925cf](a2925cf55bee4c71ac5be1bad66cb3ec2230056d))
* Clarify required language code ([e1525fc](e1525fca6eb5af17afa332d2c76a37b288673c5b))
* Fix typo ([db0153a](db0153a7213a9b0bbafb43bc2762e2060f1ec9d1))


### Features

* *(api tokens)* Add api token struct and migration
* *(api tokens)* Add crud routes to manage api tokens
* *(api tokens)* Add tests
* *(api tokens)* Better error message for invalid tokens
* *(api tokens)* Check for expiry date
* *(api tokens)* Check for scopes
* *(api tokens)* Check if a provided token matched a hashed on in the database
* *(api tokens)* Check permissions when saving
* *(api tokens)* Move token validation middleware to new function
* *(api tokens)* Properly hash tokens
* *(api)* Enable notifications for api token routes
* *(caldav)* Add support for subtasks (i.e. `RELATED-TO` property) in CalDAV (#1634)
* *(cli)* Added --confirm/-c argument when deleting users to bypass prompt (#86)
* *(docs)* Update sample config and docs about Typesense config
* *(metrics)* Add active link share logins
* *(metrics)* Add total number of attachments metric
* *(metrics)* Add total number of files metric
* *(migration)* Migration from other services now happens in the background
* *(notifications)* Add endpoint to mark all notifications as read
* *(notify)* Don't notify disabled users
* *(reminders)* Include project in reminder notification
* *(tasks)* Add periodic resync of updated tasks to Typesense
* *(tasks)* Add searching via typesense
* *(tasks)* Add typesense indexing
* *(tasks)* Allow filtering for reminders, assignees and labels with Typesense
* *(tasks)* Find tasks by their identifier when searching with Typesense
* *(tasks)* Make sorting and filtering work with Typesense
* *(tasks)* Remove deleted tasks from Typesense
* *(typesense)* Add new tasks to typesense directly when they are created
* *(webhooks)* Add basic crud actions for webhooks
* *(webhooks)* Add basic sending of webhooks
* *(webhooks)* Add created by user object when returning all webhooks
* *(webhooks)* Add event listener to send webhook payload
* *(webhooks)* Add filter based on project id
* *(webhooks)* Add hmac signing
* *(webhooks)* Add index on project id
* *(webhooks)* Add route to get all available webhook events
* *(webhooks)* Add routes
* *(webhooks)* Add setting to enable webhooks
* *(webhooks)* Add support for webhook proxy
* *(webhooks)* Add timeout config option
* *(webhooks)* Expose whether webhooks are enabled
* *(webhooks)* Prevent link shares from managing webhooks
* *(webhooks)* Register task and project events as webhook
* *(webhooks)* Set user agent header to Vikunja
* *(webhooks)* Validate events and target url* Search improvements (#1598) ([6f825fa](6f825fa4133a3200dab8a46faa2932cf5633263c))
* Accept hex values which start with a # ([a1ea77f](a1ea77f7519efe7696bce018814071cbabaaa62c))
* Add demo mode flag ([97b5cd3](97b5cd306f44a23d5f8923b1cf750533c1ca3e10))
* Add setting for default bucket ([b99b323](b99b323c4c5a003c5b34e0196da566816469c608))
* Add very basic bruno collection ([7eb59f5](7eb59f577c32791af77770e5c4ca2e1d7c01ee04))
* Api tokens ([60cd125](60cd1250a0431f33748f83da3256f19ee8144dde))
* Convert all markdown content to html (#1625) ([8a4856a](8a4856ad8747dd590f61e80212f77fb6e41cfb4b))
* Endpoint to get all token routes ([1ca93a6](1ca93a678e6d931aa3afb3aaa654763ee8304d3b))
* Make default bucket configurable ([60bd5c8](60bd5c8a79af18b09cb87c650436d0eff771d670))
* Make unauthenticated user routes rate limit configurable ([c6c465c](c6c465c273037fd2c1f02360e647366834ab0cde))
* Move done bucket setting to project ([bbbb45d](bbbb45d22461ed88d744cc1d66f74a743a51b843))
* Webhooks (#1624) ([4d9baa3](4d9baa38d0861c082aa21713744927d520750fd6))


### Miscellaneous Tasks

* *(api tokens)* Add swagger docs about api token auth
* *(api tokens)* Remove updated date from tokens as it can't be updated anyway
* *(build)* Use our own goproxy to prevent issues with packages not found
* *(caldav)* Improve trimming .ics file ending
* *(ci)* Sign drone config
* *(ci)* Use golangci-lint docker image for lint step
* *(tasks)* Better error messages when indexing tasks into Typesense
* *(test)* Add task deleted assertion to project deletion test
* *(webhooks)* Remove WebhookEvent interface
* *(webhooks)* Reuse webhook client
* *(webhooks)* Simplify registering webhook events* Remove year from copyright headers ([e518fb1](e518fb1191c0a21180f91bf2defcef80e26f02a7))
* Add pr lockdown ([0abf686](0abf686f6630e052c43537cfcaf7b90eebcaa910))
* Assume username instead of id when parsing fails for user commands (#87) ([137f3bc](137f3bc151d6417ba3cc8362afec1e7457915ef5))
* Go mod tidy ([7c4b2c9](7c4b2c9b3911214d42ab9ab9a01605828013da55))
* Reverse the coupling of module log and config (#1606) ([ad04d30](ad04d302af94fe3cf8e5a70ebb87af9002da5610))
* Update contributing guidelines ([83f02b1](83f02b1ebc4ceda8226fb6d9c004241c0c47ae8d))


### Other

* *(other)* [skip ci] Updated swagger docs


## [0.21.0] - 2023-07-07

### Bug Fixes

* *(CalDAV)* Naming
* *(api)* License (#1457)
* *(build)* Make sure the docker image can access go tools
* *(caldav)* Do not create label if it exists by title (#1444)
* *(caldav)* Incoming tasks do not get correct time zone (#1455)
* *(ci)* Pipeline dependency
* *(cli)* Rename user project command
* *(docker)* Don't chown everything in Vikunja's default root folder
* *(docs)* Added Keycloak OpenID example (#1521)
* *(docs)* Clarify error codes in swagger docs
* *(docs)* Link to usage/api
* *(docs)* Semver link (#1470)
* *(filter)* Don't try to get the real subscription for a saved filter project
* *(filters)* Return all filters with all projects, not grouped under a pseudo project
* *(filters)* Sorting tasks from filters
* *(image)* Json type of struct property (#1469)
* *(import)* Don't try to load a nonexistent attachment file
* *(lint)* Disable misspell linter on redoc
* *(migration)* Don't try to fetch task details of tasks whose projects are deleted
* *(migration)* Enable insert from structure work recursively
* *(migration)* Make file migration work with new structure
* *(migration)* Remove unused is_deleted flag from Todoist api response
* *(migration)* Remove wunderlist leftovers
* *(migration)* Remove wunderlist leftovers
* *(migration)* Remove wunderlist leftovers
* *(migration)* Rename TickTick migration
* *(migration)* Revert wrongly changed url
* *(migration)* Use correct struct
* *(project)* Don't allow un-archiving a project when its parent project is archived
* *(project)* Don't check for namespaces in overdue reminders
* *(project)* Duplicate project into parent project
* *(project)* Recursively get all users from all parent projects
* *(project)* Remove comments, clarifications, notifications about namespaces
* *(project)* Remove namespaces checks
* *(project)* Remove namespaces from creating projects
* *(project)* Remove namespaces from getting projects
* *(projects)* Delete project in the correct order
* *(projects)* Don't allow making a project child of itself
* *(projects)* Don't check if new projects are archived
* *(projects)* Don't fail to fetch a task if there's a broken subscription record associated to it
* *(projects)* Don't return child projects twice
* *(projects)* Don't try to share for nonexisting namespace
* *(projects)* Permission check now works
* *(projects)* Properly check if a user or link share is allowed to create a new project
* *(projects)* Recalculate project's position after dragging when position would be 0
* *(projects)* Reset pagination limit when fetching subprojects
* *(projects)* Return subprojects which were shared from another user
* *(saved filters)* Don't let query parameters override saved sorting parameters
* *(spelling)* In config sample (#1489)
* *(task)* Don't build partial task identifier
* *(task)* Don't try to return a project identifier if there is no project
* *(tasks)* Don't check for namespaces in filters
* *(tasks)* Get all tasks from parent projects
* *(tasks)* Make sure task deleted notification actually has information about the deleted task
* *(tasks)* Read all tests
* *(tasks)* Return a correct task identifier if the list does not have a good one set
* *(tasks)* Sql for overdue reminders
* *(tasks)* Task relation test
* *(test)* Adjust fixture bucket and list ids
* *(test)* Adjust fixture id
* *(test)* Fixtures
* *(test)* Use correct filter id
* *(tests)* Adjust parent projects
* *(tests)* Make the tests compile again
* *(tests)* Permission tests for parent projects
* *(tests)* Subscription test fixtures
* *(tests)* Task collection fixtures
* *(tests)* Task permissions from parents
* Accept for migrations ([8edbca3](8edbca39cf9d771645d6feb05ee94eebc6403cbf))
* Add missing error code ([f2d943f](f2d943f5c4f1b13ef565692b893da05c6669c6d0))
* Add missing license header ([f4e12da](f4e12dab273474c0eb27f59c00faa828bb86522c))
* Align "ID" param for Delete and Update method of Task model ([b6d5605](b6d5605ef6b2799f939d016b1572b3d43e857d4d))
* Align "otherTaskID" param for Delete method of TaskRelation model ([ac377a7](ac377a7a5d708ef7543d99f716ceaa1ee8502649))
* Align namespaceID param ([7ada82e](7ada82ea926556ae39d106dc85d5a05f3c1c8cd3))
* Align task ID param ([f76bb2b](f76bb2b4a9c8a3b53bc73d0913ba94bba350f5da))
* Check if usernames contain spaces when creating a new user ([672fb35](672fb35bcbb47e4c0331813aa837fee28f372471))
* Compile errors ([a21bff3](a21bff3ffb8497d6e1b6c3bb50d9a9b2469f4eb0))
* Correctly pass unix socket to xorm ([7ad256f](7ad256f6cd3e15aeafce2bc29c28c458c3abdc0a))
* Docs auth openID method ([4f7d69a](4f7d69a108a2836e90b3c7ffe7f05247d80bfb85))
* Don't get favorite task projects filter multiple times ([a51bbd1](a51bbd1159fb1ada5980a5b27972ccf1404641af))
* Don't send bad request errors to sentry ([c0c523f](c0c523f0a8c83eb164febbc508ac98142d572d7a))
* Don't try to load subscriptions for nonexistent projects ([b519462](b5194624e021360ccdec20cb58bba57c23028c3f))
* Fetch all tasks for all projects ([353279c](353279cbff8fd6fa6b1bb81a8726a7a5a1b6b623))
* ILIKE helper ([dff4e01](dff4e01327907d42bf0b20a20912e5e9c69dd23e))
* Lint ([50c922b](50c922b7d1135b8f75478b89502fe0bb4c39547f))
* Lint ([ad06903](ad0690369f39dab3683ac5ef7664bd765fa1cb18))
* Lint ([e17b63b](e17b63b9201889946e91e7e295f31a80055c6ae4))
* Lint ([ef779e8](ef779e8730af169101bf1ebffb8d2522e5c6b7bc))
* Lint ([f0dcce7](f0dcce702f03f237ecde107a7ba62f61e2c3e313))
* Lint config ([9111db2](9111db2a16df6a4eec9e3cc2021bc6fdcace9ead))
* Lint errors ([ebc3dd2](ebc3dd2b3e72f56880320480829aead1bf554f67))
* Make it compile again ([d79c393](d79c393e5b4e880b8b09ce5944e8247ae07c4d58))
* Make sure Vikunja is buildable without swagger docs present ([47e4223](47e42238ef47ad6e4e90284593aae278e77c8631))
* Make sure projects are correctly sorted ([db3c7aa](db3c7aa8b04e828fafdf10bcfd5bde8cf19e6f10))
* Provide a proper error message when viewing a link share with an invalid token ([aa43127](aa43127e52aeb7412b13b4aaab091442dad534db))
* Reminder fixture ([4b00f22](4b00f224d92f0c6933f6cba14433538d64545eca))
* Remove old saved openid provider settings from cache when starting Vikunja ([9bf535d](9bf535d06f5b9bb455979b0bf3b6f0942daa1c9e))
* Rename after rebase ([e93a5ff](e93a5ff11fee7adac2897b3251db7abbbad4bcc5))
* Rename incorrectly named ProjectUsers method ([7e53a21](7e53a214070ee9b48fdffffcc42de9250c323e96))
* Rename project receiver variable ([f1cbe50](f1cbe50605b46e506c3233cc8da4b325f5727c87))
* Spelling ([fc2cc4a](fc2cc4a1555ca7e63ff902cde62380035a60ebb8))
* Test fixtures ([06f1d2e](06f1d2e91237195f8e720d4dd55b491b91e6547d))
* Test import ([fb818ea](fb818ea1867f8db813ff52622695fd206c21452e))
* Trello import tests ([61a3380](61a3380a9482312eac56f4cfd436517205f601aa))
* Typo ([4c698dc](4c698dc7c71418239e24b1756604371dcb6a2f74))
* Typo in email template ([2dad404](2dad4042170677af3db7be85cbe978ce6be721aa))
* Update redoc ([8916de0](8916de03666482c2319689e950d30a6fb737f239))
* Update xgo in dockerfile to 1.20.2 ([33f0d0f](33f0d0f85a7fdfd509bc8a4aad26df95c064468c))
* Upgrade jwt v5 ([359d051](359d0512cc7e73cdde9d4dd145332591c6743d11))
* Use rewrite when hosting frontend files via the api ([b56e45d](b56e45d74389d38c747887d3cb2a2b295bb549c7))
* Users_lists name in migration ([0a3fdc0](0a3fdc0344790f059140d8e482b028ffecdb3e4b))
* Using mysql via a socket ([0a6bbc2](0a6bbc2efd6bb4468c72cff2a70cd29350a50b75))


### Dependencies

* *(deps)* Update module github.com/imdario/mergo to v0.3.14
* *(deps)* Update github.com/arran4/golang-ical digest to 19abf92
* *(deps)* Update goreleaser/nfpm docker tag to v2.27.1 (#1438)
* *(deps)* Update module github.com/swaggo/swag to v1.8.11
* *(deps)* Update module github.com/imdario/mergo to v0.3.15 (#1443)
* *(deps)* Update golangci-lint to 1.52.1
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.9
* *(deps)* Update github.com/gocarina/gocsv digest to 9a18a84
* *(deps)* Update module github.com/swaggo/swag to v1.8.12
* *(deps)* Update module github.com/getsentry/sentry-go to v0.20.0
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.0.3
* *(deps)* Update goreleaser/nfpm docker tag to v2.28.0 (#1475)
* *(deps)* Update src.techknowlogick.com/xgo digest to bff48e4 (#1474)
* *(deps)* Update module golang.org/x/sys to v0.7.0
* *(deps)* Update github.com/gocarina/gocsv digest to 6445c2b
* *(deps)* Update module golang.org/x/term to v0.7.0
* *(deps)* Update module github.com/spf13/cobra to v1.7.0
* *(deps)* Update module golang.org/x/image to v0.7.0
* *(deps)* Update module golang.org/x/oauth2 to v0.7.0
* *(deps)* Update module golang.org/x/crypto to v0.8.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.15.0
* *(deps)* Update module github.com/lib/pq to v1.10.8
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.7.1
* *(deps)* Update module github.com/lib/pq to v1.10.9
* *(deps)* Update src.techknowlogick.com/xgo digest to e65295a
* *(deps)* Update github.com/arran4/golang-ical digest to f69e132
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.0.4
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.9.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.15.1
* *(deps)* Update module golang.org/x/term to v0.8.0
* *(deps)* Update src.techknowlogick.com/xgo digest to 52d704d
* *(deps)* Update module github.com/swaggo/swag to v1.16.1
* *(deps)* Update module golang.org/x/sync to v0.2.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.21.0
* *(deps)* Update module golang.org/x/oauth2 to v0.8.0
* *(deps)* Update module golang.org/x/crypto to v0.9.0
* *(deps)* Update alpine docker tag to v3.18
* *(deps)* Update github.com/gocarina/gocsv digest to 7f30c79
* *(deps)* Update module github.com/magefile/mage to v1.15.0
* *(deps)* Update github.com/gocarina/gocsv digest to 9ddd7fd
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.6.0
* *(deps)* Update module github.com/stretchr/testify to v1.8.3
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.2.0
* *(deps)* Update goreleaser/nfpm docker tag to v2.29.0 (#1528)
* *(deps)* Update module github.com/ulule/limiter/v3 to v3.11.2
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.0.5
* *(deps)* Update module github.com/imdario/mergo to v0.3.16
* *(deps)* Update module github.com/stretchr/testify to v1.8.4
* *(deps)* Update module github.com/spf13/viper to v1.16.0
* *(deps)* Update github.com/vectordotdev/go-datemath digest to 640a500 (#1532)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.17
* *(deps)* Update klakegg/hugo docker tag to v0.110.0 (#1538)
* *(deps)* Update golangci
* *(deps)* Update klakegg/hugo docker tag to v0.111.0 (#1539)
* *(deps)* Update klakegg/hugo docker tag to v0.111.3 (#1542)
* *(deps)* Update src.techknowlogick.com/xgo digest to 494bc06
* *(deps)* Update goreleaser/nfpm docker tag to v2.30.1 (#1540)
* *(deps)* Update module golang.org/x/sys to v0.9.0
* *(deps)* Update module golang.org/x/term to v0.9.0
* *(deps)* Update module golang.org/x/image to v0.8.0
* *(deps)* Update module golang.org/x/crypto to v0.10.0
* *(deps)* Update module golang.org/x/oauth2 to v0.9.0
* *(deps)* Update module golang.org/x/sync to v0.3.0
* *(deps)* Update github.com/gocarina/gocsv digest to 2696de6
* *(deps)* Update module github.com/prometheus/client_golang to v1.16.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.22.0
* *(deps)* Update github.com/gocarina/gocsv digest to 99d496c
* *(deps)* Update module github.com/imdario/mergo to v1 (#1559)
* *(deps)* Update github.com/dustinkirkland/golang-petname digest to e794b93
* *(deps)* Update module golang.org/x/sys to v0.10.0
* *(deps)* Update module golang.org/x/image to v0.9.0
* *(deps)* Update module golang.org/x/term to v0.10.0
* *(deps)* Update module golang.org/x/crypto to v0.11.0
* *(deps)* Update module golang.org/x/oauth2 to v0.10.0


### Documentation

* Add docs for installing with sqlite in docker (#70) ([a16fd67](a16fd67b51c02e09ef6709bee9ad2b341d80cd73))
* Add information about our Helm Chart ([22f89c1](22f89c1ccc3a281a75db9e42702604f88eb0568b))
* Fix menu links ([1f13b5d](1f13b5d7b4041042ea3b26ac2a850784b11ac377))
* Remove all traces of namespaces ([3b0935d](3b0935d033c6b5060f18e955acf4a647eb10721b))
* Remove outdated information ([327bb3b](327bb3bed99e0a4c5664251e3af15accf1a13062))
* Update error references to list ([259cf7d](259cf7d25bbb7a289fe9569c81c6f7d3855543bf))
* Update prometheus docs for clarity (#1458)
* Update references to list ([8dc6c95](8dc6c95333b38eb83c8053c628d05599e79dd27e))


### Features

* *(caldav)* Sync Reminders / VALARM (#1415)
* *(docs)* Change order of sections in nav (#1471)
* *(docs)* Various improvements
* *(kanban)* Return the total task count per bucket
* *(migration)* Ignore namespace changes
* *(migration)* Use new structure for migration
* *(projects)* Add parent project, migrate namespaces
* *(projects)* Check all parent projects for permissions
* *(projects)* Check parent project when checking archived status
* *(projects)* Cleanup namespace leftovers
* *(projects)* Don't allow deleting or archiving the default project
* *(projects)* Get all projects recursively
* *(projects)* Remove namespaces
* *(projects)* Return a favorites pseudo project when the user has favorite tasks
* *(subscriptions)* Make sure all subscriptions are inherited properly
* *(users)* Don't hide user email if it was the search request* Rename lists to projects ([349e6a5](349e6a59050a0beba82a7f626c2f72f6b8c88dde))
* Add logging options to mailer settings ([9590b82](9590b82c11852666524eeab562988226574a1b1c))
* Add relative Reminders (#1427) ([3f5252d](3f5252dc24a3dea89b2e049ccb1f9d0a59a89a88))
* Add token example ([4417223](441722372af3349b677dc013b1863e678b0e7158))
* Allow saving frontend settings via api ([04e2c51](04e2c51fac24a045abe1a85c8b661b6bc628686c))
* Allow to find users with access to a project more freely ([a7231e1](a7231e197e3d86d3ef27fad89ae60863d25b5df0))
* Check for cycles when creating or updating a project's parent ([9011894](9011894a2975d9d112dc3db453739e13261c0716))
* Generate swagger docs at build time ([efa24ce](efa24cec44865c5a8ab42a106deeb331ad1bed91))
* Improve relation kinds docs ([b826c13](b826c13f385b24ed1b33b8890cc5cdd5fe8b8f22))
* Make the new inbox project the default ([0110f93](0110f933134af0460d9fed9d652148c98e94b6cd))
* Migrate lists to projects in db identifiers ([2fba7bd](2fba7bdf02983e5cf7def09803def4cbf830f53b))
* Remove ChildProjects project property ([edcb806](edcb806421c2181a8b85aed5b53e8da6350b9630))
* Remove namespaces, make projects infinitely nestable (#1362) ([82beb3b](82beb3bf671ca0670b714160f0b4d9c186dfe120))
* Rename all list files ([8f4abd2](8f4abd2fe86e7a23d80bc5ebc4fc1ae75e1b78fb))
* Rename lists to projects ([47c2da7](47c2da7f1856e95956cdb968fa95295d3441a9f6))
* Rename lists to projects ([96a0f5e](96a0f5e169c9e8f8d20e3fe1d9de5eecead53ac9))
* Rename lists to projects ([fc73c84](fc73c84bf2b9a7cbd2f6cbd2a83ea9ccc3fd58fd))
* Rename lists to projects everywhere (#1318) ([869d4a3](869d4a336cb122df894acf040e02b6b2ba786fdb))


### Miscellaneous Tasks

* *(changelog)* Fix spelling
* *(docs)* Add info about `/buckets` sorting
* *(docs)* Move login and register routes to auth category in api docs
* *(docs)* Update error docs
* *(docs)* Update list -> project
* *(docs/translation)* Remove mention of weblate
* *(export)* Remove unused events
* *(project)* Fmt
* *(projects)* use a slice again ([3e8d1b3](3e8d1b3667ccfb2960650a4506771ec3c9b3a970))
* *(test)* Show table content when db assertion failed
* Cleanup ([7a9611c](7a9611c2daa41ec2da135a2a4e804551e4ab8ff2))
* Disable false-positive linter for generated docs ([076e857](076e857507a4cf59e0b0399a2e51a8d8baa03065))
* Fix comment url ([5856f21](5856f21f31fe7b81e7ffd203f70460785955411c))
* Fix spelling ([cd90db3](cd90db3117a7fa40175ecebd3ca37cc94a46e1ee))
* Generate swagger docs ([55410ea](55410ea73d50f5bc124eaf411c77125024b6fefa))
* Go mod tidy ([93056da](93056da792dafa70f91f7d114669997b3f93f7f1))
* Go mod tidy ([e5dde31](e5dde315fb6a7163546b9f88ebafacc886744db3))
* Remove cache options ([d83e3a0](d83e3a0a037b9a4d40ce22c8c51932eb23963ac2))
* Remove reminderDates after frontend is migrated to reminders (#1448) ([4a4ba04](4a4ba041e0f3e9c71dd4844d5191c9cbe4e4e3b7))
* Rename files (fix typo) ([6aadaaa](6aadaaaffc1fff4a94e35e8fa3f6eab397cbc3ce))


## [0.20.4] - 2023-03-12

### Bug Fixes

* *(docker)* Allow non-unique group id

### Documentation

* Add link to tutorial for installing Vikunja on Synology ([4de0efe](4de0efec1dd7da95dbf936728d7e23791396a63a))


## [0.20.3] - 2023-03-10

### Bug Fixes

* *(build)* Downgrade xgo to 1.19.2 so that builds work again
* *(caldav)* Add Z suffix to dates make it clear dates are in UTC
* *(caldav)* Use const for repeat modes
* *(caldav)* Make sure only labels where the user has permission to use them are used
* *(ci)* Pipeline dependency
* *(ci)* Pin nfpm container version and binary location
* *(ci)* Set release path to /source
* *(ci)* Tagging logic for release docker images
* *(ci)* Save generated .tags file to correctly tag docker releases
* *(ci)* Sign drone config
* *(docd)* Update Subdirectory Documentation (#1363)
* *(docker)* Cross compilation with buildx
* *(docker)* Re-add expose
* *(docker)* Passing environment variables into the container
* *(docker)* Make sure the vikunja user always exists and only modify the uid instead of recreating the user
* *(docs)* Add docs about cli user delete
* *(docs)* Old helm charts url (#1344)
* *(docs)* Fix a few minor typos (#59)
* *(docs)* Fix traefik v2 example (#65)
* *(docs)* Clarify support for caldav recurrence
* *(drone)* Add type, fix pull, remove group (#1355)
* *(dump)* Make sure null dates are properly set when restoring from a dump
* *(export)* Ignore file size for export files
* *(list)* Return lists for a namespace id even if that namespace is deleted
* *(list)* When list background is removed, delete file from file system and DB (#1372)
* *(mailer)* Forcessl config (#60)
* *(migration)* Use Todoist v9 api to migrate tasks from them
* *(migration)* Import TickTick data by column name instead of index (#1356)
* *(migration)* Use the proper authorization method for Todoist's api, fix issues with importing deleted items
* *(migration)* Remove unused todoist parameters
* *(migration)* Todoist pagination now avoids too many loops
* *(migration)* Don't try to add nonexistent tasks as related
* *(migration)* Make sure trello checklists are properly imported
* *(reminders)* Overdue tasks join condition
* *(reminders)* Make sure an overdue reminder is sent when there is only one overdue task
* *(reminders)* Prevent duplicate reminders when updating task details
* *(restore)* Check if we're really dealing with a string
* *(task)* Make sure the task's last updated timestamp is always updated when related entities changed
* *(task)* Correctly load tasks by id and uuid in caldav
* *(tasks)* Don't include undone overdue tasks from archived lists or namespaces in notification mails
* *(tasks)* Don't reset the kanban bucket when updating a task and not providing one
* *(tasks)* Don't set a repeating task done when moving it do the done bucket
* *(tasks)* Recalculate position of all tasks in a list or bucket when it would hit 0
* *(tasks)* Make sure tasks are sorted by position before recalculating them
* *(user)* Make reset the user's name to empty actually work
* Swagger docs ([96b5e93](96b5e933796275e87f3007e31db0623688dbdb3a))
* Restore notifications table from dump when it already had the correct format ([8c67be5](8c67be558f697ab52740c51ab453092c0f8f7c14))
* Make sure labels are always exported as caldav (#1412) ([1afc72e](1afc72e1906c02b093bb6d9748235b93ab0eb181))
* Lint ([491a142](491a1423788b76f236d070071cb46f5b2f5d3fd0))
* Lint ([20a5994](20a5994b1717e7751750f14a9a164825a8e6ade6))
* Lint ([077baba](077baba2eaff2f10b97384f07375ece7f51ec0fa))
* Lint ([9f14466](9f14466dfa8660362a4e51b3c8c6810bf8d66a22))


### Dependencies

* *(deps)* Update module github.com/yuin/goldmark to v1.5.3 (#1317)
* *(deps)* Update module golang.org/x/crypto to v0.2.0 (#1315)
* *(deps)* Update module github.com/spf13/afero to v1.9.3 (#1320)
* *(deps)* Update module golang.org/x/crypto to v0.3.0 (#1321)
* *(deps)* Update github.com/arran4/golang-ical digest to a677353 (#1323)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.5 (#1325)
* *(deps)* Update github.com/arran4/golang-ical digest to 1093469 (#1326)
* *(deps)* Update module github.com/golang-jwt/jwt/v4 to v4.4.3 (#1328)
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.7.0 (#1332)
* *(deps)* Update module golang.org/x/sys to v0.3.0 (#1333)
* *(deps)* Update module golang.org/x/term to v0.3.0 (#1336)
* *(deps)* Update module golang.org/x/image to v0.2.0 (#1335)
* *(deps)* Update module golang.org/x/oauth2 to v0.2.0 (#1316)
* *(deps)* Update module golang.org/x/oauth2 to v0.3.0 (#1337)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.16.0 (#1338)
* *(deps)* Update module golang.org/x/crypto to v0.4.0 (#1339)
* *(deps)* Update module github.com/pquerna/otp to v1.4.0 (#1341)
* *(deps)* Update module github.com/swaggo/swag to v1.8.9 (#1327)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.6 (#1342)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.10.0 (#1343)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.7 (#1348)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.5.0 (#1349)
* *(deps)* Update module golang.org/x/sys to v0.4.0 (#1351)
* *(deps)* Update module golang.org/x/image to v0.3.0 (#1350)
* *(deps)* Update module golang.org/x/term to v0.4.0 (#1352)
* *(deps)* Update module golang.org/x/crypto to v0.5.0 (#1353)
* *(deps)* Update goreleaser/nfpm docker tag to v2.23.0 (#1347)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.8 (#1357)
* *(deps)* Update module src.techknowlogick.com/xgo to v1.6.0+1.19.5 (#1358)
* *(deps)* Update klakegg/hugo docker tag to v0.107.0 (#1272)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.17.0 (#1361)
* *(deps)* Update module src.techknowlogick.com/xgo to v1.7.0+1.19.5 (#1364)
* *(deps)* Update module github.com/spf13/viper to v1.15.0 (#1365)
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.0.1 (#1369)
* *(deps)* Update module golang.org/x/oauth2 to v0.4.0 (#1354)
* *(deps)* Update github.com/gocarina/gocsv digest to 763e25b (#1370)
* *(deps)* Update goreleaser/nfpm docker tag to v2.24.0 (#1367)
* *(deps)* Update module github.com/swaggo/swag to v1.8.10 (#1371)
* *(deps)* Update module github.com/go-redis/redis/v8 to v9 (#1377)
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.1.0
* *(deps)* Update module github.com/ulule/limiter/v3 to v3.11.0 (#1378)
* *(deps)* Update module github.com/redis/go-redis/v9 to v9.0.2
* *(deps)* Update goreleaser/nfpm docker tag to v2.25.0 (#1382)
* *(deps)* Upgrade golangci-lint to 1.51.0
* *(deps)* Update module github.com/yuin/goldmark to v1.5.4
* *(deps)* Update module go to 1.20
* *(deps)* Update xgo to 1.20
* *(deps)* Update module golang.org/x/sys to v0.5.0
* *(deps)* Update module github.com/getsentry/sentry-go to v0.18.0 (#1386)
* *(deps)* Update module golang.org/x/term to v0.5.0
* *(deps)* Update module golang.org/x/crypto to v0.6.0
* *(deps)* Update module golang.org/x/oauth2 to v0.5.0
* *(deps)* Update module golang.org/x/image to v0.4.0
* *(deps)* Update goreleaser/nfpm docker tag to v2.26.0 (#1394)
* *(deps)* Update github.com/arran4/golang-ical digest to 07c6aad
* *(deps)* Update module github.com/threedotslabs/watermill to v1.2.0 (#1384)
* *(deps)* Update module golang.org/x/image to v0.5.0 (#1396)
* *(deps)* Update golang.org/x/net to 0.7.0
* *(deps)* Update module github.com/golang-jwt/jwt/v4 to v4.5.0 (#1399)
* *(deps)* Update github.com/gocarina/gocsv digest to bcce7dc
* *(deps)* Update golangci-lint to 1.51.2
* *(deps)* Update module github.com/labstack/echo/v4 to v4.10.1
* *(deps)* Update github.com/gocarina/gocsv digest to bee85ea
* *(deps)* Update module github.com/labstack/echo/v4 to v4.10.2
* *(deps)* Update module github.com/spf13/afero to v1.9.4
* *(deps)* Update github.com/gocarina/gocsv digest to dc4ee9d
* *(deps)* Update module github.com/stretchr/testify to v1.8.2
* *(deps)* Update github.com/gocarina/gocsv digest to 70c27cb
* *(deps)* Update module golang.org/x/sys to v0.6.0
* *(deps)* Update module golang.org/x/term to v0.6.0
* *(deps)* Update module golang.org/x/crypto to v0.7.0
* *(deps)* Update module golang.org/x/oauth2 to v0.6.0
* *(deps)* Update module golang.org/x/image to v0.6.0
* *(deps)* Update github.com/kolaente/caldav-go digest to 2a4eb8b
* *(deps)* Remove fsnotify replacement
* *(deps)* Update github.com/vectordotdev/go-datemath digest to f3954d0
* *(deps)* Update src.techknowlogick.com/xgo digest to 44f7e66
* *(deps)* Update module github.com/getsentry/sentry-go to v0.19.0
* *(deps)* Update module github.com/spf13/afero to v1.9.5
* *(deps)* Update module github.com/ulule/limiter/v3 to v3.11.1
* *(deps)* Update src.techknowlogick.com/xgo digest to b607086
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.2

### Features

* *(background)* Add Last-Modified header (#1376)
* *(caldav)* Add support for repeating tasks
* *(caldav)* Export Labels to CalDAV (#1409)
* *(caldav)* Import caldav categories as Labels (#1413)
* *(migrators)* Remove wunderlist (#1346)
* *(release)* Use compressed binaries for package releases
* Use docker buildx to build multiarch images ([a6e214b](a6e214b654f28836cc8b93683dbfd5999282d11c))
* Provide logout url for openid providers (#1340) ([a79b1de](a79b1de2d0247a424f49cecaa267d30e8fa70a83))
* Refactored Dockerfile (#1375) ([522bf7d](522bf7d2fc3cc1704f58299b6435baccc7add533))
* Disable events log by default ([da9d25c](da9d25cf727c56acd7394b4b74e17a2959ee5242))
  - **BREAKING**: events log level is now off unless explicitly enabled


### Miscellaneous Tasks

* *(docs)* Adjust docs about frontend docker container
* *(docs)* Remove sponsors
* *(task)* Add test to check if a task's reminders are duplicated
* Remove custom gitea bug template in favor of githubs ([4fa45bf](4fa45bf9dcbaa8a41a53fc2305c4c2c1aa15691c))
* 0.20.2 release preparations ([d19fc80](d19fc80b8be08673136d84e10187cadb293822bf))
* Update funding links ([aa25ccd](aa25ccdc917684583a9bff4b7cb272004386f0fa))


### Other

* *(other)* Added Google & Google Workspace to OpenId examples (#1319)


## [0.20.2] - 2023-01-24

### Bug Fixes

* *(build)* Downgrade xgo to 1.19.2 so that builds work again
* *(caldav)* Add Z suffix to dates make it clear dates are in UTC
* *(caldav)* Use const for repeat modes
* *(ci)* Pipeline dependency
* *(ci)* Pin nfpm container version and binary location
* *(ci)* Set release path to /source
* *(ci)* Tagging logic for release docker images
* *(docs)* Add docs about cli user delete
* *(docs)* Old helm charts url (#1344)
* *(docs)* Fix a few minor typos (#59)
* *(drone)* Add type, fix pull, remove group (#1355)
* *(dump)* Make sure null dates are properly set when restoring from a dump
* *(export)* Ignore file size for export files
* *(list)* Return lists for a namespace id even if that namespace is deleted
* *(mailer)* Forcessl config (#60)
* *(migration)* Use Todoist v9 api to migrate tasks from them
* *(migration)* Import TickTick data by column name instead of index (#1356)
* *(migration)* Use the proper authorization method for Todoist's api, fix issues with importing deleted items
* *(reminders)* Overdue tasks join condition
* *(reminders)* Make sure an overdue reminder is sent when there is only one overdue task
* *(reminders)* Prevent duplicate reminders when updating task details
* *(restore)* Check if we're really dealing with a string
* *(tasks)* Don't include undone overdue tasks from archived lists or namespaces in notification mails
* *(tasks)* Don't reset the kanban bucket when updating a task and not providing one
* *(tasks)* Don't set a repeating task done when moving it do the done bucket
* *(user)* Make reset the user's name to empty actually work* Swagger docs ([41c9e3f](41c9e3f9a47280887b56941280904aea6ef31f85))
* Restore notifications table from dump when it already had the correct format ([15811fd](15811fd4d4485cd25cf8d2f8fdd04ebfea8e6663))


### Dependencies

* *(deps)* Update module github.com/yuin/goldmark to v1.5.3 (#1317)
* *(deps)* Update module golang.org/x/crypto to v0.2.0 (#1315)
* *(deps)* Update module github.com/spf13/afero to v1.9.3 (#1320)
* *(deps)* Update module golang.org/x/crypto to v0.3.0 (#1321)
* *(deps)* Update github.com/arran4/golang-ical digest to a677353 (#1323)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.5 (#1325)
* *(deps)* Update github.com/arran4/golang-ical digest to 1093469 (#1326)
* *(deps)* Update module github.com/golang-jwt/jwt/v4 to v4.4.3 (#1328)
* *(deps)* Update module github.com/go-sql-driver/mysql to v1.7.0 (#1332)
* *(deps)* Update module golang.org/x/sys to v0.3.0 (#1333)
* *(deps)* Update module golang.org/x/term to v0.3.0 (#1336)
* *(deps)* Update module golang.org/x/image to v0.2.0 (#1335)
* *(deps)* Update module golang.org/x/oauth2 to v0.2.0 (#1316)
* *(deps)* Update module golang.org/x/oauth2 to v0.3.0 (#1337)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.16.0 (#1338)
* *(deps)* Update module golang.org/x/crypto to v0.4.0 (#1339)
* *(deps)* Update module github.com/pquerna/otp to v1.4.0 (#1341)
* *(deps)* Update module github.com/swaggo/swag to v1.8.9 (#1327)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.6 (#1342)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.10.0 (#1343)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.7 (#1348)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.5.0 (#1349)
* *(deps)* Update module golang.org/x/sys to v0.4.0 (#1351)
* *(deps)* Update module golang.org/x/image to v0.3.0 (#1350)
* *(deps)* Update module golang.org/x/term to v0.4.0 (#1352)
* *(deps)* Update module golang.org/x/crypto to v0.5.0 (#1353)
* *(deps)* Update goreleaser/nfpm docker tag to v2.23.0 (#1347)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.8 (#1357)
* *(deps)* Update module src.techknowlogick.com/xgo to v1.6.0+1.19.5 (#1358)
* *(deps)* Update klakegg/hugo docker tag to v0.107.0 (#1272)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.17.0 (#1361)
* *(deps)* Update module src.techknowlogick.com/xgo to v1.7.0+1.19.5 (#1364)
* *(deps)* Update module github.com/spf13/viper to v1.15.0 (#1365)
* *(deps)* Update module github.com/labstack/echo-jwt/v4 to v4.0.1 (#1369)

### Features

* *(migrators)* Remove wunderlist (#1346)
* *(release)* Use compressed binaries for package releases
* Use docker buildx to build multiarch images ([9bd6795](9bd6795266fd54ae42664c20ed7633ac7daf6199))

### Miscellaneous Tasks

* Remove custom gitea bug template in favor of githubs ([7b1e1c7](7b1e1c79e358f3fcecb217259491f016402cdcc7))

### Other

* *(other)* Added Google & Google Workspace to OpenId examples (#1319)

## [0.20.1] - 2022-11-11

### Bug Fixes

* *(docs)* Add explanation on how to run the cli in docker
* *(filter)* Also check for 0 values if the filter should include nulls
* *(filter)* Only check for 0 values in filter fields with numeric values
* *(filters)* Try to parse date filter fields of the provided dates are not valid iso dates
* *(filters)* Try parsing dates without time
* *(filters)* Try parsing invalid dates like 2022-11-1
* *(metrics)* Make currently active users actually work
* *(task)* Duplicate reminders when adding different ones between winter / summer time
* *(tasks)* Allow sorting by task index* Make sure task indexes are calculated correctly when moving tasks between lists ([c495096](c4950964443a9bffc4cdd8fc25004ad951520f20))
* Look for the default bucket based on the position instead of the index ([622f2f0](622f2f0562bd8e3a5c97ec0b001c646a33a86c2b))
* Usage with postgres over unix socket (#1308) ([641a9da](641a9da93d24a18d6cbad2929eea1be6c1e0d0b2))

### Dependencies

* *(deps)* Update module github.com/prometheus/client_golang to v1.13.1 (#1307)
* *(deps)* Update module github.com/spf13/viper to v1.14.0 (#1309)
* *(deps)* Update module golang.org/x/sys to v0.2.0 (#1311)
* *(deps)* Update module golang.org/x/term to v0.2.0 (#1312)
* *(deps)* Update module github.com/prometheus/client_golang to v1.14.0 (#1313)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.15.0 (#1314)

### Features

* *(docs)* Add release checklist

### Other

* *(other)* Necessary is a common misspelling of necessary (#1304)

## [0.20.0] - 2022-10-28

### Bug Fixes

* *(caldav)* Make sure duration and due date follow rfc5545
* *(caldav)* No failed login emails for tokens (#1252)
* *(ci)* Make sure release zip files have a .zip ending
* *(ci)* Make sure release os packages are properly named
* *(docs)* Clarify using port 25 as mail port when mail does not work
* *(docs)* Document pnpm instead of yarn
* *(docs)* Fix redirect_url example (#50)
* *(lists)* Return correct max right for lists where the user has created the namespace
* *(mail)* Pass mail server timeout (#1253)
* *(migration)* Properly parse duration
* *(migration)* Expose ticktick migrator to /info
* *(migration)* Make sure importing works when the csv file has errors and don't try to parse empty values as dates
* *(namespaces)* Add list subscriptions (#1254)
* *(todoist)* Properly import all done tasks* Properly log extra message ([c194797](c19479757a20d72484b4e071b45055746ff2b67e))
* Don't try to compress riscv64 binaries in releases ([d8f387f](d8f387f7967ffb94035de2fcfc4578247ae1023e))
* Preserve dates for repeating tasks (#47) ([090c671](090c67138a16258480b866b05c6fdc2e02d12c89))
* Tasks with the same assignee as doer should not appear twice in overdue task mails ([45defeb](45defebcf435cade4b72763236e1e2dfdac770cc))
* Don't allow setting a list namespace to 0 ([96ed1e3](96ed1e33e38beec1bb1ab0813074b035dd02fade))
* Make sure pseudo namespaces and lists always have the current user as owner ([878d19b](878d19beb81869392e33a8ffc1ec247d1cf1e4d6))
* Use connection string for postgres ([fcb205a](fcb205a842a4e828e6e933339b23f5aa8b297125))
* Make sure user searches are always case-insensitive ([c076f73](c076f73a87bc9b39b17389e25d0186ab71aa24bf))
* Make cover image id actually updatable ([0e1904d](0e1904d50b8576a2e9ea5812314aa3c8f304edb5))
* Make cover image id actually updatable ([0eb4709](0eb47096db02ceb5032c7439b3b901fbadd0d1bb))
* Make sure a user can only be assigned once to a task ([008908e](008908eb49eeb50a554c416422feb3b465efa165))
* Make sure list subscriptions are set correctly when their namespace has a subscription already ([2fc690a](2fc690a783f5b702fad71da627aa616017727f56))


### Dependencies

* *(deps)* Update klakegg/hugo docker tag to v0.101.0
* *(deps)* Update golang.org/x/sync digest to 8fcdb60
* *(deps)* Update golang.org/x/oauth2 digest to f213421
* *(deps)* Update module src.techknowlogick.com/xgo to v1.5.0+1.19
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.4.0
* *(deps)* Update golang.org/x/image digest to e7cb969
* *(deps)* Update golang.org/x/term digest to 7a66f97
* *(deps)* Update module github.com/lib/pq to v1.10.7
* *(deps)* Update module github.com/spf13/viper to v1.13.0 (#1260)
* *(deps)* Update dependency golang to v1.19 (#1228)
* *(deps)* Update module github.com/wneessen/go-mail to v0.2.8 (#1258)
* *(deps)* Update module github.com/yuin/goldmark to v1.5.2 (#1261)
* *(deps)* Update module src.techknowlogick.com/xormigrate to v1.5.0 (#1262)
* *(deps)* Update module github.com/magefile/mage to v1.14.0 (#1259)
* *(deps)* Update module github.com/swaggo/swag to v1.8.6 (#1243)
* *(deps)* Update module github.com/wneessen/go-mail to v0.2.9 (#1264)
* *(deps)* Update dependency klakegg/hugo to v0.102.3 (#1265)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.14.0 (#1266)
* *(deps)* Update module github.com/labstack/gommon to v0.4.0 (#1269)
* *(deps)* Update golang.org/x/crypto digest to 4161e89 (#1268)
* *(deps)* Update golang.org/x/oauth2 digest to b44042a (#1270)
* *(deps)* Update golang.org/x/sys digest to 84dc82d (#1271)
* *(deps)* Update dependency klakegg/hugo to v0.104.2 (#1267)
* *(deps)* Update golang.org/x/crypto digest to d6f0a8c (#1275)
* *(deps)* Update golang.org/x/sys digest to 090e330 (#1276)
* *(deps)* Update module github.com/spf13/cobra to v1.6.0 (#1277)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.0 (#1278)
* *(deps)* Update golang.org/x/crypto digest to 56aed06 (#1280)
* *(deps)* Update golang.org/x/text to v0.3.8
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.1 (#1281)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.9.1 (#1282)
* *(deps)* Update golang.org/x/sys digest to 95e765b (#1283)
* *(deps)* Update golang.org/x/oauth2 digest to 6fdb5e3 (#1284)
* *(deps)* Update golang.org/x/image digest to ffcb3fe (#1288)
* *(deps)* Update module golang.org/x/sync to v0.1.0 (#1291)
* *(deps)* Update module github.com/swaggo/swag to v1.8.7 (#1290)
* *(deps)* Update golang.org/x/term digest to 8365914 (#1289)
* *(deps)* Update module github.com/coreos/go-systemd/v22 to v22.4.0 (#1287)
* *(deps)* Update module golang.org/x/oauth2 to v0.1.0 (#1296)
* *(deps)* Update module golang.org/x/crypto to v0.1.0 (#1295)
* *(deps)* Update module golang.org/x/image to v0.1.0 (#1293)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.2 (#1297)
* *(deps)* Update module github.com/stretchr/testify to v1.8.1 (#1298)
* *(deps)* Update module github.com/spf13/cobra to v1.6.1 (#1299)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.3 (#1300)
* *(deps)* Update module github.com/wneessen/go-mail to v0.3.4 (#1302)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.16 (#1301)

### Features

* *(docs)* Add docs about how to deploy Vikunja in a subdirectory
* *(docs)* Document pnpm (#1251)
* *(migration)* Add TickTick migrator
* *(migration)* Add routes for TickTick migrator
* *(migration)* Generate swagger docs
* *(task)* Add cover image attachment id property
* *(task)* Add cover image attachment id property (#1263)* Add sponsor to readme (realm) ([f814dd0](f814dd03eb7f1ae08ea67ae0e3e89b8b4e684ce3))
* Upgrade xorm ([b1fd13b](b1fd13bbcbc551d1bbfe78d91fe6209369709df5))
* Upgrade xorm ([4323803](4323803fd6801e21121eac0d9f9cd62879f090f7))
* Upgrade xorm (#1197) ([5341918](53419180be386d675b4513e7ec70aca85b5ac99b))
* Add github issue templates ([9c4bb5a](9c4bb5a24429dec686e3ccdcd2b920ce5528031c))
* Remove gitea issue template so that only the form is used ([ce621ee](ce621ee5d6b47a0776628073bbd53312a97d116b))
* Add gitea issue template ([0612f4d](0612f4d0e03fbe85018f51056c4833557e78cd3f))
* Provide default user settings for new users via config ([5a40100](5a40100ac5be33d2cbce3c25e355d4036b9b4d3f))
* Add proper checks and errors to see if an attachment belongs to the task it's being used as cover image in ([631a265](631a265d2de9a6196faf28574023fc3cdcc0bfc7))
* Allow a user to remove themselves from a team ([b8769c7](b8769c746ceddc9818f91d6a8a404293ea2e837e))
* TickTick migrator (#1273) ([df2e36c](df2e36c2a378d4bd1b81d959da180b6e9b9a37b9))


### Miscellaneous Tasks

* Upgrade echo ([86ee827](86ee8273bce36c7b4767a34e0d878d63b37ea1b4))
* Go mod tidy ([903b8ff](903b8ff43871234f41f706d571ee2caaba5f4232))
* Generate swagger docs ([e113fe3](e113fe34d074f698f4b0cb237821f359976daa5c))
* Remove unused dependencies ([f5fd849](f5fd849a0b93ff3bba53ac4907bb3fb04fa8692b))

## [0.19.2] - 2022-08-17

### Bug Fixes

* Don't fail a migration if there is no filter saved ([10ded56](10ded56f6697ef47910ec68d37f26ed47cbe9180))
* Don't override saved filters ([beb4d07](beb4d07cf95fc25f7cc5f7471b46bdab49f95fe0))

## [0.19.1] - 2022-08-17

### Bug Fixes

* Prevent moving a list into a pseudo namespace ([3ccc636](3ccc6365a6892f37ee54b0750a34a61e52f6dba1))
* Make sure generating blur hashes for bmp, tiff and webp images works ([8bf0f8b](8bf0f8bb571ddff69a7142be1acaa2e4e0c38e3b))
* Add debian-based docker image for arm 32 builds ([c9e044b](c9e044b3ad60d25e9641d22d84571a7db83a26ac))
* Only list all users when allowed ([9ddd7f4](9ddd7f48895f508539d591aeebde450a86987024))
* Lint ([0c8bed4](0c8bed4054649de8510e5a636d1a14b65d52c402))

### Dependencies

* *(deps)* Update golang.org/x/sys digest to 6e608f9 (#1229)
* *(deps)* Update golang.org/x/sync digest to 886fb93 (#1221)
* *(deps)* Update golang.org/x/sys digest to 8e32c04 (#1230)
* *(deps)* Update golang.org/x/term digest to a9ba230 (#1222)
* *(deps)* Update module github.com/prometheus/client_golang to v1.13.0
* *(deps)* Update module github.com/prometheus/client_golang to v1.13.0 (#1231)
* *(deps)* Update golang.org/x/sys digest to 1c4a2a7
* *(deps)* Update golang.org/x/oauth2 digest to 128564f (#1220)
* *(deps)* Update golang.org/x/image digest to 062f8c9 (#1219)
* *(deps)* Update golang.org/x/crypto digest to 630584e (#1218)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.8.0 (#1233)
* *(deps)* Update golang.org/x/sys digest to fbc7d0a (#1234)
* *(deps)* Update module github.com/wneessen/go-mail to v0.2.6 (#1235)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.15 (#1238)

### Features

* *(docs)* Add k8s docs* Add openid examples ([dbb0f54](dbb0f5473269fb29c4a484cd233a5b76484c4ca7))
* Search by assignee username instead of id ([7f28865](7f28865903740d6dde15ee005323fbdee3072166))
* Add migration to change user ids to usernames in saved filters ([3047ccf](3047ccfd4af8fee55d9ebff49138911ab80cb3d2))

## [0.19.0] - 2022-08-03

### Bug Fixes

* *(caldav)* Make sure the caldav tokens of non-local accounts are properly checked
* *(caldav)* Properly parse durations when returning VTODOs
* *(caldav)* Make sure description is parsed correctly when multiline
* *(ci)* Sign drone config
* *(ci)* Make sure the linter actually runs
* *(ci)* Install git in lint step
* *(docker)* Switch to debian base image
* *(docker)* Use official go image instead of our own to build
* *(docs)* Update minimum required go version
* *(docs)* Use up-to-date hugo image for building
* *(docs)* Don't use cannonify url
* *(docs)* Image urls in synology setup explanation
* *(docs)* Clarify frontend requirements to use Vikunja
* *(dump)* Don't try to save a config file if none was provided and dump vikunja env variables
* *(mage)* Handle different types of errors
* *(mail)* Don't set a username by default
* *(mail)* Don't try to authenticate against the mail server when no credentials are provided
* *(mail)* Set server name in tls config so that sending mail works with skipTlsVerify set to false
* *(restore)* Properly decode notifications json data
* *(restore)* Make sure to reset sequences after importing a dump when using postgres
* *(restore)* Use the correct initial migration* Generate swagger docs ([4de8ec5](4de8ec56a62caef22c2061376383de1fe53ca4c3))
* Make sure the full task is available in notifications ([c2b6119](c2b6119434e6e806785d2c259c3ca3d25496ec75))
* Don't try to load the namespace of a list if it is a shared list ([d7e47a2](d7e47a28d4bb04d4c7c3ed85a263134180da447a))
* Correctly load and pass the user when deleting it ([50b65a5](50b65a517da6869dc6a48fec40323e254ba4c032))
* Updating a list might remove its background ([cf05de1](cf05de19b317bd99c30de4c6a149a0d8a4ff4f49))
* Sorting for saved filters ([57e5d10](57e5d10eee4c45a04e9e1aaeaf41dd44eb8ce788))
* Importing trello attachments ([c3e0e64](c3e0e6405a634894a30dbf9c0506d1691ae4d443))
* Lint ([0b77625](0b7762590f6a0a82090ef74e9e7e32b37142d343))
* Deleting users with no namespaces ([f8a0a7e](f8a0a7e9539a44b2f790a08eb1b03028b56eaac3))
* Importing tasks from todoist without a due time set ([fd0d462](fd0d462bf4dd8225c67ba34958e5148f6167d264))
* User deletion never happens ([72d3c54](72d3c54efd3dda6ae846a069415688391cb1c9ae))
* User deletion reminder emails counting up ([f581885](f581885e65ada15439ec02f1d18d825b03581523))
* User not actually deleted ([70e005e](70e005e7ce5cf1dd25ec9ddfde3cfbbd258fadb6))
* User deletion schedule ([5c88dfe](5c88dfe88eab442724f22c3b29741e78939deae2))
* Friendly name not getting synced on first login from openid ([190a9f2](190a9f2a4c1a59bc68b839c465bb2536532c0e96))
* Importing archived lists or namespaces ([8bb3f8d](8bb3f8d37c78dc704ff4316c750e143528151b48))
* Lint ([a31086a](a31086a7a9ca7723f61a826bccbea125243478f1))
* Microsoft todo migration not importing all tasks ([43f1daf](43f1daf40c388a0aa40f7fd6a8db4c78308d4efd))
* Clarify which config file is used on startup ([44aaf0a](44aaf0a4eccebb1d1a25f5563e928bd1bb82d351))
* Disabling logging completely now works ([22e3f24](22e3f242a396aa9cf54e9426077816f97a0da36f))
* Restoring dumps with no config file saved in them ([8bf2254](8bf2254f4b87446ab0a39080cb0b7d32ccec7c0a))
* Validate email address when creating a user via cli ([75f74b4](75f74b429eea7ae3a75cb10def1ca658af35086a))
* Checking for error types ([ac6818a](ac6818a4769a162c458553944509fe64357370f9))
* Lint ([7fa0865](7fa086518800243385d8cc4696eeea9bf093e5b3))
* Return BlurHash in unsplash search results ([6b51fae](6b51fae0931308464038f55b25e81e68d014c49c))
* Go mod tidy ([e19ad11](e19ad1184662dc9ac9aa89a44abdffc091e2a1b8))
* Decoding images for blurHash generation ([d3bdafb](d3bdafb717b1ad3e2165097ef0b0c2dd47e1502e))
* Lint ([de97fcb](de97fcbd121b1d56b74175fd79ef594ef34e71c8))
* Broken link (#27) ([96e519e](96e519ea96c9537222d0b455037e11fbe9660c31))
* Add more methods to figure out the current binary location ([9845fcc](9845fcc1708431f8f736d36e7e19a1067b0e0e52))
* Set derived default values only after reading config from file or env ([f5ebada](f5ebada91351faf1e5602f0260908defaaabd810))
* Sort tasks logically and consistent across dbms (#1177) ([e52c45d](e52c45d5aabb74ea7b472e8d5b44491cdd7e9489))
* VIKUNJA_SERVICE_JWT_SECRET should be VIKUNJA_SERVICE_JWTSECRET (#1184) ([172a621](172a6214d7c30278017129b950339c78a6ddb7bc))
* Add missing migration ([d837f8a](d837f8a6248b5ff2700a4bfc300d7f9d466cb918))
* Revert renaming Attachments to Embeds everywhere ([c62e26b](c62e26b6fe9d9f362fcfb1df2d5664d7f6854c31))
* Set the correct go version in go.mod ([bc7f6a8](bc7f6a858693b0e61fff7d03b5c2b40b6ae1a55d))
* Go mod tidy ([7a30294](7a30294407843693f6c3a7414b3b9d7093359194))
* Tests ([d0e09d6](d0e09d69d048e62ee7c5b666c2f56761b03e68e6))
* Go mod tidy ([951d74b](951d74b272b1e881faa10095f47b6598bb076273))
* Prevent logging openid provider errors twice ([25ffa1b](25ffa1bc2e2f1108f20b0336708d2410bb61c9e1))
* Remove credential escaping for postgres connections to allow for passwords with special characters ([230478a](230478aae947c86f4c6f1f251dcb30aeb1293283))
* Cycles in tasks array when memory caching was enabled ([f5a4c13](f5a4c136fbca6fc5770476e6de8d81173f007df2))
* Add missing error check ([5cc4927](5cc4927b9ef97667bf763772beb36225fdbeded8))
* Properly set tls config for mailer ([5743a4a](5743a4afe51de221beeeabe66552ae4d92eed1a6))
* Return 9:00 as default time for reminders if none was set ([79b3167](79b31673e2a79eaa124976840e85757d2bebb887))
* Reset id sequence when importing a dump from postgres ([0f555b7](0f555b7ec74ad493d2f70a4f4040db333943dc1c))
* Add validation for negative repeat after values ([dd46174](dd461746a655d716ef142d96a2bcef5615de3dd9))
* Lint ([1feb62c](1feb62cc458e939d46d16d24347557e7959ddfb9))
* Make sure to use user discoverability settings when searching list users ([382a788](382a7884be1f37da5c8f657c4b17316d8691dd59))
* Properly decode params in url ([8f27e7e](8f27e7e619ac73716211d838f52c73d7d97aead5))
* Return all users on a list when no search param was provided ([c51ee94](c51ee94ad1d552d69c71adfc2180c7ad0d23235d))
* Don't return email addresses from user search results ([3688bbd](3688bbde20e989397353ea4f7e872b00a53099c2))
* Lint ([77fafd5](77fafd5dc32aee464961be40d5d0ccf82490d02a))
* Increase test timeout ([26e2d0b](26e2d0bddeaea902dba055baf7a4c866a44ba7f1))
* Switch to buster for build image ([59796fd](59796fd4905fca74d26c5541878379cda143a30e))
* Use our own build image as base build image ([b6d7323](b6d7323cdfac958c9740feba1342114ab13a0afd))
* Use golang build image to test migrations ([84bcdbf](84bcdbf937c3be7823fcf8d5fef52e3cbb1c9bde))
* Switch back to alpine for everything, disable arm 32 docker builds ([7ffe9b6](7ffe9b625e441202a704db2774dd66fc38244c6d))


### Dependencies

* *(deps)* Update golang.org/x/sys commit hash to a851e7d (#972)
* *(deps)* Update golang.org/x/sys commit hash to aa78b53 (#973)
* *(deps)* Update golang.org/x/sys commit hash to 528a39c (#974)
* *(deps)* Update golang.org/x/sys commit hash to 437939a (#975)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.1 (#976)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.1.0 (#985)
* *(deps)* Update module github.com/spf13/viper to v1.9.0 (#987)
* *(deps)* Update golang.org/x/crypto commit hash to 089bfa5 (#979)
* *(deps)* Update golang.org/x/term commit hash to 140adaa (#983)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.6.0 (#988)
* *(deps)* Update golang.org/x/sys commit hash to b8560ed (#989)
* *(deps)* Update module github.com/golang-jwt/jwt/v4 to v4.1.0 (#991)
* *(deps)* Update golang.org/x/sys commit hash to 92d5a99 (#992)
* *(deps)* Update module github.com/swaggo/swag to v1.7.3 (#990)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.6.1 (#993)
* *(deps)* Update golang.org/x/sys commit hash to 1cf2251 (#994)
* *(deps)* Update golang.org/x/sys commit hash to 39ccf1d (#995)
* *(deps)* Update golang.org/x/term commit hash to 03fcf44 (#996)
* *(deps)* Update golang.org/x/oauth2 commit hash to 6b3c2da (#1000)
* *(deps)* Update golang.org/x/sys commit hash to 69063c4 (#1001)
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.0 (#1004)
* *(deps)* Update postgres docker tag to v14 (#1005)
* *(deps)* Update module github.com/go-redis/redis/v8 to v8.11.4 (#1003)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.9 (#1008)
* *(deps)* Update golang.org/x/sys commit hash to 9d821ac (#1009)
* *(deps)* Update golang.org/x/sys commit hash to 0ec99a6 (#1010)
* *(deps)* Update golang.org/x/sys commit hash to 9d61738 (#1011)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.2 (#1012)
* *(deps)* Update golang.org/x/sys commit hash to 8e51046 (#1016)
* *(deps)* Update golang.org/x/sys commit hash to d6a326f (#1017)
* *(deps)* Update module github.com/swaggo/swag to v1.7.4 (#1018)
* *(deps)* Update golang.org/x/sys commit hash to 711f33c (#1019)
* *(deps)* Update golang.org/x/sys commit hash to 69cdffd (#1020)
* *(deps)* Update golang.org/x/oauth2 commit hash to ba495a6 (#1022)
* *(deps)* Update golang.org/x/image commit hash to 6944b10 (#1023)
* *(deps)* Update golang.org/x/sys commit hash to 6e78728 (#1024)
* *(deps)* Update golang.org/x/sys commit hash to b3129d9 (#1025)
* *(deps)* Update golang.org/x/sys commit hash to 611d5d6 (#1026)
* *(deps)* Update golang.org/x/sys commit hash to 39c9dd3 (#1027)
* *(deps)* Update golang.org/x/sys commit hash to a2f17f7 (#1028)
* *(deps)* Update golang.org/x/sys commit hash to 4dd7244 (#1029)
* *(deps)* Update golang.org/x/sys commit hash to ae416a5 (#1030)
* *(deps)* Update golang.org/x/sys commit hash to 7861aae (#1031)
* *(deps)* Update golang.org/x/oauth2 commit hash to d3ed0bb (#1032)
* *(deps)* Update module github.com/labstack/gommon to v0.3.1 (#1033)
* *(deps)* Update golang.org/x/sys commit hash to c75c477 (#1034)
* *(deps)* Update golang.org/x/sys commit hash to ebca88c (#1035)
* *(deps)* Update golang.org/x/sys commit hash to e0b2ad0 (#1037)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.3 (#1038)
* *(deps)* Update golang.org/x/crypto commit hash to ceb1ce7 (#1041)
* *(deps)* Update module github.com/lib/pq to v1.10.4 (#1040)
* *(deps)* Update golang.org/x/sys commit hash to 51b60fd (#1042)
* *(deps)* Update golang.org/x/sys commit hash to 99a5385 (#1043)
* *(deps)* Update golang.org/x/sys commit hash to f221eed (#1044)
* *(deps)* Update golang.org/x/sys commit hash to 0c823b9 (#1045)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.4 (#1046)
* *(deps)* Update golang.org/x/sys commit hash to 0a5406a (#1048)
* *(deps)* Update golang.org/x/crypto commit hash to b4de73f (#1047)
* *(deps)* Update module github.com/ulule/limiter/v3 to v3.9.0 (#1049)
* *(deps)* Update golang.org/x/crypto commit hash to ae814b3 (#1050)
* *(deps)* Update golang.org/x/sys commit hash to dee7805 (#1051)
* *(deps)* Update golang.org/x/sys commit hash to ef496fb (#1052)
* *(deps)* Update golang.org/x/sys commit hash to fe61309 (#1054)
* *(deps)* Update module github.com/swaggo/swag to v1.7.6 (#1055)
* *(deps)* Update golang.org/x/crypto commit hash to 5770296 (#1056)
* *(deps)* Update module github.com/golang-jwt/jwt/v4 to v4.2.0 (#1057)
* *(deps)* Update golang.org/x/sys commit hash to 94396e4 (#1058)
* *(deps)* Update golang.org/x/sys commit hash to 97ca703 (#1059)
* *(deps)* Update golang.org/x/crypto commit hash to 4570a08 (#1062)
* *(deps)* Update golang.org/x/sys commit hash to 798191b (#1061)
* *(deps)* Update golang.org/x/sys commit hash to af8b642 (#1063)
* *(deps)* Update module github.com/spf13/viper to v1.10.0 (#1064)
* *(deps)* Update golang.org/x/sys commit hash to 03aa0b5 (#1067)
* *(deps)* Update golang.org/x/sys commit hash to 3b038e5 (#1068)
* *(deps)* Update module github.com/spf13/cobra to v1.3.0 (#1070)
* *(deps)* Update golang.org/x/sys commit hash to 4825e8c (#1071)
* *(deps)* Update module github.com/spf13/viper to v1.10.1 (#1072)
* *(deps)* Update golang.org/x/crypto commit hash to e495a2d (#1073)
* *(deps)* Update golang.org/x/sys commit hash to 4abf325 (#1074)
* *(deps)* Update golang.org/x/sys commit hash to 1d35b9e (#1075)
* *(deps)* Update module github.com/magefile/mage to v1.12.0 (#1076)
* *(deps)* Update module github.com/magefile/mage to v1.12.1 (#1077)
* *(deps)* Update module github.com/getsentry/sentry-go to v0.12.0 (#1079)
* *(deps)* Update module github.com/swaggo/swag to v1.7.8 (#1080)
* *(deps)* Update module github.com/spf13/afero to v1.7.0 (#1078)
* *(deps)* Update module github.com/spf13/afero to v1.7.1 (#1081)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.10 (#1082)
* *(deps)* Update module github.com/spf13/afero to v1.8.0 (#1083)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.6.2 (#1084)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.6.3 (#1089)
* *(deps)* Update golang.org/x/sys commit hash to a018aaa (#1088)
* *(deps)* Update golang.org/x/sys commit hash to 5a964db (#1090)
* *(deps)* Update golang.org/x/crypto commit hash to 5e0467b (#1091)
* *(deps)* Update golang.org/x/sys commit hash to da31bd3 (#1093)
* *(deps)* Update module github.com/prometheus/client_golang to v1.12.0 (#1094)
* *(deps)* Update golang.org/x/crypto commit hash to e04a857 (#1097)
* *(deps)* Update golang.org/x/crypto commit hash to aa10faf (#1098)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.11 (#1099)
* *(deps)* Update golang.org/x/crypto commit hash to 198e437 (#1100)
* *(deps)* Update golang.org/x/sys commit hash to 99c3d69 (#1101)
* *(deps)* Update module github.com/prometheus/client_golang to v1.12.1 (#1102)
* *(deps)* Update klakegg/hugo docker tag to v0.92.0 (#1103)
* *(deps)* Update klakegg/hugo docker tag to v0.92.1 (#1104)
* *(deps)* Update golang.org/x/crypto commit hash to 30dcbda (#1105)
* *(deps)* Update module github.com/swaggo/swag to v1.7.9 (#1106)
* *(deps)* Update golang.org/x/sys commit hash to 1c1b9b1 (#1107)
* *(deps)* Update module github.com/spf13/afero to v1.8.1 (#1108)
* *(deps)* Update golang.org/x/sys commit hash to 5739886 (#1110)
* *(deps)* Update golang.org/x/crypto commit hash to 20e1d8d (#1111)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.5 (#1112)
* *(deps)* Update golang.org/x/crypto commit hash to bba287d (#1113)
* *(deps)* Update golang.org/x/crypto commit hash to dad3315 (#1114)
* *(deps)* Update module github.com/golang-jwt/jwt/v4 to v4.3.0 (#1117)
* *(deps)* Update golang.org/x/sys commit hash to 3681064 (#1116)
* *(deps)* Update golang.org/x/crypto commit hash to db63837 (#1115)
* *(deps)* Update golang.org/x/crypto commit hash to f4118a5 (#1118)
* *(deps)* Update golang.org/x/crypto commit hash to 8634188 (#1121)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.6 (#1122)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.7 (#1123)
* *(deps)* Update module github.com/swaggo/swag to v1.8.0 (#1124)
* *(deps)* Update golang.org/x/sys commit hash to 0005352 (#1125)
* *(deps)* Update golang.org/x/sys commit hash to f242548 (#1126)
* *(deps)* Update klakegg/hugo docker tag to v0.92.2 (#1127)
* *(deps)* Update golang.org/x/sys commit hash to dbe011f (#1129)
* *(deps)* Update golang.org/x/sys commit hash to 95c6836 (#1130)
* *(deps)* Update golang.org/x/oauth2 commit hash to ee48083 (#1128)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.12 (#1132)
* *(deps)* Update golang.org/x/sys commit hash to 4e6760a (#1131)
* *(deps)* Update golang.org/x/image commit hash to 723b81c (#1133)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.7.0 (#1134)
* *(deps)* Update klakegg/hugo docker tag to v0.93.0 (#1135)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.8 (#1136)
* *(deps)* Update klakegg/hugo docker tag to v0.93.2 (#1137)
* *(deps)* Update golang.org/x/sys commit hash to 22a9840 (#1138)
* *(deps)* Update golang.org/x/crypto commit hash to efcb850 (#1139)
* *(deps)* Update golang.org/x/oauth2 commit hash to 6242fa9 (#1140)
* *(deps)* Update golang.org/x/sys commit hash to b874c99 (#1141)
* *(deps)* Update klakegg/hugo docker tag to v0.93.3 (#1142)
* *(deps)* Update module github.com/labstack/echo/v4 to v4.7.1 (#1146)
* *(deps)* Update module github.com/stretchr/testify to v1.7.1 (#1148)
* *(deps)* Update module github.com/swaggo/swag to v1.8.1 (#1156)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.11 (#1143)
* *(deps)* Update module github.com/spf13/cobra to v1.4.0 (#1145)
* *(deps)* Update module github.com/lib/pq to v1.10.5 (#1157)
* *(deps)* Update module github.com/spf13/viper to v1.11.0 (#1159)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.12 (#1162)
* *(deps)* Update module github.com/prometheus/client_golang to v1.12.2 (#1166)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.13 (#1165)
* *(deps)* Update module github.com/coreos/go-oidc/v3 to v3.2.0 (#1164)
* *(deps)* Update module github.com/swaggo/swag to v1.8.2 (#1167)
* *(deps)* Update module github.com/lib/pq to v1.10.6 (#1169)
* *(deps)* Update module gopkg.in/yaml.v3 to v3.0.1 (#1179)
* *(deps)* Update module github.com/imdario/mergo to v0.3.13 (#1178)
* *(deps)* Update module github.com/stretchr/testify to v1.7.2 (#1182)
* *(deps)* Update module github.com/swaggo/swag to v1.8.3 (#1185)
* *(deps)* Update module github.com/spf13/cobra to v1.5.0 (#1192)
* *(deps)* Update module github.com/golang-jwt/jwt/v4 to v4.4.2 (#1193)
* *(deps)* Update module github.com/stretchr/testify to v1.8.0 (#1191)
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.8.0 (#1168)
* *(deps)* Update module github.com/mattn/go-sqlite3 to v1.14.14 (#1194)
* *(deps)* Update golang.org/x/term digest to 065cf7b (#1207)
* *(deps)* Update golang.org/x/image digest to 41969df (#1203)
* *(deps)* Update module github.com/yuin/goldmark to v1.4.13 (#1209)
* *(deps)* Update golang.org/x/crypto digest to 0559593 (#1202)
* *(deps)* Update module github.com/spf13/afero to v1.9.0 (#1210)
* *(deps)* Update module github.com/gabriel-vasile/mimetype to v1.4.1 (#1208)
* *(deps)* Update golang.org/x/sync digest to 0de741c (#1205)
* *(deps)* Update github.com/c2h5oh/datasize digest to 859f65c (#1201)
* *(deps)* Update golang.org/x/oauth2 digest to 2104d58 (#1204)
* *(deps)* Update golang.org/x/sys digest to c0bba94 (#1206)
* *(deps)* Update golang.org/x/oauth2 digest to c8730f7 (#1214)
* *(deps)* Update module github.com/spf13/afero to v1.9.2 (#1215)
* *(deps)* Update module github.com/swaggo/swag to v1.8.4 (#1216)
* *(deps)* Update module github.com/spf13/viper to v1.12.0 (#1180)
* *(deps)* Update golang.org/x/sys digest to 1609e55 (#1217)
* *(deps)* Update module github.com/go-testfixtures/testfixtures/v3 to v3.8.1 (#1226)
* *(deps)* Update module go to 1.18 (#1225)

### Documentation
* Add docker-compose example with no proxy ([4255bc3](4255bc3a945b6fe4314e3cd3f62908dd1be1ff4a))
* Add another youtube tutorial ([dbd6f36](dbd6f36da6e56355993cc1411379997e26c88b36))
* Fix api url in docker examples without a proxy ([68998e9](68998e90a446569869fb150bd5fc0739f496b066))
* Make sure all links to vikunja pages are https ([cc612d5](cc612d505f22e5d895b6ebda61fe62498634cec5))
* Update backup instructions ([4829c89](4829c899400544ad27cacfb7d19b40988302a413))
* Add postgres to docker-compose examples ([2aea169](2aea1691cf33b7d9e03fbe2c711af7d8f76d9724))
* Improve development docs ([9bf32aa](9bf32aae99a7e69cce0cd4477e8fc8ddcaea25ea))
* Add another tutorial link ([1fa74cb](1fa74cba6407c2b694b14f8439f1492476433d62))
* Improve wording for systemd ([13561f2](13561f211493903b17c856b3010345ea9df725d4))
* Update testing ([da318e3](da318e3db15121ba864db8450a76ba9ed18b9fd5))
* Add guide for Synology NAS ([049ae39](049ae39c62079f77921b7a9fad5023b2c1c0c1c5))


### Features

* *(docs)* Add details of using NGINX Proxy Manager to the Reverse Proxy docs (#13)
* *(docs)* Add versions explanation
* *(mail)* Don't try to authenticate when no username and password was provided* Add better error logs for mage commands ([bb086eb](bb086eb9f87669f844c283d42ea9ca9f3f5a7877))
* Expose if task comments are enabled or not in /info ([ae8db17](ae8db176db57fa6176e00b87924f70352332ca66))
* Improve account deletion email grammar (#1006) ([dcb52c0](dcb52c00f1c6b3217e2b508d7799fc83adb3b055))
* Add more debug logging when deleting users ([8f55af0](8f55af07c936218487ec94e65c6673fbddd0cdb5))
* Don't require a password for data export from users authenticated with third-party auth ([9eca971](9eca971c938699d481915fb6e14c765aea1fa3b5))
* Expose if a user is a local user through its jwt token ([516c812](516c812043e77be7f834ae1326d13d39e156ef77))
* Expose if a user is a local user through the /user endpoint ([2683ef2](2683ef23d538eb846d5d799798fa82cca70dc017))
* Enable rate limit for unauthenticated routes ([093d0c6](093d0c65ca6338358dbd1df904daadd7808f2817))
* Use wallpaper topic for default unsplash background list ([88a2ced](88a2cede19f1844814530af948c3cc5a0b026419))
* Gravatar - Lowercase emails before MD5 hash (#10) ([36bf3d2](36bf3d216a7be28e917e2816a9e5da43439f2c20))
* Add marble avatar (#1060) ([73ee696](73ee696fc3cf941af2d2c2cf81224aa01f93234e))
* Save user language in the settings ([a98119f](a98119f2d670a11efab6008129b767f9208f8113))
* Add time zone setting for reminders (#1092) ([61d49c3](61d49c3a56a59e52ce407b858ddd4aa573dbee9d))
* Add long-lived api tokens (#1085) ([1322cb1](1322cb16d76a40ad90631e3e091da0f0d44957a9))
* Upgrade golangci-lint to 1.45.2 ([5cf263a](5cf263a86f954a38cbfafb6b0857bf591f82a811))
* Add date math for filters (#1086) ([0a1d8c9](0a1d8c940410b03a78016ac6110883ca05484816))
* Add migration to create BlurHash strings for all list backgrounds ([362706b](362706b38d52720b5a1615e185a985b7708168f7))
* Generate a BlurHash when uploading a new image ([f83b09a](f83b09af59ed25425a16824ccf48d903c81e861a))
* Save BlurHash from unsplash when selecting a photo from unsplash ([2ec7d7a](2ec7d7a8a85cc12c07d20cfab9b90a78a7857eb6))
* Return BlurHash for unsplash search results ([6df8658](6df865876df961f2bec476126bf6e7fbe5d43e0e))
* Add caldav tokens (#1065) ([e4b50e8](e4b50e84a44f809cc829c2fdb6f52b03b40a367b))
* Ability to serve static files (#1174) ([acaa850](acaa85083f2bebbc67608ae0f454ed5e9a3ef8a0))
* Restrict max avatar size ([2f25b48](2f25b48869f59256bf7d692c4486c64c30b85e5e))
* Send overdue tasks email notification at 9:00 in the user's time zone ([7eb3b96](7eb3b96a4465ca6648572b07c506c06f2c28c375))
* Add setting to change overdue tasks reminder email time ([8869adf](8869adfc276f674b686bf68f949d7efbb417e55b))
* Allow only the authors of task comments to edit them ([01271c4](01271c4c0111b3b040dcb9a0d502d31078ad6d4b))
* Migrate away from gomail ([30e0e98](30e0e98f7738e36698990523377f47edcbf6806c))
* Embed the vikunja logo as inline attachment ([f4f8450](f4f8450d166f1a836eea202dd0340d2156d3dfe9))
* Use embed fs directly to embed the logo in mails ([73c4c39](73c4c399e5d610bb713f1e9feab543e0425ee959))
* Use actual uuids for tasks ([62325de](62325de9cd5da5b70987081956a28e7baa907081))
* Add issue template ([117f6b3](117f6b38e1d35c09f2657975ea75dcfedcd8425d))


### Miscellaneous Tasks

* *(ci)* Use latest version of s3 plugin
* *(ci)* Sign drone config
* *(docs)* Update docs about compiling from source
* *(docs)* Redirect properly from /docs/docs
* *(docs)* Add new mailer option to docs
* *(docs)* Clarify openid setup with environment variables
* *(docs)* Add frontendurl to all example configs
* *(mage)* Don't set api packages when they are not used* Sign drone config ([1d8d0f1](1d8d0f140e4f2a59947167bd597e5f12b84b009d))
* Cleanup namespace creation ([b60c69c](b60c69c5a8c004a780b989cf0bb8ab6455086b0f))
* Generate swagger docs ([ba2bdff](ba2bdff39109db9ecc4b525e39e2642b41ac03b8))
* Go mod tidy ([726a517](726a517bec731f1af8e3186e280718fef02cadf7))
* Upgrade trello api wrapper and remove fork ([7e99618](7e99618319547c7e7dfa2cc063f654300f7074fb))
* Use our custom build image to build docker image ([251b877](251b877015761fdd2b8dbd18cd8ec696dc374103))
* Update golangci-lint ([430057a](430057a404b04e75c62a15693f479c6fc8e63189))


### Other

* *(other)* Healthcheck endpoint (#998)
* *(other)* Added the ability to configure the JWT expiry date using a new server.jwtttl config parameter. (#999)
* *(other)* Enable a list to be moved across namespaces (#1096)
* *(other)* A bunch of dependency updates at once (#1155)
* *(other)* Add client-cert parameters of the Go pq driver to the Vikunja config (#1161)
* *(other)* Add exec to run script to run app as PID 1 (#1200)

## [0.18.1] - 2021-09-08

### Fixed

* Docs: Add another third-party tutorial link
* Don't try to export items which do not have a parent
* fix(deps): update golang.org/x/sys commit hash to 6f6e228 (#970)
* fix(deps): update golang.org/x/sys commit hash to c212e73 (#971)
* Fix exporting tasks from archived lists
* Fix lint
* Fix tasks not exported
* Fix tmp export file created in the wrong path

## [0.18.0] - 2021-09-05

### Added

* Add default list setting (#875)
* Add menu link to Vikunja Cloud in docs
* Add more logging and better error messages for openid authentication + clarify docs
* Add more logging for test data api endpoint
* Add searching for tasks by index
* Add setting for first day of the week
* Add support of Unix socket (#912)
* Add truncate parameter to test fixtures setup
* Notify the user after three failed login attempts
* Reorder tasks, lists and kanban buckets (#923)
* Send a notification on failed TOTP
* Task mentions (#926)
* Try to get more information about the user when authenticating with openid
* User account deletion (#937)
* User Data Export and import (#967)

### Changed

* Allow running migration 20210711173657 multiple times to fix issues when it didn't completely run through previously
* Better logging for errors while importing a bunch of tasks
* Change task title to TEXT instead of varchar(250) to allow for longer task titles
* Disable the user account after 10 failed password attempts
* Docs: Add a note about default password
* Docs: Add another youtube tutorial
* Docs: Add ios to the list of not working caldav clients
* Docs: Add k8s-at-home Helm Chart for Vikunja
* Docs: Add other installation resources
* Docs: Add translation docs
* Docs: Fix rewrite rules in apache example configs
* Docs: Translation now happening at crowdin
* Docs: Update translation guidelines
* Don't fail when removing the last bucket in migration from other services
* Don't notify the user who created the team
* Don't use the mariadb root user in docker-compose examples
* Ensure case insensitive search on postgres (#927)
* Increase test timeout
* Only filter out failing openid providers if multiple are configured and one of them failed
* Only send an email about failed totp after three failed attempts
* Rearrange setting frontend url in config
* Refactor user email confirmation + password reset handling (#919)
* Rename and sign drone config
* Replace jwt-go with github.com/golang-jwt/jwt
* Reset failed totp attempts when logging in successfully
* Save user tokens as text and not varchar
* Save user tokens as varchar(450) and not text to fix mysql indexing issues
* Set todoist migration redirect url to the frontend url by default
* Show config full paths and env variables with config options
* Switch the :latest docker image tag to contain the latest release instead of the latest unstable
* Tune test db server settings to speed up tests (#939)

### Fixed

* Fix authentication callback
* Fix duplicating empty lists
* Fix error handling when deleting an attachment file
* Fix error when searching for a namespace returned no results
* Fix error when searching for a namespace with subscribers
* Fix goimports
* Fix importing archived projects and done items from todoist
* Fix jwt middleware
* Fix lint
* Fix mapping task priorities from Vikunja to calDAV
* Fix moving the done bucket around
* Fix old references to master in docs
* Fix panic on invalid smtp config
* Fix parsing openid config when using a json config file
* Fix saving pointer values to memory keyvalue
* Fix saving reminders of repeating tasks
* Fix setting a saved filter as favorite
* Fix setting task favorite status of related tasks
* Fix setting up keyvalue storage in tests
* Fix swagger docs for create requests
* Fix task relations not getting properly cleaned up when deleting them
* Fix tests & lint
* Make sure a bucket exists or use the default bucket when importing tasks
* Make sure all associated entities of a task are deleted when the task is deleted
* Make sure list / task favorites are set per user, not per entity (#915)
* Make sure the configured frontend url always has a / at the end
* Refactor & fix storing struct-values in redis keyvalue
* Todoist migration: don't panic if no reminder was found for task

### Dependency updates

* fix(deps): update golang.org/x/sys commit hash to 63515b4 (#959)
* fix(deps): update golang.org/x/sys commit hash to 97244b9 (#965)
* fix(deps): update golang.org/x/sys commit hash to f475640 (#962)
* fix(deps): update golang.org/x/sys commit hash to f4d4317 (#961)
* fix(deps): update module github.com/lib/pq to v1.10.3 (#963)
* Update alpine Docker tag to v3.13 (#884)
* Update alpine Docker tag to v3.14 (#889)
* Update golang.org/x/crypto commit hash to 0a44fdf (#944)
* Update golang.org/x/crypto commit hash to 0ba0e8f (#943)
* Update golang.org/x/crypto commit hash to 32db794 (#949)
* Update golang.org/x/crypto commit hash to 5ff15b2 (#891)
* Update golang.org/x/crypto commit hash to a769d52 (#916)
* Update golang.org/x/image commit hash to 775e3b0 (#880)
* Update golang.org/x/image commit hash to a66eb64 (#900)
* Update golang.org/x/image commit hash to e6eecd4 (#893)
* Update golang.org/x/net commit hash to 37e1c6af
* Update golang.org/x/oauth2 commit hash to 14747e6 (#894)
* Update golang.org/x/oauth2 commit hash to 2bc19b1 (#955)
* Update golang.org/x/oauth2 commit hash to 6f1e639 (#931)
* Update golang.org/x/oauth2 commit hash to 7df4dd6 (#952)
* Update golang.org/x/oauth2 commit hash to a41e5a7 (#902)
* Update golang.org/x/oauth2 commit hash to a8dc77f (#896)
* Update golang.org/x/oauth2 commit hash to bce0382 (#895)
* Update golang.org/x/oauth2 commit hash to d040287 (#888)
* Update golang.org/x/oauth2 commit hash to f6687ab (#862)
* Update golang.org/x/oauth2 commit hash to faf39c7 (#935)
* Update golang.org/x/sys commit hash to 00dd8d7 (#953)
* Update golang.org/x/sys commit hash to 15123e1 (#946)
* Update golang.org/x/sys commit hash to 1e6c022 (#947)
* Update golang.org/x/sys commit hash to 30e4713 (#945)
* Update golang.org/x/sys commit hash to 41cdb87 (#956)
* Update golang.org/x/sys commit hash to 7d9622a (#948)
* Update golang.org/x/sys commit hash to bfb29a6 (#951)
* Update golang.org/x/sys commit hash to d867a43 (#934)
* Update golang.org/x/sys commit hash to e5e7981 (#933)
* Update golang.org/x/sys commit hash to f52c844 (#954)
* Update golang.org/x/term commit hash to 6886f2d (#887)
* Update module getsentry/sentry-go to v0.11.0 (#869)
* Update module github.com/coreos/go-oidc to v3 (#885)
* Update module github.com/gabriel-vasile/mimetype to v1.3.1 (#904)
* Update module github.com/golang-jwt/jwt to v3.2.2 (#928)
* Update module github.com/golang-jwt/jwt to v4 (#930)
* Update module github.com/go-redis/redis/v8 to v8.11.0 (#903)
* Update module github.com/go-redis/redis/v8 to v8.11.1 (#925)
* Update module github.com/go-redis/redis/v8 to v8.11.2 (#932)
* Update module github.com/go-redis/redis/v8 to v8.11.3 (#942)
* Update module github.com/iancoleman/strcase to v0.2.0 (#918)
* Update module github.com/labstack/echo/v4 to v4.4.0 (#917)
* Update module github.com/labstack/echo/v4 to v4.5.0 (#929)
* Update module github.com/mattn/go-sqlite3 to v1.14.8 (#921)
* Update module github.com/spf13/cobra to v1.2.0 (#905)
* Update module github.com/spf13/cobra to v1.2.1 (#906)
* Update module github.com/spf13/viper to v1.8.0 (#890)
* Update module github.com/spf13/viper to v1.8.1 (#899)
* Update module github.com/swaggo/swag to v1.7.1 (#936)
* Update module github.com/yuin/goldmark to v1.3.8 (#892)
* Update module github.com/yuin/goldmark to v1.3.9 (#901)
* Update module github.com/yuin/goldmark to v1.4.0 (#908)
* Update module go-redis/redis/v8 to v8.10.0 (#882)
* Update module go-redis/redis/v8 to v8.7.1 (#807)
* Update module go-testfixtures/testfixtures/v3 to v3.6.1 (#868)
* Update module lib/pq to v1.10.2 (#865)
* Update module prometheus/client_golang to v1.11.0 (#879)
* Update module yuin/goldmark to v1.3.6 (#863)
* Update module yuin/goldmark to v1.3.7 (#867)
* Update monachus/hugo Docker tag to v0.75.1 (#940)

## [0.17.1] - 2021-06-09

### Fixed

* Fix parsing openid config when using a json config file

## [0.17.0] - 2021-05-14

### Added

* Add a "done" option to kanban buckets (#821)
* Add arm64 builds
* Add basic auth for metrics endpoint
* Add bucket limit validation
* Add crud endpoints for notifications (#801)
* Add endpoint to remove a list background
* Add events (#777)
* Add github funding link
* Add link share password authentication (#831)
* Add names for link shares (#829)
* Add notifications package for easy sending of notifications (#779)
* Add reminders for overdue tasks (#832)
* Add repeat monthly setting for tasks (#834)
* Add security information to readme
* Add separate docker manifest file for latest docker images
* Add systemd service file to linux packages
* Add test for moving a task to another list
* Enable searching users by full email or name
* Expose tls parameter of Go MySQL driver to config file (#855)
* Pagingation for tasks in kanban buckets (#805)

### Changed

* Change keyvalue.Get to return if a value exists or not instead of an error
* Change main branch to main
* Change test file names to unstable
* Change the name of the newly created bucket from "New Bucket" to "Backlog"
* Change unstable versions in migration tests
* Check if we're on main and change the version name accordingly if that's the case
* Cleanup listener names
* Cleanup old docs themes submodule
* Disable deb repo in drone
* Don't keep old releases from os packages when releasing for master
* Don't try to get users for tasks if no tasks were found when looking for reminders
* Explicitly add docker build step for latest
* Explicitly check if there are Ids before trying to get items by a list of Ids
* Improve duration format of overdue tasks in reminders
* Improve loading labels performance (#824)
* Improve sending overdue task reminders by only sending one for all overdue tasks
* Make sure all tables are properly pluralized
* Only send reminders for undone tasks
* Re-Enable migration test steps in pipeline
* Refactor getting all namespaces
* Remove unused tools from tools.go
* Run all lint checks at once
* Send a notification to the user when they are added to the list
* Show empty avatar when the user was not found
* Subscribe a user to a task when they are assigned to it
* Subscriptions and notifications for namespaces, tasks and lists (#786)
* Switch building the docs to download the theme instead of building
* Switch telegram notifications to matrix notifications
* Temporarily disable migration step
* Temporary build fix
* Update changelog
* Update copyright year
* Update README (#858)
* Use golang's tzdata package to handle time zones

### Fixed

* Explicitly set darwin-10.15 when building binaries
* Fix build
* Fix checking list rights when accessing a bucket
* Fix /dav/principals/*/ throwing a server error when accessed with GET instead of PROPFIND (#769)
* Fix deleting task relations
* Fix docs
* Fix drone file
* Fix due dates with times when migrating from todoist
* Fix event error handler retrying infinitely
* Fix filter for task index
* Fix getting lists for shared, favorite and saved lists namespace
* Fix getting user info from /user endpoint for link shares
* Fix IncrBy and DecrBy in memory keyvalue implementation if there was no value set previously
* Fix lint
* Fix matrix notify room id
* Fix moving repeating tasks to the done bucket
* Fix multiarch docker image building
* Fix not able to make saved filters favorite
* Fix notifications table not being created on initial setup
* Fix resetting the bucket limit
* Fix retrieving over openid providers if there are none
* Fix sending notifications to users if the user object didn't have an email
* Fix setting the user in created_by when uploading an attachment
* Fix shared lists showing up twice
* Fix tests
* Fix the shared lists pseudo namespace containing owned lists
* Fix unstable version build file names
* Fix user uploaded avatars
* Pin golang alpine builder image to 3.12 to fix builds on arm
* Revert "Update alpine Docker tag to v3.13 (#768)"

### Dependency Updates

* Update alpine Docker tag to v3.13 (#768)
* Update github.com/gordonklaus/ineffassign commit hash to 2e10b26 (#803)
* Update github.com/gordonklaus/ineffassign commit hash to d0e41b2 (#780)
* Update golang.org/x/crypto commit hash to 0c34fe9 (#822)
* Update golang.org/x/crypto commit hash to 3497b51 (#853)
* Update golang.org/x/crypto commit hash to 38f3c27 (#854)
* Update golang.org/x/crypto commit hash to 4f45737 (#836)
* Update golang.org/x/crypto commit hash to 513c2a4 (#817)
* Update golang.org/x/crypto commit hash to 5bf0f12 (#839)
* Update golang.org/x/crypto commit hash to 5ea612d (#797)
* Update golang.org/x/crypto commit hash to 83a5a9b (#840)
* Update golang.org/x/crypto commit hash to b8e89b7 (#793)
* Update golang.org/x/crypto commit hash to c07d793 (#861)
* Update golang.org/x/crypto commit hash to cd7d49e (#860)
* Update golang.org/x/crypto commit hash to e6e6c4f (#816)
* Update golang.org/x/crypto commit hash to e9a3299 (#851)
* Update golang.org/x/image commit hash to 4410531 (#788)
* Update golang.org/x/image commit hash to 55ae14f (#787)
* Update golang.org/x/image commit hash to 7319ad4 (#852)
* Update golang.org/x/image commit hash to ac19c3e (#798)
* Update golang.org/x/oauth2 commit hash to 0101308 (#776)
* Update golang.org/x/oauth2 commit hash to 01de73c (#762)
* Update golang.org/x/oauth2 commit hash to 16ff188 (#789)
* Update golang.org/x/oauth2 commit hash to 22b0ada (#823)
* Update golang.org/x/oauth2 commit hash to 2e8d934 (#827)
* Update golang.org/x/oauth2 commit hash to 5366d9d (#813)
* Update golang.org/x/oauth2 commit hash to 5e61552 (#833)
* Update golang.org/x/oauth2 commit hash to 6667018 (#783)
* Update golang.org/x/oauth2 commit hash to 81ed05c (#848)
* Update golang.org/x/oauth2 commit hash to 8b1d76f (#764)
* Update golang.org/x/oauth2 commit hash to 9bb9049 (#796)
* Update golang.org/x/oauth2 commit hash to af13f52 (#773)
* Update golang.org/x/oauth2 commit hash to ba52d33 (#794)
* Update golang.org/x/oauth2 commit hash to cd4f82c (#815)
* Update golang.org/x/oauth2 commit hash to d3ed898 (#765)
* Update golang.org/x/oauth2 commit hash to f9ce19e (#775)
* Update golang.org/x/sync commit hash to 036812b (#799)
* Update golang.org/x/term commit hash to 6a3ed07 (#800)
* Update golang.org/x/term commit hash to 72f3dc4 (#828)
* Update golang.org/x/term commit hash to a79de54 (#850)
* Update golang.org/x/term commit hash to b80969c (#843)
* Update golang.org/x/term commit hash to c04ba85 (#849)
* Update golang.org/x/term commit hash to de623e6 (#818)
* Update golang.org/x/term commit hash to f5beecf (#845)
* Update module adlio/trello to v1.9.0 (#825)
* Update module coreos/go-oidc to v3 (#760)
* Update module gabriel-vasile/mimetype to v1.2.0 (#812)
* Update module gabriel-vasile/mimetype to v1.3.0 (#857)
* Update module getsentry/sentry-go to v0.10.0 (#792)
* Update module go-redis/redis/v8 to v8.4.10 (#771)
* Update module go-redis/redis/v8 to v8.4.11 (#774)
* Update module go-redis/redis/v8 to v8.4.9 (#770)
* Update module go-redis/redis/v8 to v8.5.0 (#778)
* Update module go-redis/redis/v8 to v8.6.0 (#795)
* Update module go-sql-driver/mysql to v1.6.0 (#826)
* Update module go-testfixtures/testfixtures/v3 to v3.5.0 (#761)
* Update module go-testfixtures/testfixtures/v3 to v3.6.0 (#838)
* Update module iancoleman/strcase to v0.1.3 (#766)
* Update module imdario/mergo to v0.3.12 (#811)
* Update module jgautheron/goconst to v1 (#804)
* Update module labstack/echo/v4 to v4.2.0 (#785)
* Update module labstack/echo/v4 to v4.2.1 (#810)
* Update module labstack/echo/v4 to v4.2.2 (#830)
* Update module labstack/echo/v4 to v4.3.0 (#856)
* Update module lib/pq to v1.10.0 (#809)
* Update module lib/pq to v1.10.1 (#841)
* Update module mattn/go-sqlite3 to v1.14.7 (#835)
* Update module olekukonko/tablewriter to v0.0.5 (#782)
* Update module prometheus/client_golang to v1.10.0 (#819)
* Update module spf13/afero to v1.6.0 (#820)
* Update module spf13/cobra to v1.1.2 (#781)
* Update module spf13/cobra to v1.1.3 (#784)
* Update module src.techknowlogick.com/xgo to v1.3.0+1.16.0 (#791)
* Update module src.techknowlogick.com/xgo to v1.4.0+1.16.2 (#814)
* Update module stretchr/testify to v1.7.0 (#763)

## [0.16.1] - 2021-04-22

### Fixed

* Fix checking list rights when accessing a bucket
* Remove old deb-structure ci step
* Fix docker from

## [0.16.0] - 2021-01-10

### Added

* Add colors for caldav (#738)
* Add email reminders (#743)
* Add "like" filter comparator
* Add login via email (#740)
* Add Microsoft Todo migration (#737)
* Add name field to users
* Add support for migrating todoist boards (#732)
* Add task filter for assignees (#746)
* Add task filter for labels (#747)
* Add task filter for lists and namespaces (#748)
* Add task filter for reminders (#745)
* Add task filters for kanban
* Add testing endpoint to reset db tables (#716)
* Add tests for sending task reminders (#757)
* Add trello migration (#734)
* Authentication with OpenID Connect providers (#713)

### Fixed

* Fix completion status in DAV for OpenTasks and multiline descriptions (#697)
* Fix docs about caldav tasks.org
* Fix drone badge in README
* Fix getting current user when updating avatar or user name
* Fix go header lint
* Fix /info endpoint 500 error when no openid providers were configured
* Fix missing auto increments from b0d4902406 on mysql
* Fix not possible to create tasks if metrics were enabled
* Fix password reset without a reseet token
* Fix task updated timestamp not being updated in the response after updating a task

### Changed

* Change avatar endpoint
* Change license to AGPLv3
* Clarify docs about cors configuration
* Don't create a list identifier by default
* Make sure all int64 db fields are using bigint when actually storing the data (#741)
* Make sure a password reset token can be used only once
* Make the debian repo structure for buster instead of stretch
* Refactor adding more details to tasks (#739)
* Simplify updating task reminders
* Update code header template
* Update github.com/gordonklaus/ineffassign commit hash to 3b93a88 (#701)
* Update github.com/gordonklaus/ineffassign commit hash to 8eed68e (#755)
* Update github.com/jgautheron/goconst commit hash to b58d7cf (#702)
* Update github.com/jgautheron/goconst commit hash to ccae5bf (#712)
* Update github.com/jgautheron/goconst commit hash to f8e4fe8 (#703)
* Update golang.org/x/crypto commit hash to 0c6587e (#706)
* Update golang.org/x/crypto commit hash to 5f87f34 (#729)
* Update golang.org/x/crypto commit hash to 8b5274c (#733)
* Update golang.org/x/crypto commit hash to 9d13527 (#736)
* Update golang.org/x/crypto commit hash to be400ae (#719)
* Update golang.org/x/crypto commit hash to c8d3bf9 (#710)
* Update golang.org/x/crypto commit hash to eec23a3 (#749)
* Update golang.org/x/image commit hash to 35266b9 (#727)
* Update golang.org/x/lint commit hash to 83fdc39 (#728)
* Update golang.org/x/oauth2 commit hash to 08078c5 (#722)
* Update golang.org/x/oauth2 commit hash to 0b49973 (#718)
* Update golang.org/x/oauth2 commit hash to 9fd6049 (#714)
* Update golang.org/x/sync commit hash to 09787c9 (#725)
* Update golang.org/x/sync commit hash to 67f06af (#695)
* Update golang.org/x/term commit hash to 2321bbc (#731)
* Update golang.org/x/term commit hash to ee85cb9 (#726)
* Update module cweill/gotests to v1.6.0 (#752)
* Update module fzipp/gocyclo to v0.3.1 (#696)
* Update module gabriel-vasile/mimetype to v1.1.2 (#708)
* Update module getsentry/sentry-go to v0.8.0 (#709)
* Update module getsentry/sentry-go to v0.9.0 (#723)
* Update module go-redis/redis/v8 to v8.4.4 (#742)
* Update module go-redis/redis/v8 to v8.4.6 (#756)
* Update module go-redis/redis/v8 to v8.4.7 (#758)
* Update module go-redis/redis/v8 to v8.4.8 (#759)
* Update module lib/pq to v1.9.0 (#717)
* Update module magefile/mage to v1.11.0 (#754)
* Update module mattn/go-sqlite3 to v1.14.5 (#711)
* Update module mattn/go-sqlite3 to v1.14.6 (#751)
* Update module pquerna/otp to v1.3.0 (#705)
* Update module prometheus/client_golang to v1.9.0 (#735)
* Update module spf13/afero to v1.5.0 (#724)
* Update module spf13/afero to v1.5.1 (#730)
* Update module src.techknowlogick.com/xgo to v1.2.0+1.15.6 (#720)
* Update module src.techknowlogick.com/xormigrate to v1.4.0 (#700)
* Update module swaggo/swag to v1.6.9 (#694)
* Update module swaggo/swag to v1.7.0 (#721)
* Update module ulule/limiter/v3 to v3.8.0 (#699)
* Update nfpm config for nfpm v2
* Use db sessions everywere (#750)

## [0.15.1] - 2020-10-20

### Fixed

* Fix not possible to create tasks if metrics were enabled

## [0.15.0] - 2020-10-19

### Added

* Add app support info for DAV (#692)
* Add better tests for namespaces
* Add caldav enabled/disabled to /info endpoint
* Add checks if tasks exist in maps before trying to access them
* Add config option to force ssl connections to connect with the mailer
* Add dav proxy directions to example proxy configurations
* Add docs about using vikunja with utf-8 characters
* Add FreeBSD guide to installation docs
* Add github sponsor link
* Add Golangci Lint (#676)
* Add mage command to create a new migration
* Add option to configure legal urls
* Add rootpath to deb command to not include everything in the deb file
* Add toc to docs
* Add update route to toggle team member admin status
* Add util function to move files
* Disable gocyclo for migration modules
* Favorite lists (#654)
* Favorite tasks (#653)
* Generate config docs from sample config (#684)
* Kanban bucket limits (#652)
* Key-Value Storages (#674)
* Manage users via cli (#632)
* Mention client_max_body_size in nginx proxy settings
* More avatar providers (#622)
* Return rights when reading a single item (#626)
* Saved filters (#655)

### Fixed

* Cleanup references to make
* Don't add a subtask to the top level of tasks to not add it twice in the list
* Fetch tasks for caldav lists (#641)
* Fix building for darwin with mage
* Fix creating lists with non ascii characters (#607)
* Fix decoding active users from redis
* Fix dockerimage build
* Fix docs index links
* Fix duplicating a list with background
* "Fix" gocyclo
* Fix loading list background information for uploaded backgrounds
* Fix migrating items with large items from todoist
* Fix nfpm command in drone
* Fix parsing todoist reminder dates
* Fix reading passwords on windows
* Fix release commands in drone
* Fix release trigger
* Fix release trigger in drone
* Fix token renew for link shares
* Fix trigger for pushing release artifacts to drone
* Fix updating team admin status
* Fix upload avatar not working
* Fix users with disabled totp but not enrolled being unable to login
* Makefile: make add EXTRA_GOFLAG to GOFLAGS (#605)
* Make sure built binary files are executable when compressing with upx
* Make sure lists which would have a duplicate identifier can still be duplicated
* Make sure the metrics map accesses only happen explicitly
* Make sure to copy the permissions as well when moving files
* Make sure to only initialize all variables when needed
* Make sure to require admin rights when modifying list/namespace users to be consistent with teams
* Make sure we have git installed when building os packages
* Make sure we have go installed when building os packages (for build step dependencies)
* Only check if a bucket limit is exceeded when moving a task between buckets
* Only try to download attachments from todoist when there is a url
* Pin telegram notification plugin in drone
* Regenerate swagger docs
* Skip directories when moving build release artefacts in drone
* Support absolute iCal timestamps in CalDAV requests (#691)
* Work around tasks with attachments not being duplicated

### Changed

* Replace renovate tokens with env
* Switch s3 release bucket to scaleway
* Switch to mage (#651)
* Testing improvements (#666)
* Update docs with testmail command + reorder
* Update github.com/asaskevich/govalidator commit hash to 29e1ff8 (#639)
* Update github.com/asaskevich/govalidator commit hash to 50839af (#637)
* Update github.com/asaskevich/govalidator commit hash to 7a23bdc (#657)
* Update github.com/asaskevich/govalidator commit hash to df4adff (#552)
* Update github.com/c2h5oh/datasize commit hash to 48ed595 (#644)
* Update github.com/gordonklaus/ineffassign commit hash to e36bfde (#625)
* Update github.com/jgautheron/goconst commit hash to 8f5268c (#658)
* Update github.com/shurcooL/vfsgen commit hash to 0d455de (#642)
* Update golang.org/x/crypto commit hash to 123391f (#619)
* Update golang.org/x/crypto commit hash to 5c72a88 (#640)
* Update golang.org/x/crypto commit hash to 7f63de1 (#672)
* Update golang.org/x/crypto commit hash to 84dcc77 (#678)
* Update golang.org/x/crypto commit hash to 948cd5f (#609)
* Update golang.org/x/crypto commit hash to 9e8e0b3 (#685)
* Update golang.org/x/crypto commit hash to ab33eee (#608)
* Update golang.org/x/crypto commit hash to afb6bcd (#668)
* Update golang.org/x/crypto commit hash to c90954c (#671)
* Update golang.org/x/crypto commit hash to eb9a90e (#669)
* Update golang.org/x/image commit hash to 4578eab (#663)
* Update golang.org/x/image commit hash to a67d67e (#664)
* Update golang.org/x/image commit hash to e162460 (#665)
* Update golang.org/x/image commit hash to e59bae6 (#659)
* Update golang.org/x/sync commit hash to 3042136 (#667)
* Update golang.org/x/sync commit hash to b3e1573 (#675)
* Update module 4d63.com/tz to v1.2.0 (#631)
* Update module fzipp/gocyclo to v0.2.0 (#686)
* Update module fzipp/gocyclo to v0.3.0 (#687)
* Update module getsentry/sentry-go to v0.7.0 (#617)
* Update module go-errors/errors to v1.1.1 (#677)
* Update module go-testfixtures/testfixtures/v3 to v3.4.0 (#627)
* Update module go-testfixtures/testfixtures/v3 to v3.4.1 (#693)
* Update module iancoleman/strcase to v0.1.0 (#636)
* Update module iancoleman/strcase to v0.1.1 (#645)
* Update module iancoleman/strcase to v0.1.2 (#660)
* Update module imdario/mergo to v0.3.10 (#615)
* Update module imdario/mergo to v0.3.11 (#629)
* Update module labstack/echo/v4 to v4.1.17 (#646)
* Update module lib/pq to v1.7.1 (#616)
* Update module lib/pq to v1.8.0 (#618)
* Update module mattn/go-sqlite3 to v1.14.1 (#638)
* Update module mattn/go-sqlite3 to v1.14.2 (#647)
* Update module mattn/go-sqlite3 to v1.14.3 (#661)
* Update module mattn/go-sqlite3 to v1.14.4 (#670)
* Update module prometheus/client_golang to v1.8.0 (#681)
* Update module spf13/afero to v1.3.2 (#610)
* Update module spf13/afero to v1.3.3 (#623)
* Update module spf13/afero to v1.3.4 (#628)
* Update module spf13/afero to v1.3.5 (#650)
* Update module spf13/afero to v1.4.0 (#662)
* Update module spf13/afero to v1.4.1 (#673)
* Update module spf13/cobra to v1.1.0 (#679)
* Update module spf13/cobra to v1.1.1 (#690)
* Update module spf13/viper to v1.7.1 (#620)
* Update module src.techknowlogick.com/xgo to v1.1.0+1.15.0 (#630)
* Update module src.techknowlogick.com/xgo to v1 (#613)
* Update module swaggo/swag to v1.6.8 (#680)
* Update renovate token
* Update src.techknowlogick.com/xgo commit hash to 7c2e3c9 (#611)
* Update src.techknowlogick.com/xgo commit hash to 96de19c (#612)
* update theme
* Update xgo to v1.0.0+1.14.6
* Use db sessions for task-related things (#621)
* Use nfpm to build deb, rpm and apk packages (#689)

## [0.14.1] - 2020-07-07

### Fixed

* Fix creating lists with non ascii characters (#607)
* Fix decoding active users from redis
* Fix parsing todoist reminder dates
* Make sure the metrics map accesses only happen explicitly

### Changed

* Update docs theme

## [0.14.0] - 2020-07-01

### Added

* Add ability to run the docker container with configurable user and group ids
* Add better errors if the sqlite db file is not writable
* Add cache for initial unsplash collection
* Add docker setup guide from start to finish
* Add docs for restore
* Add dump command (#592)
* Add section to full-docker-example.md for Caddy v2 (#595)
* Add go version to version command
* Add list background information when getting all lists
* Add logging if downloading an image from unsplash fails
* Add migration test in drone (#585)
* Add option to disable totp for everyone
* Add plausible to docs
* Add restarting commands to all example docker compose files
* Add separate docker pipeline for amd64 and arm
* Add test mail command (#571)
* Add todoist migrator to available migrators in info endpoint if it is enabled
* Add unsplash image proxy for images and thumbnails
* Add returning unsplash info when searching
* Don't return all tasks when a user has no lists
* Duplicate Lists (#603)
* Enable upload backgrounds by default
* Generate a random list identifier based on the list title
* List Backgrounds (#568)
* List Background upload (#582)
* Repeat tasks after completion (#587)
* Restore command (#593)
* Sentry integration (#591)
* Todoist Migration (#566)

### Fixed

* Ensure consistent naming of title fields (#528)
* Ensure task dates are in the future if a task has a repeating interval (#586)
* Fix caching of initial unsplash results per page
* Fix case-insensitive task search for postgresql (#524)
* Fix docker manifest build
* Fix docker multiarch build
* Fix docs theme build
* Fix getting unsplash thumbnails for non "photo-*" urls
* Fix migration 20200425182634
* Fix migration 20200516123847
* Fix migration to add position to task
* Fix misspell
* Fix namespace title not being updated
* Fix not loading timezones on all operating systems
* Fix proxying unsplash images (security)
* Fix removing existing sqlite files
* Fix resetting list, label & namespace colors
* Fix searching for unsplash pictures with words that contain a space
* Fix setting a list identifier to empty
* Fix sqlite db not working when creating a new one
* Fix sqlite path in default config
* Fix swagger docs
* Fix updating the index when moving a task
* Prevent crashing when trying to register with an empty payload
* Properly ping unsplash when using unsplash images
* Return errors when dumping
* Set the list identifier when creating a new task

### Changed

* Expose namespace id when querying lists
* Improve getting all namespaces performance (#526)
* Improve memory usage of dump by not loading all files in memory prior to adding them to the zip
* Improve metrics performance
* Load the list when setting a background
* Make the db timezone migration mysql compatible
* Make the `_unix` suffix optional when sorting tasks
* Migrate all timestamps to real iso dates (#594)
* Make sure docker images are only built when tests pass
* Remove build date from binary
* Remove dependencies on build step to speed up test pipeline (#521)
* Remove go mod vendor todo from pr template now that we don't keep dependencies in the repo anymore
* Remove migration dependency to models
* Remove min length for labels, lists, namespaces, tasks and teams
* Remove vendored dependencies
* Reorganize cmd init functions
* Set unsplash empty collection caching to one hour
* Simplify pipeline & add docker manifest step
* Update alpine Docker tag to v3.12 (#573)
* Update and fix staticcheck
* Update dependency github.com/mattn/go-sqlite3 to v1.14.0
* Update github.com/shurcooL/vfsgen commit hash to 92b8a71 (#599)
* Update golang.org/x/crypto commit hash to 279210d (#577)
* Update golang.org/x/crypto commit hash to 70a84ac (#578)
* Update golang.org/x/crypto commit hash to 75b2880 (#596)
* Update module go-redis/redis/v7 to v7.3.0 (#565)
* Update module go-redis/redis/v7 to v7.4.0 (#579)
* Update module go-testfixtures/testfixtures/v3 to v3.3.0 (#600)
* Update module lib/pq to v1.6.0 (#572)
* Update module lib/pq to v1.7.0 (#581)
* Update module prometheus/client_golang to v1.7.0 (#589)
* Update module prometheus/client_golang to v1.7.1 (#597)
* Update module spf13/afero to v1.3.0 (#588)
* Update module spf13/afero to v1.3.1 (#602)
* Update module spf13/cobra to v1 (#511)
* Update module src.techknowlogick.com/xormigrate to v1.2.1 (#574)
* Update module src.techknowlogick.com/xormigrate to v1.3.0 (#590)
* Update module stretchr/testify to v1.6.0 (#570)
* Update module stretchr/testify to v1.6.1 (#580)
* Update module swaggo/swag to v1.6.7 (#601)
* Update src.techknowlogick.com/xgo commit hash to 209a5cf (#523)
* Update src.techknowlogick.com/xgo commit hash to a09175e (#576)
* Update src.techknowlogick.com/xgo commit hash to eeb7c0a (#575)
* update theme
* Update theme
* Update web handler
* Update xorm.io/xorm 1.0.1 -> 1.0.2
* Use the db logger instance for logging migration related stuff

## [0.13.1] - 2020-05-19

### Fixed

* Don't get all tasks if a user has no lists

## [0.13] - 2020-05-12

#### Added

* Add 2fa for authentication (#383)
* Add categories to error docs
* Add changing email for users
* Add community link
* Add configuration options for log level
* Add creating a new first bucket when creating a new list
* Add docs for changing frontend url
* Add endpoint to disable totp auth
* Add endpoint to get the current users totp status
* Add explanation to docs about cors
* Add github token for renovate (#164)
* Add gosec static analysis
* Add moving tasks between lists (#389)
* Add real buckets for tasks which don't have one (#446)
* Add traefik 2 example configuration
* Configure Renovate (#159)
* Kanban (#393)
* Task filters (#243)
* Task Position (#412)

#### Fixed

* Add checking and logging when trying to put a task into a nonexisting bucket
* Fix bucket ID being reset with no need to do so
* Fix creating new things with a link share auth
* Fix dependencies
* Fix gosec in drone
* Fix link share creation & creating admin link shares without admin rights
* Fix moving tasks back into the empty (ID: 0) bucket
* Fix moving tasks in buckets
* Fix not moving its bucket when moving a task between lists
* Fix pagination count for task collection
* Fix parsing array style comparators by query param
* Fix reference to reverse proxies in docs
* Fix removing the last bucket
* Fix replace statements for tail
* Fix team rights not updating for namespace rights
* Fix tests after renaming json fields to snake_case
* Fix total label count when getting all labels (#477)
* Remove setting task bucket to 0
* Task Filter Fixes (#495)

#### Changed

* Change all json fields to snake_case
* Change totp secret datatype from varchar to text
* Update alpine Docker tag to v3.11 (#160)
* Update docs theme
* Update github.com/c2h5oh/datasize commit hash to 28bbd47 (#212)
* Update github.com/gordonklaus/ineffassign commit hash to 7953dde (#233)
* Update github.com/jgautheron/goconst commit hash to cda7ea3 (#228)
* Update github.com/shurcooL/httpfs commit hash to 8d4bc4b (#229)
* Update golang.org/x/crypto commit hash to 056763e (#222)
* Update golang.org/x/crypto commit hash to 06a226f (#504)
* Update golang.org/x/crypto commit hash to 0848c95 (#371)
* Update golang.org/x/crypto commit hash to 3c4aac8 (#419)
* Update golang.org/x/crypto commit hash to 44a6062 (#429)
* Update golang.org/x/crypto commit hash to 4b2356b (#475)
* Update golang.org/x/crypto commit hash to 4bdfaf4 (#438)
* Update golang.org/x/crypto commit hash to 729f1e8 (#458)
* Update golang.org/x/crypto commit hash to a76a400 (#411)
* Update golang.org/x/lint commit hash to 738671d (#223)
* Update module go-redis/redis to v6.15.7 (#234)
* Update module go-redis/redis to v6.15.7 (#290)
* Update module go-redis/redis to v7 (#277)
* Update module go-redis/redis to v7 (#309)
* Update module go-testfixtures/testfixtures/v3 to v3.1.2 (#457)
* Update module go-testfixtures/testfixtures/v3 to v3.2.0 (#505)
* Update module imdario/mergo to v0.3.9 (#238)
* Update module labstack/echo/v4 to v4.1.16 (#241)
* Update module lib/pq to v1.4.0 (#428)
* Update module lib/pq to v1.5.0 (#476)
* Update module lib/pq to v1.5.1 (#485)
* Update module lib/pq to v1.5.2 (#491)
* Update module olekukonko/tablewriter to v0.0.4 (#240)
* Update module prometheus/client_golang to v0.9.4 (#245)
* Update module prometheus/client_golang to v1
* Update module prometheus/client_golang to v1.6.0 (#463)
* Update module spf13/cobra to v0.0.7 (#271)
* Update module spf13/viper to v1.6.2 (#272)
* Update module spf13/viper to v1.6.3 (#291)
* Update module spf13/viper to v1.7.0 (#494)
* Update module stretchr/testify to v1.5.1 (#274)
* Update Renovate Configuration (#161)
* Update src.techknowlogick.com/xgo commit hash to bb0faa3 (#279)
* Update src.techknowlogick.com/xgo commit hash to c43d4c4 (#224)
* Update xorm redis cacher to use the xorm logger instead of a special separate one
* Update xorm to v1 (#323)

## [0.12] - 2020-04-04

#### Added

* Add support for archiving lists and namespaces (#152)
* Colors for lists and namespaces (#155)
* Add build time to compile flags
* Add proxying gravatar requests for user avatars (#148)
* Add empty avatar provider (#149)
* expand relative path ~/.config/vikunja to $HOME/.config/vikunja **WINDOWS** (#147)
* Show lists as archived if their namespace is archived

#### Fixed

* Workaround for timezones on windows (#151)
* Fix getting one namespace
* Fix getting the authenticated user with caldav
* Fix searching for config in home directories
* Fix updating lists with an identifier

#### Changed

* Change release bucket

## [0.11] - 2020-03-01

### Added

* Add config options for cors handling (#124)
* Add config options for task attachments (#125)
* Add generate as a make dependency for make build
* Add logging for invalid model errors (#126)
* Add more logging to web handler methods
* Add postgres support (#135)
* Add rate limit by ip for non-authenticated routes (#127)
* Better efficiency for loading teams (#128)
* Expand relative path ~/.config/vikunja to $HOME/.config/vikunja (#146)
* Task Comments (#138)

### Fixed

* Fix typo in docker-compose example (#140)
* Fix frontend url for wunderlist migration in docs
* Fix inserting task structure with related tasks (#142)
* Fix time zone settings not working in Docker
* Fix updating dates when marking a task as done (#145)
* Make sure the author is returned when creating a new comment
* Remove double user field

### Changed

* Explicitly disable wunderlist migration by default (#141)
* Migration Improvements (#122)
* Refactor User and DB handling (#123)
* Return iso dates for everything date related from the api (#130)
* Update copyright header
* Update theme
* Update xorm to use the new import path (#133)
* Use relative url in .gitmodules (#132)

## [0.10] - 2020-01-19

### Added

* Migration (#120)
* Endpoint to get tasks on a list (#108)
* Sort Order for tasks (#110)
* Add files volume to docker compose docs
* Add motd config option to docs
* Add option to disable registration (#117)
* Add task identifier (#115)
* Add tests for md5 generation (#111)
* Add user token renew (#113)

### Fixed

* Fix new tasks not getting a new task index (#116)
* Fix owner field being null for user shared namespaces (#119)
* Fix passing sort_by and order_by as query path arrays
* Fix sorting tasks by bool values
* Fix task collection tests
* Consistent copyright text in file headers (#112)

### Changed

* Task collection improvements (#109)
* Update copyright year (#118)
* Update docs with a traefik configuration
* Use redis INCRBY and DECRBY when updating metrics values (#121)
* Use utf8mb4 instead of plain utf8 (#114)
* Update docs theme

## [0.9] - 2019-11-24

### Added

* Task Attachments (#104)
* Task Relations (#103)
* Add endpoint to get a single task (#106)
* Add file volume to the docker image
* Added extra depth to logging to correctly show the functions calling the logger in logs
* Added more infos to a link share auth (#98)
* Added percent done to tasks (#102)

### Fixed

* Fix default logging settings (#107)
* Fixed a bug where adding assignees or reminders via an update would re-create them and not respect already inserted
  ones, leaving a lot of garbage
* Fixed a bug where deleting an attachment would cause a nil panic
* Fixed building docs theme
* Fixed error when setting max file size on 32-Bit systems
* Fixed labels being displayed multiple times if they were associated with more than one task (#99)
* Fixed metrics on/off setting
* Fixed migration for task relations
* Fixed not getting all labels when retrieving a list with all tasks
* Fixed panic when using link share and metrics
* Fixed rate limit panic when authenticating with a link share auth token (#97)
* Fixed removing reminders
* Small link share fixes (#96)

### Changed

* Improve pagination (#105)
* Moved `teams_{namespace|list}_*` to `{namespace|list}_teams_*` for better consistency (#101)
* Refactored getting all lists for a namespace (#100)
* Refactored getting task IDs for labels
* Switched default logger to stdout instead of stderr
* update docs theme

### Misc

* Move from markdown lists to Vikunja for roadmap

## [0.8] - 2019-09-01

### Added

* Better CalDAV support (#73)
* Added settings for max open/idle connections and max connection lifetime (#74)
* /info endpoint (#85)
* Added http endpoint to list all users on a list (#87)
* Rate limits (#91)
* Sharing of lists via public links (#94)

### Changed

* Reminders now use an extra table (#75)
* Use the username instead of a full user object when adding a user to a team or giving it rights (#76)
* Add the md5-hashed user email to user objects for use with gravatar (#78)
* Use the auth methods to get IDs to avoid unneeded casts
* Better config handling with constants (#83)
* Statically compile templates in the final binary (#84)
* Use longtext instead of varchar(1000) on description fields (#88)
* Logger refactoring (#90)

### Fixed

* Fixed `listID` not being returned in tasks
* Fixed tests (#72)
* Fixed metrics endpoint not working
* Fixed check if the user really exists before updating/deleting its rights (#77)
* Fixed duedate spelling issue (#79)

### Misc

* Integration tests (#71)
* Make sure the version works when building in drone
* Switched to another version of xgo
* Simplified the docker image (#80)
* Update echo (#82)
* Compress binaries after building them (#81)
* Simplify structure by having less files (#86)
* Limit the test pipeline to run only on pull requests (#89)
* GetUser now returns a pointer (#93)
* Refactor ListTask to Task (#92)

## [0.7] - 2019-04-05

### Added

* DB migrations (#67)
* More cli options for Vikunja (#66 #68)
* Use query params to sort tasks instead of url params (#61)
* More config paths (#55)

### Fixed

* Fixed Priority not updating when setting it to 0
* Fixed getting lists by namespace
* Fixed rights check (#70 #62)
* Fixed labels not being queried correctly on tasks
* Fixed bulk update label tasks

### Changed

* Hide a user's email address everywhere (#69)
* Refactored `canRead()` to get the list before checking rights #65
* Let rights methods return errors (#64 #63)
* Improved Swagger docs for label tasks
* Docs improvements (#58)
* Logging Handling (#57)
* Rights performance improvements (#54)

### Misc

* Releases also as Debian packages (#56)

## [0.6] - 2019-01-16

### Added

* Added prometheus endpoint to get metrics (#33)
* More unit tests (#34)
* Tests can now use config files (#36)
* Redoc for swagger ui (#39, #46)
* Start and end dates for tasks (#40)
* Get tasks between a date range (#41)
* Bulk edit for tasks (#42)
* More ci checks (#43)
* Task assignees (#44, #47)
* Task labels (#45, #48)

### Fixed

* Fixed path to get all tasks (echo bug)
* Explicitly get the peudonamespace with all shared lists (#32)
* Properly init tables Redis
* unexpected EOF when using metrics (#35)
* Task sorting in lists (#36)
* Various user fixes (#38)
* Fixed a bug where updating a list would update it with the same values it had

### Changed

* Simplified list rights check (#50)
* Refactored some structs to not expose unneeded values via json (#52)

### Misc

* Updated libraries
* Updated drone to version 1
* Releases are now signed with our pgp key (more info about this
  on [the download page](https://vikunja.io/en/download/)).

## [0.5] - 2018-12-02

### Added

* Shared lists are now shown in a pseudonamespace with all other namespaces, has the ID -1
* Tasks can have multiple reminders
* Tasks can have subtasks. Subtasks are fully-fleged tasks, but not shown in the task list of a list.
* Tasks can have priorities

### Changed

* Validation not so verbose anymore
* [License](https://git.kolaente.de/vikunja/api/src/branch/master/LICENSE) is now GPLv3
* The crudhandler now has its [own repo](https://git.kolaente.de/vikunja/web) - you can use it in your own projects!

## [0.4] - 2018-11-16

#### Added

* Get all tasks for the authenticated user sorted by their due date
* CalDAV support
* Pagination for everything which returns an array
* Search all the things
* More validation for most of the structs
* Improved Swagger docs (available on `/api/v1/swagger`)

## [0.3] - 2018-11-02

### Added

* Password reset
* Email verification when registering

Misc bugfixes and improvements to the build process

## [0.2] - 2018-10-17

## [0.1] - 2018-09-20
