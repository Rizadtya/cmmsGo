package commands

import (
	"context"

	"go.laravel.com/schedule"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Command("inspire").Hourly()
	s.Call("pm:generate", GeneratePreventive).Hourly().WithoutOverlapping().OnOneRunner()
}
