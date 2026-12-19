package registry

import "embed"

//go:embed plugins/themes
var FS embed.FS

const ThemesDir = "plugins/themes"
const LightThemeDir = ThemesDir + "/light"
