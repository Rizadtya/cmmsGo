package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func assetForm(code string, locationID int64, extra map[string]string) url.Values {
	form := url.Values{
		"asset_code":  {code},
		"name":        {"Pompa Utama"},
		"category":    {"utility"},
		"location_id": {locationIDString(locationID)},
		"status":      {"operational"},
		"criticality": {"high"},
	}
	for k, v := range extra {
		form.Set(k, v)
	}
	return form
}

func locationIDString(id int64) string { return strconv.FormatInt(id, 10) }

func TestAssetStoreNormalizesCodeAndRejectsCaseInsensitiveDuplicate(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	location := client.Create(factories.Location)
	form := assetForm(" pmp-01 ", location.ID, map[string]string{"location_id": locationIDString(location.ID)})

	client.ActingAs(&admin).Post("/assets", form).AssertRedirectContains("/assets/")

	stored, err := model.Query[models.Asset]().WhereEq("asset_code", "PMP-01").First(client.Context())
	if err != nil {
		t.Fatalf("expected asset PMP-01 to be stored: %v", err)
	}

	form.Set("asset_code", "pmp-01")
	client.ActingAs(&admin).Post("/assets", form).AssertInvalid("asset_code")

	// Updating the asset itself with the same code stays valid.
	client.ActingAs(&admin).Put("/assets/"+locationIDString(stored.ID), form).AssertRedirectContains("/assets/")
}

func TestAssetWarrantyDates(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	location := client.Create(factories.Location)
	lid := locationIDString(location.ID)

	client.ActingAs(&admin).Post("/assets", assetForm("W-1", location.ID, map[string]string{
		"location_id": lid, "warranty_until": "2030-01-01",
	})).AssertRedirectContains("/assets/")

	client.ActingAs(&admin).Post("/assets", assetForm("W-2", location.ID, map[string]string{
		"location_id": lid, "purchase_date": "2030-01-02", "warranty_until": "2030-01-01",
	})).AssertInvalid("warranty_until")

	client.ActingAs(&admin).Post("/assets", assetForm("W-3", location.ID, map[string]string{
		"location_id": lid, "purchase_date": "2030-01-01", "warranty_until": "2030-01-01",
	})).AssertRedirectContains("/assets/")
}

func TestAssetIndexSearchAndPageClamp(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	location := client.Create(factories.Location)
	for _, code := range []string{"A-1", "A_2", "A%3"} {
		client.Create(factories.Asset.State(func(_ *factory.Faker, a *models.Asset) {
			a.AssetCode, a.LocationID = code, location.ID
		}))
	}

	client.ActingAs(&admin).Get("/assets?q=%25").
		AssertProp("assets.total", 1)
	client.ActingAs(&admin).Get("/assets?q=_").
		AssertProp("assets.total", 1)
	client.ActingAs(&admin).Get("/assets?page=99&status=bogus").
		AssertProp("assets.current_page", 1).
		AssertProp("assets.total", 3)
}

func TestAssetShowHidesDetailsFromRequester(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.AsAdmin))
	requester := client.Create(factories.User.State(factories.AsRequester))
	location := client.Create(factories.Location)
	client.ActingAs(&admin).Post("/assets", assetForm("S-1", location.ID, map[string]string{
		"location_id": locationIDString(location.ID), "brand": "Grundfos", "notes": "rahasia",
	})).AssertRedirectContains("/assets/")
	asset, err := model.Query[models.Asset]().WhereEq("asset_code", "S-1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/assets/" + locationIDString(asset.ID)

	client.ActingAs(&requester).Get(path).
		AssertProp("asset.asset_code", "S-1").
		AssertPropMissing("asset.brand").
		AssertPropMissing("asset.notes").
		AssertPropMissing("activity")

	client.ActingAs(&admin).Get(path).
		AssertProp("asset.brand", "Grundfos").
		AssertDeferred("activity")

	client.ActingAs(&admin).Get("/assets/999999").AssertNotFound()
}
