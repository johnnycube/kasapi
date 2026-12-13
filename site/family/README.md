# family/

What the websites of the four tools for all-inkl.com have in common, on top of `shared/`: colors, fonts, the bar that
switches between the tools, the footer, the layout of the start page, the icons and the cards for link previews. The
hub at <https://allinkl.johanneskueber.com/> uses it too. It is the same directory, byte for byte, in all four
repositories. Change it in kasapi, then copy it to the others:

```sh
site/family/sync.sh ../terraform-provider-allinkl ../cert-manager-webhook-all-inkl ../external-dns-webhook-all-inkl
site/family/sync.sh --check ../terraform-provider-allinkl …   # compare
```

| Path | What it is |
|---|---|
| `data/family.yaml` | the tools, and the two DNS records of the hub written in the syntax of each tool. A release that changes a snippet changes this file |
| `layouts/home.html` | the start page of a tool |
| `layouts/_partials/banner.html` | the bar over the navbar |
| `layouts/_partials/custom/` | the footer with the notice; `head-end.html`, which loads `tool.css` |
| `layouts/_partials/family/` | the parts the hub and the start page are made of |
| `assets/css/tokens.css` | the palette |
| `assets/css/site.css` | everything else about the look |
| `assets/og/` | the card for link previews of each tool, and the font for the title on it |
| `static/fonts/` | Spline Sans and Spline Sans Mono, both latin subsets, with their licenses |
| `icons/<tool>/` | the favicons |
| `brand.sh` | draws the icons and the cards |

The design is a zone listing on continuous paper. The fields of a record have one color each, the same in every
notation: zone green, name plum, type blue, data brown. The mark of a tool is a zone of four records with the tool's
own one in bold; the hub is the dot at the end of a name, the root of the DNS.

## What a site has to set

1. **Mounts** in `hugo.yaml`. Of two mounts Hugo takes the first for layouts and the last for assets, so `family/`
   stands between the site's own files and `shared/` in both, in opposite order:

   ```yaml
   - { source: layouts, target: layouts }
   - { source: family/layouts, target: layouts }
   - { source: shared/layouts, target: layouts }
   - { source: shared/assets, target: assets }
   - { source: family/assets, target: assets }
   - { source: assets, target: assets }
   - { source: static, target: static }
   - { source: family/static, target: static }
   - { source: family/icons/terraform, target: static }
   - { source: family/data/family.yaml, target: data/family.yaml }
   ```

   The folder below `icons/` is the id of the tool: `kasapi`, `terraform`, `cert-manager` or `external-dns`.

2. **The tool**, with the same id, and the card, under `params`:

   ```yaml
   family: { tool: terraform }
   seo:
     card: { base: og/card-terraform.png, font: og/title.ttf, color: "#17241c", x: 80, y: 190, size: 66 }
   ```

   An unknown id fails the build.

3. **The palette where `shared/check.sh` looks for it**, as a link, and no other palette:

   ```sh
   ln -s ../../family/assets/css/tokens.css site/assets/css/tokens.css
   ```

4. **No `layouts/home.html` and no `assets/css/site.css`** of its own: they would replace the ones here. Rules that one
   site needs alone go into `assets/css/tool.css`, which is loaded last.

5. **The start page** in the front matter of `content/_index.md`:

   ```yaml
   statement: A Terraform provider for all-inkl.com      # the heading
   lead: One or two sentences, inline Markdown.
   actions:                                              # the first one is the button
     - { text: Get started, link: /docs/getting-started }
     - { text: Resources, link: /docs/resources }
   record: web                                           # web or cert: the record shown in the syntax of the tool
   ```

   The Markdown below the front matter follows under it. kasapi and Terraform have snippets for both
   records, cert-manager only for `cert`, external-dns only for `web`. A record without a snippet fails the build.

6. **The footer**: `params.footer.text` is the sentence about the license, `menu.footer` the links. The notice that the
   projects are unofficial and the imprint are in the layout.

7. **The licenses of the two fonts** in the table of `content/licences.md`: `/fonts/SplineSans-OFL.txt` and
   `/fonts/SplineSansMono-OFL.txt`.

The links in the bar begin at the root of the host (`/terraform/`). On a local server they lead nowhere, unless all
sites are built into one directory.
