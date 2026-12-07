# Unreleased

## Added

- Chat phrases can request a specific number of pictures with tags, using common Chinese classifiers, tag separators, and built-in aliases.
- Administrators can use conversation Profiles to select SFW, R18, or a random rating per request. Conversations that allow R18 also accept an explicit `r18` marker for one request.
- The official Agent can use `get_setu_image` to send pictures to the current conversation under the same rating and count rules as chat phrases.
- Optional automatic revocation deletes confirmed messages after a configured delay according to the rating sent. It is disabled by default and requires adapter support and permission to use the adapter instance.
