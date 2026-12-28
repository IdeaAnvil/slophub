# Compile-time plugins

Gitea's plugin layer lives in `modules/plugins` and `modules/plugins/web`. Plugins are normal Go packages linked into the binary; there is no runtime loading.

## Registering a plugin

A plugin package registers its metadata in `init()`:

```go
plugins.Register(plugins.Plugin{
    Name:         "my-plugin",
    Templates:    templatesFS, // root contains templates, e.g. home.tmpl
    Public:       publicFS,    // root contains assets, e.g. assets/img/logo.svg
    Locales:      localesFS,   // root contains locale_en-US.json files
    ThemeSources: []string{"plugins/my-plugin/web_src/css/themes/theme-example.css"},
    FrontendScripts: []string{"plugins/my-plugin/web_src/js/index.ts"},
    FrontendStyles:  []string{"plugins/my-plugin/web_src/css/index.css"},
})
```

Add the package as a blank import in `routers/init.go` so it is linked into both the server and integration tests.

Layers are evaluated in registration order:

1. `custom/templates` and `custom/public`
2. plugin template/public layers in registration order (first registered plugin wins on duplicate paths)
3. built-in templates/public assets

## Extension points

- **Routes:** `pluginsweb.OnRoutes(point, handler)` receives a typed `*pluginsweb.RouteAPI`. Route points and available middleware:
  - `web.root`: `Router`, `ReqSignIn`, `ReqSignOut`, `OptSignIn`, `CrossOriginProtect`, `AdminReq`, `ReqRepoActionsReader`, `MustEnableActions`
  - `web.admin`: `Router` (already mounted under `/-/admin` behind `AdminReq`)
  - `web.repo.pull`: `Router` (already mounted under `/{username}/{reponame}/pulls/{index}`), `ReqRepoActionsReader`, `MustEnableActions`
- **Events:** `pluginsweb.On(name, handler)` / `pluginsweb.Emit(ctx, name, payload)`. Events receive the web `*context.Context` and an untyped payload:
  - `web.home` (nil): home page template data
  - `auth.signup.page` (nil): signup page template data; raw form values are available via `ctx.Req.FormValue`
  - `auth.signup.validate` (nil): validate signup form input, set `ctx.Data["HasError"]` / `ctx.Flash.Error` to re-render the form
  - `auth.signup.created` (`*user_model.User`): runs after the user row was created, before post-creation handling
  - `user.profile.settings` (nil): profile settings template data
  - `user.avatar.post` (`*plugins.AvatarPostRequest`): intercept the avatar settings POST; set `Handled` and optionally `Err`
- **Default avatars:** `plugins.OnAvatarURL(resolver)` lets a plugin resolve default avatar URLs; the first non-empty result wins.
- **Locales:** JSON files in a plugin's `Locales` filesystem are merged into the matching core locale at startup (`locale_en-US.json` merges into `options/locale/locale_en-US.json`, with plugin keys taking precedence). Plugins may add keys only for their own templates/messages.
- **Frontend:** entries listed in `FrontendScripts` and `FrontendStyles` are built by Vite (discovered automatically under `plugins/*/web_src`), loaded on every page after core assets, and must use paths relative to the repository root. Plugin theme CSS files under `plugins/*/web_src/css/themes/theme-*.css` are discovered by the production theme loader; in Vite dev mode declare them in `ThemeSources`. In dev mode only `plugins/*/web_src/` is proxied by Vite.
- **Assets regeneration:** `make generate-images` also runs `plugins/slophub/tools/generate-assets.ts`, which regenerates the Slophub avatars and logo/favicon PNGs from `plugins/slophub/assets/*.svg`.

## Template precedence

Plugin templates override built-in templates as whole files, so copied core templates must be kept in sync with upstream changes. Prefer small hook templates or `custom/templates` overrides where possible.

## Built-in example

All Slophub-specific features live in `plugins/slophub`:

- templates and public assets are embedded in the package
- route handlers for wallpapers and pull request actions/artifacts
- hooks for home page title, Slophub avatars, profile settings and onboarding
- frontend TypeScript/Vue/CSS under `plugins/slophub/web_src`
- CSS themes under `plugins/slophub/web_src/css/themes`

The AI review workflow in `tools/ai-review.*` is a standalone Gitea Actions workflow and intentionally does not depend on the server plugin layer.
