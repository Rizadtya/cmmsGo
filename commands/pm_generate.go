package commands

import (
	"context"
	"strconv"

	"go.laravel.com/console"

	"app/actions"
)

// PMGenerate creates preventive work orders from due maintenance schedules.
type PMGenerate struct{}

func (*PMGenerate) Name() string { return "pm:generate" }
func (*PMGenerate) Description() string {
	return "Buat work order preventive dari jadwal PM yang jatuh tempo"
}

func (*PMGenerate) Run(ctx context.Context, c *console.Console) error {
	result, err := actions.GeneratePreventiveWorkOrders(ctx)
	c.Line("Dibuat: " + strconv.Itoa(result.Generated) + ", Dinonaktifkan: " + strconv.Itoa(result.Deactivated) + ", Gagal: " + strconv.Itoa(result.Failed))
	return err
}

// GeneratePreventive is the scheduled entry point. It returns an error when
// any schedule failed so the scheduler reports it.
func GeneratePreventive(ctx context.Context) error {
	_, err := actions.GeneratePreventiveWorkOrders(ctx)
	return err
}
