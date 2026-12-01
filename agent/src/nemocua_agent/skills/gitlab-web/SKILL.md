---
name: gitlab-web
description: >-
  Using GitLab through its web UI: projects and repositories (create, templates, README
  option, files and licenses), issues and merge requests (search, filters, labels, states,
  assignees), members and invitations, stars, following users, user profile and status,
  commits and the contributors chart. Covers where each lives and the UI's default filters.
kind: execution
profiles: [computer_use, browser_use]
---
GitLab lists hide things by default and identify people in several ways; check both before
answering.

## Lists, search and filters
- Issue and merge-request lists open on the Open tab, sorted by created date. To find the
  latest item of any state, switch to "All" (or Closed). Use the filter bar for Author,
  Assignee, Label, Milestone and free-text search; labels are exact names (some include emoji).
- A project's issues are under the project; your own across projects are under the top menu
  (Issues / Merge requests, or Your work).
- Group and project names in URLs can differ from display names; search for the project by
  name from the top search or the Explore page (Explore > Projects lists public projects).

## People
- Usernames (shown as @name) differ from display names and from commit author names. The
  Contributors chart (Repository > Contributors) groups commits by author email and shows each
  author's name and email; the same person may commit under several names with one email.
  Report the identity the question asks for (username, display name or email) as shown.
- Find users by searching the display name or part of it (accents may be typed or omitted).
  Following: open the user's profile and press Follow; check the button turns to Unfollow.

## Projects
- New project: "Create blank project", "Create from template", or "Import". For an empty
  repository leave "Initialize repository with a README" unchecked; check it only when a README
  is wanted. Templates have similar names (e.g. several Jekyll or Pages variants): pick the one
  whose name and description fit the request.
- Visibility (Private / Internal / Public) is set on the same page.
- Members: Project > Manage > Members > "Invite members": search each person, choose the role
  the task gives (Guest, Reporter, Developer, Maintainer, Owner), then Invite. Check each person
  is listed afterwards. Only project Maintainers/Owners can invite; if you lack the right, say so.
- Files: open the file and use Edit (single file) or the Web IDE; commit with a message on the
  branch the task names. A license is the repository's LICENSE file (name may vary, e.g.
  LICENSE, LICENSE.txt); edit the existing one rather than adding a second.

## Issues, merge requests, stars, status
- New issue: project > Issues > New issue; title, description, then Create issue. Assign via
  the issue sidebar (Assignee > Edit).
- Merge request: needs a source branch with changes and a target branch; you may lack the
  rights or the branch; report that instead of creating something else.
- Star: the Star button on the project page; the Explore page sorts projects by stars.
- Status: avatar menu > Set status (emoji, message, availability, clear after); Save.

## Verification
- Answers about issues or MRs were checked with the All/Closed view where state matters.
- Created projects, issues, members, stars and follows are visible after a reload.
- The identity reported for a person is the kind the question asked for.
