---
name: tidy-board
description: Review one Vikunja kanban board for stale, misplaced, duplicate or incomplete tasks and clean it up after the user confirms. Use when the user asks to clean up, tidy, groom or triage a board or project.
---

# Tidy a board

Read `references/conventions.md` first.

## Find the board

1. If the user did not name a project, call `projects_list` with `q` set to their wording and ask them to pick one when several match.
2. Call `project_views_list` for the project and take its kanban view (`view_kind: "kanban"`). If it has several, ask which one.
3. Call `project_view_buckets_tasks_list` for that view. It returns each bucket with its tasks.

## Look for

Go through these checks and keep the tasks each one finds:

- **Stale**: not done and `updated` more than four weeks ago.
- **Overdue**: not done and `due_date` in the past.
- **Done but parked**: done tasks outside the done bucket, or tasks in the done bucket that are not done. Only applies when the view has a `done_bucket_id`.
- **Duplicates**: tasks whose titles mean the same thing. Compare meaning, not just spelling.
- **Too vague**: titles with no verb or fewer than three words, and no description.
- **Over the limit**: buckets with a `limit` above 0 holding more tasks than that.
- **Board shape**: empty buckets, and no done bucket configured.

## Propose

Show one list per check, with numbered entries and a suggested action:

- stale or overdue: new due date, or mark done if it no longer matters
- done but parked: move to the right bucket
- duplicates: keep the older task, mark the newer one done and add a comment that it duplicates `/tasks/<id>`
- too vague: a sharper title
- over the limit: which tasks to move out, and where

Only report the board shape problems. Changing buckets or views is the user's call.

## Apply

After the user confirms:

- Group identical changes into one `tasks_bulk_update` call: same new due date, `done: true`, and so on.
- Move tasks between buckets with one `tasks_bulk_update` call per target bucket, using `bucket_move`.
- Write duplicate notes with `task_comments_create`.
