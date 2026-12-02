# Showboat UI and Shipshape: first feature design

Status: local page shell and native sign-in panel with cookie-backed browser
authentication implemented in [`web/`](../web/README.md). Capabilities and Shipshape
UI are not implemented; browser auth has not been deployed. Browser session and environment direction is recorded in
[browser sessions and hosting](browser-sessions-and-hosting.md). Remaining security
and integration choices require discussion before implementation. Palette and
style guide are the next visual design discussion.

## Purpose and context

Showboat is a **public portfolio first**, evolving into a digital magazine with
art, technology, articles and other work. The private workbench is sometimes
used for demonstrations; it is not the site's primary public identity. The
source repository remains private and contains no employer material.

The first magazine issue will be Dan's resume. Longer term, content can appear
in multiple issues and be presented differently through designed spreads.
Content, spreads and issues are useful concepts, not a publishing schema to
implement now. The first functional feature is Shipshape, not the resume issue.

## First page shell

- A Showboat header and navigation shared by public and authenticated views.
- A main body reserved for the future magazine, initially a simple placeholder.
- Header actions open feature panels without replacing the magazine body.
- Signed-out navigation offers sign-in; signed-in navigation offers an account
  menu and logout. Users with authorized GitHub access also see Shipshape's
  “Start a project” action. No general-purpose dashboard is needed.

Navigation is capability-driven: the backend supplies identity and available
capabilities. A missing GitHub association hides Shipshape. Hidden controls are
not authorization; every protected operation must independently enforce access.
Loading or failed capability requests must not briefly expose private actions.
Signing in establishes identity, not administrator or GitHub privileges.

## Shared panels and authentication

The first two panels are sign-in and Shipshape. Use consistent open/close,
loading, empty, error and success behavior. Initial direction: a wide side panel
on desktop and full-width on small screens, with final dimensions/layout settled
through visual discussion. Include keyboard operation, clear labels, sensible
focus movement/return, and accessible status messages from the start.

Sign-in uses email OTP: enter email, request a code, exchange it for an opaque
session, then refresh identity/capabilities. The agreed browser transport is a
host-only HttpOnly cookie so sign-in survives refresh; existing non-browser bearer
routes remain explicit and unchanged. Cookie routes and Origin/custom-header
CSRF protection are implemented locally, not deployed. Preserve generic OTP responses; do not reveal eligibility.
Logout revokes the session and clears its cookie and private UI state. Expired
or revoked sessions return the UI to an appropriate signed-out state.

Closing and reopening a panel should preserve the current draft during the
active signed-in page session; close is not cancel. Persistence across reloads,
logout, users or devices is **not yet decided**. Do not persist credentials,
conversation or drafts to browser storage by default, and do not display one
user's draft to another.

## Shipshape experience

Shipshape turns a short planning conversation into a repository ready to clone
and develop locally with pi or another tool. It does not implement the project.

1. Discuss a basic concept and clarify purpose, scope, technical direction and
   constraints. Ask useful questions rather than impose a lengthy questionnaire.
2. Draft a proposed repository name, description, authorized destination and
   three project-specific documents:
   - `README.md`: purpose, intended users, scope and technical direction.
   - `AGENTS.md`: architecture, conventions, constraints and agent instructions.
   - `PLAN.md`: agreed decisions, relevant rationale, milestones, actionable
     first steps and unresolved questions.
3. Preview the exact destination and all file contents; allow conversational
   revisions. Unknown decisions stay explicit rather than being invented.
4. Explicitly approve that exact proposal.
5. Trusted code creates a **new private repository** with the three documents
   in one initial commit, then returns its URL and clone command.

The deliverable is the agreed outcome, **not a transcript or conversation
export**. Discussion is reflected only where useful in the documents, including
relevant context in the plan. Documents are flexible, model-drafted content,
not a rigid application template. No source scaffold is required for version 1.

The agent proposes; trusted code validates and authorizes execution. Validate
file paths, allowed files, bounded content and destination. Approval binds the
exact destination and file bundle; revisions invalidate approval. Repo creation
must not execute generated code, install dependencies or accept arbitrary shell
commands. Existing repositories are out of scope. Clearly report partial
creation failures and the created repository, if known; do not silently delete
or blindly retry creation. Safe retry/reconciliation is an implementation decision.

## Users, GitHub connections and projects

Keep these concepts distinct:

- **User:** the signed-in Showboat identity.
- **GitHub connection:** the verified account and authorization used for GitHub
  operations. An editable username alone is not permission to create repos.
- **Project:** a repository created through Shipshape, associated with its user
  and approved proposal. Retain GitHub's stable repository ID plus owner/name
  and URL; a mutable name is not the only identity.

Initially only Dan has a GitHub connection and access to this feature. This
extends the existing user concept without granting GitHub rights to everyone
who can sign in. The current permanent admin sign-in safeguard does not itself
confer GitHub permissions. Exact records, ownership rules and APIs are not yet
specified.

## Frontend principles

Start with semantic HTML, CSS and vanilla JavaScript, native ES modules and
`fetch`, with **zero runtime libraries**. This is not a ban on libraries: add one
only after discussing the concrete problem it solves. Learning browser mechanics
and building distinctive features are part of the portfolio.

Keep styling simple but intentional, with reusable CSS variables and accessible,
responsive controls. Discuss visual options before committing to a design. Avoid
a generic dashboard aesthetic, a frontend framework, premature component/plugin
systems or a magazine CMS. Render model/user content as untrusted text; any
future rich-text rendering requires an explicit sanitization approach.

## Decisions before implementation

1. **Browser cloud deployment:** HttpOnly cookie transport, separate browser
   routes, CSRF mechanism and local lifecycle checks are implemented. Review
   hosting/forwarding and verify real browser behavior before deployment. See the
   [session decision](browser-sessions-and-hosting.md#session-decision).
2. **UI origin and serving:** public development at `arkcolabs.com`, with
   same-origin browser API routing. Map existing hosting before choosing the
   migration, caching and local-development setup. Future production remains
   separate. No hosting or AWS changes are implied by this design.
3. **GitHub authorization:** a GitHub App is the proposed direction, not an
   implemented choice. Resolve account linking/verification, installation access,
   minimal permissions, secret handling, revocation and allowed destinations.
4. **Conversation agent:** provider/runtime, costs, limits, data handling, and
   conversation/draft retention. No saved transcript is a product deliverable;
   that does not yet define transient backend storage policy.
5. **Proposal/project lifecycle:** records, approval binding, creation status,
   retries and partial-failure reconciliation. Avoid duplicate repository creation.

## Build sequence

After resolving each slice's prerequisites:

1. Page shell, magazine placeholder and shared panel interactions.
2. OTP sign-in/logout and authenticated navigation.
3. User-associated GitHub authorization and backend capability response.
4. Shipshape conversation, document drafting and exact proposal preview.
5. Approval-bound, trusted GitHub creation, project association and clone result.

Tests should cover capability visibility and API enforcement, session transitions,
panel focus/draft behavior, safe content rendering, proposal revisions invalidating
approval, destination ownership, and creation failures. No implementation,
permission grant, AI-provider selection or AWS write is authorized by this document.
