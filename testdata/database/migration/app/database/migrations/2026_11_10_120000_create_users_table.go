package migrations

import "context"

func createUsersTable(ctx context.Context) error { return createKeysTable(ctx) }
