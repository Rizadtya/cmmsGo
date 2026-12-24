package assetphotos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/assets"
	"app/models"
	"app/policies"
	"app/support/notify"
)

// Show streams the asset photo from the private disk after the policy check.
func Show(r *web.Request) *web.Response {
	asset, err := model.FromRoute[models.Asset](r, "asset")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.ViewAsset(&asset)); err != nil {
		return web.Fail(err)
	}
	if asset.PhotoPath == nil || *asset.PhotoPath == "" {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.Use(assets.PhotoDisk), *asset.PhotoPath)
}

// Destroy clears photo_path in a logged update, then deletes the file.
func Destroy(r *web.Request) *web.Response {
	asset, err := model.FromRoute[models.Asset](r, "asset")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateAsset(&asset)); err != nil {
		return web.Fail(err)
	}
	if asset.PhotoPath == nil || *asset.PhotoPath == "" {
		return web.Abort(http.StatusNotFound)
	}

	empty := ""
	old, err := actions.UpdateAsset(r, &asset, actions.AssetInput{
		AssetCode: asset.AssetCode, Name: asset.Name, Category: asset.Category,
		LocationID: asset.LocationID, Status: asset.Status, Criticality: asset.Criticality,
		Brand: asset.Brand, Model: asset.Model, SerialNumber: asset.SerialNumber,
		PurchaseDate: asset.PurchaseDate, WarrantyUntil: asset.WarrantyUntil, Notes: asset.Notes,
		PhotoPath: &empty,
	})
	if err != nil {
		return web.Fail(err)
	}
	assets.CleanupPhoto(r, old)

	notify.Success(r, "Foto aset berhasil dihapus.")
	return web.RedirectRoute("assets.edit", "asset", &asset)
}
