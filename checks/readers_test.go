package checks

import (
	"context"

	"cloud.google.com/go/spanner"

	big_1 "github.com/apstndb/spanner-oss-compat/gen/yo/big_1"
	big_2 "github.com/apstndb/spanner-oss-compat/gen/yo/big_2"
	big_nullable "github.com/apstndb/spanner-oss-compat/gen/yo/big_nullable"
	big_pk "github.com/apstndb/spanner-oss-compat/gen/yo/big_pk"
	items "github.com/apstndb/spanner-oss-compat/gen/yo/items"
	items_control "github.com/apstndb/spanner-oss-compat/gen/yo/items_control"
	reduced_big_pk "github.com/apstndb/spanner-oss-compat/gen/yo/reduced_big_pk"
	reduced_items "github.com/apstndb/spanner-oss-compat/gen/yo/reduced_items"
	reduced_schema_pk "github.com/apstndb/spanner-oss-compat/gen/yo/reduced_schema_pk"
	schema_1 "github.com/apstndb/spanner-oss-compat/gen/yo/schema_1"
	schema_2 "github.com/apstndb/spanner-oss-compat/gen/yo/schema_2"
	schema_nullable "github.com/apstndb/spanner-oss-compat/gen/yo/schema_nullable"
	schema_pk "github.com/apstndb/spanner-oss-compat/gen/yo/schema_pk"
)

// The generated YORODB interfaces are structurally identical. The same calls
// accept an offline recorder or a real read-only transaction.
type runCall func(context.Context, items.YORODB, spanner.KeySet) (any, error)

type adapter struct {
	Read, Reduced, Find runCall
}

var readers = map[string]adapter{
	"items": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return items.ReadItemsByItemID(ctx, tx, keys)
		},
		Reduced: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return reduced_items.ReadItemsByItemID(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return items.FindItemsByItemID(ctx, tx, "item-b")
		},
	},
	"items-control": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return items_control.ReadItemsByItemID(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return items_control.FindItemsByItemID(ctx, tx, "item-b")
		},
	},
	"big-2": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_2.ReadBigTsByK(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_2.FindBigTsByK(ctx, tx, 7)
		},
	},
	"big-1": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_1.ReadBigTsByVK(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_1.FindBigTsByVK(ctx, tx, 7)
		},
	},
	"big-pk": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_pk.ReadBigTsByVKID(ctx, tx, keys)
		},
		Reduced: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return reduced_big_pk.ReadBigTsByVKID(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_pk.FindBigTsByVKID(ctx, tx, 7, 31)
		},
	},
	"big-nullable": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_nullable.ReadBigTsByVK(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return big_nullable.FindBigTsByVK(ctx, tx, 7)
		},
	},
	"schema-2": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_2.ReadVisitsByTenantTick(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_2.FindVisitsByTenantTick(ctx, tx, 7, 12)
		},
	},
	"schema-1": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_1.ReadVisitsByScoreTenantTick(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_1.FindVisitsByScoreTenantTick(ctx, tx, 7, 12)
		},
	},
	"schema-pk": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_pk.ReadVisitsByScoreTenantTickID(ctx, tx, keys)
		},
		Reduced: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return reduced_schema_pk.ReadVisitsByScoreTenantTickID(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_pk.FindVisitsByScoreTenantTickID(ctx, tx, 7, 12, 31)
		},
	},
	"schema-nullable": {
		Read: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_nullable.ReadVisitsByScoreTenantTick(ctx, tx, keys)
		},
		Find: func(ctx context.Context, tx items.YORODB, keys spanner.KeySet) (any, error) {
			return schema_nullable.FindVisitsByScoreTenantTick(ctx, tx, 7, 12)
		},
	},
}
