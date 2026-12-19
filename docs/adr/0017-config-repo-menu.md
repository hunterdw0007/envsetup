# 0017. The config repo in the menu

**Status:** proposed.
This ADR adds details to decision 9 of [ADR 0001](0001-menu-tree.md).
#245 added this ADR.

## Context

ADR 0001 says that `menu.sh` links into the clone of the config repo, like `config.sh`.
It also says that each file in the clone gets a toggle, and that a pulled file starts on.
It does not say what happens to a `menu.sh` that exists before the link.
It does not say how envsetup stores the toggles, or where it keeps the URL.

## Decisions

1. When the clone has no `menu.sh`, envsetup moves the local `menu.sh` into the clone.
2. When the clone has its own `menu.sh`, the clone's file wins.
   envsetup moves the local file to `menu.sh.bak`, as it does for `config.sh`.
3. `ENVSETUP_CONFIG_REPO_SKIP` lists the files that are off, by their path in the clone.
   It does not list the files that are on.
   So a file that a pull brings starts on, and no list needs an update.
4. envsetup does not save the URL in `menu.sh`.
   The clone records it as its `origin`.
   Later runs do not need `ENVSETUP_CONFIG_REPO`.
   Also, `menu.sh` moves into the clone right after the clone.
5. When the clone is gone, envsetup deletes a `menu.sh` link that points into it.
   The menu then writes a new local `menu.sh`.

## Consequences

- A `menu.sh.bak` can hold choices that no longer apply.
  Uninstall keeps it and lists it.
- A file that a user turned off stays in the list after the clone loses it.
  The file is off again if it comes back.
