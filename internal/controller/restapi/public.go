package restapi

import "github.com/gofiber/fiber/v2"

// These are populated by the backend image build. A local build can use the
// configured application version and leave the commit and build time empty.
var (
	buildVersion string
	buildCommit  string
	buildTime    string
)

type buildInfo struct {
	Service string `json:"service"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	BuiltAt string `json:"built_at"`
}

func publicBuildInfo(configuredVersion string) buildInfo {
	version := buildVersion
	if version == "" {
		version = configuredVersion
	}
	return buildInfo{Service: "pipevid-backend", Version: version, Commit: buildCommit, BuiltAt: buildTime}
}

func registerPublicRoutes(app *fiber.App, info buildInfo) {
	app.Get("/healthz", func(ctx *fiber.Ctx) error { return ctx.SendStatus(fiber.StatusOK) })
	app.Get("/version", func(ctx *fiber.Ctx) error { return ctx.JSON(info) })
}
