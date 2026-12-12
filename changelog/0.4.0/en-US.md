# 0.4.0 - 2026-12-12

## Added

- Add daily fortune cards, personal theme and tag preferences, and user, mentioned-user, group, and global refresh. The official Agent can view fortunes; refresh tools require confirmation by default.
- Persist stars, illustrations, and theme text per conversation, user, and date, including after component restarts. Fortune ratings, timezone, and conversation Profile overrides have dedicated settings.
- Port Blue Archive, Endfield, Persona 5, Minecraft, and Minimal to Go templates rendered through h2i Chromium.

## Changed

- Separate illustration retrieval, media delivery, and daily fortunes while sharing chat and tool workflows and preserving existing illustration phrases, counts, ratings, and revocation behavior.
- License the plugin and contributions under AGPL-3.0 and retain source attribution and third-party notices.
- Manage themes and fonts through the SDK, shipping release assets in `assets/` while retaining embedded resources for ordinary Go builds. Render fonts through SDK Assets and remove custom CSS URL conversion while preserving all five themes visually.
