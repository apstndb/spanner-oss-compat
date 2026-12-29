# Case index

<!-- Generated with python3 scripts/matrix.py > cases/README.md -->

## sqlc

The columns show [static outcomes](sqlc/expected.json) for the [22 inputs](sqlc/cases.json). A single label applies to both revisions. Paired labels show `75191a25` / `88419d89` in that order. A dash marks a stage outside the case. In Generate, `ok` means the tool produced a reader. The `unnest-star` and `struct-array` readers still return incorrect values or fail at runtime. See [the runtime checks](../DESIGN.md) for details.

| Case | Parse | Analyze | Generate |
| --- | --- | --- | --- |
| identity | ok | - | - |
| index | empty | - | - |
| alter-stamp | error | - | - |
| drop-stamp-update | error | - | - |
| parent | error | - | - |
| interleave | error | - | - |
| qualified-interleave | error | - | - |
| one | ok | ok | error |
| alias | ok | ok | ok |
| by-id | ok | ok | ok |
| reserved-star | ok | ok | string-for-column / ok |
| reserved-explicit | ok | ok | ok |
| catalog-star | ok | ok | string-for-column / ok |
| unnest-star | ok | shape-diff | ok |
| unnest-explicit | ok | error | error |
| struct-array | ok | shape-diff | ok |
| pipe | empty | error | error |
| function-hint | error | error | error |
| in-hint | error | error | error |
| graph-table | error | error | error |
| star-except | ok | shape-diff | error |
| star-replace | ok | shape-diff | error |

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
