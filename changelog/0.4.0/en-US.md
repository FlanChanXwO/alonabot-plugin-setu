# 0.4.0 - 2026-12-26

**Requires Core 0.7.** Upgrade Core and all components together; earlier Core versions cannot load this release. Existing settings, conversation Profile overrides, and illustration phrases keep working.

## Added

- Add daily fortunes, personal theme and tag preferences, and refresh for yourself, a mentioned user, a group, or everyone. The official Agent can view fortunes. Refresh tools require confirmation by default, and the group and global tools are limited to the corresponding administrators ([#8](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/8)).
- Save stars, illustrations, and theme text per conversation, user, and date, so results survive component restarts. Fortune ratings, timezone, and conversation Profile overrides have their own settings ([#8](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/8)).
- Include five themes: Blue Archive, Endfield, Persona 5, Minecraft, and Minimal. They require a configured h2i service ([#8](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/8)).

## Changed

- Move to the AlonaBot 0.7 SDK and component protocol 3.0 ([#9](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/9), [#10](https://github.com/FlanChanXwO/alonabot-plugin-setu/pull/10)).
- License the plugin and contributions under AGPL-3.0 and retain source attribution and third-party notices.
- Ship themes and fonts in `assets/` in release packages. Ordinary Go builds still embed them.
