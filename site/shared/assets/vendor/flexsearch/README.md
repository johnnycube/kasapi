# FlexSearch, vendored

Hextra's search uses FlexSearch. By default the theme downloads it from jsDelivr during the build
(`layouts/_partials/scripts/search.html`, `resources.GetRemote`). This copy replaces that download;
`params.search.flexsearch.js` in `hugo.yaml` points to it.

| What | Value |
| --- | --- |
| Package | `flexsearch` on npm, Apache License 2.0 (`LICENSE` in this folder) |
| Version | 0.8.143, the default of Hextra v0.13.0 (`site.Params.search.flexsearch.version`) |
| Source | `https://registry.npmjs.org/flexsearch/-/flexsearch-0.8.143.tgz`, file `package/dist/flexsearch.bundle.min.js` |
| Tarball integrity (registry `dist.integrity`) | `sha512-J7TiCTSdtqSdmd723Bk9Wj5se2gGLLpRwujQztOm45n24VlW53O3H1GpWK/ZslOPB/WzQxwSGDaQ8Pm8RQW89Q==` |
| SHA-256 of `flexsearch.bundle.min.js` | `433e941a8a573ebb9931fc16fc75266ab6b93f569ac2fb4f3dc66882e0416f4c` |

## Updating

When Hextra changes its default version, take the same version:

```
v=<version>
curl -s https://registry.npmjs.org/flexsearch/$v | jq -r .dist.integrity
curl -sO https://registry.npmjs.org/flexsearch/-/flexsearch-$v.tgz
echo "sha512-$(openssl dgst -sha512 -binary flexsearch-$v.tgz | base64 -w0)"   # must equal the line above
tar -xzf flexsearch-$v.tgz
cp package/dist/flexsearch.bundle.min.js package/LICENSE .
sha256sum flexsearch.bundle.min.js
```

Then update the version in `hugo.yaml` and the table above, and review the diff.
