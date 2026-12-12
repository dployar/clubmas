package avatars

import (
	"io"

	"go.laravel.com/web"
)

// File es la imagen a subir, independiente de cómo llegó al servidor.
type File interface {
	// Name es el nombre original del archivo, sin ruta.
	Name() string
	// Open abre el contenido para lectura.
	Open() (io.ReadCloser, error)
}

// FromUpload adapta un archivo subido en un formulario multipart.
func FromUpload(upload *web.Upload) File {
	if upload == nil {
		return nil
	}

	return uploadFile{upload: upload}
}

type uploadFile struct {
	upload *web.Upload
}

func (u uploadFile) Name() string {
	return u.upload.Name
}

func (u uploadFile) Open() (io.ReadCloser, error) {
	return u.upload.Open()
}
