package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

var SparePart = factory.New(func(fake *factory.Faker) models.SparePart {
	return models.SparePart{
		PartNumber: "SP-" + strings.ToUpper(fake.Unique().Alphanumeric(8)),
		Name:       fake.Company(),
		Unit:       "pcs",
		Stock:      10,
		MinStock:   2,
	}
})
