Theme Songs v0.4.1

Files Silo never scans no longer stop an item from getting its theme.

- A leftover macOS `._` file beside the episodes, or a video in `@eaDir`, `#recycle`, `@Recycle`, `$RECYCLE.BIN` or `__MACOSX`, made the plugin refuse the whole item as holding an unknown video. The plugin now ignores the hidden files and folders Silo's scanner ignores. Any other video Silo does not list still holds the item back.
- The Theme Songs page now says that the plugin runs after library scans and on its Scheduled Tasks schedule, daily at 04:37 unless you changed it.
- `golang.org/x/net` is updated to v0.65.0, which fixes known vulnerabilities.

Nothing needs to be changed after upgrading. The next full run picks up the items that were held back.

Requires a Silo server from October 21, 2026 or later; older servers refuse plugins that declare a default schedule.

Linux amd64 and arm64 binaries and checksums are attached.
