package groundhogapp

import (
	"context"
	"flag"
	"os"
	"path/filepath"

	"github.com/earthboundkid/hmacsig"
	"github.com/spotlightpa/groundhog/internal/bob"
)

func AddFlags(fl *flag.FlagSet) func() *Services {
	secret := fl.String("signing-secret", "", "`secret` for HMAC cookie signing")
	builder := bob.Builder{
		GitURL:    "",
		RepoPath:  "",
		BuildPath: "",
	}
	fl.StringVar(&builder.GitURL, "builder-git-url", "https://github.com/spotlightpa/poor-richard.git/", "`URL` for repo to clone")
	cachedir, _ := os.UserCacheDir()
	fl.StringVar(&builder.RepoPath, "builder-repo-path", filepath.Join(cachedir, AppName, "repo"),
		"`path` to clone repo into")
	fl.StringVar(&builder.BuildPath, "builder-build-path", filepath.Join(cachedir, AppName, "build"),
		"`path` to clone repo into")

	return func() *Services {
		if *secret == "" {
			logger.Println("WARNING: no signing-secret")
		}
		if _, err := os.Stat(builder.RepoPath); os.IsNotExist(err) {
			logger.Printf("repo %q not found, cloning", builder.RepoPath)
			if log, err := builder.CloneAndInstall(context.Background()); err != nil {
				logger.Print(log)
				logger.Fatal(err)
			}
		}
		return &Services{
			Signer: hmacsig.NewSigner(*secret),
			Bob:    bob.New(context.Background(), &builder),
		}
	}
}
