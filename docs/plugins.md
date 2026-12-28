# Compile-time plugins

Gitea's plugin layer lives in `modules/plugins` and `modules/plugins/web`. Plugins are normal Go packages linked into the binary; there is no runtime loading.

## Registering a plugin

A plugin package registers its metadata in `init()`:

```go
plugins.Register(plugins.Plugin{
    Name:      "my-plugin",
    Templates: templatesFS, // root contains templates, e.g. home.tmpl
    Public:    publicFS,    // root contains assets, e.g. assets/img/logo.svg
    FrontendScripts: []string{"plugins/my-plugin/web_src/js/index.ts"},
    FrontendStyles:  []string{"plugins/my-plugin/web_src/css/index.css"},
})
```

Add the package as a blank import in `routers/init.go` so it is linked into both the server and integration tests.

Layers are evaluated in registration order:

1. `custom/templates` and `custom/public`
2. plugin template/public layers
3. built-in templates/public assets

## Extension points

- **Routes:** `pluginsweb.OnRoutes("web.root" | "web.admin" | "web.repo.pull", handler)` receives the router and core middleware helpers.
- **Events:** `pluginsweb.On(name, handler)` / `pluginsweb.Emit(ctx, name, payload)` for template-data hooks and request interception. Core hook names currently include `web.home`, `auth.signup.page`, `auth.signup.validate`, `auth.signup.created`, `user.profile.settings` and `user.avatar.post`.
- **Default avatars:** `plugins.OnAvatarURL(resolver)` lets a plugin resolve default avatar URLs.
- **Frontend:** entries listed in `FrontendScripts` and `FrontendStyles` are built by Vite (discovered automatically under `plugins/*/web_src`), loaded on every page after core assets, and must use paths relative to the repository root. Plugin theme CSS files under `plugins/*/web_src/css/themes/theme-*.css` are picked up by the theme loader.

## Built-in example

All Slophub-specific features live in `plugins/slophub`:

- templates and public assets are embedded in the package
- route handlers for wallpapers and pull request actions/artifacts
- hooks for home page title, Slophub avatars, profile settings and onboarding
- frontend TypeScript/Vue/CSS under `plugins/slophub/web_src`
- CSS themes under `plugins/slophub/web_src/css/themes`

The AI review workflow in `tools/ai-review.*` is a standalone Gitea Actions workflow and intentionally does not depend on the server plugin layer.
