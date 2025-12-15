go-FusionEngine
===============

(Repository README — summary unchanged for existing content.)

Echodyne controller archival
----------------------------
The Echodyne controller has been archived and is no longer built or
referenced from main.go on the feature/timezero-commandbridge branch.

Why
- The Echodyne controller was archived to simplify the current build
  and to decouple work-in-progress features.

What changed
- main.go was updated to remove the Echodyne import and any
  case blocks referencing it so the project compiles without the
  controller.
- New archival documentation was added under archive/echodyne/.
- A short note about the archived binary was added at
  archive/GO-FUSIONENGINE-EXE-ARCHIVE.txt.

Where to find the original files
- The original Echodyne controller source files were left in place in
  the repository (do not delete or move them). See the archive/echodyne
  README for guidance on restoration.
- The go-fusionEngine.exe binary file was preserved in its original
  location in the repository. See archive/GO-FUSIONENGINE-EXE-ARCHIVE.txt
  for details.

How to restore the Echodyne controller
- To restore the controller to the build, review archive/echodyne/README.md
  for steps. Typically this involves re-introducing the import(s) and
  re-adding any removed case blocks in main.go, then running a full
  build and testing.

(End of README additions)
