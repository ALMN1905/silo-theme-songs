Theme Songs v0.4.2

The plugin now judges unknown videos the way Silo's scanner does, and says when the profile it reads as cannot see some titles.

- Only the containers Silo catalogs count as video. DVD VOBs, disc images, `.strm` files and the clips in a Blu-ray `BDMV/STREAM` folder no longer stop an item from getting its theme, and an uncataloged `.flv`, `.mts`, `.ogv` or other video Silo reads now holds the item back like any other.
- Silo's `.nomedia`, `.ignore` and `.siloignore` files are honoured with Silo's rules, so a video they exclude no longer counts as unknown. An item whose own folder they exclude gets no themes, since Silo would never find them.
- Silo hides titles from a profile that has a content rating limit, an advisory age limit or, on current Silo, excluded tags. Those titles get no themes, and each run's report on the Theme Songs page now names the limits of the profile the plugin reads the catalog as.

Nothing needs to be changed after upgrading. The next full run picks up the items that were held back.

Requires a Silo server from October 21, 2026 or later; older servers refuse plugins that declare a default schedule.

Linux amd64 and arm64 binaries and checksums are attached.
