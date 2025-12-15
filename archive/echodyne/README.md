Echodyne controller archival
=============================

This directory contains documentation about the archival of the Echodyne
controller for the go-FusionEngine project.

Why archived
- The Echodyne controller was archived to simplify the current branch's
  build and to allow ongoing development without coupling to the
  Echodyne-specific controller.

What was done
- References to the Echodyne controller were removed from main.go on the
  feature/timezero-commandbridge branch.
- No source files or binaries were deleted or moved. The original
  Echodyne controller source files remain in the repository in their
  original location.

Restoration steps
1. Inspect the Echodyne controller source files in the repository and
   verify they are intact.
2. Re-add the necessary import(s) for the Echodyne controller in main.go.
3. Reintroduce any case blocks or call sites that were removed.
4. Run go build and tests to ensure compilation and behavior are as
   expected.

Notes
- This README documents only the archival action on the
  feature/timezero-commandbridge branch. If you need to restore the
  controller on other branches, apply the same steps on that branch.

Contact
- If you have questions, contact the repository owner or the maintainer
  who performed the archival.
