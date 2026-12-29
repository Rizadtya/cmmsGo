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

	return web.DiskFile(storage.From(r), *asset.PhotoPath)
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

	old, err := actions.RemoveAssetPhoto(r, &asset)
	if err != nil {
		return web.Fail(err)
	}
	assets.CleanupPhoto(r, old)

	notify.Success(r, "Foto aset berhasil dihapus.")
	return web.RedirectRoute("assets.edit", "asset", &asset)
}
