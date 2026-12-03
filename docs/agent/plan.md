# Showboat plan

## Goal and scope

Showboat demonstrates magazine-style publishing through two career portfolios. Dan
uses his edition for career growth and job searches; his son uses his to build a body
of work and experience. Showboat itself is portfolio work. Editions can reuse work;
general-interest editions are a future use, not a requirement for these portfolios.

In scope: public reading and stable links, repo-curated portfolio editions first,
then private edition management. Developers build layouts and views; editors select
and arrange them. Freeform page building, multi-magazine hosting, and new Shipshape
features are out of scope for this phase. Shipshape stays in the repo for now.

## Phases

1. **Compose Dan's first portfolio edition locally.** Pick one real work and spread.
   Try a Go route at `/editions/{slug}`: resolve the published edition through the
   application service backed by the JSON repository, then render its configured
   layouts and views with shared `html/template` templates. Unknown or unpublished
   slugs return a real 404. Public reading does not require JavaScript or a separate
   HTML file per edition. Establish the first palette and style guide with this spread.
2. **Make both portfolios publishable.** Compose a second edition independently
   and prove that one work can appear in both without copying it. Prepare a separate
   public release and cutover review. End of January 2027 is the best-effort target
   for both portfolios to be publishable. Neither has to wait for the editor or for
   the other portfolio's content.
3. **Build edition management.** Use the real editions to design authorized private
   drafts, spread composition and ordering, preview, and deliberate publishing.
   Choose a writable datastore when this work needs one. Verify the local browser
   sign-in, refresh, and logout experience before relying on it for editing; cloud
   browser routing and caching require separate review and verification.

Keep human-doc consolidation separate. Check current code and operating constraints
before relying on older notes about the Shipshape workflow, AWS status, or test cleanup.
