# Handoff
Branch: main

## Where we are
Implementation checkpoint: e48b22d. See web/README.md for the working local UI
and development commands; docs/showboat-ui-and-shipshape.md for product scope.

The repo retains its existing docs layout; prize-agent adoption is not done.
No implementation changes are in flight.

## Open threads
The user is ready to manually evaluate the consolidated development workflow;
no user acceptance result has been recorded yet. Do not mistake automated local
checks for approval to deploy browser auth or replace the public site.

## Parked
Palette/style-guide discussion follows functional evaluation. Neovim HTML-class
to CSS navigation was explicitly deferred. GitHub authorization and Shipshape
implementation remain future feature work, not authorized infrastructure writes.

## Next step
Have the user run make up and evaluate OTP sign-in, refresh and logout using
web/README.md. Codes are in the local SES inbox, not real email. Fix any reported
UX issues before opening the palette/style-guide discussion.
