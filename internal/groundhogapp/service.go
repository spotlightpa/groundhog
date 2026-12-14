package groundhogapp

import (
	"github.com/earthboundkid/hmacsig"
	"github.com/spotlightpa/groundhog/internal/bob"
)

type Services struct {
	Signer hmacsig.Signer
	Bob    *bob.Bob
}
