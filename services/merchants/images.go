package merchants

import (
	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// StoreLogo guarda el logotipo en el disco público y devuelve su ruta.
func StoreLogo(r *web.Request, upload *web.Upload) (string, error) {
	if upload == nil {
		return "", nil
	}

	return upload.Store(r, storage.Use("public"), "merchants")
}
