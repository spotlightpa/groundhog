package groundhogapp

import (
	"flag"

	"github.com/earthboundkid/hmacsig"
)

func AddFlags(fl *flag.FlagSet) func() *Services {
	secret := fl.String("signing-secret", "", "`secret` for HMAC cookie signing")

	return func() *Services {
		if *secret == "" {
			logger.Println("WARNING: no signing-secret")
		}
		zc := NewZipCache()
		return &Services{
			Signer:  hmacsig.NewSigner(*secret),
			FSCache: zc,
		}
	}
}
