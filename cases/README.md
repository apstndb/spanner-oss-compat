# Case index

<!-- Generated with python3 scripts/matrix.py > cases/README.md -->

## Original inputs

The memefish column applies to both pins. `ok` requires an error-free AST round trip. `at` means the parser recovered at the `@` token and returned a syntax error.

The sqlc columns show [static outcomes](sqlc/expected.json) for the [22 inputs](sqlc/cases.json). A single label applies to both revisions. Paired labels show `75191a25` / `88419d89` in that order. A dash marks a stage outside the case. In Generate, `ok` means the tool produced a reader. The `unnest-star` and `struct-array` readers still return incorrect values or fail at runtime. See [the runtime checks](../DESIGN.md) for details.

| Case | memefish | sqlc parse | Analyze | Generate |
| --- | --- | --- | --- | --- |
| identity | ok | ok | - | - |
| index | ok | empty | - | - |
| alter-stamp | ok | error | - | - |
| drop-stamp-update | ok | error | - | - |
| parent | ok | error | - | - |
| interleave | ok | error | - | - |
| qualified-interleave | ok | error | - | - |
| one | ok | ok | ok | error |
| alias | ok | ok | ok | ok |
| by-id | ok | ok | ok | ok |
| reserved-star | ok | ok | ok | string-for-column / ok |
| reserved-explicit | ok | ok | ok | ok |
| catalog-star | ok | ok | ok | string-for-column / ok |
| unnest-star | ok | ok | shape-diff | ok |
| unnest-explicit | ok | ok | error | error |
| struct-array | ok | ok | shape-diff | ok |
| pipe | ok | empty | error | error |
| function-hint | ok | error | error | error |
| in-hint | at | error | error | error |
| graph-table | ok | error | error | error |
| star-except | ok | ok | shape-diff | error |
| star-replace | ok | ok | shape-diff | error |

## Membership and subquery hints

The [82 cases](membership.json) reuse `in-hint` from the original 22. GoogleSQL shows recorded parse results. The other columns show L0 expectations. `at` marks rejection at `@`, `param` at `@values`, and `cte` inside a nested `WITH`. A Go type means both sqlc revisions generate a reader preserving the original SQL. The last column covers only the 12 [runtime controls](../checks/membership_test.go).

| Case | GoogleSQL | memefish | zetajones | sqlc | Native value / reader |
| --- | --- | --- | --- | --- | --- |
| in-hint | ok | at | at | `at` | - |
| in-proj-none | ok | ok | ok | `[]bool` | - |
| in-filter-none | ok | ok | ok | `[]sql.NullInt64` | - |
| in-filter-type | ok | at | at | `at` | - |
| in-proj-method | ok | at | at | `at` | - |
| in-filter-method | ok | at | at | `at` | - |
| in-proj-apply | ok | at | at | `at` | - |
| in-filter-apply | ok | at | at | `at` | - |
| in-unnest-none | ok | ok | ok | `[]bool` | - |
| in-unnest-type | error | at | at | `at` | - |
| in-list-none | ok | ok | ok | `[]bool` | - |
| in-list-type | error | at | at | `at` | - |
| in-singleton-none | ok | ok | ok | `[]bool` | - |
| in-singleton-type | error | at | at | `at` | - |
| in-list-scalar-none | ok | ok | ok | `[]bool` | - |
| in-list-scalar-type | error | at | at | `at` | - |
| in-graph-none | ok | ok | ok | `[]bool` | - |
| in-graph-type | error | at | at | `at` | - |
| in-cte | ok | at | at | `at` | - |
| in-double | ok | at | at | `at` | - |
| in-shards | ok | at | at | `at` | - |
| in-bad-value | ok | at | at | `at` | - |
| in-no-value | error | at | at | `at` | - |
| in-param | error | param | at | `at` | - |
| in-no-rhs | error | at | at | `at` | - |
| in-comments | ok | at | at | `at` | - |
| not-in-proj-none | ok | ok | ok | `[]bool` | - |
| not-in-filter-none | ok | ok | ok | `[]sql.NullInt64` | - |
| not-in-proj-type | ok | at | at | `at` | - |
| not-in-filter-type | ok | at | at | `at` | - |
| not-in-proj-method | ok | at | at | `at` | - |
| not-in-filter-method | ok | at | at | `at` | - |
| not-in-proj-apply | ok | at | at | `at` | - |
| not-in-filter-apply | ok | at | at | `at` | - |
| not-in-unnest-none | ok | ok | ok | `[]bool` | - |
| not-in-unnest-type | error | at | at | `at` | - |
| not-in-list-none | ok | ok | ok | `[]bool` | - |
| not-in-list-type | error | at | at | `at` | - |
| not-in-singleton-none | ok | ok | ok | `[]bool` | - |
| not-in-singleton-type | error | at | at | `at` | - |
| not-in-list-scalar-none | ok | ok | ok | `[]bool` | - |
| not-in-list-scalar-type | error | at | at | `at` | - |
| not-in-graph-none | ok | ok | ok | `[]bool` | - |
| not-in-graph-type | error | at | at | `at` | - |
| not-in-cte | ok | at | at | `at` | - |
| not-in-double | ok | at | at | `at` | - |
| not-in-shards | ok | at | at | `at` | - |
| not-in-bad-value | ok | at | at | `at` | - |
| not-in-no-value | error | at | at | `at` | - |
| not-in-param | error | param | at | `at` | - |
| not-in-no-rhs | error | at | at | `at` | - |
| not-in-comments | ok | at | at | `at` | - |
| exists-type | ok | ok | ok | `[]bool` | true / true |
| not-exists-type | ok | ok | ok | `[]bool` | false / false |
| in-cte-none | ok | cte | ok | `[]bool` | - |
| in-cte-top | ok | at | at | `at` | - |
| in-null-none | ok | ok | ok | `[]bool` | NULL / scan error |
| in-null-type | ok | at | at | `at` | NULL / no reader |
| in-is-true | ok | at | at | `at` | false / no reader |
| in-single-key | ok | at | at | `at` | - |
| in-invalid-method | ok | at | at | `at` | - |
| not-in-cte-none | ok | cte | ok | `[]bool` | - |
| not-in-cte-top | ok | at | at | `at` | - |
| not-in-null-none | ok | ok | ok | `[]bool` | NULL / scan error |
| not-in-null-type | ok | at | at | `at` | NULL / no reader |
| not-in-is-true | ok | at | at | `at` | false / no reader |
| not-in-single-key | ok | at | at | `at` | - |
| not-in-invalid-method | ok | at | at | `at` | - |
| exists-base | ok | ok | ok | `[]sql.NullInt64` | - |
| exists-hash | ok | ok | ok | `[]sql.NullInt64` | - |
| exists-alias | ok | ok | ok | `[]sql.NullInt64` | - |
| exists-apply | ok | ok | ok | `[]sql.NullInt64` | - |
| exists-bad | ok | ok | ok | `[]sql.NullInt64` | - |
| exists-projection-base | ok | ok | ok | `[]bool` | - |
| exists-projection-hash | ok | ok | ok | `[]bool` | - |
| exists-projection-alias | ok | ok | ok | `[]bool` | - |
| exists-projection-apply | ok | ok | ok | `[]bool` | - |
| exists-projection-bad | ok | ok | ok | `[]bool` | - |
| in-is-true-none | ok | ok | ok | `[]bool` | false / false |
| in-value | ok | ok | ok | `[]bool` | true / true |
| not-in-is-true-none | ok | ok | ok | `[]bool` | false / false |
| not-in-value | ok | ok | ok | `[]bool` | false / false |

## Direct parser controls

The [100 synthetic inputs](parser.json) run only through the direct parsers, with source links giving syntax context (linked PRs may still be open). `reject` marks an input parse error, `partial` marks a zetajones error with a surviving statement, and `reparse` marks memefish output that fails to parse again. `type` loses the quoted PROTO name, `span` excludes the trailing comma, and `filter` inserts `WHERE`. A memefish `ok` includes an AST round trip, and a zetajones `ok` confirms one statement of the recorded kind with no error.

| Case | Reference | memefish v0.9.0 | memefish main | zetajones v0.3.0 |
| --- | --- | --- | --- | --- |
| interval-int | [Issue #555](https://github.com/cloudspannerecosystem/memefish/issues/555) | ok | ok | ok |
| interval-expr | [Issue #555](https://github.com/cloudspannerecosystem/memefish/issues/555) | reject | reject | ok |
| interval-column | [Issue #555](https://github.com/cloudspannerecosystem/memefish/issues/555) | reject | reject | ok |
| interval-arg | [Issue #555](https://github.com/cloudspannerecosystem/memefish/issues/555) | reject | reject | ok |
| interval-string | [Issue #431](https://github.com/cloudspannerecosystem/memefish/issues/431) | reject | reject | ok |
| search-unnest | [Issue #518](https://github.com/cloudspannerecosystem/memefish/issues/518) | reject | reject | ok |
| search-add | [Issue #517](https://github.com/cloudspannerecosystem/memefish/issues/517) | reject | reject | ok |
| search-drop | [Issue #517](https://github.com/cloudspannerecosystem/memefish/issues/517) | reject | reject | ok |
| search-stored | [Issue #517](https://github.com/cloudspannerecosystem/memefish/issues/517) | ok | ok | ok |
| braced-typed | [Issue #513](https://github.com/cloudspannerecosystem/memefish/issues/513) | reject | reject | ok |
| braced-typeless | [Issue #513](https://github.com/cloudspannerecosystem/memefish/issues/513) | reject | reject | ok |
| struct-parens | [Issue #513](https://github.com/cloudspannerecosystem/memefish/issues/513) | ok | ok | ok |
| proto-column | [Issue #512](https://github.com/cloudspannerecosystem/memefish/issues/512) | type | type | ok |
| proto-cast | [Issue #511](https://github.com/cloudspannerecosystem/memefish/issues/511) | reject | reject | ok |
| proto-function | [Issue #511](https://github.com/cloudspannerecosystem/memefish/issues/511) | reject | reject | ok |
| proto-qualified | [Issue #512](https://github.com/cloudspannerecosystem/memefish/issues/512) | reject | reject | ok |
| proto-plain | [Issue #512](https://github.com/cloudspannerecosystem/memefish/issues/512) | ok | ok | ok |
| grant-all-tvfs | [Issue #504](https://github.com/cloudspannerecosystem/memefish/issues/504) | reject | reject | reject |
| revoke-all-tvfs | [Issue #504](https://github.com/cloudspannerecosystem/memefish/issues/504) | reject | reject | reject |
| grant-all-functions | [Issue #504](https://github.com/cloudspannerecosystem/memefish/issues/504) | reject | reject | ok |
| revoke-all-functions | [Issue #504](https://github.com/cloudspannerecosystem/memefish/issues/504) | reject | reject | ok |
| grant-tvf | [Issue #504](https://github.com/cloudspannerecosystem/memefish/issues/504) | ok | ok | ok |
| grant-default | [Issue #502](https://github.com/cloudspannerecosystem/memefish/issues/502) | reject | reject | ok |
| revoke-default | [Issue #502](https://github.com/cloudspannerecosystem/memefish/issues/502) | reject | reject | ok |
| grant-named | [Issue #502](https://github.com/cloudspannerecosystem/memefish/issues/502) | ok | ok | ok |
| grant-quoted-default | [Issue #502](https://github.com/cloudspannerecosystem/memefish/issues/502) | ok | ok | ok |
| add-column | [Issue #491](https://github.com/cloudspannerecosystem/memefish/issues/491) | reject | reject | reject |
| alter-column | [Issue #491](https://github.com/cloudspannerecosystem/memefish/issues/491) | reject | reject | reject |
| drop-column | [Issue #491](https://github.com/cloudspannerecosystem/memefish/issues/491) | reject | reject | reject |
| explicit-column | [Issue #491](https://github.com/cloudspannerecosystem/memefish/issues/491) | ok | ok | ok |
| name-safe-cast | [Issue #459](https://github.com/cloudspannerecosystem/memefish/issues/459) | reject | reject | ok |
| name-replace-fields | [Issue #459](https://github.com/cloudspannerecosystem/memefish/issues/459) | reject | reject | ok |
| name-sequence | [PR #509](https://github.com/cloudspannerecosystem/memefish/pull/509) | reject | reject | reject |
| ordinary-cast | [Issue #460](https://github.com/cloudspannerecosystem/memefish/issues/460) | reparse | reparse | ok |
| ordinary-replace | [Issue #460](https://github.com/cloudspannerecosystem/memefish/issues/460) | reparse | reparse | ok |
| special-cast | [Issue #460](https://github.com/cloudspannerecosystem/memefish/issues/460) | ok | ok | ok |
| graph-walk | [Issue #461](https://github.com/cloudspannerecosystem/memefish/issues/461) | reparse | reparse | ok |
| empty-options | [Issue #454](https://github.com/cloudspannerecosystem/memefish/issues/454) | reject | reject | ok |
| empty-export | [Issue #454](https://github.com/cloudspannerecosystem/memefish/issues/454) | reject | reject | ok |
| pseudo-check | [Issue #434](https://github.com/cloudspannerecosystem/memefish/issues/434) | reject | reject | ok |
| quoted-check | [Issue #434](https://github.com/cloudspannerecosystem/memefish/issues/434) | reparse | reparse | ok |
| model-array | [Issue #430](https://github.com/cloudspannerecosystem/memefish/issues/430) | reject | reject | ok |
| model-size | [Issue #430](https://github.com/cloudspannerecosystem/memefish/issues/430) | reject | reject | ok |
| select-comma | [Issue #503](https://github.com/cloudspannerecosystem/memefish/issues/503) | span | span | ok |
| pipe-where | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | ok | ok | ok |
| pipe-extend | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-set | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | ok | ok | ok |
| pipe-drop | [PR #489](https://github.com/cloudspannerecosystem/memefish/pull/489) | reject | ok | ok |
| pipe-rename | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-as | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | ok | ok | ok |
| pipe-order | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-limit | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | ok | ok | ok |
| pipe-sample | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-aggregate | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-join | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-union | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-intersect | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| pipe-except | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |
| gql-filter | [PR #540](https://github.com/cloudspannerecosystem/memefish/pull/540) | filter | filter | ok |
| gql-full | [PR #543](https://github.com/cloudspannerecosystem/memefish/pull/543) | reject | reject | ok |
| gql-call | [PR #547](https://github.com/cloudspannerecosystem/memefish/pull/547) | reject | reject | ok |
| export | [PR #542](https://github.com/cloudspannerecosystem/memefish/pull/542) | reject | reject | ok |
| graph-qualified | [PR #545](https://github.com/cloudspannerecosystem/memefish/pull/545) | reject | reject | ok |
| node-qualified | [PR #546](https://github.com/cloudspannerecosystem/memefish/pull/546) | reject | reject | ok |
| synonym-inline | [PR #544](https://github.com/cloudspannerecosystem/memefish/pull/544) | reject | reject | reject |
| synonym-add | [PR #495](https://github.com/cloudspannerecosystem/memefish/pull/495) | reject | reject | partial |
| synonym-drop | [PR #495](https://github.com/cloudspannerecosystem/memefish/pull/495) | reject | reject | partial |
| rename-table | [PR #496](https://github.com/cloudspannerecosystem/memefish/pull/496) | reject | reject | ok |
| change-create | [PR #497](https://github.com/cloudspannerecosystem/memefish/pull/497) | reject | reject | ok |
| change-alter | [PR #497](https://github.com/cloudspannerecosystem/memefish/pull/497) | reject | reject | ok |
| interleave-index | [PR #494](https://github.com/cloudspannerecosystem/memefish/pull/494) | reject | reject | ok |
| group-hint | [Issue #205](https://github.com/cloudspannerecosystem/memefish/issues/205) | ok | ok | ok |
| lookup-join | [PR #552](https://github.com/cloudspannerecosystem/memefish/pull/552) | reject | ok | ok |
| nulls-order | [PR #538](https://github.com/cloudspannerecosystem/memefish/pull/538) | reject | reject | ok |
| from-scalar | [PR #524](https://github.com/cloudspannerecosystem/memefish/pull/524) | reject | ok | ok |
| fk-null | [PR #479](https://github.com/cloudspannerecosystem/memefish/pull/479) | reject | ok | ok |
| grant-function | [Omni example](https://github.com/apstndb/spanalyzer-research/blob/2590ff812fbd6dec3ab44a994bfaafac3047f725/knowledge/research/runtime-verification/evidence/managed-recheck-20261124/receipt.json#L425-L464) | reject | reject | ok |
| volatile-remote | [Spanner DDL](https://docs.cloud.google.com/spanner/docs/reference/standard-sql/data-definition-language#create_function) | reject | reject | ok |
| volatile-language | [Spanner DDL](https://docs.cloud.google.com/spanner/docs/reference/standard-sql/data-definition-language#create_function) | reject | reject | ok |
| non-deterministic | [Spanner DDL](https://docs.cloud.google.com/spanner/docs/reference/standard-sql/data-definition-language#create_function) | ok | ok | ok |
| json-update | [GoogleSQL DML](https://github.com/google/googlesql/blob/0a80a3b976a6e2e3f892ed615e63ee9c72ea8a3e/docs/data-manipulation-language.md#L1240) | reject | reject | ok |
| json-upsert | [GoogleSQL DML](https://github.com/google/googlesql/blob/0a80a3b976a6e2e3f892ed615e63ee9c72ea8a3e/docs/data-manipulation-language.md#L1240) | reject | reject | ok |
| select-hint | [Issue #205](https://github.com/cloudspannerecosystem/memefish/issues/205) | reject | reject | ok |
| tvf-as | [PR #481](https://github.com/cloudspannerecosystem/memefish/pull/481) | reject | ok | ok |
| tvf-name | [PR #481](https://github.com/cloudspannerecosystem/memefish/pull/481) | reject | ok | ok |
| search-order | [PR #516](https://github.com/cloudspannerecosystem/memefish/pull/516) | reject | ok | reject |
| revoke-function | [Omni example](https://github.com/apstndb/spanalyzer-research/blob/2590ff812fbd6dec3ab44a994bfaafac3047f725/knowledge/research/runtime-verification/evidence/managed-recheck-20261124/receipt.json#L425-L464) | reject | reject | ok |
| grant-default-functions | [Issue #504](https://github.com/cloudspannerecosystem/memefish/issues/504) | reject | reject | ok |
| revoke-default-functions | [Issue #504](https://github.com/cloudspannerecosystem/memefish/issues/504) | reject | reject | ok |
| gql-plain | [PR #543](https://github.com/cloudspannerecosystem/memefish/pull/543) | ok | ok | ok |
| drop-queue | [PR #446](https://github.com/cloudspannerecosystem/memefish/pull/446) | ok | ok | reject |
| alter-queue | [PR #446](https://github.com/cloudspannerecosystem/memefish/pull/446) | ok | ok | reject |
| alter-statistics | [PR #163](https://github.com/cloudspannerecosystem/memefish/pull/163) | ok | ok | reject |
| count-hint | [Issue #205](https://github.com/cloudspannerecosystem/memefish/issues/205) | reject | reject | partial |
| aggregate-order-hint | [Issue #205](https://github.com/cloudspannerecosystem/memefish/issues/205) | reject | reject | ok |
| union-hint | [Issue #205](https://github.com/cloudspannerecosystem/memefish/issues/205) | reject | reject | ok |
| intersect-hint | [Issue #205](https://github.com/cloudspannerecosystem/memefish/issues/205) | reject | reject | ok |
| except-hint | [Issue #205](https://github.com/cloudspannerecosystem/memefish/issues/205) | reject | reject | ok |
| gql-optional | [PR #547](https://github.com/cloudspannerecosystem/memefish/pull/547) | reject | reject | ok |
| aliased-input | [Issue #408](https://github.com/cloudspannerecosystem/memefish/issues/408) | reject | reject | ok |

## yo

Each [reader](yo/readers.json) has a DDL fixture. The comparison packages preserve the first occurrence of each name.

| DDL | Index | Projected columns in order | Repeated |
| --- | --- | --- | --- |
| [items](yo/ddl/items.sql) | ItemsByItemId | `ParentId, ItemId, ItemId` | ItemId |
| [items-control](yo/ddl/items-control.sql) | ItemsByItemId | `ParentId, ItemId` | - |
| [big-2](yo/ddl/big-2.sql) | BigByK | `Id, K` | - |
| [big-1](yo/ddl/big-1.sql) | BigByK | `Id, K, V` | - |
| [big-pk](yo/ddl/big-pk.sql) | BigByK | `Id, K, Id, V` | Id |
| [big-nullable](yo/ddl/big-nullable.sql) | BigByK | `Id, K, V` | - |
| [schema-2](yo/ddl/schema-2.sql) | ByTenantTick | `Id, Tenant, Tick` | - |
| [schema-1](yo/ddl/schema-1.sql) | ByTenantTick | `Id, Tenant, Tick, Score` | - |
| [schema-pk](yo/ddl/schema-pk.sql) | ByTenantTick | `Id, Tenant, Tick, Id, Score` | Id |
| [schema-nullable](yo/ddl/schema-nullable.sql) | ByTenantTick | `Id, Tenant, Tick, Score` | - |
