package groundhogapp

import (
	"context"
	"flag"
	"io/fs"
	"os"

	"github.com/earthboundkid/hmacsig"
	"github.com/spotlightpa/groundhog/internal/fscache"
)

func AddFlags(fl *flag.FlagSet) func() *Services {
	secret := fl.String("signing-secret", "", "`secret` for HMAC cookie signing")

	return func() *Services {
		if *secret == "" {
			logger.Println("WARNING: no signing-secret")
		}
		zc := fscache.New(1, func(ctx context.Context, key string) (fsys fs.FS, err error) {
			// TODO Fix me
			root, err := os.OpenRoot(key)
			if err != nil {
				return nil, err
			}
			return root.FS(), nil
		})
		return &Services{
			Signer:  hmacsig.NewSigner(*secret),
			FSCache: zc,
		}
	}
}
