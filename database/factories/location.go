package factories

import (
	"strings"

	"go.laravel.com/factory"

	"app/models"
)

// Location makes a building, which has no parent.
var Location = factory.New(func(fake *factory.Faker) models.Location {
	return models.Location{
		Name: fake.Company(),
		Code: "LOC-" + strings.ToUpper(fake.Unique().Alphanumeric(8)),
		Type: models.LocationBuilding,
	}
})

// AsFloor and AsArea only set the type. Pass a parent of the right level with a ParentID override.
func AsFloor(_ *factory.Faker, location *models.Location) {
	location.Type = models.LocationFloor
}

func AsArea(_ *factory.Faker, location *models.Location) {
	location.Type = models.LocationArea
}
