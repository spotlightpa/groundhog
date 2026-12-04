package groundhogapp

import (
	"github.com/earthboundkid/hmacsig"
	"github.com/spotlightpa/groundhog/internal/fscache"
)

type Services struct {
	Signer  hmacsig.Signer
	FSCache *fscache.Cache
}
