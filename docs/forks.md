# Forks

By default every box takes its updates from this repository's releases. If you fork Notturno and change it, press
**Update** and the original's binary would replace yours. To have your own releases instead:

1. **On GitHub**: in your fork, open *Actions* and enable the workflows (a fork starts with them off).
2. **Publish a release**: push a tag like `v0.1.0` (`git tag v0.1.0 && git push origin v0.1.0`). The *release* workflow
   builds the binaries and publishes the release; it needs no setup. The *new release* workflow (Actions → *new
   release* → *Run workflow*) does the same after running the tests, but it pushes the tag with a deploy key: create
   an SSH key pair, add the public key in *Settings → Deploy keys* with write access, and the private key as the
   secret `RELEASE_DEPLOY_KEY`.
3. **On the box**: set `NOTTURNO_RELEASES_REPO=you/notturno` in the service's environment (`/etc/notturno/env`) and
   restart it. *Updates* then looks at your releases. A value that is not like `owner/repo` turns updates off, with a
   message: it never falls back to the original's.
4. **To install from your fork**: `curl -fsSL https://raw.githubusercontent.com/you/notturno/main/install.sh | NOTTURNO_REPO=you/notturno sh`.
