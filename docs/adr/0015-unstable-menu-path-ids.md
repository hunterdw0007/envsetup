# 0015. Menu path IDs stay unstable until user testing ends

**Status:** proposed.
This ADR replaces the first rule of decision 3 in [ADR 0001](0001-menu-tree.md).

## Context

ADR 0001 makes each menu path ID part of the API.
So a moved or renamed path ID is a breaking change.
A breaking change raises the major version.

ADR 0001 also says that its tree is a first pass.
User testing decides whether items move and whether options change.
Each move during testing would then raise the major version.

## Decisions

1. Path IDs are not part of the API while user testing runs.
   A move or a rename of a path ID is not a breaking change in that time.
2. `docs/interface.md` lists the path IDs under a heading that marks them unstable.
3. The names of menu actions stay part of the API, as they are today.
   A renamed action is still a breaking change.
4. A later change marks the path IDs stable.
   That change edits `docs/interface.md` and is a `feat!` change.
   From then on, ADR 0001 decision 3 applies in full.
5. The scripted UI and the smoke test still name items by path ID.
   A move during testing updates them in the same PR.

## Consequences

- #223 can ship the tree without a promise about its paths.
- Scripts that use path IDs, such as a later `envsetup menu <path>`, may break during testing.
- Someone must decide when user testing ends.
