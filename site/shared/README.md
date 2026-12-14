# shared/

What the docs sites of johanneskueber.com have in common, on top of the [Hextra](https://github.com/imfing/hextra)
theme: the version picker, search per version, what search engines and answer engines read, the base stylesheet and the
checks. It is the same directory, byte for byte, in every repository that has such a site. Change it in one, then copy
it to the others:

```sh
site/shared/sync.sh ../loupe ../stellwerk …           # copy
site/shared/sync.sh --check ../loupe ../stellwerk …   # compare
```

A file at the same place in the site's own `layouts/` or `assets/` wins over the one here, so a site that needs
something else overrides it there and leaves this directory alone. That depends on the order of the mounts in
`hugo.yaml`, since Hugo takes the first of two for layouts and the last for assets: `layouts` before `shared/layouts`,
`shared/assets` before `assets`. `check.sh` fails on the wrong order when it matters.

| Path | What it is |
|---|---|
| `versions.py` | The versions of the site: `cut` records a release, `check` finds stale config, `labels` reads the newest patches from the git tags |
| `check.sh` | Builds the site without network, once as it is published and once with the coming release, and checks both; `check-deploy.py`, `check-hosts.py`, `check-links.py` and `a11y-check.mjs` are its parts |
| `layouts/_partials/docs/` | Version picker and notice, canonical link, JSON-LD, social cards, the Markdown of a page |
| `layouts/_partials/{head,navbar,navbar-link,sidebar}.html`, `scripts/search.html`, `shortcodes/card.html`, `_markup/render-link.html`, `assets/js/flexsearch.js` | Hextra v0.13.0's files with the changes that the comment at their top names. `layouts/404.html` and `_partials/favicons.html` replace the theme's. Compare them again when the theme is updated |
| `layouts/404.html`, `_partials/docs/error-document.html` | The page for an address that does not exist, and the `.htaccess` that makes Apache show it. The upload step of the workflow has to keep files that begin with a dot |
| `layouts/llms.txt`, `*.markdown.md`, `_shortcodes/*.markdown.md` | `/llms.txt`, and every page as Markdown at its address with `.md`, with absolute links |
| `assets/css/custom.css` | The base look and the accessibility fixes; names no colour and no font |
| `assets/css/shared.css` | The version picker, the notice on older versions |
| `assets/vendor/flexsearch/`, `licenses/` | The pinned search library, and the licences of what every site ships |

## Release a version

A new minor or major release needs its docs: cut them in the release commit, before the tag.

```sh
site/shared/versions.py cut 1.4.0   # content/ becomes versions/v1.4/, the latest; commit it with the release
site/shared/check.sh
```

Before you cut, read `content/` for what stops being true with the release: a roadmap, "not yet", "planned for 1.4".

The deploy runs on the tag and stops when the docs of that minor are missing. A patch release needs nothing: the deploy
reads its number and date from the tag. When a patch changed what the docs say, copy them again with
`versions.py cut 1.4.1 --docs`.

Between the release commit and the tag, `main` has the docs of a release that is not out. `versions.py labels` stops a
deploy then, also one by hand. Pushing the tag starts the right one.

## Correct a released page

Edit it in `versions/vX.Y/content/`, and in `content/` where the next version says the same. Push it to `main`, then run
the workflow there by hand.

That run publishes the site as it is on `main`. Only the pages are kept per version. `hugo.yaml`, `layouts/`, `assets/`
and the release notes are not: a change there for the coming release is published too. Compare with the newest release
first, `git log vX.Y.Z.. -- site`.

## A patch of an older minor

1.4 is out, and 1.3.6 is tagged on a commit that has no docs of 1.4. The deploy of that tag stops: it would take 1.4 off
the site. `versions.py labels` says so, and the release itself is fine. The way in:

1. Put the notes of 1.3.6 on `main`, where the site has its own, and change `versions/v1.3/content/` there if the patch
   changed what the docs say.
2. Run the workflow on `main` by hand. It finds the tag `v1.3.6` and shows its number and date for 1.3.

## Shortcodes and Markdown

A page's Markdown has the shortcodes rendered too. One that writes HTML needs a second file for it,
`layouts/_shortcodes/<name>.markdown.md`; `callout` has one here. `check.sh` fails when HTML of the theme is left in the
Markdown. Links may be written as in any page: they come out absolute, to the `.md` of the page in the same version.

## A site under a path

Several sites can share a host, each under its own path (`baseURL: https://host/kasapi/`). Each deploy runs
`rsync --delete`, so the workflow has to name the directory, `subpath: kasapi/`, and needs `deploy-static-page.yaml` v12
or newer. `check.sh` fails when one of them is missing, and when a job of the same repository that deploys to the root of
the host does not exclude the path.

## Links to other parts of the host

A site under a path, such as `/kasapi/`, may link to the rest of its host. `check.sh` lists those links and does not
follow them. It fails when one begins with a directory that the site has itself, such as `/docs/`: then the path is
missing. `params.releaseURL` takes a full address or a path in the site, `/releases/v{version}/`.

In `content/`, a link to the notes of the coming release (`/releases/v1.5.0/`) is listed until the release is cut, not a
failure. From then on the page has to exist.
