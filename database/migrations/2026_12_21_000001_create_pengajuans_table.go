package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/models"
)

func createPengajuansTable(ctx context.Context) error {
	statuses := make([]string, len(models.Statuses))
	for i, status := range models.Statuses {
		statuses[i] = string(status)
	}

	return schema.Create(ctx, "pengajuans", func(table *schema.Blueprint) {
		table.ID()
		table.String("judul")
		table.Text("deskripsi")
		table.Enum("status", statuses...).Default(string(models.StatusDraft))
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.Timestamps()
		table.SoftDeletes()

		// Index komposit mengikuti pola query: daftar milik user (difilter status,
		// diurutkan created_at) dan daftar admin (difilter status saja).
		table.Index("user_id", "deleted_at", "status", "created_at")
		table.Index("deleted_at", "status", "created_at")
	})
}
