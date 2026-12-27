package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

// Asset makes an operational asset in a location of its own.
var Asset = factory.New(func(fake *factory.Faker) models.Asset {
	return models.Asset{
		AssetCode:   "AST-" + strings.ToUpper(fake.Unique().Alphanumeric(8)),
		Name:        fake.Words(2),
		Category:    fake.Pick(models.AssetCategories...),
		Status:      models.AssetOperational,
		Criticality: models.CriticalityMedium,
	}
}).For(Location, "location")
