# Current relation model

This describes the legacy image-booru relation machinery still in the code. It is not the target
model; the roadmap reworks it into work-level book relations.

- `internal/relations` is an operator-declared graph over image rows:
  - `duplicate` groups (`dup_groups`, `dup_group_members`)
  - `alternate` groups (`alt_groups`, `alt_group_members`)
  - `version` parent/child chains (`version_edges`)
  - `derivative` edges (`derivative_edges`)
  - `not_related` pair suppressions
- Auto-candidates come from pHash BK-tree nearest neighbours and tag-pair similarity. Candidates
  land in `potential_relation_pairs` for a review session.
- Pair rules: one relation kind per pair; version chains have one parent and one child; derivative
  has one source per pair and cannot cycle; duplicate/alternate groups resolve cross-conflicts.
- Tag copy/merge/transfer and conflict handling live in the same service.
- Web routes for `/relations` are gone; the service, API handlers and templates remain dormant.

For books this must become a work-level model: editions, formats, translations, duplicates and
derivatives grouped under one work rather than an image-to-image graph.
