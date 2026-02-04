package builder

import (
	"os"

	"mikrossg/internal/content"
	generator "mikrossg/internal/generators"
	theme "mikrossg/internal/themes"
)

func Build(dev bool) error {
	os.RemoveAll("public")
	os.MkdirAll("public", 0755)

	site, err := content.LoadSite()
	if err != nil {
		return err
	}

	generator.Generate(site, dev)
	theme.CopyStatic()

	os.WriteFile("public/.nojekyll", []byte{}, 0644)

	return nil
}
