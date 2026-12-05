package groundhogapp

import (
	"io/fs"

	"github.com/earthboundkid/hmacsig"
	"github.com/spotlightpa/groundhog/internal/sfcache"
)

type Services struct {
	Signer  hmacsig.Signer
	FSCache *sfcache.Cache[fs.FS]
}
