Theme Songs v0.4.3

One item Silo is slow to answer for no longer stops its whole library (#20).

- An item that cannot be read because of a timeout, a broken connection or an HTTP 5xx answer is skipped, and the rest of its library is processed. The next full run tries it again, as does the next run for new items in that library. Folder ownership checks are unchanged: a folder that also holds a skipped item's video still gets no theme.
- Each Silo API request may now take 30 seconds instead of 10, and a request that times out is sent once more. **Silo API timeout** in the advanced settings changes the limit, from 10 to 300 seconds.
- The Theme Songs page says when a run was partial and lists the items it could not read as `read_failed`. The log names each one's content ID and API endpoint.
- When ten items in a row cannot be read, the plugin still gives up on that library until the next run, since Silo itself is then likely unavailable.

Nothing needs to be changed after upgrading. A full run starts by itself shortly after the plugin next starts.

Requires a Silo server from October 21, 2026 or later; older servers refuse plugins that declare a default schedule.

Linux amd64 and arm64 binaries and checksums are attached.
