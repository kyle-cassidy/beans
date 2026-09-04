# Delta Beans

Delta maintains `delta/okf-provenance` in https://github.com/kyle-cassidy/beans.
Upstream remains https://github.com/hmans/beans; the Go module path and Apache-2.0 license are retained.

The fork preserves unknown YAML frontmatter through normal edits. In `.beans.yml`,
`beans.okf: true` also adds `id`, `generated`, and `delta.authored_by` on creation
through the shared core (CLI, TUI and server). Set `BEANS_ACTOR` explicitly when
the producer is known; absent that, attribution is `process:delta-beans`.
Creation never claims human acceptance or writes `verified`. Existing Beans
workflow statuses remain unchanged. Updates preserve existing provenance and
do not manufacture new verification events.

Unknown metadata is preserved semantically; YAML ordering, comments and formatting
may change. Existing files require a separate additive migration.
