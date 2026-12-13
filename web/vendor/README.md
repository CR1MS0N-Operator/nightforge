# Vendored dashboard assets

`harnessd` is a local dashboard and must render without sending third-party
requests. These assets are pinned copies of the exact upstream artifacts used
by `web/index.html`; their licenses are included beside them.

| Package | Version | Files | SHA-256 |
|---------|---------|-------|---------|
| Bootstrap | 5.3.3 | `bootstrap/bootstrap.min.css` | `3c8f27e6009ccfd710a905e6dcf12d0ee3c6f2ac7da05b0572d3e0d12e736fc8` |
| Bootstrap | 5.3.3 | `bootstrap/bootstrap.bundle.min.js` | `0833b2e9c3a26c258476c46266e6877fc75218625162e0460be9a3a098a61c6c` |
| Bootstrap Icons | 1.11.3 | `bootstrap-icons/bootstrap-icons.css` | `4ffa6bea4304d2eda418683f56261685ed47bf00995039f27e5ad62d53938d2d` |
| Bootstrap Icons | 1.11.3 | `bootstrap-icons/fonts/bootstrap-icons.woff2` | `476adf42b40325098fcfa8b36ab3e769186bb4f6ce6a249753e2e1a9c22bf99e` |
| Bootstrap Icons | 1.11.3 | `bootstrap-icons/fonts/bootstrap-icons.woff` | `bb1de989b83970f6f4e54de1cd974c5cba55b73582da5e1b225a6d0edf029483` |
| Chart.js | 4.4.7 | `chart.js/chart.umd.min.js` | `206b6e8bb00fc7bba2c7ee80ca41db3e9e05ba7be0aa35abeba9cfd5357f5d0e` |

Runtime assets came from the version-pinned jsDelivr URLs formerly referenced
by `web/index.html`. License texts came from the upstream project tags. When
updating a package, update every file, license, version and hash in the same
commit; do not re-add remote script or stylesheet URLs to the dashboard.
