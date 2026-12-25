Theme Songs v0.5.0

Runs with little to do are much faster, and they ask far less of Silo, ThemerrDB, AnimeThemes and YouTube.

**Faster runs**

- **Silo.** Scheduled runs read only items that are new, have changed or need something. Every other item is read in full about once a month. This needs a Silo server whose administrator catalog listing includes file paths (November 2026 or later); with older servers every item is read, as before (#30).
- **New items.** After a library scan, the plugin reads the newest items first and stops when it has found them all, instead of listing the whole library (#28, #32).
- **ThemerrDB.** Links are saved and looked up again about weekly. A saved link older than six hours is always looked up again before its theme is downloaded (#27).
- **AnimeThemes.** Seasons are looked up in batches of up to 25 (#23, #25).
- **Themes already in place.** An unchanged file is read in full about once a month instead of on every run. A theme is still always read in full before the plugin removes or replaces it (#26).
- **Large libraries.** Matching files, themes and anime mappings no longer slows down sharply as a library grows, and each show's folders are read far less often (#29, #34, #36, #38).
- **Audio.** Measuring a theme's loudness is about 7 to 8 times faster (#24).

**What else changes**

- A video YouTube reports as removed or private is tried again after 1, 2, 4, 8, 16 and then every 30 days, instead of every day. The item stays in the report with the date of the next try. **Download now** tries it at once (#35, #37).
- **Download now** and **Preview** find a theme added to ThemerrDB more than about five minutes after the last look (#32, #33).
- The Theme Songs page no longer waits for a slow Silo. It shows the last library list it read and says how old it is (#31).
- Folders are checked again right before each download starts, so a folder that changed during a run is refused before anything is downloaded (#38).
- Anime mapping checks keep their schedule across restarts, and an unchanged mapping file is not downloaded again (#36, #39).

**Good to know**

- Damage that leaves a theme's size and timestamps unchanged, such as from a failing disk, can now take up to 30 days to be noticed.
- When ThemerrDB is down, a small library can wait up to about five minutes longer than before.

Nothing needs to be changed after upgrading. The first full run still reads every item and theme, so it takes as long as before; later runs are faster. Going back to 0.4.3 is safe: it ignores the new saved files.

Requires a Silo server from October 21, 2026 or later; older servers refuse plugins that declare a default schedule.

Linux amd64 and arm64 binaries and checksums are attached.
