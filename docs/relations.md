# Relations

The legacy image-booru relation stack was removed. `internal/relations`, its handlers, templates,
API endpoints, review session, duplicate page, pHash/tag-pair candidate queue, and its ten
tables (`dup_groups`, `dup_group_members`, `alt_groups`, `alt_group_members`, `version_edges`,
`derivative_edges`, `not_related_pairs`, `relation_session`, `potential_relation_pairs`,
`collection_find_relations`) are gone. A migration drops them from existing libraries.

What replaces it:

- **Formats** are files under one language edition.
- **Translations** are editions under one work.
- **Same-book cleanup** is **Merge works** (first selected is target); **Remove** unlinks a
  copy/edition into its own work; **Delete** removes bytes.
- **Related books** (same author/series/year) remain metadata-derived on the work page.
- Manual work-to-work links (adaptation/derivative/related) are not implemented yet; they are a
  small future table, not the old pair graph.

The pHash column/helpers remain dormant; no similarity queue or review UI exists. The OpenAPI
spec is intentionally stale until the final cleanup pass.
